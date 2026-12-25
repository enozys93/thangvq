package main

import "time"

type mauHM struct {
	ma, ten, cap string
	ngay         int64
}

var mauDayDu = []mauHM{
	{"1.1", "Chủ trương đầu tư", CapHangMuc, 7},
	{"1.2", "Nhiệm vụ thiết kế, dự toán, KHLCNT tư vấn", CapHangMuc, 14},
	{"1.3", "Gói tư vấn khảo sát, lập BCKTKT", CapGoiThau, 57},
	{"1.4", "Gói tư vấn thẩm tra thiết kế, dự toán", CapGoiThau, 64},
	{"1.5", "Phê duyệt dự án, KHLCNT", CapHangMuc, 70},
	{"2.1", "Gói mua sắm vật tư, thiết bị", CapGoiThau, 81},
	{"2.2", "Gói thi công xây lắp", CapGoiThau, 124},
	{"2.9", "Nghiệm thu đưa vào sử dụng (PAC)", CapHangMuc, 124},
	{"3.1", "Quyết toán, tăng tài sản", CapHangMuc, 205},
}

func bot(ma ...string) (ds []mauHM) {
	for _, m := range mauDayDu {
		giu := true
		for _, x := range ma {
			giu = giu && x != m.ma
		}
		if giu {
			ds = append(ds, m)
		}
	}
	return
}

var loaiMacDinh = []struct {
	ten string
	hm  []mauHM
}{
	{"Xây lắp – đủ tư vấn, có thẩm tra", mauDayDu},
	{"Xây lắp – không thẩm tra", bot("1.4")},
	{"Lắp đặt – thiết bị được cấp", bot("1.4", "2.1")},
	{"Mua sắm thiết bị", []mauHM{
		{"1.1", "Chủ trương đầu tư", CapHangMuc, 7},
		{"1.5", "Phê duyệt dự án, KHLCNT", CapHangMuc, 20},
		{"2.1", "Gói mua sắm vật tư, thiết bị", CapGoiThau, 65},
		{"2.9", "Nghiệm thu đưa vào sử dụng (PAC)", CapHangMuc, 65},
		{"3.1", "Quyết toán, tăng tài sản", CapHangMuc, 146},
	}},
}

var cauHinhMacDinh = [][3]string{
	{"ten_don_vi", "Quản lý dự án đầu tư", "Tên hiện ở góc trên màn hình và trên báo cáo"},
	{"so_ngay_sap_han", "14", "Báo “sắp đến hạn” trước bao nhiêu ngày"},
	{"so_ngay_lau_cap_nhat", "14", "Nhắc khi dự án không có ai cập nhật quá bao nhiêu ngày"},
	{khoaNguong, "10", "Tự đánh giá: lệch kế hoạch từ bao nhiêu % thì coi là nhanh hoặc có nguy cơ chậm (gấp đôi là chậm)"},
}

const khoaNguong = "nguong_lech_tien_do"

// KhoiTao nạp cấu hình và mẫu hạng mục cho tệp dữ liệu mới tinh.
func (k *Kho) KhoiTao() error {
	var n int
	if err := k.db.QueryRow("SELECT (SELECT COUNT(*) FROM nhat_ky)+(SELECT COUNT(*) FROM cau_hinh)").Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return k.nangCap()
	}
	return k.Ghi(Ai{Ten: "Chương trình"}, "khoi-tao", func(p *phien) error {
		for _, c := range cauHinhMacDinh {
			if _, err := p.tao("cau_hinh", Dong{"khoa": c[0], "gia_tri": c[1], "mo_ta": c[2]}); err != nil {
				return err
			}
		}
		for _, l := range loaiMacDinh {
			d, err := p.tao("loai_du_an", Dong{"ten": l.ten})
			if err != nil {
				return err
			}
			for _, h := range l.hm {
				if _, err := p.tao("mau_hang_muc", Dong{"loai_id": d["id"], "ma_con": h.ma, "ten": h.ten, "cap": h.cap, "ngay_thu": h.ngay}); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

const maNghiemThu = "2.9"

// tinhHan: có ngày bắt đầu thì hạn = ngày bắt đầu + ngày thứ; không có thì tính lùi
// từ hạn PAC. Mục nghiệm thu PAC luôn lấy hạn PAC nếu đã có.
func tinhHan(mau []Dong, batDau, pac string) map[string]string {
	ngayPAC := int64(0)
	for _, m := range mau {
		if m.S("ma_con") == maNghiemThu {
			ngayPAC = m.I("ngay_thu")
		}
	}
	han := map[string]string{}
	for _, m := range mau {
		ma := m.S("ma_con")
		switch {
		case ma == maNghiemThu && pac != "":
			han[ma] = pac
		case batDau != "":
			han[ma] = congNgay(batDau, int(m.I("ngay_thu")))
		case pac != "" && ngayPAC > 0:
			han[ma] = congNgay(pac, int(m.I("ngay_thu")-ngayPAC))
		}
	}
	return han
}

// taoDuAn thêm một dự án kèm các hạng mục theo mẫu của loại dự án.
func (p *phien) taoDuAn(moi Dong) (Dong, error) {
	d, err := p.tao("du_an", moi)
	if err != nil {
		return nil, err
	}
	if !d.Co("loai_id") {
		return d, nil
	}
	mau, err := docDong(p.tx, "SELECT * FROM mau_hang_muc WHERE xoa=0 AND loai_id=? ORDER BY ma_con", d.I("loai_id"))
	if err != nil {
		return nil, err
	}
	han := tinhHan(mau, d.S("ngay_bat_dau"), d.S("han_pac"))
	if x := han[maNghiemThu]; x != "" && !d.Co("han_pac") { // hạn dự án = hạn nghiệm thu tính được
		if d, err = p.sua("du_an", d.I("id"), Dong{"han_pac": x}, nil); err != nil {
			return nil, err
		}
	}
	for _, m := range mau {
		h := Dong{"du_an_id": d["id"], "ma_con": m["ma_con"], "ten": m["ten"], "cap": m["cap"], "phu_trach": d["phu_trach"]}
		if x := han[m.S("ma_con")]; x != "" {
			h["han"] = x
		}
		if _, err := p.tao("hang_muc", h); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func maLo(t time.Time, loai string) string { return loai + "-" + t.Format("20060102-150405.000") }
