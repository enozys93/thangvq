package main

import (
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// tepIMS dựng tệp giống mẫu đọc từ IMS với số liệu giả.
func tepIMS(t *testing.T, trang map[string][][]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	for ten, hang := range trang {
		f.NewSheet(ten)
		for i, r := range hang {
			f.SetSheetRow(ten, o(1, i+1), &r)
		}
	}
	b, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestNapTepIMS(t *testing.T) {
	k := khoThu(t)
	ct := taoThu(t, k, "chuong_trinh", Dong{"ma": "CT1", "ten": "Cáp"})
	ngA := taoThu(t, k, "nguon_von", Dong{"ten": "Nguồn A"})
	ngB := taoThu(t, k, "nguon_von", Dong{"ten": "Nguồn B"})
	tao := func(ma, pac string) int64 {
		da := taoThu(t, k, "du_an", Dong{"ma": ma, "ten": "Dự án " + ma, "chuong_trinh_id": ct, "nam": int64(2026), "han_pac": pac, "ghi_chu": "giữ nguyên"})
		taoThu(t, k, "hang_muc", Dong{"du_an_id": da, "ma_con": "1.5", "ten": "Phê duyệt"})
		taoThu(t, k, "hang_muc", Dong{"du_an_id": da, "ma_con": "2.9", "ten": "Nghiệm thu PAC", "giai_doan": int64(2), "han": pac})
		return da
	}
	d1, d2 := tao("900P260001", "2026-06-30"), tao("TAM-01", "2026-09-30")
	d9 := tao("NGOAI-IMS", "2026-09-30")
	q1 := taoThu(t, k, "quyet_dinh_von", Dong{"ten": "Đầu năm", "so_hieu": "01/QĐ", "nam": int64(2026)})
	taoThu(t, k, "giao_von", Dong{"quyet_dinh_id": q1, "nguon_id": ngA, "so_tien": int64(500)})
	taoThu(t, k, "phan_bo", Dong{"quyet_dinh_id": q1, "du_an_id": d1, "nguon_id": ngA, "so_tien": int64(300)})
	taoThu(t, k, "phan_bo", Dong{"quyet_dinh_id": q1, "du_an_id": d2, "nguon_id": ngA, "so_tien": int64(200)}) // IMS ghi ở nguồn B
	taoThu(t, k, "phan_bo", Dong{"quyet_dinh_id": q1, "du_an_id": d9, "nguon_id": ngA, "so_tien": int64(7)})
	taoThu(t, k, "ke_hoach_von", Dong{"du_an_id": d1, "nam": int64(2026), "thang": int64(3), "thuc_hien": int64(100)})

	trang := map[string][][]any{
		"1_DuAn": {{"1. Danh sách"}, {}, {"STT", "Mã dự án", "Tên dự án", "Ngày văn bản đầu tư (QĐĐT)", "Dự kiến bắt đầu", "Thực tế bắt đầu", "TMĐT trước VAT (VNĐ)", "VAT của TMĐT (VNĐ)"},
			{1, "900P260001", "Tên đủ 1", "05/03/2026", "01/02/2026", "03/02/2026", 1000, 80},
			{2, "900P260002", "Tên đủ 2", imsTrong, "01/04/2026", imsTrong, 2000, 2000},    // VAT sai
			{3, "900P260003", "Tên đủ 3", "20/12/2026", "01/05/2026", imsTrong, 3000, 300}, // QĐĐT còn ở tương lai
			{4, "900P260004", "Tên đủ 4", imsTrong, "01/05/2026", imsTrong, 10, 1},
			{"Số dòng đọc được: 4"}},
		"2_VonBoTri_T6": {{"2. Vốn bố trí - tháng 6/2026"}, {"STT", "Mã dự án", "Chương trình đầu tư", "Vốn phân bổ (đồng)", "Thời điểm PAC", "Giá trị hoàn thành VTH (đồng)"},
			{1, "900P260001", "Nguồn A", 450, "15/07/2026", 250},
			{2, "900P260002", "Nguồn B", 180, "30/09/2026", 0},
			{3, "900P260003", "Nguồn C", 70, "30/11/2026", 0}},
		"4b_ChuongTrinh": {{"Lần", "Chương trình đầu tư", "Tổng tiền sau điều chỉnh (VNĐ)"}, {1, "Nguồn A", 999}, {2, "Nguồn A", 450}, {2, "Nguồn B", 180}, {2, "Nguồn C", 70},
			{"Cộng theo lần"}, {1, 1, 999}, {2, 3, 700}},
		"GhepMa": {{"Mã trong chương trình", "Mã IMS", "Tên ngắn", "Thuộc chương trình"}, {"TAM-01", "900P260002"}, {nil, "900P260003", "Dự án mới", "CT1"}},
	}
	b := tepIMS(t, trang)
	nap := func(lo string) *KetQuaNap {
		t.Helper()
		kq := &KetQuaNap{}
		if err := k.Ghi(Ai{Ten: "Thử"}, lo, func(p *phien) error { return p.napExcel(b, kq) }); err != nil {
			t.Fatal(err)
		}
		if len(kq.Loi) > 0 {
			t.Fatal(kq.Loi)
		}
		return kq
	}
	truoc, _ := tinhThu(t, k, 2026)
	kq := nap("lan-1")
	bo := chuoi(kq.BoQua)
	for _, s := range []string{"900P260004", "VAT trên IMS", "NGOAI-IMS"} {
		if !strings.Contains(bo, s) {
			t.Errorf("phần bỏ qua phải nêu %q: %s", s, bo)
		}
	}
	dl, x := tinhThu(t, k, 2026)
	ma := map[string]Dong{}
	for _, d := range dl["du_an"] {
		ma[d.S("ma")] = d
	}
	for _, c := range []struct {
		ma, bd, pac string
		tmdt, von   int64
	}{{"900P260001", "2026-02-03", "2026-07-15", 1080, 450}, {"900P260002", "2026-04-01", "2026-09-30", 0, 180}, {"900P260003", "2026-05-01", "2026-11-30", 3300, 70}, {"NGOAI-IMS", "", "2026-09-30", 0, 7}} {
		d := ma[c.ma]
		if d == nil {
			t.Fatal("thiếu", c.ma)
		}
		if d.S("ngay_bat_dau") != c.bd || d.S("han_pac") != c.pac || d.I("tmdt") != c.tmdt || x.DuAn[d.I("id")].Nam.PhanBo != c.von {
			t.Errorf("%s: %v vốn %d", c.ma, d, x.DuAn[d.I("id")].Nam.PhanBo)
		}
	}
	if ma["900P260002"].I("id") != d2 || ma["900P260001"].S("ghi_chu") != "giữ nguyên" {
		t.Error("ghép mã phải giữ đúng dự án cũ và ghi chú")
	}
	if x.Nguon[ngA].Von.PhanBo != 457 || x.Nguon[ngB].Von.PhanBo != 180 || x.Tong.Giao != 700 {
		t.Errorf("nguồn A %d, B %d, giao %d", x.Nguon[ngA].Von.PhanBo, x.Nguon[ngB].Von.PhanBo, x.Tong.Giao)
	}
	if x.DuAn[d1].Nam.HoanThanh != 250 {
		t.Error("giá trị hoàn thành phải bằng số luỹ kế của IMS:", x.DuAn[d1].Nam.HoanThanh)
	}
	for _, q := range dl["phan_bo"] {
		if q.I("quyet_dinh_id") == q1 && q.I("du_an_id") == d1 && q.I("so_tien") != 300 {
			t.Error("không được sửa đợt đã có số quyết định")
		}
	}
	for _, h := range dl["hang_muc"] {
		if h.I("du_an_id") != d1 {
			continue
		}
		if h.S("ma_con") == "1.5" && (h.S("trang_thai") != TTXong || h.S("ngay_xong") != "2026-03-05") || h.S("ma_con") == "2.9" && h.S("han") != "2026-07-15" {
			t.Error(h)
		}
	}

	if kq := nap("lan-2"); len(kq.Them)+len(kq.Sua) != 0 {
		t.Errorf("nạp lại phải không đổi gì: %+v %+v", kq.Them, kq.Sua)
	}
	if err := k.Ghi(Ai{Ten: "Thử"}, "ht", func(p *phien) error { _, err := p.hoanTacLo("lan-1"); return err }); err != nil {
		t.Fatal(err)
	}
	sau, y := tinhThu(t, k, 2026)
	if len(sau["du_an"]) != len(truoc["du_an"]) || y.Tong.Von.PhanBo != 507 || y.Tong.Giao != 500 {
		t.Error("hoàn tác phải trả lại như cũ")
	}

	// IMS đổi mẫu: báo ngay, không ghi gì
	trang["2_VonBoTri_T6"][1][3] = "Vốn"
	b = tepIMS(t, trang)
	if err := k.Ghi(Ai{Ten: "Thử"}, "lan-3", func(p *phien) error { return p.napExcel(b, &KetQuaNap{}) }); err == nil || !strings.Contains(err.Error(), "thiếu cột") {
		t.Error("phải báo thiếu cột:", err)
	}
}
