package main

import "fmt"

// Số liệu minh hoạ hoàn toàn hư cấu, để xem thử chương trình.

func (k *Kho) NapMinhHoa() error {
	var n int
	if err := k.db.QueryRow("SELECT COUNT(*) FROM du_an").Scan(&n); err != nil || n > 0 {
		return err
	}
	hom := k.gio()
	nam := int64(hom.Year())
	// d: số ngày so với hôm nay
	d := func(n int) string { return hom.AddDate(0, 0, n).Format("2006-01-02") }
	type da struct {
		ma, ten      string
		ct, loai, ng int
		dg, pt       string
		bd           int
		von, hd, tra int64 // triệu đồng
		xong         int   // số hạng mục đầu đã xong
		dang         float64
		vuong        string
		bdNamTruoc   bool
	}
	ds := []da{
		{"DA-001", "Cáp quang khu vực Sông Lam đợt 1", 0, 0, 0, DGXong, "Nguyễn An", -230, 4200, 3950, 3800, 9, 0, "", false},
		{"DA-002", "Cáp quang khu vực Đồi Thông đợt 1", 0, 1, 0, DGDung, "Nguyễn An", -110, 2750, 2600, 1500, 6, 60, "", false},
		{"DA-003", "Cáp quang trục Bắc – Nam huyện Hoà Bình Mới", 0, 0, 0, DGCham, "Trần Bình", -160, 6100, 5900, 1800, 6, 45, "Vướng mặt bằng 1,2 km đoạn qua chợ, chờ UBND xã chấp thuận hướng tuyến", false},
		{"DA-004", "Hạ tầng viễn thông khu dân cư Hoa Sen", 1, 2, 1, DGNguy, "Lê Chi", -85, 1650, 1500, 0, 5, 30, "", false},
		{"DA-005", "Hạ tầng viễn thông khu đô thị Bình Minh", 1, 0, 1, DGDung, "Lê Chi", -40, 1300, 240, 0, 2, 50, "", false},
		{"DA-006", "Điện mặt trời áp mái 20 trạm đợt 1", 2, 2, 2, DGDung, "Phạm Dung", -100, 3400, 3300, 990, 5, 70, "", false},
		{"DA-007", "Điện mặt trời áp mái 18 trạm đợt 2", 2, 2, 2, DGNguy, "Phạm Dung", -70, 3100, 0, 0, 3, 20, "Chưa chốt được danh sách trạm đủ điều kiện kết cấu mái", false},
		{"DA-008", "Máy phát điện dự phòng cho trạm", 3, 3, 3, DGXong, "Hoàng Em", -170, 1500, 1480, 1480, 5, 0, "", false},
		{"DA-009", "Bình ắc quy và nguồn điện đợt 1", 3, 3, 3, DGDung, "Hoàng Em", -50, 2300, 2250, 675, 2, 40, "", false},
		{"DA-010", "Thay trụ anten phòng chống thiên tai", 4, 0, 4, DGChuaR, "Trần Bình", -120, 2000, 1900, 570, 5, 0, "", false},
	}
	return k.Ghi(Ai{Ten: "Số liệu minh hoạ"}, "minh-hoa", func(p *phien) error {
		var loi error
		tao := func(b string, x Dong) int64 {
			if loi != nil {
				return 0
			}
			r, err := p.tao(b, x)
			if err != nil {
				loi = fmt.Errorf("%s: %w", b, err)
				return 0
			}
			return r.I("id")
		}
		ct, ng := []int64{}, []int64{}
		for i, t := range []string{"Cáp quang", "Hạ tầng khu dân cư mới", "Điện mặt trời áp mái", "Nguồn điện, thiết bị phụ trợ", "Phòng chống thiên tai"} {
			ct = append(ct, tao("chuong_trinh", Dong{"ma": fmt.Sprintf("CT%d", i+1), "ten": t, "thu_tu": int64(i + 1)}))
		}
		for i, t := range []string{"Vốn mạng truy nhập", "Vốn hạ tầng khu dân cư", "Vốn giảm chi phí", "Vốn đầu tư khác", "Vốn phòng chống thiên tai"} {
			ng = append(ng, tao("nguon_von", Dong{"ten": t, "thu_tu": int64(i + 1)}))
		}
		q1 := tao("quyet_dinh_von", Dong{"ten": "Giao vốn đầu năm", "so_hieu": "01/QĐ-MH", "ngay": fmt.Sprintf("%d-01-15", nam), "loai": "Giao đầu năm", "nam": nam})
		q2 := tao("quyet_dinh_von", Dong{"ten": "Bổ sung vốn đợt 2", "so_hieu": "02/QĐ-MH", "ngay": fmt.Sprintf("%d-06-30", nam), "loai": "Bổ sung", "nam": nam})
		for i, so := range []int64{12500, 3200, 6500, 4000, 2000} {
			tao("giao_von", Dong{"quyet_dinh_id": q1, "nguon_id": ng[i], "so_tien": so * 1e6})
		}
		tao("giao_von", Dong{"quyet_dinh_id": q2, "nguon_id": ng[0], "so_tien": int64(1000 * 1e6)})
		loai, err := docDong(p.tx, "SELECT id FROM loai_du_an WHERE xoa=0 ORDER BY id")
		if err != nil || len(loai) < 4 {
			return fmt.Errorf("thiếu loại dự án mẫu: %v", err)
		}
		for i, a := range ds {
			if loi != nil {
				return loi
			}
			r, err := p.taoDuAn(Dong{"ma": a.ma, "ten": a.ten, "ten_day_du": "Đầu tư " + a.ten + fmt.Sprintf(" năm %d (minh hoạ)", nam), "chuong_trinh_id": ct[a.ct],
				"loai_id": loai[a.loai]["id"], "nam": nam, "danh_gia": a.dg, "phu_trach": a.pt, "ngay_bat_dau": d(a.bd), "tmdt": a.von * 105 / 100 * 1e6})
			if err != nil {
				return err
			}
			id := r.I("id")
			hm, err := docDong(p.tx, "SELECT * FROM hang_muc WHERE du_an_id=? ORDER BY giai_doan, thu_tu", id)
			if err != nil {
				return err
			}
			goi := int64(0)
			for j, h := range hm {
				m := Dong{}
				if h.S("ma_con") == "2.2" || (goi == 0 && h.S("ma_con") == "2.1") {
					goi = h.I("id")
				}
				switch {
				case j < a.xong:
					m["trang_thai"], m["ngay_xong"] = TTXong, congNgay(h.S("han"), i%4-1)
					if m["ngay_xong"].(string) > d(0) {
						m["ngay_xong"] = d(0)
					}
					if h.S("cap") == CapGoiThau && j%2 == 0 {
						m["ngay_ban_giao"] = m["ngay_xong"]
					}
				case j == a.xong && a.vuong != "":
					m["trang_thai"], m["tien_do"], m["ghi_chu"] = TTVuong, a.dang, a.vuong
				case j == a.xong && a.dang > 0:
					m["trang_thai"], m["tien_do"] = TTDangLam, a.dang
				}
				if h.S("ma_con") == "2.2" && a.ct == 0 {
					m["kl_ke_hoach"], m["don_vi"], m["kl_thuc_hien"] = float64(40+i*12), "km", float64(40+i*12)*a.dang/100
					if j < a.xong {
						m["kl_thuc_hien"] = m["kl_ke_hoach"]
					}
				}
				if len(m) > 0 {
					if _, err := p.sua("hang_muc", h.I("id"), m, nil); err != nil {
						return err
					}
				}
			}
			tao("phan_bo", Dong{"quyet_dinh_id": q1, "du_an_id": id, "nguon_id": ng[a.ng], "so_tien": a.von * 1e6})
			if i == 2 {
				tao("phan_bo", Dong{"quyet_dinh_id": q2, "du_an_id": id, "nguon_id": ng[0], "so_tien": int64(400 * 1e6)})
			}
			if a.hd > 0 {
				h := tao("hop_dong", Dong{"du_an_id": id, "hang_muc_id": goi, "so_hieu": fmt.Sprintf("%02d/HĐ-MH", i+1), "ten": "Gói thầu chính", "nha_thau": fmt.Sprintf("Công ty Minh hoạ %c", 'A'+i%4),
					"gia_tri": a.hd * 1e6, "ngay_ky": d(min(a.bd+75, -12)), "so_ngay": int64(45)})
				if a.tra > 0 {
					tu := min(a.tra, a.hd*3/10)
					tao("thanh_toan", Dong{"du_an_id": id, "hop_dong_id": h, "loai": "Tạm ứng", "ngay": d(min(a.bd+80, -8)), "so_tien": tu * 1e6, "chung_tu": fmt.Sprintf("UNC %03d", i+1)})
					if a.tra > tu {
						tao("thanh_toan", Dong{"du_an_id": id, "hop_dong_id": h, "loai": "Thanh toán", "ngay": d(min(a.bd+105, -2)), "so_tien": (a.tra - tu) * 1e6, "chung_tu": fmt.Sprintf("HĐ %04d", 100+i)})
					}
				}
			}
			for t := 0; t < 3; t++ {
				th := int64(3 + (i*2+t*2)%10)
				kh := Dong{"du_an_id": id, "nam": nam, "thang": th, "ke_hoach": a.von * 1e6 / 3}
				if th < int64(hom.Month()) && a.hd > 0 {
					kh["thuc_hien"] = a.von * 1e6 / 3 * int64(70+(i*7+t*11)%35) / 100
				}
				tao("ke_hoach_von", kh)
			}
			if i == 2 {
				tao("viec", Dong{"noi_dung": "Làm việc với UBND xã về hướng tuyến qua chợ, báo cáo kết quả", "du_an_id": id, "nguoi_giao": "Giám đốc", "phu_trach": a.pt, "ngay_giao": d(-12), "han": d(-3), "trang_thai": TTDangLam})
			}
			if i == 6 {
				tao("viec", Dong{"noi_dung": "Rà soát danh sách trạm đủ điều kiện kết cấu mái", "du_an_id": id, "nguoi_giao": "Phó giám đốc", "phu_trach": a.pt, "ngay_giao": d(-5), "han": d(6), "trang_thai": TTChuaLam})
			}
		}
		return loi
	})
}
