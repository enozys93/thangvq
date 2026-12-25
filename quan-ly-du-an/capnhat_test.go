package main

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"qlda/chuky"
)

const heMay = runtime.GOOS + "/" + runtime.GOARCH

func khoaThu(t *testing.T) (string, ed25519.PrivateKey) {
	t.Helper()
	c, b, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(c), b
}

func goiThu(t *testing.T, b ed25519.PrivateKey, exe []byte, p chuky.Phieu) []byte {
	t.Helper()
	g, err := chuky.Dong(b, exe, p)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// suaGoi thay nội dung một tệp trong gói zip, giữ nguyên phần còn lại.
func suaGoi(t *testing.T, g []byte, ten string, f func([]byte) []byte) []byte {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(g), int64(len(g)))
	if err != nil {
		t.Fatal(err)
	}
	var ra bytes.Buffer
	z := zip.NewWriter(&ra)
	for _, x := range r.File {
		o, _ := x.Open()
		nd, _ := io.ReadAll(o)
		if x.Name == ten {
			nd = f(nd)
		}
		w, _ := z.Create(x.Name)
		w.Write(nd)
	}
	z.Close()
	return ra.Bytes()
}

func TestKiemGoiCapNhat(t *testing.T) {
	cu := khoaCongKhai
	defer func() { khoaCongKhai = cu }()
	c, b := khoaThu(t)
	_, la := khoaThu(t)
	khoaCongKhai = c
	exe := []byte("tệp chạy")
	tot := goiThu(t, b, exe, chuky.Phieu{PhienBan: "99.0", He: heMay, NoiDung: "Mới"})
	if e, p, err := kiemGoi(tot); err != nil || !bytes.Equal(e, exe) || p.NoiDung != "Mới" {
		t.Fatal("gói đúng phải nhận:", err)
	}
	doi := func(tu, den string) func([]byte) []byte {
		return func(x []byte) []byte { return bytes.Replace(x, []byte(tu), []byte(den), 1) }
	}
	for ten, g := range map[string][]byte{
		"khoá lạ":           goiThu(t, la, exe, chuky.Phieu{PhienBan: "99.0", He: heMay}),
		"sửa tệp chạy":      suaGoi(t, tot, chuky.TepChay, doi("tệp", "mã độc")),
		"sửa phiên bản":     suaGoi(t, tot, chuky.TepKy, doi("99.0", "99.1")),
		"sửa nội dung mới":  suaGoi(t, tot, chuky.TepKy, doi("Mới", "Khác")),
		"bỏ chữ ký":         suaGoi(t, tot, chuky.TepKy, func([]byte) []byte { return []byte("{}") }),
		"bản đang chạy":     goiThu(t, b, exe, chuky.Phieu{PhienBan: phienBan, He: heMay}),
		"bản cũ hơn":        goiThu(t, b, exe, chuky.Phieu{PhienBan: "1.0", He: heMay}),
		"hệ điều hành khác": goiThu(t, b, exe, chuky.Phieu{PhienBan: "99.0", He: "plan9/386"}),
		"không phải zip":    []byte("abc"),
	} {
		if _, _, err := kiemGoi(g); err == nil {
			t.Error("phải từ chối:", ten)
		}
	}
	if !moiHon("1.10", "1.9") || moiHon("1.2", "1.2.0") || moiHon("1.2", "1.3") {
		t.Error("so phiên bản sai")
	}
}

func TestCapNhatChiTaiMayChu(t *testing.T) {
	bv, err := TaoBaoVe("", "")
	if err != nil {
		t.Fatal(err)
	}
	d := TaoMay(khoThu(t), bv, "8080").Duong()
	for _, c := range []struct {
		ip, host string
		ma       int
	}{
		{"192.168.1.20:5000", "192.168.1.5:8080", 403},
		{"192.168.1.20:5000", "localhost:8080", 403}, // máy khác tự ghi Host
		{"127.0.0.1:5000", "192.168.1.5:8080", 403},
		{"127.0.0.1:5000", "localhost:8080", 400}, // được vào, nhưng tệp không phải gói cập nhật
		{"[::1]:5000", "[::1]:8080", 400},
	} {
		r := httptest.NewRequest("POST", "/api/cap-nhat?ghi=1", strings.NewReader("abc"))
		r.RemoteAddr, r.Host = c.ip, c.host
		r.Header.Set("X-QLDA", "1")
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		if w.Code != c.ma {
			t.Errorf("%s → %s: mã %d, cần %d", c.ip, c.host, w.Code, c.ma)
		}
	}
}

// Thử thật từ đầu đến cuối: dựng tệp chạy, cập nhật qua HTTP, xem tiến trình mới và số liệu.
func TestCapNhatThat(t *testing.T) {
	if testing.Short() {
		t.Skip("phải dựng nhiều tệp chạy")
	}
	congKhai, bi := khoaThu(t)
	duoi := ""
	if runtime.GOOS == "windows" {
		duoi = ".exe"
	}
	dung := t.TempDir()
	dungTep := func(ten, noi string, them ...string) []byte {
		t.Helper()
		ra := filepath.Join(dung, ten+duoi)
		c := exec.Command("go", append(append([]string{"build", "-o", ra}, them...), noi)...)
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("dựng %s: %v\n%s", ten, err, b)
		}
		b, err := os.ReadFile(ra)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	x := func(pb string) string {
		return "-ldflags=-X main.phienBan=" + pb + " -X main.khoaCongKhai=" + congKhai + " -X main.choBanMoi=5s"
	}
	v1, v2 := dungTep("v1", ".", x("91.0")), dungTep("v2", ".", x("92.0"))
	// Bản hỏng: báo đúng phiên bản khi chạy thử, nhưng khi mở thật thì phá tệp dữ liệu rồi tắt hoặc treo.
	hong := func(ten, cuoi string) []byte {
		f := filepath.Join(dung, ten+".go")
		os.WriteFile(f, []byte(`package main
import ("fmt"; "os"; "time")
func main() {
	if os.Args[1] == "-phien-ban" { fmt.Println("92.0"); return }
	for i, a := range os.Args { if a == "-du-lieu" { os.WriteFile(os.Args[i+1], []byte("hong"), 0o644); os.WriteFile(os.Args[i+1]+"-wal", []byte("hong"), 0o644) } }
	`+cuoi+`
	_ = time.Now
}`), 0o644)
		return dungTep(ten, f)
	}
	for _, c := range []struct {
		ten  string
		exe  []byte
		sang string // phiên bản sau cùng
		loi  string
	}{
		{"len", v2, "92.0", ""},
		{"tat", hong("tat", "os.Exit(1)"), "91.0", "tự tắt"},
		{"treo", hong("treo", "time.Sleep(time.Minute)"), "91.0", "không trả lời"},
	} {
		t.Run(c.ten, func(t *testing.T) {
			l, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			cong := strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
			l.Close()
			goc, err := os.MkdirTemp("", "qlda thử") // có dấu cách và dấu tiếng Việt như thư mục thật
			if err != nil {
				t.Fatal(err)
			}
			ten := "qlda-thu-" + c.ten + "-" + cong + duoi
			exe, dl := filepath.Join(goc, ten), filepath.Join(goc, "du-lieu", "qlda.db")
			os.WriteFile(exe, v1, 0o755)
			nk, _ := os.Create(filepath.Join(goc, "nhat-ky.txt"))
			cha := exec.Command(exe, "-cong", cong, "-du-lieu", dl, "-khong-mo")
			cha.Stdout, cha.Stderr = nk, nk
			t.Cleanup(func() {
				if runtime.GOOS == "windows" {
					exec.Command("taskkill", "/F", "/IM", ten).Run()
				} else {
					exec.Command("pkill", "-f", ten).Run()
				}
				nk.Close()
				if t.Failed() {
					b, _ := os.ReadFile(nk.Name())
					t.Logf("%s", b)
				}
				time.Sleep(500 * time.Millisecond)
				os.RemoveAll(goc)
			})
			if err := cha.Start(); err != nil {
				t.Fatal(err)
			}
			t.Parallel() // chỉ song song từ đây: vừa ghi tệp chạy vừa mở tiến trình khác thì Linux báo tệp đang bận
			xongCha := make(chan error, 1)
			go func() { xongCha <- cha.Wait() }()
			goi := func(pp, dg string, than []byte) (int, map[string]any) {
				r, _ := http.NewRequest(pp, "http://localhost:"+cong+dg, bytes.NewReader(than))
				r.Header.Set("X-QLDA", "1")
				r.Header.Set("X-Nguoi-Dung", "Thu")
				r.Header.Set("Content-Type", "application/json")
				p, err := http.DefaultClient.Do(r)
				if err != nil {
					return 0, nil
				}
				defer p.Body.Close()
				j := map[string]any{}
				json.NewDecoder(p.Body).Decode(&j)
				return p.StatusCode, j
			}
			cho := func(dk func(map[string]any) bool) map[string]any {
				t.Helper()
				for i := 0; i < 200; i++ {
					if ma, j := goi("GET", "/api/may-chu", nil); ma == 200 && dk(j) {
						return j
					}
					time.Sleep(200 * time.Millisecond)
				}
				t.Fatal("chờ quá lâu")
				return nil
			}
			cho(func(j map[string]any) bool { return j["phien_ban"] == "91.0" })
			if ma, j := goi("POST", "/api/b/chuong_trinh", []byte(`{"ma":"GIU","ten":"Phải còn nguyên"}`)); ma != 200 {
				t.Fatal(ma, j)
			}
			g := goiThu(t, bi, c.exe, chuky.Phieu{PhienBan: "92.0", He: heMay})
			if ma, j := goi("POST", "/api/cap-nhat", g); ma != 200 || j["phien_ban"] != "92.0" {
				t.Fatal("xem trước:", ma, j)
			}
			if ma, j := goi("POST", "/api/cap-nhat?ghi=1", g); ma != 200 {
				t.Fatal("cập nhật:", ma, j)
			}
			j := cho(func(j map[string]any) bool {
				l, _ := j["loi_cap_nhat"].(string)
				return j["phien_ban"] == c.sang && strings.Contains(l, c.loi) && (c.loi == "") == (l == "")
			})
			if j["tai_cho"] != true {
				t.Error("localhost phải được coi là máy chủ")
			}
			if _, j := goi("GET", "/api/all?nam=0", nil); !strings.Contains(chuoi(j), "Phải còn nguyên") {
				t.Error("mất số liệu")
			}
			if ma, j := goi("POST", "/api/b/chuong_trinh", []byte(`{"ma":"SAU","ten":"Ghi tiếp được"}`)); ma != 200 {
				t.Error("không ghi tiếp được:", ma, j)
			}
			if _, err := os.Stat(filepath.Join(goc, "du-lieu", "sao-luu", "truoc-khi-len-ban-92.0.db")); err != nil {
				t.Error("phải có bản sao lưu:", err)
			}
			nay, _ := os.ReadFile(exe)
			if can := map[string][]byte{"91.0": v1, "92.0": v2}[c.sang]; !bytes.Equal(nay, can) {
				t.Error("tệp chạy không đúng bản")
			}
			if _, err := os.Stat(tepCanh(exe, "-moi")); err == nil {
				t.Error("còn sót tệp -moi")
			}
			select {
			case err := <-xongCha:
				if err != nil {
					t.Error("tiến trình cũ thoát lỗi:", err)
				}
			case <-time.After(10 * time.Second):
				t.Error("tiến trình cũ chưa thoát")
			}
		})
	}
}

func chuoi(v any) string { b, _ := json.Marshal(v); return string(b) }
