package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

var homThu = time.Date(2026, 6, 15, 9, 0, 0, 0, time.Local)

func khoThu(t *testing.T) *Kho {
	t.Helper()
	k, err := MoKho(filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { k.Dong() })
	k.gio = func() time.Time { return homThu }
	if err := k.KhoiTao(); err != nil {
		t.Fatal(err)
	}
	return k
}

func ghi(t *testing.T, k *Kho, f func(p *phien) error) {
	t.Helper()
	if err := k.Ghi(Ai{Ten: "Thử", IP: "127.0.0.1"}, "", f); err != nil {
		t.Fatal(err)
	}
}

func taoThu(t *testing.T, k *Kho, b string, d Dong) int64 {
	t.Helper()
	var id int64
	ghi(t, k, func(p *phien) error {
		r, err := p.tao(b, d)
		if err == nil {
			id = r.I("id")
		}
		return err
	})
	return id
}

func suaThu(k *Kho, b string, id int64, moi, cu Dong) error {
	return k.Ghi(Ai{Ten: "Thử"}, "", func(p *phien) error { _, err := p.sua(b, id, moi, cu); return err })
}

func tinhThu(t *testing.T, k *Kho, nam int64) (DuLieu, *Tinh) {
	t.Helper()
	dl, _, err := k.TaiHet()
	if err != nil {
		t.Fatal(err)
	}
	return dl, TinhToan(dl, k.gio().Format("2006-01-02"), nam)
}

// một chương trình, một nguồn, một dự án theo mẫu đầy đủ 9 mục
func nenThu(t *testing.T, k *Kho) (da, nguon, qd int64, hm []Dong) {
	ct := taoThu(t, k, "chuong_trinh", Dong{"ma": "CT1", "ten": "Cáp"})
	nguon = taoThu(t, k, "nguon_von", Dong{"ten": "Nguồn A"})
	qd = taoThu(t, k, "quyet_dinh_von", Dong{"ten": "Đầu năm", "nam": int64(2026)})
	ghi(t, k, func(p *phien) error {
		l, err := docDong(p.tx, "SELECT id FROM loai_du_an ORDER BY id LIMIT 1")
		if err != nil {
			return err
		}
		d, err := p.taoDuAn(Dong{"ma": "D1", "ten": "Dự án một", "chuong_trinh_id": ct, "loai_id": l[0]["id"], "nam": int64(2026), "han_pac": "2026-06-30", "phu_trach": "An"})
		if err != nil {
			return err
		}
		da = d.I("id")
		hm, err = docDong(p.tx, "SELECT * FROM hang_muc WHERE du_an_id=? ORDER BY giai_doan, thu_tu", da)
		return err
	})
	return
}

func TestTaoDuAnTheoMau(t *testing.T) {
	k := khoThu(t)
	_, _, _, hm := nenThu(t, k)
	if len(hm) != 9 {
		t.Fatalf("cần 9 hạng mục, có %d", len(hm))
	}
	// không có ngày bắt đầu: tính lùi từ hạn PAC. 1.1 ở ngày 7, PAC ở ngày 124 → lùi 117 ngày
	han := map[string]string{}
	for _, h := range hm {
		han[h.S("ma_con")] = h.S("han")
	}
	if han["2.9"] != "2026-06-30" || han["1.1"] != "2026-03-05" || han["3.1"] != "2026-09-19" {
		t.Fatalf("hạn sai: %v", han)
	}
	h := tinhHan([]Dong{{"ma_con": "1.1", "ngay_thu": int64(7)}, {"ma_con": "2.9", "ngay_thu": int64(100)}}, "2026-01-01", "2026-03-01")
	if h["1.1"] != "2026-01-08" || h["2.9"] != "2026-03-01" {
		t.Fatalf("có ngày bắt đầu thì tính xuôi, PAC giữ nguyên: %v", h)
	}
}

func TestTienDoVaTrangThai(t *testing.T) {
	h := func(tt string, td float64) Dong { return Dong{"trang_thai": tt, "tien_do": td, "ten": tt} }
	hm := []Dong{h(TTXong, 100), h(TTDangLam, 50), h(TTVuong, 80), h(TTKhongAD, 0), h(TTChuaLam, 0)}
	td, tong, xong := tienDoNhom(hm)
	if td != 37.5 || tong != 4 || xong != 1 { // (1 + 0,5) / 4; vướng mắc không cộng, giống công thức trên Sheet
		t.Fatalf("tiến độ %v tổng %d xong %d", td, tong, xong)
	}
	for _, c := range []struct {
		hm []Dong
		tt string
	}{
		{hm, TTVuong}, {[]Dong{h(TTKhongAD, 0)}, TTKhongAD}, {[]Dong{h(TTXong, 100), h(TTKhongAD, 0)}, TTXong},
		{[]Dong{h(TTXong, 100), h(TTChuaLam, 0)}, TTDangLam}, {[]Dong{h(TTChuaRo, 0), h(TTChuaLam, 0)}, TTChuaRo}, {[]Dong{h(TTChuaLam, 0)}, TTChuaLam},
	} {
		if x := trangThaiNhom(c.hm); x != c.tt {
			t.Errorf("trạng thái %s, cần %s", x, c.tt)
		}
	}
	if dangO(hm) != TTDangLam || dangO([]Dong{h(TTXong, 100)}) != "Đã xong các hạng mục" {
		t.Error("đang ở hạng mục sai")
	}
}

func TestDongBoHangMuc(t *testing.T) {
	k := khoThu(t)
	_, _, _, hm := nenThu(t, k)
	id := hm[0].I("id")
	doc := func() Dong {
		ds, _ := docDong(k.db, "SELECT * FROM hang_muc WHERE id=?", id)
		return ds[0]
	}
	buoc := func(moi Dong) Dong {
		t.Helper()
		if err := suaThu(k, "hang_muc", id, moi, nil); err != nil {
			t.Fatal(err)
		}
		return doc()
	}
	if d := buoc(Dong{"tien_do": float64(30)}); d.S("trang_thai") != TTDangLam {
		t.Error("nhập tiến độ phải chuyển sang Đang làm", d)
	}
	if d := buoc(Dong{"trang_thai": TTXong}); d.F("tien_do") != 100 || d.S("ngay_xong") != "2026-06-15" {
		t.Error("Xong phải là 100% và có ngày hôm nay", d)
	}
	if d := buoc(Dong{"trang_thai": TTDangLam}); d.Co("ngay_xong") {
		t.Error("mở lại phải bỏ ngày hoàn thành", d)
	}
	if d := buoc(Dong{"ngay_xong": "2026-06-10"}); d.S("trang_thai") != TTXong || d.S("ngay_xong") != "2026-06-10" {
		t.Error("nhập ngày hoàn thành phải chuyển sang Xong", d)
	}
}

func TestVon(t *testing.T) {
	k := khoThu(t)
	da, ng, qd, hm := nenThu(t, k)
	taoThu(t, k, "giao_von", Dong{"quyet_dinh_id": qd, "nguon_id": ng, "so_tien": int64(1000)})
	taoThu(t, k, "phan_bo", Dong{"quyet_dinh_id": qd, "du_an_id": da, "nguon_id": ng, "so_tien": int64(1200)})
	qd2 := taoThu(t, k, "quyet_dinh_von", Dong{"ten": "Điều chỉnh", "nam": int64(2026), "loai": "Điều chỉnh"})
	taoThu(t, k, "phan_bo", Dong{"quyet_dinh_id": qd2, "du_an_id": da, "nguon_id": ng, "so_tien": int64(-100)})
	qd3 := taoThu(t, k, "quyet_dinh_von", Dong{"ten": "Năm sau", "nam": int64(2027)})
	taoThu(t, k, "phan_bo", Dong{"quyet_dinh_id": qd3, "du_an_id": da, "nguon_id": ng, "so_tien": int64(500)})
	hd := taoThu(t, k, "hop_dong", Dong{"du_an_id": da, "hang_muc_id": hm[2]["id"], "so_hieu": "01", "gia_tri": int64(1700), "ngay_ky": "2026-05-01", "so_ngay": int64(30)})
	taoThu(t, k, "thanh_toan", Dong{"du_an_id": da, "hop_dong_id": hd, "so_tien": int64(1800), "ngay": "2027-01-10"})

	_, x := tinhThu(t, k, 2026)
	d := x.DuAn[da]
	if d.Nam.PhanBo != 1100 || d.LuyKe.PhanBo != 1600 || d.Nam.ThanhToan != 0 || d.LuyKe.ThanhToan != 1800 || d.Nam.HopDong != 1700 {
		t.Fatalf("vốn sai: %+v %+v", d.Nam, d.LuyKe)
	}
	if x.Tong.Giao != 1000 || x.Nguon[ng].Von.PhanBo != 1100 || x.Tong.Von.PhanBo != 1100 || len(x.CanhBao) != 1 {
		t.Fatalf("nguồn vốn sai: %+v %v", x.Nguon[ng], x.CanhBao)
	}
	cb := ""
	for _, c := range d.CanhBao {
		cb += c.Chu + "\n"
	}
	for _, s := range []string{"Hợp đồng vượt vốn phân bổ", "Đã thanh toán vượt vốn phân bổ", "Thanh toán vượt giá trị hợp đồng 01"} {
		if !strings.Contains(cb, s) {
			t.Errorf("thiếu cảnh báo %q trong %q", s, cb)
		}
	}
	if y := x.HopDong[hd]; y.HetHan != "2026-05-30" || y.QuaHan != 16 {
		t.Errorf("hạn hợp đồng sai: %+v", y)
	}
	// đợt chưa nhập vốn được giao: chỉ nhắc nhập, không báo vượt
	if _, y := tinhThu(t, k, 2027); len(y.CanhBao) != 1 || y.CanhBao[0].Muc != "vang" || y.Tong.ChuaGiao != 500 {
		t.Errorf("đợt chưa nhập vốn giao: %+v %v", y.Tong, y.CanhBao)
	}
	if _, y := tinhThu(t, k, 0); y.Tong.Von.PhanBo != 1600 {
		t.Error("cộng mọi năm sai")
	}
	// không cho gắn hợp đồng của dự án khác, không cho xoá nguồn/hợp đồng đang dùng
	if err := k.Ghi(Ai{}, "", func(p *phien) error { return p.xoa("nguon_von", ng) }); err == nil {
		t.Error("phải chặn xoá nguồn vốn đang dùng")
	}
	if err := k.Ghi(Ai{}, "", func(p *phien) error { return p.xoa("hop_dong", hd) }); err == nil {
		t.Error("phải chặn xoá hợp đồng đã có thanh toán")
	}
	if s := tienViet(1234567800000); s != "1.234.567,8 triệu đồng" {
		t.Error(s)
	}
}

func TestDonDoc(t *testing.T) {
	k := khoThu(t)
	da, _, _, hm := nenThu(t, k)
	suaThu(k, "hang_muc", hm[0].I("id"), Dong{"han": "2026-06-14"}, nil)
	for _, h := range hm[1:] {
		suaThu(k, "hang_muc", h.I("id"), Dong{"han": "2026-08-30"}, nil)
	}
	suaThu(k, "hang_muc", hm[1].I("id"), Dong{"han": "2026-06-29", "trang_thai": TTVuong}, nil)
	dem := func() map[string]int {
		_, x := tinhThu(t, k, 2026)
		m := map[string]int{}
		for _, d := range x.DonDoc {
			m[d.Nhom]++
		}
		return m
	}
	if m := dem(); m["qua_han"] != 1 || m["sap_han"] != 1 || m["vuong"] != 1 {
		t.Fatal(m)
	}
	suaThu(k, "du_an", da, Dong{"danh_gia": DGDung2}, nil)
	if m := dem(); m["qua_han"] != 0 || m["sap_han"] != 0 {
		t.Fatal("dự án tạm dừng không nhắc hạn", m)
	}
	k.gio = func() time.Time { return homThu.AddDate(0, 0, 15) }
	suaThu(k, "du_an", da, Dong{"danh_gia": DGDung}, nil)
	k.gio = func() time.Time { return homThu.AddDate(0, 0, 30) }
	if m := dem(); m["lau"] != 1 {
		t.Fatal("phải nhắc dự án lâu chưa cập nhật", m)
	}
}

func TestXungDotHoanTacXoa(t *testing.T) {
	k := khoThu(t)
	da, _, _, hm := nenThu(t, k)
	if err := suaThu(k, "du_an", da, Dong{"phu_trach": "Bình"}, Dong{"phu_trach": "An"}); err != nil {
		t.Fatal(err)
	}
	var xd LoiXungDot
	if err := suaThu(k, "du_an", da, Dong{"phu_trach": "Chi"}, Dong{"phu_trach": "An"}); !errors.As(err, &xd) || xd.HienTai.S("phu_trach") != "Bình" {
		t.Fatal("phải báo xung đột", err)
	}
	// hai người sửa hai ô khác nhau thì cả hai đều được ghi
	if err := suaThu(k, "du_an", da, Dong{"ghi_chu": "x"}, Dong{"ghi_chu": nil}); err != nil {
		t.Fatal(err)
	}
	nk, _ := k.NhatKy(LocNhatKy{Bang: "du_an", HanhDong: "sua"})
	if err := k.Ghi(Ai{}, "", func(p *phien) error { return p.hoanTac(nk[1].I("id")) }); err != nil {
		t.Fatal(err)
	}
	dl, _ := tinhThu(t, k, 0)
	if d := dl["du_an"][0]; d.S("phu_trach") != "An" || d.S("ghi_chu") != "x" {
		t.Fatal("hoàn tác sai", d)
	}
	if err := k.Ghi(Ai{}, "", func(p *phien) error { return p.hoanTac(nk[1].I("id")) }); err == nil {
		t.Fatal("không được hoàn tác hai lần")
	}
	// xoá dự án: hạng mục ẩn theo; khôi phục: hiện lại đủ
	ghi(t, k, func(p *phien) error { return p.xoa("du_an", da) })
	if dl, _ := tinhThu(t, k, 0); len(dl["hang_muc"]) != 0 {
		t.Fatal("hạng mục phải ẩn theo dự án")
	}
	if err := suaThu(k, "hang_muc", hm[0].I("id"), Dong{"ten": "y"}, nil); err == nil {
		t.Fatal("không được sửa hạng mục của dự án đã xoá")
	}
	nk, _ = k.NhatKy(LocNhatKy{HanhDong: "xoa"})
	ghi(t, k, func(p *phien) error { return p.hoanTac(nk[0].I("id")) })
	if dl, _ := tinhThu(t, k, 0); len(dl["hang_muc"]) != 9 {
		t.Fatal("khôi phục thiếu hạng mục")
	}
	// trùng mã, bản ghi lỗi giữa chừng không để lại gì
	err := k.Ghi(Ai{}, "", func(p *phien) error {
		if _, err := p.tao("nguon_von", Dong{"ten": "Tạm"}); err != nil {
			return err
		}
		_, err := p.tao("chuong_trinh", Dong{"ma": "CT1", "ten": "Trùng"})
		return err
	})
	if err == nil || !strings.Contains(err.Error(), "đã có rồi") {
		t.Fatal(err)
	}
	if dl, _ := tinhThu(t, k, 0); len(dl["nguon_von"]) != 1 {
		t.Fatal("giao dịch lỗi phải huỷ hết")
	}
}

func TestExcelDiVaVe(t *testing.T) {
	k := khoThu(t)
	if err := k.NapMinhHoa(); err != nil {
		t.Fatal(err)
	}
	xuat := func() []byte {
		dl, rev, err := k.TaiHet()
		if err != nil {
			t.Fatal(err)
		}
		b, err := XuatExcel(dl, TinhToan(dl, "2026-06-15", 0), rev, k.gio())
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	nap := func(b []byte, lo string) *KetQuaNap {
		t.Helper()
		kq := &KetQuaNap{}
		if err := k.Ghi(Ai{Ten: "Nạp"}, lo, func(p *phien) error { return p.napExcel(b, kq) }); err != nil {
			t.Fatal(err)
		}
		return kq
	}
	b := xuat()
	if kq := nap(b, "l1"); len(kq.Sua)+len(kq.Them)+len(kq.Loi)+len(kq.BoQua) != 0 {
		t.Fatalf("nạp lại tệp vừa xuất phải không đổi gì: %+v", kq)
	}
	// sửa vài ô trong tệp rồi nạp
	f, _ := excelize.OpenReader(bytes.NewReader(b))
	rows, _ := f.GetRows(sheetCay)
	da2, hm := 0, 0
	for i, r := range rows {
		if r[0] == "DA-002" {
			da2 = i + 1
		}
		if r[0] == "DA-005.1.3" {
			hm = i + 1
		}
	}
	f.SetCellValue(sheetCay, o(11, da2), "Ghi chú từ Excel")
	f.SetCellValue(sheetCay, o(5, hm), 0.75)
	f.SetCellValue(sheetCay, o(7, hm), "5/9/2026")
	n := len(rows) + 1
	for c, v := range []any{"DA-002.2.3", "Gói phát sinh", CapGoiThau, TTXong} {
		f.SetCellValue(sheetCay, o(c+1, n), v)
	}
	tt, _ := f.GetRows("Thanh toán")
	for c, v := range []any{nil, "DA-002", "02/HĐ-MH", "Quyết toán", "30/11/2026", 1234567} {
		f.SetCellValue("Thanh toán", o(c+1, len(tt)+1), v)
	}
	var buf bytes.Buffer
	f.Write(&buf)
	kq := nap(buf.Bytes(), "l2")
	if len(kq.Loi) != 0 || len(kq.Sua) != 3 || len(kq.Them) != 2 {
		t.Fatalf("kết quả nạp sai: %+v", kq)
	}
	dl, _ := tinhThu(t, k, 0)
	thay := 0
	for _, h := range dl["hang_muc"] {
		if h.S("ma_con") == "1.3" && h.F("tien_do") == 75 && h.S("han") == "2026-09-05" {
			thay++
		}
		if h.S("ten") == "Gói phát sinh" && h.S("trang_thai") == TTXong && !h.Co("ngay_xong") {
			thay++ // không bịa ngày hoàn thành
		}
	}
	if thay != 2 {
		t.Fatal("nội dung nạp sai", thay)
	}
	// nạp lại tệp cũ: các ô đã có người sửa sau khi xuất phải được giữ
	if kq := nap(b, "l3"); len(kq.Sua) != 0 || len(kq.BoQua) == 0 {
		t.Fatalf("tệp cũ không được đè số liệu mới: %+v", kq)
	}
	ghi(t, k, func(p *phien) error { _, err := p.hoanTacLo("l2"); return err })
	if !bytes.Equal(nd(t, xuat()), nd(t, b)) {
		t.Fatal("hoàn tác cả lần nạp phải về như trước")
	}
}

func nd(t *testing.T, b []byte) []byte {
	f, err := excelize.OpenReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	var s bytes.Buffer
	for _, sh := range f.GetSheetList() {
		if sh != sheetTin && sh != sheetTong {
			r, _ := f.GetRows(sh)
			json.NewEncoder(&s).Encode(r)
		}
	}
	return s.Bytes()
}

func TestChiMangNoiBo(t *testing.T) {
	bv, err := TaoBaoVe("", "qlda.noi-bo.vn")
	if err != nil {
		t.Fatal(err)
	}
	h := TaoMay(khoThu(t), bv, "8080").Duong()
	goi := func(ip, host, pp string, dau map[string]string) int {
		r := httptest.NewRequest(pp, "/api/b/nguon_von", strings.NewReader(`{"ten":"N`+ip+host+`"}`))
		if pp == "GET" {
			r = httptest.NewRequest(pp, "/api/all", nil)
		}
		r.RemoteAddr, r.Host = ip, host
		for k, v := range dau {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	dung := map[string]string{"X-QLDA": "1", "X-Nguoi-Dung": "An", "Content-Type": "application/json", "Origin": "http://192.168.1.5:8080"}
	ho := "192.168.1.5:8080"
	doi := func(k, v string) map[string]string {
		m := map[string]string{}
		for a, b := range dung {
			m[a] = b
		}
		m[k] = v
		return m
	}
	for _, c := range []struct {
		ten, ip, host, pp string
		dau               map[string]string
		ma                int
	}{
		{"máy trong mạng", "192.168.1.20:1", ho, "GET", nil, 200},
		{"mạng 10.x", "10.9.8.7:1", ho, "GET", nil, 200},
		{"IPv6 nội bộ", "[fe80::1%eth0]:1", ho, "GET", nil, 200},
		{"IPv4 viết kiểu IPv6", "[::ffff:192.168.1.9]:1", ho, "GET", nil, 200},
		{"ngoài Internet", "8.8.8.8:1", ho, "GET", nil, 403},
		{"giả X-Forwarded-For", "8.8.8.8:1", ho, "GET", map[string]string{"X-Forwarded-For": "192.168.1.2"}, 403},
		{"172.32 không phải nội bộ", "172.32.0.1:1", ho, "GET", nil, 403},
		{"tên miền lạ trỏ về", "192.168.1.20:1", "xau.example.com", "GET", nil, 403},
		{"tên máy", "192.168.1.20:1", "MAY-PDT:8080", "GET", nil, 200},
		{"tên miền đã khai", "192.168.1.20:1", "qlda.noi-bo.vn", "GET", nil, 200},
		{"sửa đúng cách", "192.168.1.20:1", ho, "POST", dung, 200},
		{"trang khác gọi vào", "192.168.1.21:1", ho, "POST", doi("Origin", "http://xau.example.com"), 403},
		{"thiếu tiêu đề riêng", "192.168.1.22:1", ho, "POST", doi("X-QLDA", ""), 403},
		{"chưa có tên người sửa", "192.168.1.23:1", ho, "POST", doi("X-Nguoi-Dung", ""), 400},
	} {
		if ma := goi(c.ip, c.host, c.pp, c.dau); ma != c.ma {
			t.Errorf("%s: trả %d, cần %d", c.ten, ma, c.ma)
		}
	}
	hep, err := TaoBaoVe("192.168.1.0/24", "")
	if err != nil || hep.diaChiDuoc("10.0.0.1") || !hep.diaChiDuoc("192.168.1.7") || !hep.diaChiDuoc("127.0.0.1") {
		t.Error("thu hẹp dải mạng không đúng")
	}
	if _, err := TaoBaoVe("192.168.1", ""); err == nil {
		t.Error("dải mạng sai phải báo lỗi")
	}
}

func TestBaoCoMoi(t *testing.T) {
	k := khoThu(t)
	bv, _ := TaoBaoVe("", "")
	s := httptest.NewServer(TaoMay(k, bv, "0").Duong())
	defer s.Close()
	r, err := http.Get(s.URL + "/api/su-kien?ten=An")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	nhan := make(chan string, 1)
	go func() {
		var b []byte
		p := make([]byte, 512)
		for !strings.Contains(string(b), "data: 99999") {
			n, err := r.Body.Read(p)
			b = append(b, p[:n]...)
			if err != nil && err != io.EOF || n == 0 {
				break
			}
			if strings.Count(string(b), "event: moi") >= 2 {
				break
			}
		}
		nhan <- string(b)
	}()
	time.Sleep(100 * time.Millisecond)
	taoThu(t, k, "nguon_von", Dong{"ten": "Mới"})
	select {
	case b := <-nhan:
		if strings.Count(b, "event: moi") < 2 || !strings.Contains(b, `["An"]`) {
			t.Fatalf("thiếu thông báo: %q", b)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("không nhận được thông báo")
	}
}

func TestSaoLuu(t *testing.T) {
	k := khoThu(t)
	nenThu(t, k)
	os.MkdirAll(k.thuMucSaoLuu(), 0o755)
	for i := 0; i < giuSaoLuu+3; i++ {
		os.WriteFile(filepath.Join(k.thuMucSaoLuu(), "qlda-"+homThu.AddDate(0, 0, -100-i).Format("2006-01-02")+".db"), nil, 0o644)
	}
	if err := k.SaoLuuNgay(); err != nil {
		t.Fatal(err)
	}
	ds, _ := filepath.Glob(filepath.Join(k.thuMucSaoLuu(), "*.db"))
	if len(ds) != giuSaoLuu {
		t.Fatalf("giữ %d bản, có %d", giuSaoLuu, len(ds))
	}
	b, err := MoKho(filepath.Join(k.thuMucSaoLuu(), "qlda-2026-06-15.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer b.Dong()
	if dl, _, err := b.TaiHet(); err != nil || len(dl["hang_muc"]) != 9 {
		t.Fatal("bản sao lưu không mở được đủ dữ liệu", err)
	}
}
