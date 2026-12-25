package main

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

const (
	sheetTong = "Tổng hợp"
	sheetCay  = "Cây dự án"
	sheetDon  = "Đôn đốc"
	sheetTin  = "_thong_tin"
)

// Các bảng xuất ra và nạp lại được theo từng dòng.
var sheetBang = []struct{ ten, bang string }{
	{"Đợt giao vốn", "quyet_dinh_von"},
	{"Vốn được giao", "giao_von"},
	{"Phân bổ vốn", "phan_bo"},
	{"Hợp đồng", "hop_dong"},
	{"Thanh toán", "thanh_toan"},
	{"Kế hoạch tháng", "ke_hoach_von"},
	{"Việc lãnh đạo giao", "viec"},
}

var cotCay = []string{"Mã", "Chương trình / dự án / hạng mục", "Cấp", "Trạng thái / đánh giá", "Tiến độ", "Phụ trách", "Hạn", "Ngày hoàn thành",
	"Nhà thầu / số văn bản", "Vốn, giá trị (trđ)", "Ghi chú, vướng mắc, cần chỉ đạo", "Cập nhật lần cuối", "Dự án (tự động)", "Chương trình", "Đang ở hạng mục (tự động)", "Tên đầy đủ (theo IMS)"}

var tenNhomDon = map[string]string{"qua_han": "Quá hạn", "sap_han": "Sắp đến hạn", "vuong": "Vướng mắc", "viec": "Việc lãnh đạo giao",
	"hop_dong": "Hợp đồng quá hạn", "ho_so": "Chưa giao hồ sơ kế toán", "lau": "Lâu chưa cập nhật"}

// khoaNoi: chữ dùng để chỉ một bản ghi khi xuất ra Excel.
func khoaNoi(bang string, d Dong) string {
	switch bang {
	case "du_an", "chuong_trinh":
		return d.S("ma")
	case "hang_muc":
		return d.S("ma_con")
	case "hop_dong":
		return d.S("so_hieu")
	}
	return d.S("ten")
}

type bangTinh struct {
	f                                            *excelize.File
	dau, dam, ngay, tien, trieu, ty, chu, du, gd int
}

func XuatExcel(dl DuLieu, t *Tinh, rev int64, luc time.Time) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	x := &bangTinh{f: f}
	kieu := func(s *excelize.Style) int {
		s.Font.Family = "Segoe UI"
		s.Font.Size = 10
		n, _ := f.NewStyle(s)
		return n
	}
	nf := func(s string) *string { return &s }
	tren := &excelize.Alignment{Vertical: "top", WrapText: true}
	x.dau = kieu(&excelize.Style{Font: &excelize.Font{Bold: true, Color: "FFFFFF"}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1B64BE"}}, Alignment: &excelize.Alignment{Vertical: "center", WrapText: true}})
	x.dam = kieu(&excelize.Style{Font: &excelize.Font{Bold: true}})
	x.ngay = kieu(&excelize.Style{Font: &excelize.Font{}, CustomNumFmt: nf("dd/mm/yyyy"), Alignment: tren})
	x.tien = kieu(&excelize.Style{Font: &excelize.Font{}, CustomNumFmt: nf("#,##0"), Alignment: tren})
	x.trieu = kieu(&excelize.Style{Font: &excelize.Font{}, CustomNumFmt: nf("#,##0.0"), Alignment: tren})
	x.ty = kieu(&excelize.Style{Font: &excelize.Font{}, CustomNumFmt: nf("0%"), Alignment: tren})
	x.chu = kieu(&excelize.Style{Font: &excelize.Font{}, Alignment: tren})
	x.du = kieu(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"CCE3FD"}}, Alignment: tren})
	x.gd = kieu(&excelize.Style{Font: &excelize.Font{Bold: true}, Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"EFEFEF"}}, Alignment: tren})

	theo := map[string]map[int64]Dong{}
	for b, ds := range dl {
		theo[b] = map[int64]Dong{}
		for _, d := range ds {
			theo[b][d.I("id")] = d
		}
	}
	f.SetSheetName("Sheet1", sheetTong)
	x.tongHop(dl, t, theo, luc)
	x.cay(dl, t)
	x.don(t, theo)
	for _, s := range sheetBang {
		x.bang(s.ten, bangTheoTen[s.bang], dl, theo)
	}
	f.NewSheet(sheetTin)
	f.SetCellValue(sheetTin, "A1", "rev")
	f.SetCellValue(sheetTin, "B1", rev)
	f.SetSheetVisible(sheetTin, false)
	f.SetActiveSheet(0)
	b, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func o(c, r int) string { s, _ := excelize.CoordinatesToCellName(c, r); return s }

func (x *bangTinh) dat(sh string, c, r int, v any, kieu int) {
	if v != nil && v != "" {
		x.f.SetCellValue(sh, o(c, r), v)
	}
	if kieu > 0 {
		x.f.SetCellStyle(sh, o(c, r), o(c, r), kieu)
	}
}

func (x *bangTinh) hangDau(sh string, r int, ten []string, rong []float64) {
	for i, t := range ten {
		x.dat(sh, i+1, r, t, x.dau)
		if i < len(rong) {
			c, _ := excelize.ColumnNumberToName(i + 1)
			x.f.SetColWidth(sh, c, c, rong[i])
		}
	}
	x.f.SetRowHeight(sh, r, 32)
	x.f.SetPanes(sh, &excelize.Panes{Freeze: true, XSplit: 2, YSplit: r, TopLeftCell: o(3, r+1), ActivePane: "bottomRight"})
}

func ngayEx(s string) any {
	if t, ok := ngay(s); ok {
		return t
	}
	return nil
}

func (x *bangTinh) tongHop(dl DuLieu, t *Tinh, theo map[string]map[int64]Dong, luc time.Time) {
	sh := sheetTong
	nam := "mọi năm"
	if t.Nam > 0 {
		nam = fmt.Sprintf("năm %d", t.Nam)
	}
	x.dat(sh, 1, 1, "TỔNG HỢP TIẾN ĐỘ VÀ NGUỒN VỐN – "+strings.ToUpper(nam), x.dam)
	x.dat(sh, 1, 2, "Xuất lúc "+luc.Format("15:04 02/01/2006")+". Tiền tính bằng đồng.", 0)
	ten := []string{"Mã dự án", "Tên dự án", "Chương trình", "Đánh giá", "Tiến độ", "Đang ở hạng mục", "Phụ trách", "Hạn PAC", "Hạng mục quá hạn",
		"Tổng mức đầu tư", "Vốn phân bổ", "Giá trị hợp đồng", "Giá trị hoàn thành", "Đã thanh toán", "Còn chưa thanh toán so với vốn", "Cảnh báo"}
	x.hangDau(sh, 4, ten, []float64{15, 40, 28, 18, 9, 32, 18, 12, 10, 17, 17, 17, 17, 17, 17, 60})
	r := 5
	for _, d := range dl["du_an"] {
		y := t.DuAn[d.I("id")]
		if !y.TrongNam {
			continue
		}
		cb := []string{}
		for _, c := range y.CanhBao {
			cb = append(cb, c.Chu)
		}
		x.dat(sh, 1, r, d.S("ma"), x.chu)
		x.dat(sh, 2, r, d.S("ten"), x.chu)
		x.dat(sh, 3, r, theo["chuong_trinh"][d.I("chuong_trinh_id")].S("ten"), x.chu)
		x.dat(sh, 4, r, y.DanhGia, x.chu)
		x.dat(sh, 5, r, y.TienDo/100, x.ty)
		x.dat(sh, 6, r, y.DangO, x.chu)
		x.dat(sh, 7, r, d.S("phu_trach"), x.chu)
		x.dat(sh, 8, r, ngayEx(d.S("han_pac")), x.ngay)
		x.dat(sh, 9, r, y.QuaHan, x.tien)
		x.dat(sh, 10, r, d["tmdt"], x.tien)
		x.dat(sh, 11, r, y.Nam.PhanBo, x.tien)
		x.dat(sh, 12, r, y.Nam.HopDong, x.tien)
		x.dat(sh, 13, r, y.Nam.HoanThanh, x.tien)
		x.dat(sh, 14, r, y.Nam.ThanhToan, x.tien)
		x.f.SetCellFormula(sh, o(15, r), fmt.Sprintf("K%d-N%d", r, r))
		x.dat(sh, 15, r, nil, x.tien)
		x.dat(sh, 16, r, strings.Join(cb, "\n"), x.chu)
		r++
	}
	if r > 5 {
		x.dat(sh, 2, r, "Cộng", x.du)
		for c := 10; c <= 15; c++ {
			n, _ := excelize.ColumnNumberToName(c)
			x.f.SetCellFormula(sh, o(c, r), fmt.Sprintf("SUBTOTAL(109,%s5:%s%d)", n, n, r-1))
			x.dat(sh, c, r, nil, x.tien)
		}
		x.f.AutoFilter(sh, "A4:"+o(16, r-1), nil)
	}
}

func (x *bangTinh) cay(dl DuLieu, t *Tinh) {
	sh := sheetCay
	x.f.NewSheet(sh)
	x.hangDau(sh, 1, cotCay, []float64{16, 46, 13, 24, 9, 18, 12, 14, 34, 14, 48, 14, 28, 12, 32, 60})
	x.f.SetSheetProps(sh, &excelize.SheetPropsOptions{OutlineSummaryBelow: new(bool)})
	hmTheo := map[int64][]Dong{}
	for _, h := range dl["hang_muc"] {
		hmTheo[h.I("du_an_id")] = append(hmTheo[h.I("du_an_id")], h)
	}
	r := 2
	hang := func(muc uint8, kieu int, v map[int]any) {
		for c := 1; c <= 16; c++ {
			k := x.chu
			switch c {
			case 5:
				k = x.ty
			case 7, 8, 12:
				k = x.ngay
			case 10:
				k = x.trieu
			}
			if kieu > 0 && c <= 4 {
				k = kieu
			}
			x.dat(sh, c, r, v[c], k)
		}
		if muc > 0 {
			x.f.SetRowOutlineLevel(sh, r, muc)
		}
		r++
	}
	for _, ct := range dl["chuong_trinh"] {
		g := t.ChuongTrinh[ct.I("id")]
		hang(0, x.dau, map[int]any{1: ct.S("ma"), 2: ct.S("ten"), 3: "Chương trình", 4: fmt.Sprintf("%d/%d dự án hoàn thành", g.HoanThanh, g.SoDuAn),
			5: g.TienDo / 100, 10: float64(g.Von.PhanBo) / 1e6, 11: ct.S("ghi_chu"), 14: ct.S("ma")})
		for _, d := range dl["du_an"] {
			y := t.DuAn[d.I("id")]
			if d.I("chuong_trinh_id") != ct.I("id") || !y.TrongNam {
				continue
			}
			hang(1, x.du, map[int]any{1: d.S("ma"), 2: "   " + d.S("ten"), 3: "Dự án", 4: y.DanhGia, 5: y.TienDo / 100, 6: d.S("phu_trach"),
				7: ngayEx(d.S("han_pac")), 10: float64(y.Nam.PhanBo) / 1e6, 11: d.S("ghi_chu"), 12: ngayEx(y.CapNhat), 13: d.S("ten"), 14: ct.S("ma"), 15: y.DangO, 16: d.S("ten_day_du")})
			for _, gd := range y.GiaiDoan {
				hang(2, x.gd, map[int]any{1: fmt.Sprintf("%s.%d", d.S("ma"), gd.So), 2: "      " + gd.Ten, 3: "Giai đoạn", 4: gd.TrangThai, 5: gd.TienDo / 100, 13: d.S("ten"), 14: ct.S("ma")})
				for _, h := range hmTheo[d.I("id")] {
					if h.I("giai_doan") != gd.So {
						continue
					}
					v := map[int]any{1: d.S("ma") + "." + h.S("ma_con"), 2: "         " + h.S("ten"), 3: h.S("cap"), 4: h.S("trang_thai"), 6: h.S("phu_trach"),
						7: ngayEx(h.S("han")), 8: ngayEx(h.S("ngay_xong")), 9: h.S("nha_thau"), 11: h.S("ghi_chu"), 13: d.S("ten"), 14: ct.S("ma")}
					if s := h.S("sua_luc"); len(s) >= 10 {
						v[12] = ngayEx(s[:10])
					}
					if h.S("trang_thai") == TTDangLam || h.S("trang_thai") == TTVuong {
						v[5] = h.F("tien_do") / 100
					}
					hang(3, 0, v)
				}
			}
		}
	}
	dv := excelize.NewDataValidation(true)
	dv.SetSqref(fmt.Sprintf("D2:D%d", max(r, 3)))
	dv.SetDropList(append(append([]string{}, dsTrangThai...), dsDanhGia...))
	dv.ShowErrorMessage = false
	x.f.AddDataValidation(sh, dv)
}

func (x *bangTinh) don(t *Tinh, theo map[string]map[int64]Dong) {
	sh := sheetDon
	x.f.NewSheet(sh)
	x.hangDau(sh, 1, []string{"Nhóm", "Nội dung", "Dự án", "Hạn / mốc", "Quá hạn (ngày)", "Phụ trách", "Ghi chú"}, []float64{22, 50, 40, 13, 10, 20, 60})
	r := 2
	for _, d := range t.DonDoc {
		da := theo["du_an"][d.DuAnID]
		x.dat(sh, 1, r, tenNhomDon[d.Nhom], x.chu)
		x.dat(sh, 2, r, d.Ten, x.chu)
		x.dat(sh, 3, r, strings.TrimSpace(da.S("ma")+" "+da.S("ten")), x.chu)
		x.dat(sh, 4, r, ngayEx(d.Han), x.ngay)
		if d.Han != "" {
			x.dat(sh, 5, r, d.SoNgay, x.tien)
		}
		x.dat(sh, 6, r, d.PhuTrach, x.chu)
		x.dat(sh, 7, r, d.GhiChu, x.chu)
		r++
	}
	if r > 2 {
		x.f.AutoFilter(sh, "A1:"+o(7, r-1), nil)
	}
}

func (x *bangTinh) bang(sh string, b *Bang, dl DuLieu, theo map[string]map[int64]Dong) {
	x.f.NewSheet(sh)
	ten, rong := []string{"ID"}, []float64{7}
	for _, c := range b.Cot {
		ten = append(ten, c.Nhan)
		w := 18.0
		if c.Kieu == KDai || c.Ten == "ten" {
			w = 40
		}
		rong = append(rong, w)
	}
	x.hangDau(sh, 1, ten, rong)
	for i, d := range dl[b.Ten] {
		r := i + 2
		x.dat(sh, 1, r, d.I("id"), x.chu)
		for j, c := range b.Cot {
			v, k := d[c.Ten], x.chu
			switch c.Kieu {
			case KNgay:
				v, k = ngayEx(d.S(c.Ten)), x.ngay
			case KTien:
				k = x.tien
			case KNoi:
				v = nil
				if d.Co(c.Ten) {
					v = khoaNoi(c.Noi, theo[c.Noi][d.I(c.Ten)])
				}
			}
			x.dat(sh, j+2, r, v, k)
		}
	}
	for j, c := range b.Cot {
		if c.Kieu != KChon {
			continue
		}
		n, _ := excelize.ColumnNumberToName(j + 2)
		dv := excelize.NewDataValidation(true)
		dv.SetSqref(n + "2:" + n + "2000")
		dv.SetDropList(c.Chon)
		x.f.AddDataValidation(sh, dv)
	}
}

// ---------------------------------------------------------------- nạp Excel

type DongNap struct {
	Noi string `json:"noi"`
	Cot string `json:"cot,omitempty"`
	Cu  string `json:"cu,omitempty"`
	Moi string `json:"moi,omitempty"`
}

type KetQuaNap struct {
	Them  []DongNap `json:"them"`
	Sua   []DongNap `json:"sua"`
	BoQua []DongNap `json:"bo_qua"`
	Loi   []DongNap `json:"loi"`
	Lo    string    `json:"lo"`
}

type napEx struct {
	p   *phien
	kq  *KetQuaNap
	rev int64 // số hiệu lần sửa lúc tệp được xuất ra; 0 nếu tệp không do chương trình xuất
}

func (p *phien) napExcel(b []byte, kq *KetQuaNap) error {
	kq.Them, kq.Sua, kq.BoQua, kq.Loi, kq.Lo = []DongNap{}, []DongNap{}, []DongNap{}, []DongNap{}, p.lo
	f, err := excelize.OpenReader(bytes.NewReader(b), excelize.Options{RawCellValue: true, UnzipSizeLimit: 300 << 20})
	if err != nil {
		return loiNhap("Không đọc được tệp. Hãy dùng tệp .xlsx")
	}
	defer f.Close()
	hom := p.hom
	p.hom = "" // số liệu cũ: không tự điền ngày hoàn thành là hôm nay
	defer func() { p.hom = hom }()
	n := &napEx{p: p, kq: kq}
	if s, err := f.GetCellValue(sheetTin, "B1"); err == nil {
		n.rev, _ = strconv.ParseInt(s, 10, 64)
	}
	if laTepIMS(f) {
		return n.ims(f, hom)
	}
	co := false
	for _, sh := range f.GetSheetList() {
		if strings.TrimSpace(sh) == sheetCay {
			rows, err := f.GetRows(sh)
			if err != nil {
				return err
			}
			co = true
			if err := n.cay(rows, hom); err != nil {
				return err
			}
		}
	}
	for _, s := range sheetBang { // đúng thứ tự: đợt giao vốn trước, phân bổ sau
		for _, sh := range f.GetSheetList() {
			if strings.TrimSpace(sh) != s.ten {
				continue
			}
			rows, err := f.GetRows(sh)
			if err != nil {
				return err
			}
			co = true
			if err := n.bang(s.ten, bangTheoTen[s.bang], rows); err != nil {
				return err
			}
		}
	}
	if !co {
		return loiNhap("Không thấy trang nào nạp được. Cần có trang “%s” các trang chương trình đã xuất ra, hoặc tệp số liệu IMS.", sheetCay)
	}
	return nil
}

func lay(r []string, i int) string {
	if i < len(r) {
		return strings.TrimSpace(r[i])
	}
	return ""
}

func ngayTuO(s string) (any, error) {
	if s == "" {
		return nil, nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		if t, err := excelize.ExcelDateToTime(f, false); err == nil && f > 20000 && f < 80000 {
			return t.Format("2006-01-02"), nil
		}
		return nil, fmt.Errorf("ngày không hợp lệ: %s", s)
	}
	for _, m := range []string{"2/1/2006", "2-1-2006", "2.1.2006", "2006-01-02", "2006-01-02T15:04:05Z", "2006-01-02 15:04:05"} {
		if t, err := time.Parse(m, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return nil, fmt.Errorf("ngày không hợp lệ: %s", s)
}

var reNghin = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})+(,\d+)?$`)

func soTuO(s string) (any, error) {
	if s == "" {
		return nil, nil
	}
	if reNghin.MatchString(s) && strings.Count(s, ".") > 1 || strings.Contains(s, ",") {
		s = strings.ReplaceAll(strings.ReplaceAll(s, ".", ""), ",", ".")
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return nil, fmt.Errorf("không phải số: %s", s)
	}
	return f, nil
}

func hien(c *Cot, v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case int64:
		if c.Kieu == KTien {
			return tienViet(x)
		}
		return strconv.FormatInt(x, 10)
	case float64:
		return strconv.FormatFloat(math.Round(x*100)/100, 'f', -1, 64)
	case string:
		if c.Kieu == KNgay {
			if t, ok := ngay(x); ok {
				return t.Format("02/01/2006")
			}
		}
		return x
	}
	return fmt.Sprint(v)
}

// danhGiaNap: tệp Excel ghi mức đang áp dụng. Dự án để Tự động thì mức tự tính trong tệp không
// biến thành lựa chọn tay; chỉ nhận khi người dùng ghi Tạm dừng, hoặc Hoàn thành mà chưa xong hết.
func (n *napEx) danhGiaNap(d Dong, v string) string {
	switch {
	case d == nil:
		if mucTuTinh(v) {
			return DGTuDong
		}
	case d.S("danh_gia") == DGTuDong || d.S("danh_gia") == "":
		if mucTuTinh(v) {
			return ""
		}
		if v == DGXong {
			if hm, err := docDong(n.p.tx, "SELECT * FROM hang_muc WHERE xoa=0 AND du_an_id=?", d["id"]); err == nil && daXongHet(denNghiemThu(hm)) {
				return ""
			}
		}
	}
	return v
}

// capNhat ghi các ô khác với bản hiện có. Ô trống trong tệp nghĩa là giữ nguyên.
func (n *napEx) capNhat(b *Bang, noi string, cu, moi Dong) error {
	doi := Dong{}
	for t, v := range moi {
		c := b.cot(t)
		x, err := chuanHoa(c, v)
		if err != nil {
			n.kq.Loi = append(n.kq.Loi, DongNap{Noi: noi, Cot: c.Nhan, Moi: err.Error()})
			continue
		}
		if x != nil && !bang2(x, cu[t]) {
			doi[t] = x
		}
	}
	if len(doi) == 0 {
		return nil
	}
	ten := make([]string, 0, len(doi))
	for t := range doi {
		ten = append(ten, t)
	}
	sort.Strings(ten)
	if n.rev > 0 {
		var moiHon int
		if err := n.p.tx.QueryRow("SELECT COUNT(*) FROM nhat_ky WHERE bang=? AND ban_ghi_id=? AND id>? AND COALESCE(lo,'')<>?", b.Ten, cu.I("id"), n.rev, n.p.lo).Scan(&moiHon); err != nil {
			return err
		}
		if moiHon > 0 {
			for _, t := range ten {
				n.kq.BoQua = append(n.kq.BoQua, DongNap{noi, b.cot(t).Nhan + " – đã có người sửa trên chương trình sau khi xuất tệp, giữ bản trên chương trình", n.hienNoi(b.cot(t), cu[t]), n.hienNoi(b.cot(t), doi[t])})
			}
			return nil
		}
	}
	if _, err := n.p.sua(b.Ten, cu.I("id"), doi, nil); err != nil {
		return n.loi(noi, err)
	}
	for _, t := range ten {
		n.kq.Sua = append(n.kq.Sua, DongNap{noi, b.cot(t).Nhan, n.hienNoi(b.cot(t), cu[t]), n.hienNoi(b.cot(t), doi[t])})
	}
	return nil
}

func (n *napEx) hienNoi(c *Cot, v any) string {
	if id, ok := v.(int64); ok && c.Kieu == KNoi {
		if d, err := n.p.lay(c.Noi, id); err == nil {
			return khoaNoi(c.Noi, d)
		}
	}
	return hien(c, v)
}

func (n *napEx) loi(noi string, err error) error {
	if _, ok := err.(LoiNhap); ok {
		n.kq.Loi = append(n.kq.Loi, DongNap{Noi: noi, Moi: err.Error()})
		return nil
	}
	return err
}

func (n *napEx) tim(bang, dk string, a ...any) (Dong, error) {
	ds, err := docDong(n.p.tx, "SELECT * FROM "+bang+" WHERE xoa=0 AND "+dk+" ORDER BY id LIMIT 2", a...)
	if err != nil || len(ds) == 0 {
		return nil, err
	}
	if len(ds) > 1 {
		return nil, loiNhap("có hơn một %s cùng tên, không biết chọn dòng nào", strings.ToLower(bangTheoTen[bang].Nhan))
	}
	return ds[0], nil
}

var (
	reNam   = regexp.MustCompile(`20[2-4]\d`)
	reMaNam = regexp.MustCompile(`P(\d\d)\d{4}`)
	reMaHM  = regexp.MustCompile(`^(.+)\.([123]\.\d+)$`)
)

func namDuAn(ma, ten, day, hom string) int64 {
	for _, s := range []string{day, ten} {
		if x := reNam.FindAllString(s, -1); len(x) > 0 {
			v, _ := strconv.ParseInt(x[len(x)-1], 10, 64)
			return v
		}
	}
	if x := reMaNam.FindStringSubmatch(ma); x != nil {
		v, _ := strconv.ParseInt("20"+x[1], 10, 64)
		return v
	}
	return namCua(hom)
}

func (n *napEx) cay(rows [][]string, hom string) error {
	dau := -1
	for i, r := range rows {
		if i > 15 {
			break
		}
		if lay(r, 0) == "Mã" && lay(r, 2) == "Cấp" {
			dau = i
			break
		}
	}
	if dau < 0 {
		return loiNhap("Trang “%s” không đúng mẫu: cần dòng tiêu đề có “Mã” ở cột A và “Cấp” ở cột C", sheetCay)
	}
	var ct Dong
	for i := dau + 1; i < len(rows); i++ {
		r := rows[i]
		ma, ten, cap := lay(r, 0), lay(r, 1), lay(r, 2)
		if ma == "" && ten == "" {
			continue
		}
		noi := fmt.Sprintf("%s dòng %d (%s)", sheetCay, i+1, ma)
		bao := func(cot, s string) { n.kq.Loi = append(n.kq.Loi, DongNap{Noi: noi, Cot: cot, Moi: s}) }
		ngayO := func(c int) any {
			v, err := ngayTuO(lay(r, c))
			if err != nil {
				bao(cotCay[c], err.Error())
			}
			return v
		}
		if ma == "" {
			bao("Mã", "thiếu mã")
			continue
		}
		var err error
		switch cap {
		case "Chương trình":
			if ct, err = n.tim("chuong_trinh", "ma=?", ma); err != nil {
				return err
			}
			if ct == nil {
				so, _ := strconv.ParseInt(strings.TrimLeft(ma, "CTct"), 10, 64)
				if ct, err = n.p.tao("chuong_trinh", Dong{"ma": ma, "ten": ten, "thu_tu": so, "ghi_chu": lay(r, 10)}); err != nil {
					if err = n.loi(noi, err); err != nil {
						return err
					}
					continue
				}
				n.kq.Them = append(n.kq.Them, DongNap{Noi: noi, Moi: ten})
			} else if err := n.capNhat(bangTheoTen["chuong_trinh"], noi, ct, Dong{"ten": ten, "ghi_chu": lay(r, 10)}); err != nil {
				return err
			}
		case "Dự án":
			d, err := n.tim("du_an", "ma=?", ma)
			if err != nil {
				return err
			}
			moi := Dong{"ten": ten, "danh_gia": n.danhGiaNap(d, lay(r, 3)), "phu_trach": lay(r, 5), "han_pac": ngayO(6), "ghi_chu": lay(r, 10), "ten_day_du": lay(r, 15)}
			c := ct
			if m := lay(r, 13); m != "" && (ct == nil || ct.S("ma") != m) {
				if c, err = n.tim("chuong_trinh", "ma=?", m); err != nil {
					return err
				}
			}
			if c != nil {
				moi["chuong_trinh_id"] = c["id"]
			}
			if d == nil {
				moi["ma"], moi["nam"] = ma, namDuAn(ma, ten, lay(r, 15), hom)
				if cn, ok := ngayO(11).(string); ok {
					moi["sua_luc"] = cn
				}
				if d, err = n.p.tao("du_an", moi); err != nil {
					if err = n.loi(noi, err); err != nil {
						return err
					}
					continue
				}
				n.kq.Them = append(n.kq.Them, DongNap{Noi: noi, Moi: ten})
			} else if err := n.capNhat(bangTheoTen["du_an"], noi, d, moi); err != nil {
				return err
			}
			if v, _ := soTuO(lay(r, 9)); v != nil {
				var pb int64
				if err := n.p.tx.QueryRow("SELECT COALESCE(SUM(so_tien),0) FROM phan_bo WHERE xoa=0 AND du_an_id=? AND quyet_dinh_id IN (SELECT id FROM quyet_dinh_von WHERE xoa=0)", d["id"]).Scan(&pb); err != nil {
					return err
				}
				if so := int64(math.Round(v.(float64) * 1e6)); n.rev == 0 && so != pb {
					n.kq.BoQua = append(n.kq.BoQua, DongNap{noi, "Vốn – không lấy từ trang này, hãy nhập ở màn hình Nguồn vốn theo đợt giao vốn", tienViet(pb), tienViet(so)})
				}
			}
		case "Giai đoạn": // tự tính
		case CapHangMuc, CapGoiThau:
			m := reMaHM.FindStringSubmatch(ma)
			if m == nil {
				bao("Mã", "mã hạng mục phải có dạng <mã dự án>.<giai đoạn>.<số>, ví dụ DA01.1.3")
				continue
			}
			d, err := n.tim("du_an", "ma=?", m[1])
			if err != nil {
				return err
			}
			if d == nil {
				bao("Mã", "không có dự án "+m[1])
				continue
			}
			tienDo, err := soTuO(strings.TrimSuffix(lay(r, 4), "%"))
			if err != nil {
				bao("Tiến độ", err.Error())
			}
			moi := Dong{"ten": ten, "cap": cap, "trang_thai": lay(r, 3), "phu_trach": lay(r, 5), "han": ngayO(6), "ngay_xong": ngayO(7), "nha_thau": lay(r, 8), "ghi_chu": lay(r, 10)}
			if v, ok := tienDo.(float64); ok {
				if !strings.HasSuffix(lay(r, 4), "%") {
					v *= 100
				}
				moi["tien_do"] = math.Round(v*100) / 100
			}
			h, err := n.tim("hang_muc", "du_an_id=? AND ma_con=?", d["id"], m[2])
			if err != nil {
				return err
			}
			if h == nil {
				moi["du_an_id"], moi["ma_con"] = d["id"], m[2]
				if cn, ok := ngayO(11).(string); ok {
					moi["sua_luc"] = cn
				} else if s := d.S("sua_luc"); s != "" {
					moi["sua_luc"] = s
				}
				if _, err = n.p.tao("hang_muc", moi); err != nil {
					if err = n.loi(noi, err); err != nil {
						return err
					}
					continue
				}
				n.kq.Them = append(n.kq.Them, DongNap{Noi: noi, Moi: ten})
			} else {
				if t := lay(r, 3); t == TTXong || t == TTChuaLam || t == TTKhongAD {
					delete(moi, "tien_do")
				}
				if err := n.capNhat(bangTheoTen["hang_muc"], noi, h, moi); err != nil {
					return err
				}
			}
		default:
			bao("Cấp", "không có cấp “"+cap+"”")
		}
	}
	return nil
}

func (n *napEx) bang(sh string, b *Bang, rows [][]string) error {
	if len(rows) == 0 {
		return nil
	}
	vt := map[string]int{}
	cotID := -1
	for i, t := range rows[0] {
		t = strings.TrimSpace(t)
		if t == "ID" {
			cotID = i
		}
		for _, c := range b.Cot {
			if c.Nhan == t {
				vt[c.Ten] = i
			}
		}
	}
	for i, r := range rows[1:] {
		noi := fmt.Sprintf("%s dòng %d", sh, i+2)
		moi, trong, hong := Dong{}, true, false
		for j := range b.Cot {
			c := &b.Cot[j]
			k, co := vt[c.Ten]
			if !co || lay(r, k) == "" {
				continue
			}
			s := lay(r, k)
			trong = false
			var v any = s
			var err error
			switch c.Kieu {
			case KNgay:
				v, err = ngayTuO(s)
			case KTien, KNguyen, KThuc, KTyLe:
				v, err = soTuO(s)
				if x, ok := v.(float64); ok && c.Kieu == KTien {
					v = math.Round(x)
				}
			case KNoi:
				var d Dong
				switch c.Noi {
				case "du_an", "chuong_trinh":
					d, err = n.tim(c.Noi, "ma=?", s)
				case "hang_muc":
					d, err = n.tim(c.Noi, "du_an_id=? AND ma_con=?", moi["du_an_id"], s)
				case "hop_dong":
					d, err = n.tim(c.Noi, "du_an_id=? AND so_hieu=?", moi["du_an_id"], s)
				default:
					d, err = n.tim(c.Noi, "ten=?", s)
				}
				if d != nil {
					v = d["id"]
				} else if err == nil {
					err = fmt.Errorf("không tìm thấy “%s”", s)
				}
			}
			if err != nil {
				n.kq.Loi = append(n.kq.Loi, DongNap{Noi: noi, Cot: c.Nhan, Moi: err.Error()})
				hong = true
				continue
			}
			moi[c.Ten] = v
		}
		if trong || hong {
			continue
		}
		id := int64(0)
		if cotID >= 0 {
			id, _ = strconv.ParseInt(lay(r, cotID), 10, 64)
		}
		if id > 0 {
			d, err := n.p.lay(b.Ten, id)
			if err == errKhongCo || (err == nil && d.I("xoa") != 0) {
				n.kq.BoQua = append(n.kq.BoQua, DongNap{Noi: noi, Cot: "Dòng này đã bị xoá trên chương trình"})
				continue
			}
			if err != nil {
				return err
			}
			if x, co := moi["du_an_id"]; co && !bang2(x, d["du_an_id"]) {
				n.kq.Loi = append(n.kq.Loi, DongNap{Noi: noi, Cot: "ID", Moi: "ID không thuộc dự án này. Dòng mới thì để trống ID."})
				continue
			}
			if err := n.capNhat(b, noi, d, moi); err != nil {
				return err
			}
			continue
		}
		d, err := n.p.tao(b.Ten, moi)
		if err != nil {
			if err = n.loi(noi, err); err != nil {
				return err
			}
			continue
		}
		n.kq.Them = append(n.kq.Them, DongNap{Noi: noi, Moi: n.p.moTa(b, d)})
	}
	return nil
}
