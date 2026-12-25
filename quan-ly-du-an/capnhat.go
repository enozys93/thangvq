package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"qlda/chuky"
)

// Cập nhật chương trình từ màn hình Cài đặt. Chương trình không có đăng nhập, nên việc này
// chỉ nhận từ chính máy đang chạy và chỉ nhận gói có chữ ký của người phát hành.

var khoaCongKhai = "lE+yLEc3DhzxP/w63jN+NwDILpdEb1DIb+UGx1FGzHI=" // khoá kiểm chữ ký; khoá bí mật không nằm trong mã nguồn
var choBanMoi = "90s"                                             // chờ bản mới trả lời trước khi quay lại bản cũ

const (
	bienLoiCapNhat  = "QLDA_LOI_CAP_NHAT"  // bản cũ được mở lại: lý do chưa cập nhật được
	bienDangCapNhat = "QLDA_DANG_CAP_NHAT" // bản mới đang được theo dõi: lỗi thì thoát ngay, không chờ Enter
)

type banMoi struct {
	phieu chuky.Phieu
	tep   string // tệp chạy mới, đã kiểm và chạy thử, nằm cạnh tệp đang chạy
}

func taiCho(r *http.Request) bool {
	a, err := netip.ParseAddr(ipCua(r))
	if err != nil || !a.Unmap().IsLoopback() {
		return false
	}
	h := tachHost(r.Host)
	b, err := netip.ParseAddr(h)
	return h == "localhost" || err == nil && b.Unmap().IsLoopback()
}

// moiHon so hai phiên bản dạng 1.2.3.
func moiHon(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < max(len(x), len(y)); i++ {
		so := func(s []string) int {
			if i >= len(s) {
				return 0
			}
			n, _ := strconv.Atoi(s[i])
			return n
		}
		if so(x) != so(y) {
			return so(x) > so(y)
		}
	}
	return false
}

func kiemGoi(b []byte) ([]byte, chuky.Phieu, error) {
	exe, p, err := chuky.Mo(khoaCongKhai, b)
	if err != nil {
		return nil, p, loiNhap("Không nhận tệp này: %s.", err)
	}
	if he := runtime.GOOS + "/" + runtime.GOARCH; p.He != he {
		return nil, p, loiNhap("Bản này dành cho %s, máy này là %s.", p.He, he)
	}
	if !moiHon(p.PhienBan, phienBan) {
		return nil, p, loiNhap("Đang chạy bản %s, tệp này là bản %s nên không cần cập nhật.", phienBan, p.PhienBan)
	}
	return exe, p, nil
}

func tepCanh(exe, duoi string) string {
	e := filepath.Ext(exe)
	return strings.TrimSuffix(exe, e) + duoi + e
}

// datBanMoi ghi tệp chạy mới cạnh tệp cũ và chạy thử để chắc máy này mở được nó.
func datBanMoi(dangChay string, exe []byte, p chuky.Phieu) (*banMoi, error) {
	t := tepCanh(dangChay, "-moi")
	if err := os.WriteFile(t, exe, 0o755); err != nil {
		return nil, loiNhap("Không ghi được vào thư mục chương trình: %s", err)
	}
	ctx, huy := context.WithTimeout(context.Background(), 30*time.Second)
	defer huy()
	ra, err := exec.CommandContext(ctx, t, "-phien-ban").Output()
	if err != nil || strings.TrimSpace(string(ra)) != p.PhienBan {
		os.Remove(t)
		return nil, loiNhap("Máy này không chạy được bản mới (%v). Có thể phần mềm diệt virus đang chặn. Chương trình vẫn dùng bản cũ.", err)
	}
	return &banMoi{phieu: p, tep: t}, nil
}

func (m *May) duongCapNhat(w http.ResponseWriter, r *http.Request) {
	if !taiCho(r) {
		traJSON(w, 403, map[string]any{"loi": "Chỉ cập nhật được trên máy đang chạy chương trình, mở bằng http://localhost:" + m.cong})
		return
	}
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 120<<20))
	if err != nil {
		traLoi(w, loiNhap("Tệp quá lớn hoặc gửi chưa trọn"))
		return
	}
	exe, p, err := kiemGoi(b)
	if err != nil {
		traLoi(w, err)
		return
	}
	kq := map[string]any{"phien_ban": p.PhienBan, "dang_dung": phienBan, "noi_dung": p.NoiDung}
	if r.URL.Query().Get("ghi") != "1" { // chỉ xem trước
		traJSON(w, 200, kq)
		return
	}
	if !m.dangCapNhat.CompareAndSwap(false, true) {
		traLoi(w, loiNhap("Đang cập nhật rồi, hãy chờ"))
		return
	}
	tep, err := os.Executable()
	var bm *banMoi
	if err == nil {
		bm, err = datBanMoi(tep, exe, p)
	}
	if err != nil {
		m.dangCapNhat.Store(false)
		traLoi(w, err)
		return
	}
	m.loiCapNhat.Store("")
	traJSON(w, 200, kq)
	http.NewResponseController(w).Flush()
	m.capNhat <- bm
}

func chepTep(tu, den string) error {
	a, err := os.Open(tu)
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := os.Create(den)
	if err != nil {
		return err
	}
	_, err = io.Copy(b, a)
	return errors.Join(err, b.Sync(), b.Close())
}

// chepDuLieu chép tệp SQLite đã đóng, kèm tệp -wal nếu còn, và bỏ tệp phụ cũ ở nơi đến.
func chepDuLieu(tu, den string) error {
	for _, d := range []string{"-wal", "-shm"} {
		if err := thuLai(func() error { return os.Remove(den + d) }); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if err := chepTep(tu, den); err != nil {
		return err
	}
	if i, err := os.Stat(tu + "-wal"); err == nil && i.Size() > 0 {
		return chepTep(tu+"-wal", den+"-wal")
	}
	return nil
}

// thuLai làm lại trong vài giây: trên Windows, phần mềm diệt virus hay tiến trình vừa tắt
// còn giữ tệp trong giây lát.
func thuLai(f func() error) (err error) {
	for i := 0; i < 20; i++ {
		if err = f(); err == nil || os.IsNotExist(err) {
			return err
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

func doiTen(tu, den string) error { return thuLai(func() error { return os.Rename(tu, den) }) }

// thamSoMoLai: mở lại với đúng tham số cũ, nhưng không mở thêm trình duyệt và không nạp minh hoạ.
func thamSoMoLai(cu []string) []string {
	ds := []string{"-khong-mo"}
	for _, a := range cu {
		if t := strings.TrimLeft(a, "-"); t != "minh-hoa" && !strings.HasPrefix(t, "minh-hoa=") && t != "khong-mo" {
			ds = append(ds, a)
		}
	}
	return ds
}

// thayBan chạy sau khi máy chủ và tệp dữ liệu đã đóng: sao lưu, thay tệp chạy, mở bản mới và
// theo dõi. Bản mới không lên thì khôi phục cả tệp chạy lẫn số liệu rồi mở lại bản cũ.
func thayBan(exe, tepDL, cong string, thamSo []string, bm *banMoi) error {
	cu := tepCanh(exe, "-cu")
	luu := filepath.Join(filepath.Dir(tepDL), "sao-luu", "truoc-khi-len-ban-"+bm.phieu.PhienBan+".db")
	moLai := func(loi error) error {
		fmt.Println("CHƯA CẬP NHẬT ĐƯỢC, mở lại bản cũ:", loi)
		os.Remove(bm.tep)
		_, err := moBan(exe, thamSo, bienLoiCapNhat+"="+loi.Error())
		return err
	}
	fmt.Println("Đang cập nhật lên bản", bm.phieu.PhienBan, "- đừng đóng cửa sổ này...")
	if err := os.MkdirAll(filepath.Dir(luu), 0o755); err != nil {
		return moLai(err)
	}
	if err := chepDuLieu(tepDL, luu); err != nil {
		return moLai(fmt.Errorf("không sao lưu được số liệu: %w", err))
	}
	if err := thuLai(func() error { return os.Remove(cu) }); err != nil && !os.IsNotExist(err) {
		return moLai(fmt.Errorf("không xoá được bản cũ hơn %s: %w", filepath.Base(cu), err))
	}
	if err := doiTen(exe, cu); err != nil {
		return moLai(fmt.Errorf("không thay được tệp chạy: %w", err))
	}
	if err := doiTen(bm.tep, exe); err != nil {
		if e := doiTen(cu, exe); e != nil {
			return fmt.Errorf("%w; hãy đổi tên %s thành %s bằng tay", errors.Join(err, e), filepath.Base(cu), filepath.Base(exe))
		}
		return moLai(fmt.Errorf("không thay được tệp chạy: %w", err))
	}

	tt, err := moBan(exe, thamSo, bienDangCapNhat+"=1")
	if err == nil {
		if err = choLen(tt, cong, bm.phieu.PhienBan); err == nil {
			fmt.Println("Đã lên bản", bm.phieu.PhienBan)
			return nil // bản mới dùng tiếp cửa sổ này
		}
		tt.lenh.Process.Kill()
		<-tt.xong
	}
	hong := err
	if err := thuLai(func() error { return os.Remove(exe) }); err != nil {
		if err := doiTen(exe, tepCanh(exe, "-hong")); err != nil {
			return fmt.Errorf("bản mới lỗi (%w) và không khôi phục được tệp chạy: %v", hong, err)
		}
	}
	if err := errors.Join(doiTen(cu, exe), chepDuLieu(luu, tepDL)); err != nil {
		return fmt.Errorf("bản mới lỗi (%w) và không khôi phục được: %v. Số liệu nằm ở %s", hong, err, luu)
	}
	return moLai(fmt.Errorf("bản %s không chạy được trên máy này (%w)", bm.phieu.PhienBan, hong))
}

type tienTrinh struct {
	lenh *exec.Cmd
	xong chan struct{}
}

func moBan(exe string, thamSo []string, moiTruong ...string) (*tienTrinh, error) {
	c := exec.Command(exe, thamSo...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, bienLoiCapNhat+"=") && !strings.HasPrefix(e, bienDangCapNhat+"=") {
			c.Env = append(c.Env, e)
		}
	}
	c.Env = append(c.Env, moiTruong...)
	if err := c.Start(); err != nil {
		return nil, err
	}
	t := &tienTrinh{c, make(chan struct{})}
	go func() { c.Wait(); close(t.xong) }()
	return t, nil
}

func choLen(t *tienTrinh, cong, pb string) error {
	cho, err := time.ParseDuration(choBanMoi)
	if err != nil {
		cho = 90 * time.Second
	}
	het := time.After(cho)
	for {
		select {
		case <-t.xong:
			return errors.New("tự tắt ngay khi mở")
		case <-het:
			return fmt.Errorf("không trả lời sau %s", cho)
		case <-time.After(300 * time.Millisecond):
		}
		if banDangChay(cong) == pb {
			return nil
		}
	}
}

// banDangChay trả về phiên bản đang nghe ở cổng này, hoặc rỗng.
func banDangChay(cong string) string {
	c := http.Client{Timeout: 3 * time.Second}
	r, err := c.Get("http://localhost:" + cong + "/api/may-chu")
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	var j struct {
		PhienBan string `json:"phien_ban"`
	}
	if r.StatusCode != 200 || json.NewDecoder(r.Body).Decode(&j) != nil {
		return ""
	}
	return j.PhienBan
}
