package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Tự đánh giá tiến độ. Dự án để "Tự động" thì chương trình chọn mức theo quy tắc ở đây và
// luôn kèm lý do; người dùng vẫn chọn tay được, ví dụ khi tạm dừng dự án.

type viecDA struct { // hạng mục đang áp dụng cùng hạn dùng để đánh giá
	h      Dong
	han    string
	batDau string
}

// daXongHet: có hạng mục và mọi hạng mục đang áp dụng đều Xong.
func daXongHet(hm []Dong) bool {
	_, tong, xong := tienDoNhom(hm)
	return tong > 0 && tong == xong
}

// keHoach trả về tiến độ thực tế và tiến độ phải đạt đến hôm nay của các hạng mục có hạn.
// ok = false khi dưới một nửa số hạng mục có hạn: khi đó so sánh không có ý nghĩa.
func keHoach(ds []viecDA, hom string) (thuc, phai float64, ok bool) {
	n := 0
	for _, v := range ds {
		if v.han == "" {
			continue
		}
		n++
		switch v.h.S("trang_thai") {
		case TTXong:
			thuc += 100
		case TTDangLam:
			thuc += v.h.F("tien_do")
		}
		bd := v.batDau
		if bd == "" || bd > v.han {
			bd = v.han
		}
		switch {
		case v.han < hom:
			phai += 100
		case bd < hom:
			phai += 100 * float64(soNgay(bd, hom)) / float64(soNgay(bd, v.han)+1)
		}
	}
	if n == 0 || n*2 < len(ds) {
		return 0, 0, false
	}
	return thuc / float64(n), phai / float64(n), true
}

// tuDanhGia chọn mức đánh giá và lý do. x đã có số hạng mục quá hạn, vướng mắc, hạn dự kiến.
func tuDanhGia(d Dong, hm []Dong, x *TinhDuAn, y map[int64]*TinhHangMuc, hom string, sapHan, nguong int) (muc, lyDo string) {
	pac := d.S("han_pac")
	ds, conTruoc, coHan := []viecDA{}, 0, false
	var nt Dong // hạng mục nghiệm thu PAC
	for _, h := range hm {
		if h.S("trang_thai") == TTKhongAD {
			continue
		}
		if h.S("ma_con") == maNghiemThu {
			nt = h
			if pac == "" {
				pac = h.S("han")
			}
		} else if h.I("giai_doan") < 3 && h.S("trang_thai") != TTXong {
			conTruoc++
		}
		v := viecDA{h: h, han: h.S("han")}
		if t := y[h.I("id")]; t != nil {
			v.batDau = t.BatDau
		}
		coHan = coHan || v.han != ""
		ds = append(ds, v)
	}
	nghiemThu, daNT := "", false
	if nt != nil {
		nghiemThu, daNT = nt.S("ngay_xong"), nt.S("trang_thai") == TTXong
	}
	soVoiPAC := func() (int, string) { // số ngày muộn (+) hoặc sớm (−) so với hạn PAC
		if nghiemThu == "" || pac == "" {
			return 0, "Đã nghiệm thu PAC"
		}
		n := soNgay(pac, nghiemThu)
		switch {
		case n > 0:
			return n, fmt.Sprintf("Nghiệm thu PAC muộn %d ngày", n)
		case n < 0:
			return n, fmt.Sprintf("Nghiệm thu PAC sớm %d ngày", -n)
		}
		return 0, "Nghiệm thu PAC đúng hạn"
	}

	if daXongHet(hm) {
		if daNT {
			_, s := soVoiPAC()
			return DGXong, "Đã xong mọi hạng mục. " + s
		}
		return DGXong, "Đã xong mọi hạng mục"
	}
	if daNT {
		n, s := soVoiPAC()
		s += fmt.Sprintf(", còn %d hạng mục chưa xong", x.Tong-x.Xong)
		switch {
		case n > 0:
			return DGCham, s
		case x.QuaHan > 0 || x.Vuong > 0:
			return DGNguy, s + fmt.Sprintf(" (%d quá hạn, %d vướng mắc)", x.QuaHan, x.Vuong)
		case n < 0:
			return DGNhanh, s
		}
		return DGDung, s
	}
	if pac != "" && pac < hom {
		return DGCham, fmt.Sprintf("Quá hạn nghiệm thu PAC %d ngày", soNgay(pac, hom))
	}
	if pac == "" && !coHan {
		return DGChuaR, "Chưa nhập hạn PAC và hạn các hạng mục"
	}
	if len(ds) == 0 {
		return DGChuaR, "Chưa có hạng mục nào"
	}

	thuc, phai, ok := keHoach(ds, hom)
	if !ok { // ít hạng mục có hạn: so theo thời gian từ ngày bắt đầu đến hạn PAC
		if bd := d.S("ngay_bat_dau"); bd != "" && bd < pac && bd <= hom {
			truoc := []Dong{}
			for _, v := range ds {
				if v.h.I("giai_doan") < 3 {
					truoc = append(truoc, v.h)
				}
			}
			thuc, _, _ = tienDoNhom(truoc)
			phai, ok = 100*float64(soNgay(bd, hom))/float64(soNgay(bd, pac)+1), len(truoc) > 0
		}
	}
	lech := thuc - phai
	soSanh := fmt.Sprintf("đạt %.0f%%, kế hoạch đến hôm nay %.0f%%", thuc, phai)
	if ok && lech <= -2*float64(nguong) {
		return DGCham, "Tiến độ " + soSanh
	}
	nguy := []string{}
	if x.Vuong > 0 {
		nguy = append(nguy, fmt.Sprintf("%d hạng mục vướng mắc", x.Vuong))
	}
	if x.QuaHan > 0 {
		nguy = append(nguy, fmt.Sprintf("%d hạng mục quá hạn", x.QuaHan))
	}
	if x.DuKienTre > 0 {
		nguy = append(nguy, fmt.Sprintf("hạn các hạng mục muộn hơn hạn PAC %d ngày", x.DuKienTre))
	}
	if ok && lech <= -float64(nguong) {
		nguy = append(nguy, soSanh)
	}
	if n := soNgay(hom, pac); pac != "" && n <= sapHan && conTruoc >= 2 {
		nguy = append(nguy, fmt.Sprintf("còn %d ngày tới hạn PAC mà %d hạng mục trước nghiệm thu chưa xong", n, conTruoc))
	}
	if len(nguy) > 0 {
		s := []rune(strings.Join(nguy, "; "))
		return DGNguy, strings.ToUpper(string(s[:1])) + string(s[1:])
	}
	if ok && lech >= float64(nguong) {
		return DGNhanh, "Tiến độ " + soSanh
	}
	if ok {
		return DGDung, "Tiến độ " + soSanh
	}
	return DGDung, "Chưa tới hạn PAC, không có hạng mục quá hạn hoặc vướng mắc"
}

// nangCap đưa tệp dữ liệu của bản 1.0 sang cách tự đánh giá. Mức "Hoàn thành" và "Tạm dừng"
// là quyết định của người dùng nên giữ nguyên. Hoàn tác được cả lô ở màn hình Nhật ký.
func (k *Kho) nangCap() error {
	var n int
	if err := k.db.QueryRow("SELECT COUNT(*) FROM cau_hinh WHERE khoa=?", khoaNguong).Scan(&n); err != nil || n > 0 {
		return err
	}
	if err := k.SaoLuu(filepath.Join(k.thuMucSaoLuu(), "truoc-khi-len-ban-1.1.db")); err != nil {
		return fmt.Errorf("sao lưu trước khi nâng cấp: %w", err)
	}
	return k.Ghi(Ai{Ten: "Chương trình"}, "nang-cap-1.1", func(p *phien) error {
		for _, c := range cauHinhMacDinh {
			if c[0] == khoaNguong {
				if _, err := p.tao("cau_hinh", Dong{"khoa": c[0], "gia_tri": c[1], "mo_ta": c[2]}); err != nil {
					return err
				}
			}
		}
		ds, err := docDong(p.tx, "SELECT * FROM du_an WHERE xoa=0")
		if err != nil {
			return err
		}
		for _, d := range ds {
			if !mucTuTinh(d.S("danh_gia")) {
				continue
			}
			if _, err := p.sua("du_an", d.I("id"), Dong{"danh_gia": DGTuDong}, nil); err != nil {
				return err
			}
			// Đây không phải cập nhật số liệu của dự án: giữ ngày và người sửa gần nhất.
			if _, err := p.tx.Exec("UPDATE du_an SET sua_luc=?, sua_boi=? WHERE id=?", d["sua_luc"], d["sua_boi"], d["id"]); err != nil {
				return err
			}
		}
		return nil
	})
}

// mucTuTinh: các mức chương trình tự chọn được; khác với Hoàn thành, Tạm dừng do người quyết định.
func mucTuTinh(s string) bool {
	return s == "" || s == DGDung || s == DGNhanh || s == DGNguy || s == DGCham || s == DGChuaR
}
