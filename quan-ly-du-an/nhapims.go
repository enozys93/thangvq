package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Nạp tệp số liệu đọc từ IMS. Mỗi trang của tệp là một trang trên IMS, khoá nối là "Mã dự án".
// Số tiền được đưa về đúng tổng của IMS bằng cách ghi phần chênh lệch, nên nạp lại cùng một
// tệp không đổi gì. Không tự ghép dự án theo tên: chỉ ghép theo trang GhepMa do người dùng kiểm.

const (
	maPheDuyet = "1.5" // hạng mục "Phê duyệt dự án, KHLCNT" trong mẫu
	imsTrong   = "(trống trên trang)"
)

var (
	reMaIMS    = regexp.MustCompile(`^\d{3}P\d{6}$`)
	reThangNam = regexp.MustCompile(`(?i)tháng (\d{1,2})/(20\d\d)`)
)

type bangIMS struct {
	ten  string
	dau  map[string]int
	hang [][]string
	tu   int // số dòng trong Excel của hàng đầu tiên
	tren string
}

func (b *bangIMS) o(r []string, ten string) string {
	i, ok := b.dau[ten]
	if !ok {
		return ""
	}
	if s := lay(r, i); s != imsTrong {
		return s
	}
	return ""
}

// docIMS lấy trang có tên bắt đầu bằng dau, với dòng tiêu đề chứa cột moc.
func docIMS(f *excelize.File, dau, moc string) (*bangIMS, error) {
	for _, sh := range f.GetSheetList() {
		if !strings.HasPrefix(strings.TrimSpace(sh), dau) {
			continue
		}
		rows, err := f.GetRows(sh)
		if err != nil {
			return nil, err
		}
		b := &bangIMS{ten: sh}
		for i, r := range rows {
			for j := range r {
				if lay(r, j) == moc {
					b.dau = map[string]int{}
					for k := range r {
						b.dau[lay(r, k)] = k
					}
					b.hang, b.tu = rows[i+1:], i+2
					return b, nil
				}
			}
			b.tren += strings.Join(r, " ") + "\n"
		}
		return nil, loiNhap("Trang “%s” không có cột “%s”", sh, moc)
	}
	return nil, nil
}

func laTepIMS(f *excelize.File) bool {
	du, von := false, false
	for _, sh := range f.GetSheetList() {
		sh = strings.TrimSpace(sh)
		du = du || strings.HasPrefix(sh, "1_DuAn")
		von = von || strings.HasPrefix(sh, "2_VonBoTri")
	}
	return du && von
}

// can kiểm đủ cột trước khi ghi: IMS đổi mẫu thì báo ngay, không nạp thiếu mà không ai biết.
func (b *bangIMS) can(cot ...string) error {
	for _, c := range cot {
		if _, ok := b.dau[c]; !ok {
			return loiNhap("Trang “%s” thiếu cột “%s”", b.ten, c)
		}
	}
	return nil
}

func (n *napEx) boQua(noi, vi string) {
	n.kq.BoQua = append(n.kq.BoQua, DongNap{Noi: noi, Cot: vi})
}

func (n *napEx) ims(f *excelize.File, hom string) error {
	duAn, err := docIMS(f, "1_DuAn", "Mã dự án")
	if err != nil {
		return err
	}
	von, err := docIMS(f, "2_VonBoTri", "Mã dự án")
	if err != nil {
		return err
	}
	ct, err := docIMS(f, "4b_", "Chương trình đầu tư")
	if err != nil {
		return err
	}
	ghep, err := docIMS(f, "GhepMa", "Mã IMS")
	if err != nil {
		return err
	}
	const (
		cQD, cTT, cDK = "Ngày văn bản đầu tư (QĐĐT)", "Thực tế bắt đầu", "Dự kiến bắt đầu"
		cTM, cVAT     = "TMĐT trước VAT (VNĐ)", "VAT của TMĐT (VNĐ)"
		cVon, cPAC    = "Vốn phân bổ (đồng)", "Thời điểm PAC"
		cVTH, cCT     = "Giá trị hoàn thành VTH (đồng)", "Chương trình đầu tư"
		cLan, cSau    = "Lần", "Tổng tiền sau điều chỉnh (VNĐ)"
	)
	if err := duAn.can("Tên dự án", cQD, cTT, cDK, cTM, cVAT); err != nil {
		return err
	}
	if err := von.can(cVon, cPAC, cVTH, cCT); err != nil {
		return err
	}
	if ct != nil {
		if err := ct.can(cLan, cSau); err != nil {
			return err
		}
	}
	m := reThangNam.FindStringSubmatch(von.tren)
	if m == nil {
		return loiNhap("Trang “%s” phải ghi rõ tháng, ví dụ “tháng 12/2026”, ở phía trên bảng", von.ten)
	}
	thang, _ := strconv.ParseInt(m[1], 10, 64)
	nam, _ := strconv.ParseInt(m[2], 10, 64)
	if thang < 1 || thang > 12 {
		return loiNhap("Trang “%s” ghi tháng không đúng: %s", von.ten, m[0])
	}

	tenDayDu := map[string]string{}
	for _, r := range duAn.hang {
		tenDayDu[duAn.o(r, "Mã dự án")] = duAn.o(r, "Tên dự án")
	}
	if ghep != nil {
		if err := n.ghepMa(ghep, tenDayDu, nam); err != nil {
			return err
		}
	}
	noiDong := func(b *bangIMS, i int, ma string) string { return fmt.Sprintf("%s dòng %d (%s)", b.ten, b.tu+i, ma) }
	bao := func(noi, cot string, err error) {
		n.kq.Loi = append(n.kq.Loi, DongNap{Noi: noi, Cot: cot, Moi: err.Error()})
	}
	tien := func(b *bangIMS, r []string, noi, cot string) (int64, bool) {
		v, err := soTuO(b.o(r, cot))
		if err != nil {
			bao(noi, cot, err)
		}
		x, ok := v.(float64)
		return int64(math.Round(x)), ok
	}
	ngayO := func(b *bangIMS, r []string, noi, cot string) string {
		v, err := ngayTuO(b.o(r, cot))
		if err != nil {
			bao(noi, cot, err)
		}
		s, _ := v.(string)
		return s
	}
	bDA, bHM := bangTheoTen["du_an"], bangTheoTen["hang_muc"]

	// 1. Dự án: tổng mức đầu tư, ngày bắt đầu, ngày quyết định đầu tư
	for i, r := range duAn.hang {
		ma := duAn.o(r, "Mã dự án")
		if !reMaIMS.MatchString(ma) {
			continue
		}
		noi := noiDong(duAn, i, ma)
		d, err := n.tim("du_an", "ma=?", ma)
		if err != nil {
			return err
		}
		if d == nil {
			n.boQua(noi, "Chưa có mã này trong chương trình. Thêm vào trang GhepMa rồi nạp lại")
			continue
		}
		moi := Dong{"ngay_bat_dau": ngayO(duAn, r, noi, cTT)}
		if moi["ngay_bat_dau"] == "" {
			moi["ngay_bat_dau"] = ngayO(duAn, r, noi, cDK)
		}
		tm, co := tien(duAn, r, noi, cTM)
		vat, coVAT := tien(duAn, r, noi, cVAT)
		switch {
		case !co || !coVAT:
			n.boQua(noi, "Tổng mức đầu tư: IMS chưa ghi đủ TMĐT và VAT")
		case vat*8 > tm: // VAT cao nhất 10%, chừa phần chi phí không chịu thuế
			n.boQua(noi, "Tổng mức đầu tư: VAT trên IMS là "+tienViet(vat)+", quá lớn so với "+tienViet(tm)+". Hãy sửa trên IMS hoặc nhập tay")
		default:
			moi["tmdt"] = tm + vat
		}
		if err := n.capNhat(bDA, noi, d, moi); err != nil {
			return err
		}
		if qd := ngayO(duAn, r, noi, cQD); qd != "" && qd <= hom {
			h, err := n.tim("hang_muc", "du_an_id=? AND ma_con=?", d["id"], maPheDuyet)
			if err != nil {
				return err
			}
			if h != nil {
				if err := n.capNhat(bHM, noi+" "+h.S("ten"), h, Dong{"trang_thai": TTXong, "ngay_xong": qd}); err != nil {
					return err
				}
			}
		}
	}

	// 2. Vốn phân bổ, PAC, giá trị hoàn thành
	k := &khopVon{n: n, nam: nam, ten: fmt.Sprintf("Khớp theo IMS tháng %d/%d", thang, nam)}
	coVon := map[int64]bool{}
	for i, r := range von.hang {
		ma := von.o(r, "Mã dự án")
		if !reMaIMS.MatchString(ma) {
			continue
		}
		noi := noiDong(von, i, ma)
		d, err := n.tim("du_an", "ma=?", ma)
		if err != nil {
			return err
		}
		if d == nil {
			n.boQua(noi, "Chưa có mã này trong chương trình. Thêm vào trang GhepMa rồi nạp lại")
			continue
		}
		coVon[d.I("id")] = true
		if pac := ngayO(von, r, noi, cPAC); pac != "" {
			h, err := n.tim("hang_muc", "du_an_id=? AND ma_con=?", d["id"], maNghiemThu)
			if err != nil {
				return err
			}
			if err := n.capNhat(bDA, noi, d, Dong{"han_pac": pac}); err != nil {
				return err
			}
			if h != nil && (!h.Co("han") || h.S("han") == d.S("han_pac")) { // hạn hạng mục đang theo hạn dự án
				if err := n.capNhat(bHM, noi+" "+h.S("ten"), h, Dong{"han": pac}); err != nil {
					return err
				}
			}
		}
		if so, ok := tien(von, r, noi, cVon); ok {
			ng, err := k.nguon(von.o(r, cCT))
			if err != nil {
				return err
			}
			if err := k.duAn(noi, d["id"], ng, so); err != nil {
				return err
			}
		}
		if so, ok := tien(von, r, noi, cVTH); ok {
			if err := k.hoanThanh(noi, d["id"], thang, so); err != nil {
				return err
			}
		}
	}
	// Dự án năm trước còn vốn năm nay không có ở trang 1: lấy tổng mức đầu tư ở trang vốn xác nhận.
	xn, err := docIMS(f, "3_VonXacNhan", "Mã dự án")
	if err != nil {
		return err
	}
	if xn != nil {
		if err := xn.can("Tổng mức đầu tư (đồng)"); err != nil {
			return err
		}
		for i, r := range xn.hang {
			ma := xn.o(r, "Mã dự án")
			if _, co := tenDayDu[ma]; co || !reMaIMS.MatchString(ma) {
				continue
			}
			noi := noiDong(xn, i, ma)
			d, err := n.tim("du_an", "ma=?", ma)
			if err != nil {
				return err
			}
			if so, ok := tien(xn, r, noi, "Tổng mức đầu tư (đồng)"); ok && d != nil {
				if err := n.capNhat(bDA, noi, d, Dong{"tmdt": so}); err != nil {
					return err
				}
			}
		}
	}
	con, err := docDong(n.p.tx, `SELECT d.id, d.ma, d.ten, SUM(p.so_tien) so FROM phan_bo p JOIN du_an d ON d.id=p.du_an_id JOIN quyet_dinh_von q ON q.id=p.quyet_dinh_id
		WHERE p.xoa=0 AND d.xoa=0 AND q.xoa=0 AND q.nam=? GROUP BY d.id HAVING so<>0 ORDER BY d.ma`, nam)
	if err != nil {
		return err
	}
	for _, d := range con {
		if !coVon[d.I("id")] {
			n.boQua(d.S("ma")+" "+d.S("ten"), "Có vốn "+tienViet(d.I("so"))+" trong chương trình nhưng không có ở trang vốn bố trí của IMS, giữ nguyên")
		}
	}

	if err := n.tienDoIMS(f); err != nil {
		return err
	}

	// 3. Vốn được giao theo chương trình đầu tư, sau lần điều chỉnh cuối
	if ct == nil {
		return nil
	}
	cuoi := 0
	for _, r := range ct.hang {
		if ct.o(r, cCT) != "" {
			l, _ := strconv.Atoi(ct.o(r, cLan))
			cuoi = max(cuoi, l)
		}
	}
	for i, r := range ct.hang {
		// phần cộng theo lần ở cuối trang có số ở cột này, không phải tên chương trình
		if l, _ := strconv.Atoi(ct.o(r, cLan)); l == 0 || l != cuoi || !strings.ContainsFunc(ct.o(r, cCT), func(c rune) bool { return c > '9' }) {
			continue
		}
		noi := noiDong(ct, i, ct.o(r, cCT))
		if so, ok := tien(ct, r, noi, cSau); ok {
			ng, err := k.nguon(ct.o(r, cCT))
			if err != nil {
				return err
			}
			if err := k.giao(noi, ng, so); err != nil {
				return err
			}
		}
	}
	return nil
}

// ghepMa đổi mã tạm sang mã IMS và thêm dự án mới, theo đúng những gì ghi ở trang GhepMa.
func (n *napEx) ghepMa(b *bangIMS, tenDayDu map[string]string, nam int64) error {
	const cCu, cTen, cCT = "Mã trong chương trình", "Tên ngắn", "Thuộc chương trình"
	if err := b.can(cCu, cTen, cCT); err != nil {
		return err
	}
	bDA := bangTheoTen["du_an"]
	for i, r := range b.hang {
		moi, cu := b.o(r, "Mã IMS"), b.o(r, cCu)
		if !reMaIMS.MatchString(moi) {
			continue
		}
		noi := fmt.Sprintf("%s dòng %d (%s)", b.ten, b.tu+i, moi)
		co, err := n.tim("du_an", "ma=?", moi)
		if err != nil {
			return err
		}
		if cu != "" {
			d, err := n.tim("du_an", "ma=?", cu)
			if err != nil {
				return err
			}
			switch {
			case d == nil && co == nil:
				n.boQua(noi, "Không thấy mã "+cu+" trong chương trình")
			case d != nil && co != nil:
				n.boQua(noi, "Chương trình có cả "+cu+" và "+moi+", không ghép")
			case d != nil:
				if err := n.capNhat(bDA, noi+" "+d.S("ten"), d, Dong{"ma": moi, "ten_day_du": tenDayDu[moi]}); err != nil {
					return err
				}
			}
			continue
		}
		if co != nil {
			continue
		}
		c, err := n.tim("chuong_trinh", "ma=?", b.o(r, cCT))
		if err != nil {
			return err
		}
		if c == nil || b.o(r, cTen) == "" {
			n.boQua(noi, "Dự án mới cần có “"+cTen+"” và “"+cCT+"” (ví dụ CT2)")
			continue
		}
		d, err := n.p.tao("du_an", Dong{"ma": moi, "ten": b.o(r, cTen), "ten_day_du": tenDayDu[moi], "chuong_trinh_id": c["id"], "nam": nam, "danh_gia": DGTuDong})
		if err != nil {
			if err = n.loi(noi, err); err != nil {
				return err
			}
			continue
		}
		n.kq.Them = append(n.kq.Them, DongNap{Noi: noi, Moi: d.S("ma") + " " + d.S("ten")})
	}
	return nil
}

// khopVon ghi phần chênh lệch giữa chương trình và IMS vào một đợt vốn duy nhất.
type khopVon struct {
	n   *napEx
	nam int64
	ten string
	dot Dong
}

func (k *khopVon) nguon(ten string) (any, error) {
	if ten == "" {
		return nil, loiNhap("Có dòng vốn thiếu tên chương trình đầu tư")
	}
	d, err := k.n.tim("nguon_von", "ten=?", ten)
	if err == nil && d == nil {
		if d, err = k.n.p.tao("nguon_von", Dong{"ten": ten}); err == nil {
			k.n.kq.Them = append(k.n.kq.Them, DongNap{Noi: "Nguồn vốn", Moi: ten})
		}
	}
	return d["id"], err
}

// layDot: dùng đợt điều chỉnh cuối cùng chưa có số văn bản (số tạm, đang chờ thay); không có
// thì thêm đợt mới. Đợt đã có số văn bản là số chính thức, không đụng tới.
func (k *khopVon) layDot() (Dong, error) {
	if k.dot != nil {
		return k.dot, nil
	}
	ds, err := docDong(k.n.p.tx, "SELECT * FROM quyet_dinh_von WHERE xoa=0 AND nam=? AND loai='Điều chỉnh' AND COALESCE(so_hieu,'')='' ORDER BY COALESCE(ngay,'9999') DESC, id DESC LIMIT 1", k.nam)
	if err != nil {
		return nil, err
	}
	ghiChu := k.ten + ": số chênh lệch để tổng vốn từng dự án và từng nguồn bằng IMS. Chưa có số quyết định."
	if len(ds) > 0 {
		k.dot = ds[0]
		return k.dot, k.n.capNhat(bangTheoTen["quyet_dinh_von"], "Đợt giao vốn "+k.dot.S("ten"), k.dot, Dong{"ghi_chu": ghiChu})
	}
	if k.dot, err = k.n.p.tao("quyet_dinh_von", Dong{"ten": k.ten, "loai": "Điều chỉnh", "nam": k.nam, "ghi_chu": ghiChu}); err == nil {
		k.n.kq.Them = append(k.n.kq.Them, DongNap{Noi: "Đợt giao vốn", Moi: k.ten})
	}
	return k.dot, err
}

// congVao cộng lech vào dòng của đợt khớp; chưa có thì thêm dòng.
func (k *khopVon) congVao(bang, noi string, khoa Dong, lech int64) error {
	dot, err := k.layDot()
	if err != nil {
		return err
	}
	khoa["quyet_dinh_id"] = dot["id"]
	return k.cong(bang, noi, khoa, "so_tien", lech)
}

func (k *khopVon) cong(bang, noi string, khoa Dong, cot string, lech int64) error {
	ten := make([]string, 0, len(khoa))
	for t := range khoa {
		ten = append(ten, t)
	}
	sort.Strings(ten)
	gt := []any{}
	for _, t := range ten {
		gt = append(gt, khoa[t])
	}
	cu, err := k.n.tim(bang, strings.Join(ten, "=? AND ")+"=?", gt...)
	if err != nil {
		return err
	}
	if cu != nil {
		return k.n.capNhat(bangTheoTen[bang], noi, cu, Dong{cot: cu.I(cot) + lech})
	}
	khoa[cot] = lech
	d, err := k.n.p.tao(bang, khoa)
	if err != nil {
		return k.n.loi(noi, err)
	}
	k.n.kq.Them = append(k.n.kq.Them, DongNap{Noi: noi, Moi: k.n.p.moTa(bangTheoTen[bang], d) + ": " + tienViet(lech)})
	return nil
}

// theoNguon trả về tổng tiền đang có trong năm theo từng nguồn, kèm nguồn ng dù đang bằng 0.
func (k *khopVon) theoNguon(ng any, sql string, a ...any) ([]Dong, error) {
	ds, err := docDong(k.n.p.tx, sql, a...)
	if err != nil {
		return nil, err
	}
	for _, d := range ds {
		if bang2(d["nguon_id"], ng) {
			return ds, nil
		}
	}
	return append(ds, Dong{"nguon_id": ng, "so": int64(0)}), nil
}

func (k *khopVon) duAn(noi string, da, ng any, dich int64) error {
	ds, err := k.theoNguon(ng, "SELECT nguon_id, SUM(so_tien) so FROM phan_bo WHERE xoa=0 AND du_an_id=? AND quyet_dinh_id IN (SELECT id FROM quyet_dinh_von WHERE xoa=0 AND nam=?) GROUP BY nguon_id ORDER BY nguon_id", da, k.nam)
	if err != nil {
		return err
	}
	for _, d := range ds {
		can := int64(0) // vốn đang ghi ở nguồn khác với IMS thì chuyển sang nguồn của IMS
		if bang2(d["nguon_id"], ng) {
			can = dich
		}
		if l := can - d.I("so"); l != 0 {
			if err := k.congVao("phan_bo", noi+" vốn phân bổ", Dong{"du_an_id": da, "nguon_id": d["nguon_id"]}, l); err != nil {
				return err
			}
		}
	}
	return nil
}

func (k *khopVon) giao(noi string, ng any, dich int64) error {
	ds, err := docDong(k.n.p.tx, "SELECT COALESCE(SUM(so_tien),0) so FROM giao_von WHERE xoa=0 AND nguon_id=? AND quyet_dinh_id IN (SELECT id FROM quyet_dinh_von WHERE xoa=0 AND nam=?)", ng, k.nam)
	if err != nil {
		return err
	}
	if l := dich - ds[0].I("so"); l != 0 {
		return k.congVao("giao_von", noi+" vốn được giao", Dong{"nguon_id": ng}, l)
	}
	return nil
}

// hoanThanh: IMS chỉ cho số luỹ kế, nên phần tăng thêm so với chương trình ghi vào tháng của tệp.
func (k *khopVon) hoanThanh(noi string, da any, thang, dich int64) error {
	ds, err := docDong(k.n.p.tx, "SELECT COALESCE(SUM(thuc_hien),0) so FROM ke_hoach_von WHERE xoa=0 AND du_an_id=? AND nam=?", da, k.nam)
	if err != nil {
		return err
	}
	if l := dich - ds[0].I("so"); l != 0 {
		return k.cong("ke_hoach_von", fmt.Sprintf("%s giá trị hoàn thành ghi vào tháng %d", noi, thang), Dong{"du_an_id": da, "nam": k.nam, "thang": thang}, "thuc_hien", l)
	}
	return nil
}

type mucIMS struct{ noi, duAn, maCon, ten, tt, xong string }

var reCotHM = regexp.MustCompile(`^([123]\.\d+) (.+)$`)

// docMucIMS đọc trạng thái hạng mục: trang 7b_ mỗi hạng mục một dòng, có ngày; không có thì
// trang 7_TienDo_HangMuc, mỗi dự án một dòng và chỉ có ngày nghiệm thu cuối.
func docMucIMS(f *excelize.File) ([]mucIMS, error) {
	const cMa, cTen, cTT, cXong, cNT = "Mã hạng mục", "Hạng mục", "Trạng thái", "Ngày hoàn thành", "Ngày nghiệm thu cuối"
	ds := []mucIMS{}
	b, err := docIMS(f, "7b_", cMa)
	if err != nil {
		return nil, err
	}
	if b != nil {
		if err := b.can(cTen, cTT, cXong); err != nil {
			return nil, err
		}
		for i, r := range b.hang {
			if m := reMaHM.FindStringSubmatch(b.o(r, cMa)); m != nil {
				ds = append(ds, mucIMS{fmt.Sprintf("%s dòng %d (%s) %s", b.ten, b.tu+i, m[1], b.o(r, cTen)), m[1], m[2], b.o(r, cTen), b.o(r, cTT), b.o(r, cXong)})
			}
		}
		return ds, nil
	}
	if b, err = docIMS(f, "7_TienDo", "Mã dự án"); err != nil || b == nil {
		return nil, err
	}
	cot := []string{}
	for c := range b.dau {
		if reCotHM.MatchString(c) {
			cot = append(cot, c)
		}
	}
	sort.Strings(cot)
	for i, r := range b.hang {
		ma := b.o(r, "Mã dự án")
		if !reMaIMS.MatchString(ma) {
			continue
		}
		for _, c := range cot {
			m := reCotHM.FindStringSubmatch(c)
			x := mucIMS{fmt.Sprintf("%s dòng %d (%s) %s", b.ten, b.tu+i, ma, m[2]), ma, m[1], m[2], b.o(r, c), ""}
			if m[1] == maNghiemThu {
				x.xong = b.o(r, cNT)
			}
			ds = append(ds, x)
		}
	}
	return ds, nil
}

// tienDoIMS ghi trạng thái và ngày hoàn thành của hạng mục. Mục đang Xong không bị hạ xuống vì
// IMS thường cập nhật sau thực tế; chỗ khác nhau được báo để người dùng quyết định.
func (n *napEx) tienDoIMS(f *excelize.File) error {
	ds, err := docMucIMS(f)
	if err != nil {
		return err
	}
	goiThau := map[string]bool{"1.3": true, "1.4": true, "2.1": true, "2.2": true}
	trong := map[int64]bool{} // dự án chưa có hạng mục nào khi bắt đầu nạp
	daXet := map[int64]bool{}
	for _, m := range ds {
		if m.tt == "" {
			continue
		}
		d, err := n.tim("du_an", "ma=?", m.duAn)
		if err != nil {
			return err
		}
		if d == nil {
			continue // đã báo ở trang 1
		}
		id := d.I("id")
		if !daXet[id] {
			daXet[id] = true
			h, err := docDong(n.p.tx, "SELECT id FROM hang_muc WHERE xoa=0 AND du_an_id=? LIMIT 1", id)
			if err != nil {
				return err
			}
			trong[id] = len(h) == 0
		}
		var xong any
		if m.tt == TTXong {
			if xong, err = ngayTuO(m.xong); err != nil {
				n.kq.Loi = append(n.kq.Loi, DongNap{Noi: m.noi, Cot: "Ngày hoàn thành", Moi: err.Error()})
				continue
			}
		}
		h, err := n.tim("hang_muc", "du_an_id=? AND ma_con=?", id, m.maCon)
		if err != nil {
			return err
		}
		switch {
		case h == nil && m.tt == TTKhongAD:
		case h == nil && !trong[id]:
			n.boQua(m.noi, "Chương trình không có hạng mục này, không tự thêm. IMS ghi "+m.tt)
		case h == nil:
			moi := Dong{"du_an_id": id, "ma_con": m.maCon, "ten": m.ten, "cap": CapHangMuc, "trang_thai": m.tt, "ngay_xong": xong, "phu_trach": d["phu_trach"]}
			if goiThau[m.maCon] {
				moi["cap"] = CapGoiThau
			}
			if m.maCon == maNghiemThu {
				moi["han"] = d["han_pac"]
			}
			if _, err := n.p.tao("hang_muc", moi); err != nil {
				if err = n.loi(m.noi, err); err != nil {
					return err
				}
				continue
			}
			n.kq.Them = append(n.kq.Them, DongNap{Noi: m.noi, Moi: m.ten + ": " + m.tt})
		case h.S("trang_thai") == TTXong && m.tt == TTKhongAD:
		case h.S("trang_thai") == TTXong && m.tt != TTXong:
			if h.I("giai_doan") < 3 {
				n.boQua(m.noi, "Chương trình đang Xong, IMS ghi "+m.tt+". Giữ Xong, hãy kiểm tra lại")
			}
		case h.S("trang_thai") == TTVuong && m.tt != TTXong && m.tt != TTKhongAD: // giữ vướng mắc do người dùng ghi
		default:
			vuaXong := h.S("trang_thai") != TTXong
			if err := n.capNhat(bangTheoTen["hang_muc"], m.noi, h, Dong{"trang_thai": m.tt, "ngay_xong": xong}); err != nil {
				return err
			}
			if m.tt == TTXong && vuaXong && xong == nil { // chương trình tự điền hôm nay, IMS không có ngày thì để trống
				if _, err := n.p.sua("hang_muc", h.I("id"), Dong{"ngay_xong": nil}, nil); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
