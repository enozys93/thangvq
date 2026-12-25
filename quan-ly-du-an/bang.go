package main

// Khai báo các bảng dữ liệu. Lược đồ SQLite, kiểm tra đầu vào, nhật ký và
// phần nhập/xuất Excel đều đọc từ đây, nên thêm một cột chỉ cần sửa một chỗ.

type Kieu string

const (
	KChu    Kieu = "chu"    // chuỗi
	KDai    Kieu = "dai"    // chuỗi nhiều dòng
	KNguyen Kieu = "nguyen" // số nguyên
	KThuc   Kieu = "thuc"   // số thực (khối lượng)
	KTien   Kieu = "tien"   // số tiền, đơn vị đồng, lưu số nguyên
	KTyLe   Kieu = "tyle"   // phần trăm 0..100
	KNgay   Kieu = "ngay"   // yyyy-mm-dd
	KChon   Kieu = "chon"   // chọn trong danh sách
	KNoi    Kieu = "noi"    // id của bảng khác
)

type Cot struct {
	Ten     string   `json:"ten"`
	Nhan    string   `json:"nhan"`
	Kieu    Kieu     `json:"kieu"`
	Chon    []string `json:"chon,omitempty"`
	Noi     string   `json:"noi,omitempty"`
	Cha     bool     `json:"cha,omitempty"` // bản ghi này thuộc về bản ghi kia: cha bị xoá thì con ẩn theo
	BatBuoc bool     `json:"bat_buoc,omitempty"`
	Mac     any      `json:"mac,omitempty"` // giá trị mặc định khi tạo
}

type Bang struct {
	Ten     string     `json:"ten"`
	Nhan    string     `json:"nhan"`
	Cot     []Cot      `json:"cot"`
	DuyNhat [][]string `json:"-"` // bộ cột không được trùng giữa các bản ghi chưa xoá
	ThuTu   string     `json:"-"`
}

func (b *Bang) cot(ten string) *Cot {
	for i := range b.Cot {
		if b.Cot[i].Ten == ten {
			return &b.Cot[i]
		}
	}
	return nil
}

const (
	TTChuaLam = "Chưa làm"
	TTDangLam = "Đang làm"
	TTVuong   = "Vướng mắc"
	TTXong    = "Xong"
	TTChuaRo  = "Chưa rõ"
	TTKhongAD = "Không áp dụng"

	DGTuDong = "Tự động"
	DGDung   = "Đúng tiến độ"
	DGNhanh  = "Nhanh hơn tiến độ"
	DGNguy   = "Có nguy cơ chậm"
	DGCham   = "Chậm tiến độ"
	DGChuaR  = "Chưa rõ – cần cập nhật"
	DGDung2  = "Tạm dừng"
	DGXong   = "Hoàn thành"

	CapHangMuc = "Hạng mục"
	CapGoiThau = "Gói thầu"
)

var (
	dsTrangThai = []string{TTChuaLam, TTDangLam, TTVuong, TTXong, TTChuaRo, TTKhongAD}
	dsDanhGia   = []string{DGTuDong, DGNhanh, DGDung, DGNguy, DGCham, DGChuaR, DGDung2, DGXong}
	dsCap       = []string{CapHangMuc, CapGoiThau}
	tenGiaiDoan = map[int64]string{1: "Chuẩn bị đầu tư", 2: "Thực hiện đầu tư", 3: "Kết thúc đầu tư"}
)

var dsBang = []*Bang{
	{Ten: "chuong_trinh", Nhan: "Chương trình", ThuTu: "thu_tu, ma, id", DuyNhat: [][]string{{"ma"}}, Cot: []Cot{
		{Ten: "ma", Nhan: "Mã", Kieu: KChu, BatBuoc: true},
		{Ten: "ten", Nhan: "Tên chương trình", Kieu: KChu, BatBuoc: true},
		{Ten: "thu_tu", Nhan: "Thứ tự", Kieu: KNguyen, Mac: int64(0)},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "nguon_von", Nhan: "Nguồn vốn", ThuTu: "thu_tu, id", DuyNhat: [][]string{{"ten"}}, Cot: []Cot{
		{Ten: "ten", Nhan: "Tên nguồn vốn", Kieu: KChu, BatBuoc: true},
		{Ten: "thu_tu", Nhan: "Thứ tự", Kieu: KNguyen, Mac: int64(0)},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "loai_du_an", Nhan: "Loại dự án", ThuTu: "id", DuyNhat: [][]string{{"ten"}}, Cot: []Cot{
		{Ten: "ten", Nhan: "Loại dự án", Kieu: KChu, BatBuoc: true},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "mau_hang_muc", Nhan: "Mẫu hạng mục", ThuTu: "loai_id, ma_con, id", DuyNhat: [][]string{{"loai_id", "ma_con"}}, Cot: []Cot{
		{Ten: "loai_id", Nhan: "Loại dự án", Kieu: KNoi, Noi: "loai_du_an", Cha: true, BatBuoc: true},
		{Ten: "ma_con", Nhan: "Mã con", Kieu: KChu, BatBuoc: true},
		{Ten: "ten", Nhan: "Tên hạng mục", Kieu: KChu, BatBuoc: true},
		{Ten: "cap", Nhan: "Cấp", Kieu: KChon, Chon: dsCap, Mac: CapHangMuc},
		{Ten: "ngay_thu", Nhan: "Xong ở ngày thứ", Kieu: KNguyen, BatBuoc: true},
		{Ten: "ghi_chu", Nhan: "Căn cứ", Kieu: KDai},
	}},
	{Ten: "du_an", Nhan: "Dự án", ThuTu: "ma, id", DuyNhat: [][]string{{"ma"}}, Cot: []Cot{
		{Ten: "ma", Nhan: "Mã dự án", Kieu: KChu, BatBuoc: true},
		{Ten: "ten", Nhan: "Tên ngắn", Kieu: KChu, BatBuoc: true},
		{Ten: "ten_day_du", Nhan: "Tên đầy đủ", Kieu: KDai},
		{Ten: "chuong_trinh_id", Nhan: "Chương trình", Kieu: KNoi, Noi: "chuong_trinh", BatBuoc: true},
		{Ten: "loai_id", Nhan: "Loại dự án", Kieu: KNoi, Noi: "loai_du_an"},
		{Ten: "nam", Nhan: "Năm kế hoạch", Kieu: KNguyen, BatBuoc: true},
		{Ten: "danh_gia", Nhan: "Đánh giá", Kieu: KChon, Chon: dsDanhGia, Mac: DGTuDong},
		{Ten: "phu_trach", Nhan: "Phụ trách", Kieu: KChu},
		{Ten: "ngay_bat_dau", Nhan: "Ngày bắt đầu", Kieu: KNgay},
		{Ten: "han_pac", Nhan: "Hạn nghiệm thu PAC", Kieu: KNgay},
		{Ten: "tmdt", Nhan: "Tổng mức đầu tư", Kieu: KTien},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "hang_muc", Nhan: "Hạng mục", ThuTu: "du_an_id, giai_doan, thu_tu, id", DuyNhat: [][]string{{"du_an_id", "ma_con"}}, Cot: []Cot{
		{Ten: "du_an_id", Nhan: "Dự án", Kieu: KNoi, Noi: "du_an", Cha: true, BatBuoc: true},
		{Ten: "ma_con", Nhan: "Mã con", Kieu: KChu, BatBuoc: true},
		{Ten: "ten", Nhan: "Tên", Kieu: KChu, BatBuoc: true},
		{Ten: "giai_doan", Nhan: "Giai đoạn", Kieu: KNguyen, BatBuoc: true, Mac: int64(1)},
		{Ten: "cap", Nhan: "Cấp", Kieu: KChon, Chon: dsCap, Mac: CapHangMuc},
		{Ten: "trang_thai", Nhan: "Trạng thái", Kieu: KChon, Chon: dsTrangThai, Mac: TTChuaLam},
		{Ten: "tien_do", Nhan: "Tiến độ", Kieu: KTyLe, Mac: float64(0)},
		{Ten: "phu_trach", Nhan: "Phụ trách", Kieu: KChu},
		{Ten: "ngay_bat_dau", Nhan: "Bắt đầu", Kieu: KNgay},
		{Ten: "han", Nhan: "Hạn", Kieu: KNgay},
		{Ten: "ngay_xong", Nhan: "Ngày hoàn thành", Kieu: KNgay},
		{Ten: "nha_thau", Nhan: "Nhà thầu/văn bản", Kieu: KChu},
		{Ten: "kl_ke_hoach", Nhan: "Khối lượng kế hoạch", Kieu: KThuc},
		{Ten: "kl_thuc_hien", Nhan: "Khối lượng thực hiện", Kieu: KThuc},
		{Ten: "don_vi", Nhan: "Đơn vị tính", Kieu: KChu},
		{Ten: "ho_so_thieu", Nhan: "Hồ sơ còn thiếu", Kieu: KDai},
		{Ten: "ngay_ban_giao", Nhan: "Ngày giao hồ sơ kế toán", Kieu: KNgay},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
		{Ten: "thu_tu", Nhan: "Thứ tự", Kieu: KNguyen, Mac: int64(0)},
	}},
	{Ten: "quyet_dinh_von", Nhan: "Đợt giao vốn", ThuTu: "nam, ngay, id", Cot: []Cot{
		{Ten: "ten", Nhan: "Tên đợt", Kieu: KChu, BatBuoc: true},
		{Ten: "so_hieu", Nhan: "Số văn bản", Kieu: KChu},
		{Ten: "ngay", Nhan: "Ngày", Kieu: KNgay},
		{Ten: "loai", Nhan: "Loại", Kieu: KChon, Chon: []string{"Giao đầu năm", "Bổ sung", "Điều chỉnh"}, Mac: "Giao đầu năm"},
		{Ten: "nam", Nhan: "Năm", Kieu: KNguyen, BatBuoc: true},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "giao_von", Nhan: "Vốn được giao", ThuTu: "id", DuyNhat: [][]string{{"quyet_dinh_id", "nguon_id"}}, Cot: []Cot{
		{Ten: "quyet_dinh_id", Nhan: "Đợt giao vốn", Kieu: KNoi, Noi: "quyet_dinh_von", Cha: true, BatBuoc: true},
		{Ten: "nguon_id", Nhan: "Nguồn vốn", Kieu: KNoi, Noi: "nguon_von", BatBuoc: true},
		{Ten: "so_tien", Nhan: "Số tiền", Kieu: KTien, BatBuoc: true},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "phan_bo", Nhan: "Phân bổ vốn", ThuTu: "id", DuyNhat: [][]string{{"quyet_dinh_id", "du_an_id", "nguon_id"}}, Cot: []Cot{
		{Ten: "quyet_dinh_id", Nhan: "Đợt giao vốn", Kieu: KNoi, Noi: "quyet_dinh_von", Cha: true, BatBuoc: true},
		{Ten: "du_an_id", Nhan: "Dự án", Kieu: KNoi, Noi: "du_an", Cha: true, BatBuoc: true},
		{Ten: "nguon_id", Nhan: "Nguồn vốn", Kieu: KNoi, Noi: "nguon_von", BatBuoc: true},
		{Ten: "so_tien", Nhan: "Số tiền (+/−)", Kieu: KTien, BatBuoc: true},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "hop_dong", Nhan: "Hợp đồng", ThuTu: "du_an_id, ngay_ky, id", Cot: []Cot{
		{Ten: "du_an_id", Nhan: "Dự án", Kieu: KNoi, Noi: "du_an", Cha: true, BatBuoc: true},
		{Ten: "hang_muc_id", Nhan: "Gói thầu", Kieu: KNoi, Noi: "hang_muc"},
		{Ten: "so_hieu", Nhan: "Số hợp đồng", Kieu: KChu, BatBuoc: true},
		{Ten: "ten", Nhan: "Nội dung", Kieu: KChu},
		{Ten: "nha_thau", Nhan: "Nhà thầu", Kieu: KChu},
		{Ten: "gia_tri", Nhan: "Giá trị", Kieu: KTien, BatBuoc: true},
		{Ten: "ngay_ky", Nhan: "Ngày ký", Kieu: KNgay},
		{Ten: "so_ngay", Nhan: "Số ngày thực hiện", Kieu: KNguyen},
		{Ten: "trang_thai", Nhan: "Trạng thái", Kieu: KChon, Chon: []string{"Đang thực hiện", "Đã nghiệm thu", "Đã thanh lý"}, Mac: "Đang thực hiện"},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "thanh_toan", Nhan: "Thanh toán", ThuTu: "ngay, id", Cot: []Cot{
		{Ten: "du_an_id", Nhan: "Dự án", Kieu: KNoi, Noi: "du_an", Cha: true, BatBuoc: true},
		{Ten: "hop_dong_id", Nhan: "Hợp đồng", Kieu: KNoi, Noi: "hop_dong"},
		{Ten: "loai", Nhan: "Loại", Kieu: KChon, Chon: []string{"Tạm ứng", "Thanh toán", "Quyết toán", "Chi phí khác"}, Mac: "Thanh toán"},
		{Ten: "ngay", Nhan: "Ngày", Kieu: KNgay},
		{Ten: "so_tien", Nhan: "Số tiền", Kieu: KTien, BatBuoc: true},
		{Ten: "chung_tu", Nhan: "Hoá đơn/chứng từ", Kieu: KChu},
		{Ten: "ghi_chu", Nhan: "Ghi chú", Kieu: KDai},
	}},
	{Ten: "ke_hoach_von", Nhan: "Giá trị hoàn thành theo tháng", ThuTu: "du_an_id, nam, thang", DuyNhat: [][]string{{"du_an_id", "nam", "thang"}}, Cot: []Cot{
		{Ten: "du_an_id", Nhan: "Dự án", Kieu: KNoi, Noi: "du_an", Cha: true, BatBuoc: true},
		{Ten: "nam", Nhan: "Năm", Kieu: KNguyen, BatBuoc: true},
		{Ten: "thang", Nhan: "Tháng", Kieu: KNguyen, BatBuoc: true},
		{Ten: "ke_hoach", Nhan: "Kế hoạch", Kieu: KTien},
		{Ten: "thuc_hien", Nhan: "Thực hiện", Kieu: KTien},
	}},
	{Ten: "viec", Nhan: "Việc lãnh đạo giao", ThuTu: "han IS NULL, han, id", Cot: []Cot{
		{Ten: "noi_dung", Nhan: "Nội dung", Kieu: KDai, BatBuoc: true},
		{Ten: "du_an_id", Nhan: "Dự án", Kieu: KNoi, Noi: "du_an", Cha: true},
		{Ten: "nguoi_giao", Nhan: "Người giao", Kieu: KChu},
		{Ten: "phu_trach", Nhan: "Phụ trách", Kieu: KChu},
		{Ten: "ngay_giao", Nhan: "Ngày giao", Kieu: KNgay},
		{Ten: "han", Nhan: "Hạn", Kieu: KNgay},
		{Ten: "trang_thai", Nhan: "Trạng thái", Kieu: KChon, Chon: []string{TTChuaLam, TTDangLam, TTVuong, TTXong}, Mac: TTChuaLam},
		{Ten: "ket_qua", Nhan: "Kết quả", Kieu: KDai},
	}},
	{Ten: "cau_hinh", Nhan: "Cấu hình", ThuTu: "id", DuyNhat: [][]string{{"khoa"}}, Cot: []Cot{
		{Ten: "khoa", Nhan: "Khoá", Kieu: KChu, BatBuoc: true},
		{Ten: "gia_tri", Nhan: "Giá trị", Kieu: KChu},
		{Ten: "mo_ta", Nhan: "Mô tả", Kieu: KChu},
	}},
}

var bangTheoTen = func() map[string]*Bang {
	m := map[string]*Bang{}
	for _, b := range dsBang {
		m[b.Ten] = b
	}
	return m
}()
