package main

import (
	"fmt"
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

func TestNapTienDoIMS(t *testing.T) {
	for _, dai := range []bool{true, false} {
		k := khoThu(t)
		ct := taoThu(t, k, "chuong_trinh", Dong{"ma": "CT1", "ten": "Cáp"})
		hm := func(da int64, ma, tt, xong string) {
			taoThu(t, k, "hang_muc", Dong{"du_an_id": da, "ma_con": ma, "ten": ma, "trang_thai": tt, "ngay_xong": xong})
		}
		d1 := taoThu(t, k, "du_an", Dong{"ma": "900P260001", "ten": "A", "chuong_trinh_id": ct, "nam": int64(2026), "han_pac": "2026-06-01"})
		hm(d1, "1.1", TTDangLam, "")
		hm(d1, "2.1", TTXong, "2026-04-01")
		hm(d1, "2.2", TTVuong, "")
		hm(d1, "2.9", TTChuaRo, "")
		hm(d1, "3.1", TTChuaRo, "")
		d2 := taoThu(t, k, "du_an", Dong{"ma": "900P260002", "ten": "B", "chuong_trinh_id": ct, "nam": int64(2026)})
		hm(d2, "2.1", TTXong, "2026-04-02")
		hm(d2, "2.2", TTVuong, "")
		d3 := taoThu(t, k, "du_an", Dong{"ma": "900P260003", "ten": "C", "chuong_trinh_id": ct, "nam": int64(2026), "han_pac": "2026-05-05"})

		trang := map[string][][]any{
			"1_DuAn":        {{"Mã dự án", "Tên dự án", "Ngày văn bản đầu tư (QĐĐT)", "Dự kiến bắt đầu", "Thực tế bắt đầu", "TMĐT trước VAT (VNĐ)", "VAT của TMĐT (VNĐ)"}},
			"2_VonBoTri_T6": {{"tháng 6/2026"}, {"Mã dự án", "Chương trình đầu tư", "Vốn phân bổ (đồng)", "Thời điểm PAC", "Giá trị hoàn thành VTH (đồng)"}},
			"7_TienDo_HangMuc": {{"7. Tiến độ"}, {"Mã dự án", "1.1 Chủ trương", "2.1 Mua sắm", "2.2 Thi công", "2.9 Nghiệm thu PAC", "3.1 Quyết toán", "Ngày nghiệm thu cuối"},
				{"900P260001", TTXong, TTKhongAD, TTXong, TTXong, TTChuaLam, "05/06/2026"},
				{"900P260002", TTXong, TTChuaLam, TTDangLam, TTKhongAD, TTKhongAD, nil},
				{"900P260003", TTXong, TTKhongAD, TTDangLam, TTChuaLam, TTChuaLam, nil}},
		}
		if dai {
			trang["7b_HangMuc"] = [][]any{{"Mã hạng mục", "Hạng mục", "Trạng thái", "Ngày hoàn thành"},
				{"900P260001.1.1", "Chủ trương", TTXong, nil}, {"900P260001.2.1", "Mua sắm", TTKhongAD, nil}, {"900P260001.2.2", "Thi công", TTXong, "04/06/2026"},
				{"900P260001.2.9", "Nghiệm thu PAC", TTXong, "05/06/2026"}, {"900P260001.3.1", "Quyết toán", TTChuaLam, nil},
				{"900P260002.1.1", "Chủ trương", TTXong, nil}, {"900P260002.2.1", "Mua sắm", TTChuaLam, nil}, {"900P260002.2.2", "Thi công", TTDangLam, nil},
				{"900P260003.1.1", "Chủ trương", TTXong, nil}, {"900P260003.2.1", "Mua sắm", TTKhongAD, nil}, {"900P260003.2.2", "Thi công", TTDangLam, nil},
				{"900P260003.2.9", "Nghiệm thu PAC", TTChuaLam, nil}, {"900P260003.3.1", "Quyết toán", TTChuaLam, nil}}
		}
		b := tepIMS(t, trang)
		nap := func(lo string) *KetQuaNap {
			t.Helper()
			kq := &KetQuaNap{}
			if err := k.Ghi(Ai{Ten: "Thử"}, lo, func(p *phien) error { return p.napExcel(b, kq) }); err != nil || len(kq.Loi) > 0 {
				t.Fatal(err, kq.Loi)
			}
			return kq
		}
		bo := chuoi(nap("lan-1").BoQua)
		if strings.Count(bo, "không tự thêm") != 1 || strings.Count(bo, "Giữ Xong") != 1 {
			t.Error("phải báo 1 mục không có và 1 mục giữ Xong:", bo)
		}
		dl, x := tinhThu(t, k, 2026)
		co := map[string]string{}
		for _, h := range dl["hang_muc"] {
			co[fmt.Sprint(h.I("du_an_id"), " ", h.S("ma_con"))] = h.S("trang_thai") + " " + h.S("ngay_xong")
			if h.I("du_an_id") == d3 && (h.S("ma_con") == "2.9" && h.S("han") != "2026-05-05" || h.S("ma_con") == "2.2" && h.S("cap") != CapGoiThau) {
				t.Error("hạng mục mới sai:", h)
			}
		}
		thiCong := TTXong + " "
		if dai {
			thiCong += "2026-06-04"
		}
		can := map[string]string{
			fmt.Sprint(d1, " 1.1"): TTXong + " ", fmt.Sprint(d1, " 2.1"): TTXong + " 2026-04-01", fmt.Sprint(d1, " 2.2"): thiCong, fmt.Sprint(d1, " 2.9"): TTXong + " 2026-06-05", fmt.Sprint(d1, " 3.1"): TTChuaLam + " ",
			fmt.Sprint(d2, " 2.1"): TTXong + " 2026-04-02", fmt.Sprint(d2, " 2.2"): TTVuong + " ",
			fmt.Sprint(d3, " 1.1"): TTXong + " ", fmt.Sprint(d3, " 2.2"): TTDangLam + " ", fmt.Sprint(d3, " 2.9"): TTChuaLam + " ", fmt.Sprint(d3, " 3.1"): TTChuaLam + " ",
		}
		if fmt.Sprint(co) != fmt.Sprint(can) {
			t.Errorf("được %v\ncần  %v", co, can)
		}
		if d := x.DuAn[d1]; d.TienDo != 100 || d.DanhGia != DGXong || d.QuaHan != 0 || !strings.Contains(d.LyDo, "còn quyết toán") || !strings.Contains(d.LyDo, "muộn 4 ngày") {
			t.Errorf("dự án đã nghiệm thu: %+v", d)
		}
		if kq := nap("lan-2"); len(kq.Them)+len(kq.Sua) != 0 {
			t.Errorf("nạp lại phải không đổi gì: %+v %+v", kq.Them, kq.Sua)
		}
	}
}

func TestQuyetToanNgoaiTienDo(t *testing.T) {
	k := khoThu(t)
	da, _, _, hm := nenThu(t, k)
	for _, h := range hm {
		if h.I("giai_doan") < 3 {
			suaThu(k, "hang_muc", h.I("id"), Dong{"trang_thai": TTXong}, nil)
		} else {
			suaThu(k, "hang_muc", h.I("id"), Dong{"han": "2026-01-01"}, nil)
		}
	}
	_, x := tinhThu(t, k, 2026)
	if d := x.DuAn[da]; d.TienDo != 100 || d.DanhGia != DGXong || d.QuaHan != 1 {
		t.Errorf("xong đến nghiệm thu là 100%%, vẫn nhắc quyết toán quá hạn: %+v", d)
	}
	if _, y := tinhThu(t, k, 2027); !y.DuAn[da].TrongNam {
		t.Error("còn quyết toán thì phải chuyển tiếp sang năm sau")
	}
}
