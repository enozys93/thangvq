package main

import (
	"fmt"
	"sort"
	"strconv"
	"time"
)

// Toàn bộ công thức tiến độ và vốn nằm ở tệp này. Giao diện chỉ hiển thị kết quả,
// nên màn hình, tệp Excel và danh sách đôn đốc luôn cùng một con số.

type GiaiDoan struct {
	So        int64   `json:"so"`
	Ten       string  `json:"ten"`
	TrangThai string  `json:"trang_thai"`
	TienDo    float64 `json:"tien_do"`
	Tong      int     `json:"tong"`
	Xong      int     `json:"xong"`
}

type CanhBao struct {
	Muc string `json:"muc"` // do | vang
	Chu string `json:"chu"`
}

// Von: các con số đi từ giao vốn tới thanh toán, đơn vị đồng.
type Von struct {
	PhanBo    int64 `json:"phan_bo"`
	HopDong   int64 `json:"hop_dong"`
	KeHoach   int64 `json:"ke_hoach"`
	HoanThanh int64 `json:"hoan_thanh"`
	ThanhToan int64 `json:"thanh_toan"`
}

func (v *Von) cong(x Von) {
	v.PhanBo += x.PhanBo
	v.HopDong += x.HopDong
	v.KeHoach += x.KeHoach
	v.HoanThanh += x.HoanThanh
	v.ThanhToan += x.ThanhToan
}

type TinhDuAn struct {
	TrongNam  bool        `json:"trong_nam"`
	DanhGia   string      `json:"danh_gia"` // mức đang áp dụng: tự tính hoặc người dùng chọn
	LyDo      string      `json:"ly_do"`
	TuDong    bool        `json:"tu_dong"`
	TienDo    float64     `json:"tien_do"`
	Tong      int         `json:"tong"`
	Xong      int         `json:"xong"`
	DangO     string      `json:"dang_o"`
	GiaiDoan  []*GiaiDoan `json:"giai_doan"`
	QuaHan    int         `json:"qua_han"`
	SapHan    int         `json:"sap_han"`
	Vuong     int         `json:"vuong"`
	CapNhat   string      `json:"cap_nhat"`
	SoNgayCu  int         `json:"so_ngay_cu"`
	Nam       Von         `json:"nam"`     // riêng năm đang xem
	LuyKe     Von         `json:"luy_ke"`  // cộng mọi năm
	TamUng    int64       `json:"tam_ung"` // luỹ kế
	NguonID   int64       `json:"nguon_id"`
	CanhBao   []CanhBao   `json:"canh_bao"`
	BatDau    string      `json:"bat_dau"`
	KetThuc   string      `json:"ket_thuc"`
	DuKienTre int         `json:"du_kien_tre"` // hạn muộn nhất của giai đoạn 1–2 trễ hơn hạn PAC bao nhiêu ngày
}

type TinhHangMuc struct {
	Tre    int    `json:"tre"` // số ngày quá hạn (>0) khi chưa xong
	Con    *int   `json:"con"` // số ngày còn lại
	BatDau string `json:"bat_dau"`
	Het    string `json:"het"`
}

type TinhNhom struct {
	SoDuAn    int     `json:"so_du_an"`
	HoanThanh int     `json:"hoan_thanh"`
	TienDo    float64 `json:"tien_do"`
	Giao      int64   `json:"giao"`
	ChuaGiao  int64   `json:"chua_giao"` // phần phân bổ tăng ở các đợt chưa nhập vốn được giao
	Von       Von     `json:"von"`
}

type TinhHopDong struct {
	DaTra   int64  `json:"da_tra"`
	HetHan  string `json:"het_han"`
	QuaHan  int    `json:"qua_han"`
	VuotTra bool   `json:"vuot_tra"`
}

type Thang struct {
	Thang     int64 `json:"thang"`
	KeHoach   int64 `json:"ke_hoach"`
	ThucHien  int64 `json:"thuc_hien"`
	ThanhToan int64 `json:"thanh_toan"`
}

type DonDoc struct {
	Nhom     string `json:"nhom"` // qua_han | sap_han | vuong | viec | hop_dong | ho_so | lau
	DuAnID   int64  `json:"du_an_id,omitempty"`
	Bang     string `json:"bang"`
	ID       int64  `json:"id"`
	Ten      string `json:"ten"`
	Han      string `json:"han"`
	SoNgay   int    `json:"so_ngay"` // âm: còn lại, dương: đã quá
	PhuTrach string `json:"phu_trach"`
	GhiChu   string `json:"ghi_chu"`
}

type Tinh struct {
	HomNay      string                 `json:"hom_nay"`
	Nam         int64                  `json:"nam"`
	DsNam       []int64                `json:"ds_nam"`
	DuAn        map[int64]*TinhDuAn    `json:"du_an"`
	HangMuc     map[int64]*TinhHangMuc `json:"hang_muc"`
	ChuongTrinh map[int64]*TinhNhom    `json:"chuong_trinh"`
	Nguon       map[int64]*TinhNhom    `json:"nguon"`
	Dot         map[int64]*TinhNhom    `json:"dot"`
	HopDong     map[int64]*TinhHopDong `json:"hop_dong"`
	Thang       []Thang                `json:"thang"`
	DanhGia     map[string]int         `json:"danh_gia"`
	Tong        TinhNhom               `json:"tong"`
	QuaHan      int                    `json:"qua_han"`
	SapHan      int                    `json:"sap_han"`
	Vuong       int                    `json:"vuong"`
	DonDoc      []DonDoc               `json:"don_doc"`
	CanhBao     []CanhBao              `json:"canh_bao"`
}

func ngay(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	return t, err == nil
}
func soNgay(tu, den string) int {
	a, ok1 := ngay(tu)
	b, ok2 := ngay(den)
	if !ok1 || !ok2 {
		return 0
	}
	return int(b.Sub(a).Hours() / 24)
}
func congNgay(s string, n int) string {
	t, ok := ngay(s)
	if !ok {
		return ""
	}
	return t.AddDate(0, 0, n).Format("2006-01-02")
}
func namCua(s string) int64 {
	if len(s) < 4 {
		return 0
	}
	n, _ := strconv.ParseInt(s[:4], 10, 64)
	return n
}

// trangThaiNhom và tienDoNhom theo đúng công thức của bảng "Cây dự án":
// tiến độ = (số Xong + tổng tiến độ của mục Đang làm) / (tổng − Không áp dụng).
// Tiến độ của dự án chỉ tính đến nghiệm thu, xem denNghiemThu.
func trangThaiNhom(hm []Dong) string {
	dem := map[string]int{}
	for _, h := range hm {
		dem[h.S("trang_thai")]++
	}
	con := len(hm) - dem[TTKhongAD]
	switch {
	case con == 0:
		return TTKhongAD
	case dem[TTXong] == con:
		return TTXong
	case dem[TTVuong] > 0:
		return TTVuong
	case dem[TTDangLam]+dem[TTXong] > 0:
		return TTDangLam
	case dem[TTChuaRo] > 0:
		return TTChuaRo
	}
	return TTChuaLam
}

func tienDoNhom(hm []Dong) (tienDo float64, tong, xong int) {
	diem := 0.0
	for _, h := range hm {
		switch h.S("trang_thai") {
		case TTKhongAD:
			continue
		case TTXong:
			xong++
			diem += 100
		case TTDangLam:
			diem += h.F("tien_do")
		}
		tong++
	}
	if tong == 0 {
		return 0, 0, 0
	}
	return diem / float64(tong), tong, xong
}

// denNghiemThu bỏ giai đoạn 3: quyết toán theo dõi riêng, không tính vào tiến độ dự án.
func denNghiemThu(hm []Dong) []Dong {
	ds := []Dong{}
	for _, h := range hm {
		if h.I("giai_doan") < 3 {
			ds = append(ds, h)
		}
	}
	return ds
}

func dangO(hm []Dong) string {
	if len(hm) == 0 {
		return "Chưa có hạng mục"
	}
	for _, h := range hm {
		if t := h.S("trang_thai"); t == TTDangLam || t == TTVuong {
			return h.S("ten")
		}
	}
	for _, h := range hm {
		if t := h.S("trang_thai"); t != TTXong && t != TTKhongAD {
			return h.S("ten")
		}
	}
	return "Đã xong các hạng mục"
}

func cauHinh(dl DuLieu, khoa string, mac int) int {
	for _, d := range dl["cau_hinh"] {
		if d.S("khoa") == khoa {
			if n, err := strconv.Atoi(d.S("gia_tri")); err == nil && n > 0 {
				return n
			}
		}
	}
	return mac
}

func tienViet(n int64) string {
	s := strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64)
	nguyen, le := s[:len(s)-2], s[len(s)-1:]
	am := ""
	if nguyen[0] == '-' {
		am, nguyen = "-", nguyen[1:]
	}
	for i := len(nguyen) - 3; i > 0; i -= 3 {
		nguyen = nguyen[:i] + "." + nguyen[i:]
	}
	if le != "0" {
		nguyen += "," + le
	}
	return am + nguyen + " triệu đồng"
}

// TinhToan tính cho một năm kế hoạch; nam = 0 là cộng mọi năm.
func TinhToan(dl DuLieu, hom string, nam int64) *Tinh {
	sapHan, lau := cauHinh(dl, "so_ngay_sap_han", 14), cauHinh(dl, "so_ngay_lau_cap_nhat", 14)
	nguong := cauHinh(dl, khoaNguong, 10)
	t := &Tinh{HomNay: hom, Nam: nam, DuAn: map[int64]*TinhDuAn{}, HangMuc: map[int64]*TinhHangMuc{},
		ChuongTrinh: map[int64]*TinhNhom{}, Nguon: map[int64]*TinhNhom{}, Dot: map[int64]*TinhNhom{},
		HopDong: map[int64]*TinhHopDong{}, DanhGia: map[string]int{}, DonDoc: []DonDoc{}, CanhBao: []CanhBao{}}
	for i := int64(1); i <= 12; i++ {
		t.Thang = append(t.Thang, Thang{Thang: i})
	}
	for _, d := range dl["chuong_trinh"] {
		t.ChuongTrinh[d.I("id")] = &TinhNhom{}
	}
	for _, d := range dl["nguon_von"] {
		t.Nguon[d.I("id")] = &TinhNhom{}
	}
	for _, d := range dl["quyet_dinh_von"] {
		t.Dot[d.I("id")] = &TinhNhom{}
	}
	dsNam := map[int64]bool{}
	trong := func(n int64) bool { return nam == 0 || n == nam }

	hmTheo := map[int64][]Dong{}
	hmTheoID := map[int64]Dong{}
	for _, h := range dl["hang_muc"] {
		hmTheo[h.I("du_an_id")] = append(hmTheo[h.I("du_an_id")], h)
		hmTheoID[h.I("id")] = h
	}
	daTheoID := map[int64]Dong{}
	for _, d := range dl["du_an"] {
		id := d.I("id")
		daTheoID[id] = d
		dsNam[d.I("nam")] = true
		// Dự án năm trước chưa hoàn thành thì chuyển tiếp sang năm đang xem.
		tu := d.S("danh_gia") == DGTuDong || d.S("danh_gia") == ""
		chuyenTiep := d.I("nam") < nam && d.S("danh_gia") != DGXong && !(tu && daXongHet(hmTheo[id]))
		t.DuAn[id] = &TinhDuAn{TuDong: tu, DanhGia: d.S("danh_gia"), TrongNam: trong(d.I("nam")) || chuyenTiep, CanhBao: []CanhBao{}, GiaiDoan: []*GiaiDoan{}}
	}

	// ---- Vốn ----
	qd := map[int64]Dong{}
	for _, q := range dl["quyet_dinh_von"] {
		qd[q.I("id")] = q
		dsNam[q.I("nam")] = true
	}
	coGiao := map[int64]bool{}
	for _, g := range dl["giao_von"] {
		coGiao[g.I("quyet_dinh_id")] = true
		q := qd[g.I("quyet_dinh_id")]
		t.Dot[q.I("id")].Giao += g.I("so_tien")
		if trong(q.I("nam")) {
			t.Nguon[g.I("nguon_id")].Giao += g.I("so_tien")
			t.Tong.Giao += g.I("so_tien")
		}
	}
	tangChuaGiao := map[[2]int64]int64{} // [đợt, nguồn vốn]
	nguonCuaDA := map[int64]map[int64]int64{}
	for _, p := range dl["phan_bo"] {
		q, da, so := qd[p.I("quyet_dinh_id")], t.DuAn[p.I("du_an_id")], p.I("so_tien")
		t.Dot[q.I("id")].Von.PhanBo += so
		da.LuyKe.PhanBo += so
		if nguonCuaDA[p.I("du_an_id")] == nil {
			nguonCuaDA[p.I("du_an_id")] = map[int64]int64{}
		}
		nguonCuaDA[p.I("du_an_id")][p.I("nguon_id")] += so
		if trong(q.I("nam")) {
			da.Nam.PhanBo += so
			da.TrongNam = true
			t.Nguon[p.I("nguon_id")].Von.PhanBo += so
			if !coGiao[q.I("id")] {
				tangChuaGiao[[2]int64{q.I("id"), p.I("nguon_id")}] += so
			}
		}
	}
	for k, so := range tangChuaGiao {
		if so > 0 { // đợt chỉ chuyển vốn giữa các dự án thì không cần vốn được giao
			t.Dot[k[0]].ChuaGiao += so
			t.Nguon[k[1]].ChuaGiao += so
			t.Tong.ChuaGiao += so
		}
	}
	for id, m := range nguonCuaDA { // nguồn chính = nguồn cấp nhiều nhất
		var lon int64
		for n, so := range m {
			if t.DuAn[id].NguonID == 0 || so > lon || (so == lon && n < t.DuAn[id].NguonID) {
				t.DuAn[id].NguonID, lon = n, so
			}
		}
	}
	for _, k := range dl["ke_hoach_von"] {
		da := t.DuAn[k.I("du_an_id")]
		dsNam[k.I("nam")] = true
		da.LuyKe.KeHoach += k.I("ke_hoach")
		da.LuyKe.HoanThanh += k.I("thuc_hien")
		if trong(k.I("nam")) {
			da.TrongNam = true
			da.Nam.KeHoach += k.I("ke_hoach")
			da.Nam.HoanThanh += k.I("thuc_hien")
			if th := k.I("thang"); th >= 1 && th <= 12 {
				t.Thang[th-1].KeHoach += k.I("ke_hoach")
				t.Thang[th-1].ThucHien += k.I("thuc_hien")
			}
		}
	}
	for _, h := range dl["hop_dong"] {
		x := &TinhHopDong{}
		t.HopDong[h.I("id")] = x
		if h.Co("ngay_ky") && h.I("so_ngay") > 0 {
			x.HetHan = congNgay(h.S("ngay_ky"), int(h.I("so_ngay"))-1)
			if h.S("trang_thai") == "Đang thực hiện" && x.HetHan < hom {
				goi := hmTheoID[h.I("hang_muc_id")]
				if goi == nil || goi.S("trang_thai") != TTXong {
					x.QuaHan = soNgay(x.HetHan, hom)
				}
			}
		}
		da := t.DuAn[h.I("du_an_id")]
		da.LuyKe.HopDong += h.I("gia_tri")
		n := namCua(h.S("ngay_ky"))
		if n == 0 {
			n = daTheoID[h.I("du_an_id")].I("nam")
		}
		if trong(n) {
			da.Nam.HopDong += h.I("gia_tri")
		}
	}
	for _, p := range dl["thanh_toan"] {
		da, so := t.DuAn[p.I("du_an_id")], p.I("so_tien")
		da.LuyKe.ThanhToan += so
		if p.S("loai") == "Tạm ứng" {
			da.TamUng += so
		}
		if x := t.HopDong[p.I("hop_dong_id")]; x != nil {
			x.DaTra += so
		}
		n := namCua(p.S("ngay"))
		if n == 0 {
			n = daTheoID[p.I("du_an_id")].I("nam")
		}
		if trong(n) {
			da.Nam.ThanhToan += so
			if ng, ok := ngay(p.S("ngay")); ok {
				t.Thang[int(ng.Month())-1].ThanhToan += so
			}
		}
	}

	// ---- Tiến độ từng dự án ----
	for _, d := range dl["du_an"] {
		id := d.I("id")
		x, hm := t.DuAn[id], hmTheo[id]
		x.TienDo, x.Tong, x.Xong = tienDoNhom(denNghiemThu(hm))
		x.DangO = dangO(hm)
		dongTay := x.DanhGia == DGXong || x.DanhGia == DGDung2
		dong := dongTay || x.TuDong && x.Tong > 0 && x.Xong == x.Tong
		for g := int64(1); g <= 3; g++ {
			con := []Dong{}
			for _, h := range hm {
				if h.I("giai_doan") == g {
					con = append(con, h)
				}
			}
			if len(con) == 0 {
				continue
			}
			gd := &GiaiDoan{So: g, Ten: tenGiaiDoan[g], TrangThai: trangThaiNhom(con)}
			gd.TienDo, gd.Tong, gd.Xong = tienDoNhom(con)
			x.GiaiDoan = append(x.GiaiDoan, gd)
		}
		x.CapNhat = ""
		if s := d.S("sua_luc"); len(s) >= 10 {
			x.CapNhat = s[:10]
		}
		truoc := d.S("ngay_bat_dau")
		x.BatDau = truoc
		mon := ""
		for _, h := range hm {
			if s := h.S("sua_luc"); len(s) >= 10 && s[:10] > x.CapNhat {
				x.CapNhat = s[:10]
			}
			tt := h.S("trang_thai")
			y := &TinhHangMuc{}
			t.HangMuc[h.I("id")] = y
			han := h.S("han")
			mo := tt != TTXong && tt != TTKhongAD
			if han != "" && mo {
				n := soNgay(hom, han)
				y.Con = &n
				if n < 0 {
					y.Tre = -n
				}
			}
			// Thanh Gantt: từ ngày bắt đầu (hoặc hạn của mục trước) đến ngày xong/hạn.
			y.Het = han
			if tt == TTXong && h.Co("ngay_xong") {
				y.Het = h.S("ngay_xong")
			}
			y.BatDau = h.S("ngay_bat_dau")
			if y.BatDau == "" && y.Het != "" {
				if truoc != "" && truoc <= y.Het {
					y.BatDau = truoc
				} else {
					y.BatDau = congNgay(y.Het, -7)
				}
			}
			if tt != TTKhongAD && y.Het != "" {
				if x.BatDau == "" || y.BatDau < x.BatDau {
					x.BatDau = y.BatDau
				}
				if y.Het > x.KetThuc {
					x.KetThuc = y.Het
				}
				if h.I("giai_doan") < 3 && y.Het > mon {
					mon = y.Het
				}
				truoc = y.Het
			}
			if !x.TrongNam {
				continue
			}
			dd := DonDoc{DuAnID: id, Bang: "hang_muc", ID: h.I("id"), Ten: h.S("ten"), Han: han, PhuTrach: h.S("phu_trach"), GhiChu: h.S("ghi_chu")}
			if dd.PhuTrach == "" {
				dd.PhuTrach = d.S("phu_trach")
			}
			if tt == TTVuong {
				x.Vuong++
				v := dd
				v.Nhom, v.SoNgay = "vuong", y.Tre
				t.DonDoc = append(t.DonDoc, v)
			}
			if tt == TTXong && h.S("cap") == CapGoiThau && !h.Co("ngay_ban_giao") && d.S("danh_gia") != DGXong {
				v := dd
				v.Nhom, v.GhiChu = "ho_so", h.S("ho_so_thieu")
				if h.Co("ngay_xong") {
					v.Han, v.SoNgay = h.S("ngay_xong"), soNgay(h.S("ngay_xong"), hom)
				}
				t.DonDoc = append(t.DonDoc, v)
			}
			if dongTay || y.Con == nil { // đã nghiệm thu xong thì vẫn nhắc hạn quyết toán
				continue
			}
			dd.SoNgay = -*y.Con
			if y.Tre > 0 {
				x.QuaHan++
				dd.Nhom = "qua_han"
				t.DonDoc = append(t.DonDoc, dd)
			} else if *y.Con <= sapHan {
				x.SapHan++
				dd.Nhom = "sap_han"
				t.DonDoc = append(t.DonDoc, dd)
			}
		}
		if pac := d.S("han_pac"); pac != "" && mon > pac {
			x.DuKienTre = soNgay(pac, mon)
		}
		if x.CapNhat != "" {
			x.SoNgayCu = soNgay(x.CapNhat, hom)
		}
		if x.TuDong {
			x.DanhGia, x.LyDo = tuDanhGia(d, hm, x, t.HangMuc, hom, sapHan, nguong)
		}
		if !x.TrongNam {
			continue
		}

		// ---- Cảnh báo của dự án ----
		bao := func(muc, f string, a ...any) { x.CanhBao = append(x.CanhBao, CanhBao{muc, fmt.Sprintf(f, a...)}) }
		if v := x.LuyKe; v.HopDong > v.PhanBo && v.HopDong > 0 {
			bao("do", "Hợp đồng vượt vốn phân bổ %s", tienViet(v.HopDong-v.PhanBo))
		}
		if v := x.LuyKe; v.ThanhToan > v.PhanBo && v.ThanhToan > 0 {
			bao("do", "Đã thanh toán vượt vốn phân bổ %s", tienViet(v.ThanhToan-v.PhanBo))
		}
		if tm := d.I("tmdt"); tm > 0 && x.LuyKe.PhanBo > tm {
			bao("do", "Vốn phân bổ vượt tổng mức đầu tư %s", tienViet(x.LuyKe.PhanBo-tm))
		}
		if x.LuyKe.PhanBo < 0 {
			bao("do", "Vốn phân bổ đang âm")
		}
		if d.S("danh_gia") == DGDung && x.QuaHan > 0 {
			bao("vang", "Đánh giá “Đúng tiến độ” nhưng có %d hạng mục quá hạn", x.QuaHan)
		}
		if x.DanhGia == DGXong && x.TienDo < 100 && x.Tong > 0 {
			bao("vang", "Đánh giá “Hoàn thành” nhưng còn %d hạng mục chưa xong", x.Tong-x.Xong)
		}
		if x.DuKienTre > 0 && !dong {
			bao("vang", "Hạn các hạng mục muộn hơn hạn PAC %d ngày", x.DuKienTre)
		}
		if !dong && x.CapNhat != "" && x.SoNgayCu > lau {
			t.DonDoc = append(t.DonDoc, DonDoc{Nhom: "lau", DuAnID: id, Bang: "du_an", ID: id, Ten: "Chưa cập nhật số liệu", Han: x.CapNhat, SoNgay: x.SoNgayCu, PhuTrach: d.S("phu_trach")})
		}

		// ---- Cộng dồn lên chương trình, nguồn, tổng ----
		nhom := []*TinhNhom{&t.Tong, t.ChuongTrinh[d.I("chuong_trinh_id")]}
		for _, g := range nhom {
			if g == nil {
				continue
			}
			g.SoDuAn++
			g.TienDo += x.TienDo
			if x.DanhGia == DGXong {
				g.HoanThanh++
			}
			g.Von.cong(x.Nam)
		}
		if g := t.Nguon[x.NguonID]; g != nil {
			g.SoDuAn++
			g.TienDo += x.TienDo
			v := x.Nam
			v.PhanBo = 0 // đã cộng đúng theo từng dòng phân bổ ở trên
			g.Von.cong(v)
		}
		t.DanhGia[x.DanhGia]++
		t.QuaHan += x.QuaHan
		t.SapHan += x.SapHan
		t.Vuong += x.Vuong
	}
	chia := func(g *TinhNhom) {
		if g.SoDuAn > 0 {
			g.TienDo /= float64(g.SoDuAn)
		}
	}
	chia(&t.Tong)
	for _, g := range t.ChuongTrinh {
		chia(g)
	}
	for _, g := range t.Nguon {
		chia(g)
	}

	// ---- Hợp đồng quá hạn, thanh toán vượt hợp đồng ----
	for _, h := range dl["hop_dong"] {
		x, d := t.HopDong[h.I("id")], t.DuAn[h.I("du_an_id")]
		x.VuotTra = x.DaTra > h.I("gia_tri")
		if x.VuotTra {
			d.CanhBao = append(d.CanhBao, CanhBao{"do", fmt.Sprintf("Thanh toán vượt giá trị hợp đồng %s: %s", h.S("so_hieu"), tienViet(x.DaTra-h.I("gia_tri")))})
		}
		if x.QuaHan > 0 && d.TrongNam {
			t.DonDoc = append(t.DonDoc, DonDoc{Nhom: "hop_dong", DuAnID: h.I("du_an_id"), Bang: "hop_dong", ID: h.I("id"),
				Ten: "HĐ " + h.S("so_hieu") + " " + h.S("ten"), Han: x.HetHan, SoNgay: x.QuaHan,
				PhuTrach: daTheoID[h.I("du_an_id")].S("phu_trach"), GhiChu: h.S("nha_thau")})
		}
	}
	for _, v := range dl["viec"] {
		if v.S("trang_thai") == TTXong {
			continue
		}
		dd := DonDoc{Nhom: "viec", DuAnID: v.I("du_an_id"), Bang: "viec", ID: v.I("id"), Ten: v.S("noi_dung"), Han: v.S("han"), PhuTrach: v.S("phu_trach"), GhiChu: v.S("ket_qua")}
		if dd.Han != "" {
			dd.SoNgay = soNgay(dd.Han, hom)
		}
		t.DonDoc = append(t.DonDoc, dd)
	}
	sort.SliceStable(t.DonDoc, func(i, j int) bool { return t.DonDoc[i].SoNgay > t.DonDoc[j].SoNgay })

	// ---- Cảnh báo cấp nguồn vốn ----
	// Đợt chưa nhập vốn được giao thì chỉ nhắc nhập, không coi là phân bổ vượt.
	for _, n := range dl["nguon_von"] {
		if g := t.Nguon[n.I("id")]; g.Von.PhanBo-g.ChuaGiao > g.Giao {
			t.CanhBao = append(t.CanhBao, CanhBao{"do", fmt.Sprintf("%s: phân bổ vượt vốn được giao %s", n.S("ten"), tienViet(g.Von.PhanBo-g.ChuaGiao-g.Giao))})
		}
	}
	for _, q := range dl["quyet_dinh_von"] {
		if g := t.Dot[q.I("id")]; g.ChuaGiao > 0 {
			t.CanhBao = append(t.CanhBao, CanhBao{"vang", fmt.Sprintf("Đợt “%s” phân bổ tăng %s nhưng chưa nhập vốn được giao", q.S("ten"), tienViet(g.ChuaGiao))})
		}
	}
	if n := namCua(hom); n > 0 {
		dsNam[n] = true
	}
	for n := range dsNam {
		if n > 0 {
			t.DsNam = append(t.DsNam, n)
		}
	}
	sort.Slice(t.DsNam, func(i, j int) bool { return t.DsNam[i] > t.DsNam[j] })
	return t
}
