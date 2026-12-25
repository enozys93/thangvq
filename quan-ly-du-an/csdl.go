package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Dong map[string]any

func (d Dong) I(k string) int64 {
	switch v := d[k].(type) {
	case int64:
		return v
	case float64:
		return int64(v)
	}
	return 0
}
func (d Dong) F(k string) float64 {
	switch v := d[k].(type) {
	case int64:
		return float64(v)
	case float64:
		return v
	}
	return 0
}
func (d Dong) S(k string) string { s, _ := d[k].(string); return s }
func (d Dong) Co(k string) bool  { return d[k] != nil }

type Kho struct {
	db   *sql.DB
	khoa sync.Mutex // mỗi lúc một thao tác ghi
	tep  string
	// báo có thay đổi (gọi sau khi ghi xong)
	KhiDoi func(rev int64)
	gio    func() time.Time
}

// Ai là người đang thao tác, dùng để ghi nhật ký.
type Ai struct{ Ten, IP string }

// LoiNhap là lỗi do dữ liệu người dùng gửi lên, hiển thị nguyên văn được.
type LoiNhap struct{ s string }

func (l LoiNhap) Error() string { return l.s }
func loiNhap(f string, a ...any) error {
	return LoiNhap{fmt.Sprintf(f, a...)}
}

// LoiXungDot: ô đang sửa đã bị người khác đổi từ lúc mình tải trang.
type LoiXungDot struct {
	Truong   []string `json:"truong"`
	HienTai  Dong     `json:"hien_tai"`
	NguoiSua string   `json:"nguoi_sua"`
	Luc      string   `json:"luc"`
}

func (l LoiXungDot) Error() string { return "dữ liệu vừa được người khác sửa" }

var errKhongCo = errors.New("không tìm thấy bản ghi")

func kieuSQL(k Kieu) string {
	switch k {
	case KNguyen, KTien, KNoi:
		return "INTEGER"
	case KThuc, KTyLe:
		return "REAL"
	}
	return "TEXT"
}

func MoKho(tep string) (*Kho, error) {
	if err := os.MkdirAll(filepath.Dir(tep), 0o755); err != nil {
		return nil, err
	}
	dsn := "file:" + filepath.ToSlash(tep) + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)&_txlock=immediate"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	k := &Kho{db: db, tep: tep, gio: time.Now}
	if err := k.taoLuocDo(); err != nil {
		db.Close()
		return nil, err
	}
	return k, nil
}

func (k *Kho) Dong() error { return k.db.Close() }

// DongHan chờ lần ghi đang dở xong, gộp nhật ký WAL vào tệp chính rồi mới đóng. Sau khi hàm
// này trả về thì chép được tệp dữ liệu như một tệp thường.
func (k *Kho) DongHan() error {
	ctx, huy := context.WithTimeout(context.Background(), 30*time.Second)
	defer huy()
	c, err := k.db.Conn(ctx) // kho chỉ có một kết nối: có được nó nghĩa là không ai đang ghi
	if err != nil {
		return err
	}
	_, err = c.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
	return errors.Join(err, k.db.Close(), c.Close())
}

func (k *Kho) taoLuocDo() error {
	var ok string
	if err := k.db.QueryRow("PRAGMA quick_check(1)").Scan(&ok); err != nil {
		return err
	}
	if ok != "ok" {
		return fmt.Errorf("tệp dữ liệu bị hỏng (%s), hãy khôi phục từ thư mục sao-luu", ok)
	}
	for _, b := range dsBang {
		cot := []string{"id INTEGER PRIMARY KEY AUTOINCREMENT"}
		for _, c := range b.Cot {
			cot = append(cot, c.Ten+" "+kieuSQL(c.Kieu))
		}
		cot = append(cot, "xoa INTEGER NOT NULL DEFAULT 0", "sua_luc TEXT", "sua_boi TEXT")
		if _, err := k.db.Exec("CREATE TABLE IF NOT EXISTS " + b.Ten + " (" + strings.Join(cot, ", ") + ")"); err != nil {
			return err
		}
		// Bản mới của chương trình có thêm cột thì tự thêm vào tệp dữ liệu cũ.
		co := map[string]bool{}
		rows, err := k.db.Query("SELECT name FROM pragma_table_info('" + b.Ten + "')")
		if err != nil {
			return err
		}
		for rows.Next() {
			var t string
			if err := rows.Scan(&t); err != nil {
				rows.Close()
				return err
			}
			co[t] = true
		}
		rows.Close()
		for _, c := range b.Cot {
			if !co[c.Ten] {
				if _, err := k.db.Exec("ALTER TABLE " + b.Ten + " ADD COLUMN " + c.Ten + " " + kieuSQL(c.Kieu)); err != nil {
					return err
				}
			}
		}
		for i, dn := range b.DuyNhat {
			q := fmt.Sprintf("CREATE UNIQUE INDEX IF NOT EXISTS dn_%s_%d ON %s(%s) WHERE xoa=0", b.Ten, i, b.Ten, strings.Join(dn, ","))
			if _, err := k.db.Exec(q); err != nil {
				return err
			}
		}
	}
	_, err := k.db.Exec(`CREATE TABLE IF NOT EXISTS nhat_ky (
		id INTEGER PRIMARY KEY AUTOINCREMENT, luc TEXT NOT NULL, ai TEXT, ip TEXT,
		hanh_dong TEXT NOT NULL, bang TEXT NOT NULL, ban_ghi_id INTEGER NOT NULL,
		du_an_id INTEGER, mo_ta TEXT, truoc TEXT, sau TEXT, lo TEXT, hoan_tac_boi INTEGER);
		CREATE INDEX IF NOT EXISTS nk_ban_ghi ON nhat_ky(bang, ban_ghi_id);
		CREATE INDEX IF NOT EXISTS nk_du_an ON nhat_ky(du_an_id);
		CREATE INDEX IF NOT EXISTS nk_lo ON nhat_ky(lo);`)
	return err
}

type hoi interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func docDong(q hoi, cau string, a ...any) ([]Dong, error) {
	rows, err := q.QueryContext(context.Background(), cau, a...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ten, _ := rows.Columns()
	ds := []Dong{}
	for rows.Next() {
		v := make([]any, len(ten))
		p := make([]any, len(ten))
		for i := range v {
			p[i] = &v[i]
		}
		if err := rows.Scan(p...); err != nil {
			return nil, err
		}
		d := Dong{}
		for i, t := range ten {
			if b, ok := v[i].([]byte); ok {
				v[i] = string(b)
			}
			d[t] = v[i]
		}
		ds = append(ds, d)
	}
	return ds, rows.Err()
}

type DuLieu map[string][]Dong

// TaiHet đọc mọi bản ghi còn hiệu lực. Con của bản ghi đã xoá bị ẩn theo.
func (k *Kho) TaiHet() (DuLieu, int64, error) {
	tx, err := k.db.Begin()
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()
	dl := DuLieu{}
	con := map[string]map[int64]bool{}
	for _, b := range dsBang { // dsBang xếp cha trước con
		ds, err := docDong(tx, "SELECT * FROM "+b.Ten+" WHERE xoa=0 ORDER BY "+b.ThuTu)
		if err != nil {
			return nil, 0, err
		}
		giu := ds[:0]
		con[b.Ten] = map[int64]bool{}
		for _, d := range ds {
			ok := true
			for _, c := range b.Cot {
				if c.Cha && d.Co(c.Ten) && !con[c.Noi][d.I(c.Ten)] {
					ok = false
				}
			}
			if ok {
				delete(d, "xoa")
				giu = append(giu, d)
				con[b.Ten][d.I("id")] = true
			}
		}
		dl[b.Ten] = giu
	}
	var rev int64
	if err := tx.QueryRow("SELECT COALESCE(MAX(id),0) FROM nhat_ky").Scan(&rev); err != nil {
		return nil, 0, err
	}
	return dl, rev, nil
}

func (k *Kho) Rev() (rev int64, err error) {
	err = k.db.QueryRow("SELECT COALESCE(MAX(id),0) FROM nhat_ky").Scan(&rev)
	return
}

// chuanHoa đưa một giá trị JSON về đúng kiểu của cột. Trả nil nếu để trống.
func chuanHoa(c *Cot, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	if s, ok := v.(string); ok {
		s = strings.TrimSpace(s)
		if s == "" {
			return nil, nil
		}
		v = s
	}
	so := func() (float64, error) {
		switch x := v.(type) {
		case float64:
			if math.IsNaN(x) || math.IsInf(x, 0) {
				return 0, loiNhap("%s: số không hợp lệ", c.Nhan)
			}
			return x, nil
		case int64:
			return float64(x), nil
		case int:
			return float64(x), nil
		case json.Number:
			return x.Float64()
		}
		return 0, loiNhap("%s: phải là số", c.Nhan)
	}
	switch c.Kieu {
	case KNguyen, KTien, KNoi:
		f, err := so()
		if err != nil {
			return nil, err
		}
		if f != math.Trunc(f) {
			return nil, loiNhap("%s: phải là số nguyên", c.Nhan)
		}
		if math.Abs(f) > 1e15 {
			return nil, loiNhap("%s: số quá lớn", c.Nhan)
		}
		return int64(f), nil
	case KThuc:
		return so()
	case KTyLe:
		f, err := so()
		if err != nil {
			return nil, err
		}
		if f < 0 || f > 100 {
			return nil, loiNhap("%s: phải từ 0 đến 100%%", c.Nhan)
		}
		return f, nil
	}
	s, ok := v.(string)
	if !ok {
		return nil, loiNhap("%s: phải là chữ", c.Nhan)
	}
	if len(s) > 20000 {
		return nil, loiNhap("%s: quá dài", c.Nhan)
	}
	switch c.Kieu {
	case KNgay:
		t, err := time.Parse("2006-01-02", s)
		if err != nil || t.Year() < 1990 || t.Year() > 2100 {
			return nil, loiNhap("%s: ngày không hợp lệ", c.Nhan)
		}
	case KChon:
		for _, x := range c.Chon {
			if x == s {
				return s, nil
			}
		}
		return nil, loiNhap("%s: không có lựa chọn “%s”", c.Nhan, s)
	}
	return s, nil
}

func kiemMien(b *Bang, d Dong) error {
	trong := func(cot string, lo, hi int64) error {
		if d.Co(cot) && (d.I(cot) < lo || d.I(cot) > hi) {
			return loiNhap("%s: phải từ %d đến %d", b.cot(cot).Nhan, lo, hi)
		}
		return nil
	}
	khongAm := func(cot ...string) error {
		for _, c := range cot {
			if d.F(c) < 0 {
				return loiNhap("%s: không được âm", b.cot(c).Nhan)
			}
		}
		return nil
	}
	var e1, e2 error
	switch b.Ten {
	case "du_an":
		e1, e2 = trong("nam", 2000, 2100), khongAm("tmdt")
	case "quyet_dinh_von":
		e1 = trong("nam", 2000, 2100)
	case "ke_hoach_von":
		if e1 = trong("nam", 2000, 2100); e1 == nil {
			e1 = trong("thang", 1, 12)
		}
		e2 = khongAm("ke_hoach", "thuc_hien")
	case "hang_muc":
		e1, e2 = trong("giai_doan", 1, 3), khongAm("kl_ke_hoach", "kl_thuc_hien")
	case "hop_dong":
		e1, e2 = trong("so_ngay", 1, 5000), khongAm("gia_tri")
	case "mau_hang_muc":
		e1 = trong("ngay_thu", 0, 5000)
		if g := giaiDoanTuMa(d.S("ma_con")); e1 == nil && g == 0 {
			e1 = loiNhap("Mã con phải bắt đầu bằng 1., 2. hoặc 3. (số giai đoạn)")
		}
	}
	return errors.Join(e1, e2)
}

func giaiDoanTuMa(ma string) int64 {
	if len(ma) >= 3 && ma[1] == '.' && ma[0] >= '1' && ma[0] <= '3' {
		return int64(ma[0] - '0')
	}
	return 0
}

// phien là một giao dịch ghi; mọi thay đổi trong đó đều vào nhật ký.
type phien struct {
	tx  *sql.Tx
	ai  Ai
	lo  string
	luc string
	hom string // ngày hôm nay yyyy-mm-dd; để trống thì không tự điền ngày hoàn thành
}

// Ghi chạy f trong một giao dịch: có lỗi thì không đổi gì cả.
func (k *Kho) Ghi(ai Ai, lo string, f func(p *phien) error) error {
	k.khoa.Lock()
	defer k.khoa.Unlock()
	tx, err := k.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	t := k.gio()
	p := &phien{tx: tx, ai: ai, lo: lo, luc: t.Format("2006-01-02T15:04:05"), hom: t.Format("2006-01-02")}
	if err := f(p); err != nil {
		return err
	}
	var rev int64
	if err := tx.QueryRow("SELECT COALESCE(MAX(id),0) FROM nhat_ky").Scan(&rev); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if k.KhiDoi != nil {
		k.KhiDoi(rev)
	}
	return nil
}

func (p *phien) lay(bang string, id int64) (Dong, error) {
	ds, err := docDong(p.tx, "SELECT * FROM "+bang+" WHERE id=?", id)
	if err != nil {
		return nil, err
	}
	if len(ds) == 0 {
		return nil, errKhongCo
	}
	return ds[0], nil
}

func duAnCua(b *Bang, d Dong) any {
	if b.Ten == "du_an" {
		return d["id"]
	}
	return d["du_an_id"]
}

func (p *phien) moTa(b *Bang, d Dong) string {
	s := ""
	for _, c := range []string{"ma", "ma_con", "so_hieu", "khoa", "ten", "noi_dung"} {
		if b.cot(c) != nil && d.S(c) != "" {
			if s != "" {
				s += " "
			}
			s += d.S(c)
		}
	}
	switch b.Ten {
	case "ke_hoach_von":
		s = fmt.Sprintf("Tháng %02d/%d", d.I("thang"), d.I("nam"))
	case "phan_bo", "giao_von":
		if q, err := p.lay("quyet_dinh_von", d.I("quyet_dinh_id")); err == nil {
			s = q.S("ten")
		}
		if n, err := p.lay("nguon_von", d.I("nguon_id")); err == nil {
			s += " · " + n.S("ten")
		}
	case "thanh_toan":
		s = d.S("loai")
		if d.S("chung_tu") != "" {
			s += " " + d.S("chung_tu")
		}
	}
	if b.Ten != "du_an" && d.Co("du_an_id") {
		if da, err := p.lay("du_an", d.I("du_an_id")); err == nil {
			s = da.S("ma") + " · " + s
		}
	}
	if r := []rune(s); len(r) > 200 {
		s = string(r[:200]) + "…"
	}
	return s
}

func (p *phien) ghiNhatKy(hd string, b *Bang, d Dong, truoc, sau Dong) (int64, error) {
	js := func(x Dong) any {
		if x == nil {
			return nil
		}
		s, _ := json.Marshal(x)
		return string(s)
	}
	var lo any
	if p.lo != "" {
		lo = p.lo
	}
	r, err := p.tx.Exec(`INSERT INTO nhat_ky(luc,ai,ip,hanh_dong,bang,ban_ghi_id,du_an_id,mo_ta,truoc,sau,lo) VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		p.luc, p.ai.Ten, p.ai.IP, hd, b.Ten, d.I("id"), duAnCua(b, d), p.moTa(b, d), js(truoc), js(sau), lo)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// kiemTra xem bản ghi đầy đủ có hợp lệ không: đủ cột bắt buộc, id nối tới bản ghi còn dùng.
func (p *phien) kiemTra(b *Bang, d Dong) error {
	for _, c := range b.Cot {
		if c.BatBuoc && !d.Co(c.Ten) {
			return loiNhap("Chưa nhập %s", c.Nhan)
		}
		if c.Kieu == KNoi && d.Co(c.Ten) {
			x, err := p.lay(c.Noi, d.I(c.Ten))
			if err != nil || x.I("xoa") != 0 {
				return loiNhap("%s: bản ghi đã chọn không còn", c.Nhan)
			}
			// hợp đồng/gói thầu phải thuộc cùng dự án
			if !c.Cha && b.cot("du_an_id") != nil && x.Co("du_an_id") && x.I("du_an_id") != d.I("du_an_id") {
				return loiNhap("%s thuộc dự án khác", c.Nhan)
			}
		}
	}
	return kiemMien(b, d)
}

func (p *phien) loiGhi(b *Bang, d Dong, err error) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		dn := []string{}
		for _, bo := range b.DuyNhat {
			for _, c := range bo {
				if x := b.cot(c); !x.Cha {
					dn = append(dn, x.Nhan)
				}
			}
		}
		return loiNhap("%s đã có rồi (trùng %s): %s", b.Nhan, strings.Join(dn, ", "), p.moTa(b, d))
	}
	return err
}

func (p *phien) tao(bang string, moi Dong) (Dong, error) {
	b := bangTheoTen[bang]
	if b == nil {
		return nil, loiNhap("không có bảng %s", bang)
	}
	d := Dong{}
	for i := range b.Cot {
		c := &b.Cot[i]
		v, err := chuanHoa(c, moi[c.Ten])
		if err != nil {
			return nil, err
		}
		if v == nil && c.Mac != nil {
			v = c.Mac
		}
		d[c.Ten] = v
	}
	if bang == "hang_muc" {
		if g := giaiDoanTuMa(d.S("ma_con")); g != 0 {
			d["giai_doan"] = g
		}
		if d.I("thu_tu") == 0 {
			d["thu_tu"] = thuTuTuMa(d.S("ma_con"))
		}
		dongBoHangMuc(d, moi, p.hom)
	}
	if err := p.kiemTra(b, d); err != nil {
		return nil, err
	}
	ten, hoi, gt := []string{"sua_luc", "sua_boi"}, []string{"?", "?"}, []any{p.luc, p.ai.Ten}
	if s, ok := moi["sua_luc"].(string); ok && s != "" { // chỉ dùng khi nạp dữ liệu cũ
		gt[0] = s
	}
	for _, c := range b.Cot {
		ten, hoi, gt = append(ten, c.Ten), append(hoi, "?"), append(gt, d[c.Ten])
	}
	r, err := p.tx.Exec("INSERT INTO "+b.Ten+"("+strings.Join(ten, ",")+") VALUES("+strings.Join(hoi, ",")+")", gt...)
	if err != nil {
		return nil, p.loiGhi(b, d, err)
	}
	id, _ := r.LastInsertId()
	d["id"] = id
	sau := Dong{}
	for _, c := range b.Cot {
		if d[c.Ten] != nil {
			sau[c.Ten] = d[c.Ten]
		}
	}
	if _, err := p.ghiNhatKy("tao", b, d, nil, sau); err != nil {
		return nil, err
	}
	return p.lay(bang, id)
}

// "2.10" xếp sau "2.9"
func thuTuTuMa(ma string) int64 {
	n := int64(0)
	if i := strings.LastIndex(ma, "."); i >= 0 {
		fmt.Sscan(ma[i+1:], &n)
	}
	return n
}

func bang2(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	x, ok1 := soCua(a)
	y, ok2 := soCua(b)
	if ok1 && ok2 {
		return math.Abs(x-y) < 1e-9
	}
	return a == b
}
func soCua(v any) (float64, bool) {
	switch x := v.(type) {
	case int64:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// sua ghi các cột trong moi. cu là giá trị người sửa đang nhìn thấy; khác với
// giá trị trong máy chủ nghĩa là có người vừa sửa trước, trả LoiXungDot.
func (p *phien) sua(bang string, id int64, moi, cu Dong) (Dong, error) {
	b := bangTheoTen[bang]
	if b == nil {
		return nil, loiNhap("không có bảng %s", bang)
	}
	d, err := p.lay(bang, id)
	if err != nil {
		return nil, err
	}
	if d.I("xoa") != 0 {
		return nil, loiNhap("Bản ghi này đã bị xoá. Vào Nhật ký để khôi phục.")
	}
	doi, lech := Dong{}, []string{}
	for t, v := range moi {
		c := b.cot(t)
		if c == nil {
			return nil, loiNhap("không có cột %s", t)
		}
		x, err := chuanHoa(c, v)
		if err != nil {
			return nil, err
		}
		if bang2(x, d[t]) {
			continue
		}
		if vc, co := cu[t]; co {
			y, err := chuanHoa(c, vc)
			if err != nil || !bang2(y, d[t]) {
				lech = append(lech, t)
			}
		}
		doi[t] = x
	}
	if len(lech) > 0 {
		sort.Strings(lech)
		x := LoiXungDot{Truong: lech, HienTai: d, NguoiSua: d.S("sua_boi"), Luc: d.S("sua_luc")}
		return nil, x
	}
	if len(doi) == 0 {
		return d, nil
	}
	sauDu := Dong{}
	for t, v := range d {
		sauDu[t] = v
	}
	for t, v := range doi {
		sauDu[t] = v
	}
	if bang == "hang_muc" {
		dongBoHangMuc(sauDu, doi, p.hom)
	}
	return p.capNhat(b, d, sauDu, "sua")
}

func (p *phien) capNhat(b *Bang, truocDu, sauDu Dong, hd string) (Dong, error) {
	if err := p.kiemTra(b, sauDu); err != nil {
		return nil, err
	}
	truoc, sau := Dong{}, Dong{}
	dat, gt := []string{"sua_luc=?", "sua_boi=?"}, []any{p.luc, p.ai.Ten}
	for _, c := range b.Cot {
		if !bang2(truocDu[c.Ten], sauDu[c.Ten]) {
			truoc[c.Ten], sau[c.Ten] = truocDu[c.Ten], sauDu[c.Ten]
			dat, gt = append(dat, c.Ten+"=?"), append(gt, sauDu[c.Ten])
		}
	}
	if len(sau) == 0 {
		return truocDu, nil
	}
	id := truocDu.I("id")
	if _, err := p.tx.Exec("UPDATE "+b.Ten+" SET "+strings.Join(dat, ",")+" WHERE id=?", append(gt, id)...); err != nil {
		return nil, p.loiGhi(b, sauDu, err)
	}
	if _, err := p.ghiNhatKy(hd, b, sauDu, truoc, sau); err != nil {
		return nil, err
	}
	return p.lay(b.Ten, id)
}

// dongBoHangMuc giữ trạng thái, tiến độ và ngày hoàn thành khớp nhau.
// doi là các cột người dùng vừa nhập; cột họ tự nhập thì không đè.
func dongBoHangMuc(d, doi Dong, hom string) {
	if _, co := doi["trang_thai"]; !co || doi["trang_thai"] == nil {
		if doi["tien_do"] != nil && d.F("tien_do") > 0 && d.S("trang_thai") == TTChuaLam {
			d["trang_thai"] = TTDangLam
		}
		if doi["ngay_xong"] != nil && d.S("trang_thai") != TTXong {
			d["trang_thai"] = TTXong
		}
	}
	switch d.S("trang_thai") {
	case TTXong:
		d["tien_do"] = float64(100)
		_, tuNhap := doi["ngay_xong"]
		if _, vuaXong := doi["trang_thai"]; vuaXong && !tuNhap && !d.Co("ngay_xong") && hom != "" {
			d["ngay_xong"] = hom
		}
	case TTChuaLam, TTKhongAD:
		d["tien_do"] = float64(0)
		d["ngay_xong"] = nil
	default:
		d["ngay_xong"] = nil
	}
}

func (p *phien) xoa(bang string, id int64) error {
	b := bangTheoTen[bang]
	if b == nil {
		return loiNhap("không có bảng %s", bang)
	}
	d, err := p.lay(bang, id)
	if err != nil {
		return err
	}
	if d.I("xoa") != 0 {
		return nil
	}
	// Bản ghi đang được nơi khác dùng (không phải con của nó) thì không cho xoá.
	for _, x := range dsBang {
		for _, c := range x.Cot {
			if c.Noi != bang || c.Cha {
				continue
			}
			ds, err := docDong(p.tx, "SELECT * FROM "+x.Ten+" WHERE xoa=0 AND "+c.Ten+"=?", id)
			if err != nil {
				return err
			}
			for _, y := range ds {
				an, err := p.biAn(x, y)
				if err != nil {
					return err
				}
				if !an {
					return loiNhap("Chưa xoá được: đang có %s dùng %s này (%s)", strings.ToLower(x.Nhan), strings.ToLower(b.Nhan), p.moTa(x, y))
				}
			}
		}
	}
	if _, err := p.tx.Exec("UPDATE "+bang+" SET xoa=1, sua_luc=?, sua_boi=? WHERE id=?", p.luc, p.ai.Ten, id); err != nil {
		return err
	}
	truoc := Dong{}
	for _, c := range b.Cot {
		if d[c.Ten] != nil {
			truoc[c.Ten] = d[c.Ten]
		}
	}
	_, err = p.ghiNhatKy("xoa", b, d, truoc, nil)
	return err
}

// biAn: bản ghi nằm dưới một bản ghi cha đã xoá.
func (p *phien) biAn(b *Bang, d Dong) (bool, error) {
	for _, c := range b.Cot {
		if !c.Cha || !d.Co(c.Ten) {
			continue
		}
		cha, err := p.lay(c.Noi, d.I(c.Ten))
		if err != nil {
			return false, err
		}
		if cha.I("xoa") != 0 {
			return true, nil
		}
		if an, err := p.biAn(bangTheoTen[c.Noi], cha); an || err != nil {
			return an, err
		}
	}
	return false, nil
}

func (p *phien) hoiSinh(b *Bang, d Dong) error {
	if err := p.kiemTra(b, d); err != nil {
		return err
	}
	if _, err := p.tx.Exec("UPDATE "+b.Ten+" SET xoa=0, sua_luc=?, sua_boi=? WHERE id=?", p.luc, p.ai.Ten, d.I("id")); err != nil {
		return p.loiGhi(b, d, err)
	}
	_, err := p.ghiNhatKy("khoi_phuc", b, d, nil, nil)
	return err
}

// hoanTac đảo ngược một dòng nhật ký.
func (p *phien) hoanTac(nkID int64) error {
	ds, err := docDong(p.tx, "SELECT * FROM nhat_ky WHERE id=?", nkID)
	if err != nil {
		return err
	}
	if len(ds) == 0 {
		return errKhongCo
	}
	n := ds[0]
	if n.Co("hoan_tac_boi") {
		return loiNhap("Thao tác này đã được hoàn tác rồi")
	}
	b := bangTheoTen[n.S("bang")]
	if b == nil {
		return errKhongCo
	}
	id := n.I("ban_ghi_id")
	d, err := p.lay(b.Ten, id)
	if err != nil {
		return err
	}
	switch n.S("hanh_dong") {
	case "tao", "khoi_phuc":
		if err := p.xoa(b.Ten, id); err != nil {
			return err
		}
	case "xoa":
		if d.I("xoa") == 0 {
			return loiNhap("Bản ghi này đã được khôi phục rồi")
		}
		if err := p.hoiSinh(b, d); err != nil {
			return err
		}
	case "sua", "hoan_tac":
		if d.I("xoa") != 0 {
			return loiNhap("Bản ghi này đang ở trạng thái đã xoá, hãy khôi phục trước")
		}
		truoc, sau := docJSON(b, n.S("truoc")), docJSON(b, n.S("sau"))
		moi := Dong{}
		for t, v := range d {
			moi[t] = v
		}
		for t := range sau {
			if !bang2(d[t], sau[t]) {
				return loiNhap("Không hoàn tác được: “%s” đã được sửa tiếp sau đó", b.cot(t).Nhan)
			}
			moi[t] = truoc[t]
		}
		if _, err := p.capNhat(b, d, moi, "hoan_tac"); err != nil {
			return err
		}
	default:
		return loiNhap("Thao tác này không hoàn tác được")
	}
	_, err = p.tx.Exec("UPDATE nhat_ky SET hoan_tac_boi=(SELECT MAX(id) FROM nhat_ky) WHERE id=?", nkID)
	return err
}

func docJSON(b *Bang, s string) Dong {
	raw := map[string]any{}
	json.Unmarshal([]byte(s), &raw)
	d := Dong{}
	for t, v := range raw {
		if c := b.cot(t); c != nil {
			d[t], _ = chuanHoa(c, v)
		}
	}
	return d
}

func (p *phien) hoanTacLo(lo string) (int, error) {
	ds, err := docDong(p.tx, "SELECT id FROM nhat_ky WHERE lo=? AND hoan_tac_boi IS NULL ORDER BY id DESC", lo)
	if err != nil {
		return 0, err
	}
	for _, d := range ds {
		if err := p.hoanTac(d.I("id")); err != nil {
			return 0, err
		}
	}
	return len(ds), nil
}

type LocNhatKy struct {
	DuAn, Truoc, BanGhi int64
	Bang, HanhDong, Tim string
}

func (k *Kho) NhatKy(l LocNhatKy) ([]Dong, error) {
	dk, gt := []string{"1=1"}, []any{}
	them := func(s string, v ...any) { dk, gt = append(dk, s), append(gt, v...) }
	if l.DuAn > 0 {
		them("du_an_id=?", l.DuAn)
	}
	if l.Truoc > 0 {
		them("id<?", l.Truoc)
	}
	if l.Bang != "" {
		them("bang=?", l.Bang)
	}
	if l.BanGhi > 0 {
		them("ban_ghi_id=?", l.BanGhi)
	}
	if l.HanhDong != "" {
		them("hanh_dong=?", l.HanhDong)
	}
	if l.Tim != "" {
		them("(instr(lower(coalesce(mo_ta,'')),lower(?))>0 OR instr(lower(coalesce(ai,'')),lower(?))>0)", l.Tim, l.Tim)
	}
	return docDong(k.db, "SELECT * FROM nhat_ky WHERE "+strings.Join(dk, " AND ")+" ORDER BY id DESC LIMIT 200", gt...)
}

// SaoLuu ghi một bản sao nhất quán của tệp dữ liệu, dùng được khi đang chạy.
func (k *Kho) SaoLuu(dich string) error {
	if err := os.MkdirAll(filepath.Dir(dich), 0o755); err != nil {
		return err
	}
	tam := dich + ".tam"
	os.Remove(tam)
	if _, err := k.db.Exec("VACUUM INTO ?", tam); err != nil {
		return err
	}
	return os.Rename(tam, dich)
}

const giuSaoLuu = 30

func (k *Kho) thuMucSaoLuu() string { return filepath.Join(filepath.Dir(k.tep), "sao-luu") }

// SaoLuuNgay tạo bản sao của hôm nay nếu chưa có và bỏ bớt bản quá cũ.
func (k *Kho) SaoLuuNgay() error {
	dich := filepath.Join(k.thuMucSaoLuu(), "qlda-"+k.gio().Format("2006-01-02")+".db")
	if _, err := os.Stat(dich); err == nil {
		return nil
	}
	if err := k.SaoLuu(dich); err != nil {
		return err
	}
	ds, _ := filepath.Glob(filepath.Join(k.thuMucSaoLuu(), "qlda-????-??-??.db"))
	sort.Strings(ds)
	for len(ds) > giuSaoLuu {
		os.Remove(ds[0])
		ds = ds[1:]
	}
	return nil
}
