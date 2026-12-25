package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

//go:embed web
var tepWeb embed.FS

type May struct {
	kho     *Kho
	phat    *Phat
	bv      *BaoVe
	cong    string
	mu      sync.Mutex
	nho     map[int64][]byte // /api/all đã nén theo năm, dùng lại khi chưa ai sửa
	nhoRev  int64
	nhoNgay string

	capNhat     chan *banMoi // có bản mới đã kiểm xong, chờ thay
	dangCapNhat atomic.Bool
	loiCapNhat  atomic.Value // string: lý do lần cập nhật trước không thành
}

func TaoMay(k *Kho, bv *BaoVe, cong string) *May {
	m := &May{kho: k, bv: bv, phat: TaoPhat(), cong: cong, capNhat: make(chan *banMoi, 1)}
	m.loiCapNhat.Store("")
	k.KhiDoi = m.phat.CoMoi
	return m
}

func (m *May) hom() string { return m.kho.gio().Format("2006-01-02") }

func aiCua(r *http.Request) Ai {
	t, _ := url.QueryUnescape(r.Header.Get("X-Nguoi-Dung"))
	return Ai{Ten: sachTen(t), IP: ipCua(r)}
}

func sachTen(t string) string {
	t = strings.TrimSpace(strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, t))
	if r := []rune(t); len(r) > 60 {
		t = string(r[:60])
	}
	return t
}

func traJSON(w http.ResponseWriter, ma int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(ma)
	json.NewEncoder(w).Encode(v)
}

func traLoi(w http.ResponseWriter, err error) {
	var ln LoiNhap
	var xd LoiXungDot
	switch {
	case errors.As(err, &xd):
		traJSON(w, 409, map[string]any{"loi": xd.Error(), "xung_dot": xd})
	case errors.As(err, &ln):
		traJSON(w, 400, map[string]any{"loi": err.Error()})
	case errors.Is(err, errKhongCo):
		traJSON(w, 404, map[string]any{"loi": err.Error()})
	default:
		log.Println("LỖI:", err)
		traJSON(w, 500, map[string]any{"loi": "Lỗi máy chủ: " + err.Error()})
	}
}

func docThan(w http.ResponseWriter, r *http.Request, v any) error {
	if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
		return loiNhap("Phải gửi dạng JSON")
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v); err != nil {
		return loiNhap("Dữ liệu gửi lên không đọc được")
	}
	return nil
}

func soQ(r *http.Request, k string) int64 {
	n, _ := strconv.ParseInt(r.URL.Query().Get(k), 10, 64)
	return n
}
func soP(r *http.Request, k string) int64 {
	n, _ := strconv.ParseInt(r.PathValue(k), 10, 64)
	return n
}

func (m *May) tatCa(nam int64) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rev, err := m.kho.Rev()
	if err != nil {
		return nil, err
	}
	hom := m.hom()
	if m.nho == nil || m.nhoRev != rev || m.nhoNgay != hom {
		m.nho, m.nhoRev, m.nhoNgay = map[int64][]byte{}, rev, hom
	}
	if b := m.nho[nam]; b != nil {
		return b, nil
	}
	dl, rev2, err := m.kho.TaiHet()
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	err = json.NewEncoder(z).Encode(map[string]any{"rev": rev2, "bang": dl, "tinh": TinhToan(dl, hom, nam), "meta": dsBang})
	if err == nil {
		err = z.Close()
	}
	if err != nil {
		return nil, err
	}
	if rev2 == rev && len(m.nho) < 16 {
		m.nho[nam] = buf.Bytes()
	}
	return buf.Bytes(), nil
}

func (m *May) Duong() http.Handler {
	x := http.NewServeMux()
	web, _ := fs.Sub(tepWeb, "web")
	tinhTai := http.FileServerFS(web)
	x.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		tinhTai.ServeHTTP(w, r)
	})
	x.HandleFunc("GET /api/all", func(w http.ResponseWriter, r *http.Request) {
		b, err := m.tatCa(soQ(r, "nam"))
		if err != nil {
			traLoi(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Write(b)
			return
		}
		z, err := gzip.NewReader(bytes.NewReader(b))
		if err == nil {
			io.Copy(w, z)
		}
	})
	x.HandleFunc("GET /api/su-kien", func(w http.ResponseWriter, r *http.Request) {
		rev, err := m.kho.Rev()
		if err != nil {
			traLoi(w, err)
			return
		}
		m.phat.ServeHTTP(w, r, rev, sachTen(r.URL.Query().Get("ten")))
	})
	ghi := func(w http.ResponseWriter, r *http.Request, lo string, f func(*phien) (any, error)) {
		ai := aiCua(r)
		if ai.Ten == "" {
			traLoi(w, loiNhap("Hãy nhập tên của bạn trước khi sửa"))
			return
		}
		var kq any
		if err := m.kho.Ghi(ai, lo, func(p *phien) (err error) { kq, err = f(p); return }); err != nil {
			traLoi(w, err)
			return
		}
		traJSON(w, 200, kq)
	}
	x.HandleFunc("POST /api/b/{bang}", func(w http.ResponseWriter, r *http.Request) {
		moi := Dong{}
		if err := docThan(w, r, &moi); err != nil {
			traLoi(w, err)
			return
		}
		delete(moi, "sua_luc")
		ghi(w, r, "", func(p *phien) (any, error) { return p.tao(r.PathValue("bang"), moi) })
	})
	x.HandleFunc("PATCH /api/b/{bang}/{id}", func(w http.ResponseWriter, r *http.Request) {
		var t struct{ Moi, Cu Dong }
		if err := docThan(w, r, &t); err != nil {
			traLoi(w, err)
			return
		}
		ghi(w, r, "", func(p *phien) (any, error) { return p.sua(r.PathValue("bang"), soP(r, "id"), t.Moi, t.Cu) })
	})
	x.HandleFunc("DELETE /api/b/{bang}/{id}", func(w http.ResponseWriter, r *http.Request) {
		ghi(w, r, "", func(p *phien) (any, error) {
			return map[string]bool{"xong": true}, p.xoa(r.PathValue("bang"), soP(r, "id"))
		})
	})
	x.HandleFunc("POST /api/tao-du-an", func(w http.ResponseWriter, r *http.Request) {
		moi := Dong{}
		if err := docThan(w, r, &moi); err != nil {
			traLoi(w, err)
			return
		}
		delete(moi, "sua_luc")
		ghi(w, r, maLo(m.kho.gio(), "du-an-moi"), func(p *phien) (any, error) { return p.taoDuAn(moi) })
	})
	x.HandleFunc("POST /api/hoan-tac/{id}", func(w http.ResponseWriter, r *http.Request) {
		ghi(w, r, "", func(p *phien) (any, error) {
			return map[string]bool{"xong": true}, p.hoanTac(soP(r, "id"))
		})
	})
	x.HandleFunc("POST /api/hoan-tac-lo/{lo}", func(w http.ResponseWriter, r *http.Request) {
		ghi(w, r, maLo(m.kho.gio(), "hoan-tac"), func(p *phien) (any, error) {
			n, err := p.hoanTacLo(r.PathValue("lo"))
			return map[string]int{"so": n}, err
		})
	})
	x.HandleFunc("GET /api/nhat-ky", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		ds, err := m.kho.NhatKy(LocNhatKy{DuAn: soQ(r, "du_an"), Truoc: soQ(r, "truoc"), BanGhi: soQ(r, "ban_ghi"),
			Bang: q.Get("bang"), HanhDong: q.Get("hanh_dong"), Tim: strings.TrimSpace(q.Get("tim"))})
		if err != nil {
			traLoi(w, err)
			return
		}
		traJSON(w, 200, ds)
	})
	x.HandleFunc("GET /api/may-chu", func(w http.ResponseWriter, r *http.Request) {
		sl := []map[string]any{}
		ds, _ := filepath.Glob(filepath.Join(m.kho.thuMucSaoLuu(), "*.db"))
		tt := []os.FileInfo{}
		for _, d := range ds {
			if s, err := os.Stat(d); err == nil {
				tt = append(tt, s)
			}
		}
		sort.SliceStable(tt, func(i, j int) bool { return tt[i].ModTime().After(tt[j].ModTime()) }) // mới nhất trước
		for _, s := range tt {
			sl = append(sl, map[string]any{"ten": s.Name(), "kb": s.Size() / 1024})
		}
		tep, _ := filepath.Abs(m.kho.tep)
		traJSON(w, 200, map[string]any{"dia_chi": diaChiMay(m.bv, m.cong), "tep": tep, "sao_luu": sl, "phien_ban": phienBan,
			"tai_cho": taiCho(r), "loi_cap_nhat": m.loiCapNhat.Load()})
	})
	x.HandleFunc("POST /api/cap-nhat", m.duongCapNhat)
	taiVe := func(w http.ResponseWriter, ten, kieu string) {
		w.Header().Set("Content-Type", kieu)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": ten}))
		w.Header().Set("Cache-Control", "no-store")
	}
	x.HandleFunc("GET /api/sao-luu", func(w http.ResponseWriter, r *http.Request) {
		tam, err := os.MkdirTemp("", "qlda")
		if err != nil {
			traLoi(w, err)
			return
		}
		defer os.RemoveAll(tam)
		f := filepath.Join(tam, "qlda.db")
		if err := m.kho.SaoLuu(f); err != nil {
			traLoi(w, err)
			return
		}
		b, err := os.ReadFile(f)
		if err != nil {
			traLoi(w, err)
			return
		}
		taiVe(w, "qlda-"+m.kho.gio().Format("2006-01-02-1504")+".db", "application/octet-stream")
		w.Write(b)
	})
	x.HandleFunc("GET /api/xuat.xlsx", func(w http.ResponseWriter, r *http.Request) {
		dl, rev, err := m.kho.TaiHet()
		if err != nil {
			traLoi(w, err)
			return
		}
		b, err := XuatExcel(dl, TinhToan(dl, m.hom(), soQ(r, "nam")), rev, m.kho.gio())
		if err != nil {
			traLoi(w, err)
			return
		}
		taiVe(w, "quan-ly-du-an-"+m.kho.gio().Format("2006-01-02")+".xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Write(b)
	})
	// ?ghi=1 mới ghi thật; không có thì chỉ xem trước các thay đổi.
	x.HandleFunc("POST /api/nap-excel", func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 30<<20))
		if err != nil {
			traLoi(w, loiNhap("Tệp quá lớn (tối đa 30 MB)"))
			return
		}
		kq := &KetQuaNap{}
		lo := maLo(m.kho.gio(), "nap-excel")
		chay := func(p *phien) error { return p.napExcel(b, kq) }
		if r.URL.Query().Get("ghi") == "1" {
			ghi(w, r, lo, func(p *phien) (any, error) {
				if err := chay(p); err != nil {
					return nil, err
				}
				if len(kq.Loi) > 0 {
					return nil, loiNhap("Tệp còn %d lỗi, chưa ghi gì vào chương trình", len(kq.Loi))
				}
				return kq, nil
			})
			return
		}
		errThu := errors.New("xem thu")
		err = m.kho.Ghi(aiCua(r), lo, func(p *phien) error {
			if err := chay(p); err != nil {
				return err
			}
			return errThu // huỷ giao dịch
		})
		if err != errThu {
			traLoi(w, err)
			return
		}
		traJSON(w, 200, kq)
	})
	return m.bv.Boc(x)
}

func (m *May) MayChu(dc string) *http.Server {
	return &http.Server{Addr: dc, Handler: m.Duong(), ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout: 60 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 2 * time.Minute}
}
