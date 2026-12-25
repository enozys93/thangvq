package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// homThu là "hôm nay" của mọi test; hạn tính bằng số ngày so với hôm đó.
func TestTuDanhGia(t *testing.T) {
	ng := func(n int) string { return homThu.AddDate(0, 0, n).Format("2006-01-02") }
	type hm struct {
		ma, tt string
		han    int // 999: không có hạn
		xong   int
		td     float64
	}
	ca := []struct {
		ten, bd, pac string
		hm           []hm
		muc, lyDo    string
	}{
		{"xong hết, sớm", "", ng(-5), []hm{{"1.1", TTXong, -60, -60, 0}, {"2.9", TTXong, -5, -8, 0}}, DGXong, "sớm 3 ngày"},
		{"xong hết, muộn", "", ng(-5), []hm{{"2.9", TTXong, -5, -1, 0}, {"3.1", TTKhongAD, 999, 0, 0}}, DGXong, "muộn 4 ngày"},
		{"xong hết, đúng ngày", "", ng(-5), []hm{{"2.9", TTXong, -5, -5, 0}}, DGXong, "đúng hạn"},
		{"quá hạn PAC", "", ng(-3), []hm{{"1.1", TTXong, -60, -60, 0}, {"2.9", TTChuaLam, -3, 0, 0}}, DGCham, "Quá hạn nghiệm thu PAC 3 ngày"},
		{"nghiệm thu muộn, còn quyết toán", "", ng(-20), []hm{{"2.9", TTXong, -20, -10, 0}, {"3.1", TTChuaLam, 60, 0, 0}}, DGXong, "còn quyết toán. Nghiệm thu PAC muộn 10 ngày"},
		{"nghiệm thu sớm, còn quyết toán", "", ng(10), []hm{{"2.9", TTXong, 10, -2, 0}, {"3.1", TTChuaLam, 60, 0, 0}}, DGXong, "còn quyết toán. Nghiệm thu PAC sớm 12 ngày"},
		{"nghiệm thu muộn, còn gói chưa xong", "", ng(-20), []hm{{"2.1", TTDangLam, 999, 0, 0}, {"2.9", TTXong, -20, -10, 0}, {"3.1", TTChuaLam, 60, 0, 0}}, DGCham, "muộn 10 ngày, còn 1 hạng mục"},
		{"không có hạn nào", "", "", []hm{{"1.1", TTChuaLam, 999, 0, 0}}, DGChuaR, "Chưa nhập hạn"},
		{"không hạng mục, không hạn", "", "", nil, DGChuaR, "Chưa nhập hạn"},
		{"chỉ có hạn PAC, còn xa", "", ng(90), []hm{{"1.1", TTDangLam, 999, 0, 30}, {"1.5", TTChuaLam, 999, 0, 0}, {"2.2", TTChuaLam, 999, 0, 0}, {"2.9", TTChuaLam, 90, 0, 0}}, DGDung, "Chưa tới hạn PAC"},
		{"sát hạn PAC, còn nhiều việc", "", ng(7), []hm{{"1.1", TTDangLam, 999, 0, 30}, {"1.5", TTChuaLam, 999, 0, 0}, {"2.2", TTChuaLam, 999, 0, 0}, {"2.9", TTChuaLam, 7, 0, 0}}, DGNguy, "3 hạng mục trước nghiệm thu"},
		{"vướng mắc", "", ng(90), []hm{{"1.1", TTVuong, 80, 0, 0}, {"2.9", TTChuaLam, 90, 0, 0}}, DGNguy, "1 hạng mục vướng mắc"},
		{"một mục quá hạn trong nhiều mục", "", ng(90), []hm{{"1.1", TTXong, -60, -60, 0}, {"1.2", TTXong, -50, -50, 0}, {"1.3", TTXong, -40, -40, 0}, {"1.4", TTXong, -30, -30, 0}, {"1.5", TTDangLam, -2, 0, 90}, {"2.9", TTChuaLam, 90, 0, 0}}, DGNguy, "1 hạng mục quá hạn"},
		{"tụt xa kế hoạch", "", ng(90), []hm{{"1.1", TTXong, -60, -60, 0}, {"1.2", TTChuaLam, -50, 0, 0}, {"1.3", TTChuaLam, -40, 0, 0}, {"2.9", TTChuaLam, 90, 0, 0}}, DGCham, "kế hoạch đến hôm nay"},
		{"đi trước kế hoạch", "", ng(90), []hm{{"1.1", TTXong, -60, -60, 0}, {"1.2", TTXong, 40, -1, 0}, {"1.3", TTXong, 50, -1, 0}, {"2.2", TTChuaLam, 80, 0, 0}, {"2.9", TTChuaLam, 90, 0, 0}}, DGNhanh, "kế hoạch đến hôm nay"},
		{"theo ngày bắt đầu: chậm", ng(-80), ng(20), []hm{{"1.1", TTXong, 999, 0, 0}, {"1.2", TTChuaLam, 999, 0, 0}, {"2.2", TTChuaLam, 999, 0, 0}, {"2.9", TTChuaLam, 20, 0, 0}}, DGCham, "đạt 25%"},
		{"hạn mục muộn hơn PAC", "", ng(30), []hm{{"1.1", TTXong, -60, -60, 0}, {"2.2", TTChuaLam, 45, 0, 0}, {"2.9", TTChuaLam, 30, 0, 0}}, DGNguy, "muộn hơn hạn PAC 15 ngày"},
	}
	for _, c := range ca {
		t.Run(c.ten, func(t *testing.T) {
			k := khoThu(t)
			ct := taoThu(t, k, "chuong_trinh", Dong{"ma": "CT", "ten": "x"})
			m := Dong{"ma": "D", "ten": "d", "chuong_trinh_id": ct, "nam": int64(2026)}
			if c.bd != "" {
				m["ngay_bat_dau"] = c.bd
			}
			if c.pac != "" {
				m["han_pac"] = c.pac
			}
			da := taoThu(t, k, "du_an", m)
			for i, h := range c.hm {
				x := Dong{"du_an_id": da, "ma_con": h.ma, "ten": h.ma, "trang_thai": h.tt, "tien_do": h.td, "thu_tu": int64(i), "giai_doan": int64(h.ma[0] - '0')}
				if h.han != 999 {
					x["han"] = ng(h.han)
				}
				if h.tt == TTXong {
					x["ngay_xong"] = ng(h.xong)
				}
				taoThu(t, k, "hang_muc", x)
			}
			_, x := tinhThu(t, k, 2026)
			d := x.DuAn[da]
			if d.DanhGia != c.muc || !strings.Contains(d.LyDo, c.lyDo) || !d.TuDong || x.DanhGia[c.muc] != 1 {
				t.Fatalf("được %q (%s), cần %q (%s)", d.DanhGia, d.LyDo, c.muc, c.lyDo)
			}
			// chọn tay thì chương trình không tự đổi
			suaThu(k, "du_an", da, Dong{"danh_gia": DGDung2}, nil)
			if _, x = tinhThu(t, k, 2026); x.DuAn[da].DanhGia != DGDung2 || x.DuAn[da].TuDong {
				t.Fatal("phải giữ mức chọn tay")
			}
		})
	}
}

func TestNangCapBan10(t *testing.T) {
	k := khoThu(t)
	ct := taoThu(t, k, "chuong_trinh", Dong{"ma": "CT", "ten": "x"})
	id := map[string]int64{}
	for i, m := range []string{DGCham, DGDung, DGXong, DGDung2} {
		id[m] = taoThu(t, k, "du_an", Dong{"ma": string(rune('A' + i)), "ten": m, "chuong_trinh_id": ct, "nam": int64(2026), "danh_gia": m})
	}
	if _, err := k.db.Exec("DELETE FROM cau_hinh WHERE khoa=?; UPDATE du_an SET sua_luc='2026-01-02 08:00:00', sua_boi='An'", khoaNguong); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // chạy lại lần hai không đổi gì thêm
		if err := k.KhoiTao(); err != nil {
			t.Fatal(err)
		}
	}
	dl, _ := tinhThu(t, k, 2026)
	for _, d := range dl["du_an"] {
		can := map[string]string{DGCham: DGTuDong, DGDung: DGTuDong, DGXong: DGXong, DGDung2: DGDung2}[d.S("ten")]
		if d.S("danh_gia") != can || d.S("sua_boi") != "An" || !strings.HasPrefix(d.S("sua_luc"), "2026-01-02") {
			t.Errorf("%s: %v", d.S("ten"), d)
		}
	}
	if cauHinh(dl, khoaNguong, 0) != 10 {
		t.Error("thiếu cấu hình ngưỡng")
	}
	if _, err := os.Stat(filepath.Join(k.thuMucSaoLuu(), "truoc-khi-len-ban-1.1.db")); err != nil {
		t.Error("phải sao lưu trước khi nâng cấp:", err)
	}
}

// Xuất rồi nạp lại không được biến mức tự tính thành mức chọn tay.
func TestExcelGiuTuDong(t *testing.T) {
	k := khoThu(t)
	da, _, _, hm := nenThu(t, k)
	thu := func(can string) {
		t.Helper()
		dl, x := tinhThu(t, k, 2026)
		if x.DuAn[da].DanhGia != can {
			t.Fatalf("mức %q, cần %q", x.DuAn[da].DanhGia, can)
		}
		_, rev, _ := k.TaiHet()
		b, err := XuatExcel(dl, x, rev, k.gio())
		if err != nil {
			t.Fatal(err)
		}
		kq := &KetQuaNap{}
		err = k.Ghi(Ai{Ten: "Thử"}, "nap", func(p *phien) error { return p.napExcel(b, kq) })
		if err != nil || len(kq.Them)+len(kq.Sua)+len(kq.Loi) != 0 {
			t.Fatalf("nạp lại phải không đổi gì: %+v %v", kq, err)
		}
	}
	_, x := tinhThu(t, k, 2026)
	thu(x.DuAn[da].DanhGia)
	for _, h := range hm {
		suaThu(k, "hang_muc", h.I("id"), Dong{"trang_thai": TTXong}, nil)
	}
	thu(DGXong)
}
