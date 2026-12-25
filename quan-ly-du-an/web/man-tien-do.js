// Các màn hình về tiến độ: Tổng quan, Dự án, Chi tiết dự án, Gantt, Đôn đốc.
import { S, h, s, so, tien, tienGon, donViTen, pt, tyLe, ngay, gio, cong, nhanTT, thanhTD, o, oBang, cotMeta, moForm, ghiXoa, ghiSua, taiLai, goi, canTen, baoLoi, duAnLoc, thanhLoc, chiu, cap, chep, khongDau, tenNoi, goiY, bao } from './nen.js';
import { pheuVon, thanhDanhGia, thangVon, bangThang } from './bieu-do.js';
import { bangHopDong, dongKeHoach } from './man-von.js';

const the = (tieu, nut, ...than) => h('section', { class: 'the' }, h('div', { class: 'dau-the' }, h('h2', null, tieu), h('span', { class: 'day' }), nut), than);
const tenDA = d => h('a', { href: '#du-an/' + d.id }, d.ten);
let veLai; export const datVe2 = f => { veLai = f; };

// ================= Tổng quan
const TQ = { luyKe: false, bang: false };
export function tongQuan() {
  const t = S.tinh, v = t.tong.von, dg = t.danh_gia;
  const kpi = (nhan, tri, phu, den) => h(den ? 'a' : 'div', { class: 'the', href: den, style: den ? { color: 'inherit', textDecoration: 'none' } : null }, h('div', { class: 'nhan' }, nhan), h('div', { class: 'tri' }, tri), h('div', { class: 'phu' }, phu));
  const cham = (dg['Chậm tiến độ'] || 0) + (dg['Có nguy cơ chậm'] || 0);
  if (!t.tong.so_du_an) return h('div', { class: 'the' }, h('h2', null, 'Chưa có dự án nào' + (S.nam ? ' trong năm ' + S.nam : '')), h('p', { class: 'mo' }, 'Vào màn hình Dự án để thêm từng dự án hoặc nạp từ tệp Excel “Cây dự án”.'), h('p', null, h('a', { href: '#du-an' }, 'Mở màn hình Dự án')));
  const cbVon = [...t.canh_bao, ...S.bang.du_an.flatMap(d => t.du_an[d.id].trong_nam ? t.du_an[d.id].canh_bao.filter(c => c.muc === 'do').map(c => ({ ...c, da: d })) : [])];
  const can = t.don_doc.filter(d => d.nhom === 'vuong' || d.nhom === 'viec' && d.so_ngay > 0);
  return [
    h('div', { class: 'hang' }, h('h1', null, 'Tổng quan ' + (S.nam ? 'năm ' + S.nam : 'mọi năm')), h('span', { class: 'mo' }, 'Tính đến ' + ngay(t.hom_nay)), h('span', { class: 'day' }), h('button', { class: 'nut', onclick: () => print() }, 'In')),
    h('div', { class: 'luoi kpi' },
      kpi('Dự án', so(t.tong.so_du_an), so(t.tong.hoan_thanh) + ' đã hoàn thành', '#du-an'),
      kpi('Tiến độ bình quân', pt(t.tong.tien_do), 'đến nghiệm thu, không gồm quyết toán'),
      kpi('Chậm hoặc có nguy cơ', so(cham), pt(tyLe(cham, t.tong.so_du_an)) + ' số dự án', '#du-an'),
      kpi('Hạng mục quá hạn', so(t.qua_han), `${so(t.sap_han)} sắp đến hạn · ${so(t.vuong)} vướng mắc`, '#don-doc'),
      kpi('Vốn được giao', tienGon(t.tong.giao), t.tong.chua_giao ? 'chưa nhập đủ các đợt giao' : 'đã phân bổ ' + pt(tyLe(v.phan_bo, t.tong.giao)), '#von/giao'),
      kpi('Đã thanh toán', tienGon(v.thanh_toan), pt(tyLe(v.thanh_toan, v.phan_bo)) + ' vốn phân bổ', '#von')),
    h('div', { class: 'luoi hai' },
      the('Vốn đi tới đâu', h('a', { href: '#von', class: 'nho' }, 'Từng dự án'), pheuVon([['Vốn được giao', t.tong.giao, v.phan_bo], ['Đã phân bổ', v.phan_bo], ['Đã ký hợp đồng', v.hop_dong, v.phan_bo], ['Giá trị hoàn thành', v.hoan_thanh, v.phan_bo], ['Đã thanh toán', v.thanh_toan, v.phan_bo]])),
      the('Đánh giá tiến độ', null, thanhDanhGia(dg, x => { S.loc = { ct: '', pt: '', dg: x }; }), h('div', { style: { height: '14px' } }),
        cbVon.length ? [h('h2', null, 'Cảnh báo về vốn'), cbVon.slice(0, 6).map(c => h('div', { class: 'bao ' + c.muc }, h('i', { 'aria-hidden': 'true' }, c.muc === 'do' ? '!' : '▲'), h('span', null, c.da && [tenDA(c.da), ': '], c.chu))), cbVon.length > 6 && h('a', { href: '#von', class: 'nho' }, `và ${cbVon.length - 6} cảnh báo khác`)] : h('p', { class: 'mo' }, 'Không có cảnh báo về vốn.'))),
    h('div', { class: 'luoi hai' },
      the('Giá trị hoàn thành theo tháng', h('div', { class: 'nhom-nut khong-in' }, [['Từng tháng', !TQ.luyKe && !TQ.bang, false, false], ['Luỹ kế', TQ.luyKe && !TQ.bang, true, false], ['Bảng số', TQ.bang, false, true]].map(([x, chon, lk, b]) => h('button', { 'aria-pressed': String(chon), onclick: () => { TQ.luyKe = lk; TQ.bang = b; veLai(); } }, x))),
        TQ.bang ? bangThang(t.thang) : thangVon(t.thang, TQ.luyKe)),
      the('Cần lãnh đạo chỉ đạo', h('a', { href: '#don-doc', class: 'nho' }, 'Danh sách đôn đốc'), can.length ? h('table', null, h('tbody', null, can.slice(0, 8).map(d => h('tr', null,
        h('td', null, d.nhom === 'vuong' ? nhanTT('Vướng mắc') : h('span', { class: 'tt do' }, h('i', null, '!'), 'Việc quá hạn')),
        h('td', null, d.du_an_id ? tenDA(S.idx.du_an.get(d.du_an_id)) : null, h('div', null, d.ten), d.ghi_chu && h('div', { class: 'mo nho gon', title: d.ghi_chu }, d.ghi_chu)),
        h('td', { class: 'khong-ngat' }, d.phu_trach)))), can.length > 8 && h('tfoot', null, h('tr', null, h('td', { colspan: 3, class: 'mo' }, `và ${can.length - 8} việc khác`)))) : h('p', { class: 'mo' }, 'Không có hạng mục vướng mắc hay việc giao quá hạn.'))),
    the('Theo chương trình', h('span', { class: 'mo nho' }, donViTen()), h('div', { class: 'cuon' }, h('table', null,
      h('thead', null, h('tr', null, ['Chương trình', 'Dự án', 'Tiến độ bình quân', 'Vốn phân bổ', 'Hợp đồng', 'Hoàn thành', 'Đã thanh toán', 'Thanh toán/vốn'].map((x, i) => h('th', { class: i && i !== 2 ? 'so' : '' }, x)))),
      h('tbody', null, S.bang.chuong_trinh.filter(c => t.chuong_trinh[c.id].so_du_an).map(c => { const g = t.chuong_trinh[c.id]; return h('tr', { class: 'dong' },
        h('td', null, h('a', { href: '#du-an', onclick: () => { S.loc = { ct: c.id, pt: '', dg: '' }; } }, c.ma + ' · ' + c.ten)), h('td', { class: 'so' }, `${g.hoan_thanh}/${g.so_du_an}`), h('td', null, thanhTD(g.tien_do)),
        ['phan_bo', 'hop_dong', 'hoan_thanh', 'thanh_toan'].map(k => h('td', { class: 'so' }, tien(g.von[k]))), h('td', { class: 'so' }, pt(tyLe(g.von.thanh_toan, g.von.phan_bo)))); })),
      h('tfoot', null, h('tr', null, h('td', null, 'Cộng'), h('td', { class: 'so' }, `${t.tong.hoan_thanh}/${t.tong.so_du_an}`), h('td', null, thanhTD(t.tong.tien_do)), ['phan_bo', 'hop_dong', 'hoan_thanh', 'thanh_toan'].map(k => h('td', { class: 'so' }, tien(v[k]))), h('td', { class: 'so' }, pt(tyLe(v.thanh_toan, v.phan_bo)))))))),
  ];
}

// ================= Dự án (cây)
const hanO = (d, x) => o('hang_muc', d, 'han', { lop: 'khong-ngat', hien: d.han && h('span', { class: x.tre ? 'tre' : '', title: x.tre ? `Quá hạn ${x.tre} ngày` : x.con != null ? `Còn ${x.con} ngày` : '' }, ngay(d.han), x.tre > 0 && ` (−${x.tre})`) });
// Ô đánh giá: hiện mức đang áp dụng; bấm vào để chọn Tự động hoặc chọn tay.
const oDanhGia = (d, x, day) => o('du_an', d, 'danh_gia', { hien: h('span', { title: x.tu_dong ? 'Tự đánh giá. ' + x.ly_do : 'Chọn tay' }, nhanTT(x.danh_gia), day ? h('div', { class: 'mo nho' }, x.tu_dong ? 'Tự đánh giá: ' + x.ly_do : 'Chọn tay. Chọn “Tự động” để chương trình tự đánh giá.') : !x.tu_dong && h('div', { class: 'mo nho' }, 'chọn tay')) });
const coHM = d => S.bang.hang_muc.filter(x => x.du_an_id === d.id);

export function themDuAn() {
  moForm('du_an', { nam: S.nam || +S.tinh.hom_nay.slice(0, 4), chuong_trinh_id: +S.loc.ct || null }, {
    tieuDe: 'Thêm dự án', chu: 'Chọn loại dự án và nhập ngày bắt đầu hoặc hạn PAC: chương trình tự tạo các hạng mục, gói thầu và tính hạn theo mẫu.',
    gui: async v => { const r = await goi('POST', '/api/tao-du-an', v); await taiLai(); location.hash = '#du-an/' + r.id; return r; },
  });
}
const moGon = (khoa, ...x) => h('button', { class: 'mo-dong', 'aria-expanded': String(S.mo.has(khoa)), 'aria-label': 'Mở hoặc gọn', onclick: e => { e.stopPropagation(); S.mo.has(khoa) ? S.mo.delete(khoa) : S.mo.add(khoa); veLai(); } }, S.mo.has(khoa) ? '▾' : '▸', x);

export function duAn(napExcel) {
  const ds = duAnLoc(), t = S.tinh, hang = [];
  const hmTheo = Map.groupBy ? Map.groupBy(S.bang.hang_muc, x => x.du_an_id) : S.bang.hang_muc.reduce((m, x) => m.set(x.du_an_id, [...(m.get(x.du_an_id) || []), x]), new Map());
  for (const c of S.bang.chuong_trinh) {
    const con = ds.filter(d => d.chuong_trinh_id === c.id);
    if (!con.length) continue;
    const gon = 'ct' + c.id; // chương trình mặc định mở, nên khoá có mặt nghĩa là đang gọn
    hang.push(h('tr', { class: 'ct' }, h('td', { class: 'co-dinh thut1' }, h('button', { class: 'mo-dong', 'aria-label': 'Mở hoặc gọn', onclick: () => { S.mo.has(gon) ? S.mo.delete(gon) : S.mo.add(gon); veLai(); } }, S.mo.has(gon) ? '▸' : '▾'), c.ma + ' · ' + c.ten),
      h('td', null, `${con.filter(d => t.du_an[d.id].danh_gia === 'Hoàn thành').length}/${con.length} xong`), h('td', null, thanhTD(cong(con, d => t.du_an[d.id].tien_do) / con.length)), h('td'), h('td'), h('td'), h('td'), h('td', { class: 'so' }, tien(cong(con, d => t.du_an[d.id].nam.phan_bo))), h('td', { class: 'so' }, tien(cong(con, d => t.du_an[d.id].nam.thanh_toan))), h('td'), h('td')));
    if (S.mo.has(gon)) continue;
    for (const d of con) {
      const x = t.du_an[d.id], k = 'da' + d.id;
      hang.push(h('tr', { class: 'da' },
        h('td', { class: 'co-dinh ten-cot thut2' }, moGon(k), h('span', { class: 'mo nho' }, d.ma), h('br'), tenDA(d)),
        oDanhGia(d, x), h('td', null, thanhTD(x.tien_do)), h('td', null, nhanTT((x.giai_doan.find(g => g.so === 3) || {}).trang_thai)),
        h('td', { class: 'dai' }, h('div', { class: 'gon', title: x.dang_o }, x.dang_o), (x.vuong > 0 || x.qua_han > 0) && h('div', { class: 'tre nho' }, [x.vuong && `${x.vuong} vướng mắc`, x.qua_han && `${x.qua_han} quá hạn`].filter(Boolean).join(' · '))),
        o('du_an', d, 'phu_trach', { lop: 'khong-ngat' }), o('du_an', d, 'han_pac'), h('td', { class: 'so' }, h('a', { href: '#du-an/' + d.id }, tien(x.nam.phan_bo))), h('td', { class: 'so' }, tien(x.nam.thanh_toan)),
        o('du_an', d, 'ghi_chu'), h('td', { class: 'khong-ngat mo nho' }, ngay(x.cap_nhat))));
      if (!S.mo.has(k)) continue;
      for (const g of x.giai_doan) {
        hang.push(h('tr', { class: 'gd' }, h('td', { class: 'co-dinh thut2' }, `${g.so}. ${g.ten}`), h('td', null, nhanTT(g.trang_thai)), h('td', null, thanhTD(g.tien_do)), h('td', { colspan: 8 }, `${g.xong}/${g.tong} mục xong`)));
        for (const m of hmTheo.get(d.id) || []) if (m.giai_doan === g.so) {
          const y = t.hang_muc[m.id];
          hang.push(h('tr', { class: 'hm' }, h('td', { class: 'co-dinh ten-cot thut3' }, h('span', { class: 'mo' }, m.ma_con + ' '), m.ten, m.cap === 'Gói thầu' && h('span', { class: 'mo nho' }, ' · gói thầu')),
            o('hang_muc', m, 'trang_thai'), o('hang_muc', m, 'tien_do', { hien: m.trang_thai === 'Không áp dụng' ? '' : thanhTD(m.tien_do) }), h('td'), o('hang_muc', m, 'nha_thau', { lop: 'dai' }), o('hang_muc', m, 'phu_trach'), hanO(m, y), h('td'), h('td'), o('hang_muc', m, 'ghi_chu'), h('td', { class: 'khong-ngat mo nho' }, ngay(m.sua_luc))));
        }
      }
    }
  }
  const tatCa = ds.every(d => S.mo.has('da' + d.id)) && ds.length;
  return [
    h('div', { class: 'hang' }, h('h1', null, 'Dự án'), thanhLoc(), h('span', { class: 'mo' }, so(ds.length) + ' dự án'), h('span', { class: 'day' }),
      h('button', { class: 'nut', onclick: () => { for (const d of ds) tatCa ? S.mo.delete('da' + d.id) : S.mo.add('da' + d.id); veLai(); } }, tatCa ? 'Gọn lại' : 'Mở hết'),
      h('button', { class: 'nut', onclick: napExcel }, 'Nạp Excel'), h('a', { class: 'nut', href: '/api/xuat.xlsx?nam=' + (S.nam || 0) }, 'Xuất Excel'), h('button', { class: 'nut chinh', onclick: themDuAn }, 'Thêm dự án')),
    h('div', { class: 'cuon cao' }, h('table', null,
      h('thead', null, h('tr', null, h('th', { class: 'co-dinh' }, 'Dự án / hạng mục'), h('th', null, 'Trạng thái'), h('th', { title: 'Tính đến nghiệm thu PAC, không gồm quyết toán' }, 'Tiến độ'), h('th', null, 'Quyết toán'), h('th', null, 'Đang ở / nhà thầu'), h('th', null, 'Phụ trách'), h('th', null, 'Hạn'), h('th', { class: 'so' }, 'Vốn'), h('th', { class: 'so' }, 'Đã thanh toán'), h('th', null, 'Ghi chú, vướng mắc'), h('th', null, 'Cập nhật'))),
      h('tbody', null, hang.length ? hang : h('tr', null, h('td', { colspan: 11, class: 'mo' }, S.bang.du_an.length ? 'Không có dự án nào khớp bộ lọc, ô tìm kiếm hoặc năm đang chọn.' : 'Chưa có dự án nào. Bấm Thêm dự án, hoặc Nạp Excel với tệp có trang “Cây dự án”.'))))),
    h('p', { class: 'mo nho', style: { marginTop: '8px' } }, `Bấm vào ô để sửa. Enter lưu, Tab lưu và sang ô kế, Esc bỏ. Tiền tính bằng ${donViTen()}.`),
  ];
}

// ================= Chi tiết một dự án
export function chiTiet(id) {
  const d = S.idx.du_an.get(id);
  if (!d) return h('div', { class: 'the' }, h('h2', null, 'Không có dự án này'), h('p', { class: 'mo' }, 'Có thể dự án đã bị xoá. Xem màn hình Nhật ký để khôi phục.'), h('a', { href: '#du-an' }, 'Về danh sách dự án'));
  const x = S.tinh.du_an[id], v = x.luy_ke, hm = coHM(d);
  const hangTT = ten => h('tr', null, h('th', null, cotMeta('du_an', ten).nhan), ten === 'danh_gia' ? oDanhGia(d, x, true) : o('du_an', d, ten));
  const kpi = (n, t, p) => h('div', { class: 'the' }, h('div', { class: 'nhan' }, n), h('div', { class: 'tri' }, t), h('div', { class: 'phu' }, p));
  const pb = S.bang.phan_bo.filter(p => p.du_an_id === id), viec = S.bang.viec.filter(w => w.du_an_id === id);
  const nk = h('div', { class: 'mo' }, 'Đang tải…');
  goi('GET', '/api/nhat-ky?du_an=' + id).then(r => nk.replaceChildren(bangNhatKy(r.slice(0, 30), true))).catch(baoLoi);
  const themHM = () => {
    const co = new Set(hm.map(m => m.ma_con)); let n = 1; while (co.has('2.' + n) || n === 9) n++;
    moForm('hang_muc', { du_an_id: id, ma_con: '2.' + n, giai_doan: 2, cap: 'Gói thầu', phu_trach: d.phu_trach }, { tieuDe: 'Thêm hạng mục, gói thầu', an: ['du_an_id', 'thu_tu', 'giai_doan', 'ngay_ban_giao', 'ho_so_thieu', 'kl_thuc_hien', 'ngay_xong'], chu: 'Mã con bắt đầu bằng số giai đoạn: 1 chuẩn bị, 2 thực hiện, 3 kết thúc đầu tư.' });
  };
  return [
    h('div', { class: 'hang' }, h('a', { href: '#du-an' }, '← Dự án'), h('span', { class: 'mo' }, d.ma), h('h1', null, d.ten), nhanTT(x.danh_gia), h('span', { class: 'day' }),
      h('button', { class: 'nut', onclick: () => print() }, 'In'), h('button', { class: 'nut', onclick: () => moForm('du_an', d) }, 'Sửa thông tin')),
    x.canh_bao.length > 0 && h('div', { class: 'the the-bao ' + (x.canh_bao.some(c => c.muc === 'do') ? 'do' : ''), style: { marginBottom: '14px' } }, x.canh_bao.map(bao)),
    h('div', { class: 'luoi kpi' }, kpi('Tiến độ', pt(x.tien_do), `${x.xong}/${x.tong} mục xong đến nghiệm thu · ${x.dang_o}`), kpi('Vốn phân bổ', tienGon(v.phan_bo), d.tmdt ? 'TMĐT ' + tienGon(d.tmdt) : 'chưa nhập TMĐT'), kpi('Hợp đồng đã ký', tienGon(v.hop_dong), pt(tyLe(v.hop_dong, v.phan_bo)) + ' vốn'), kpi('Giá trị hoàn thành', tienGon(v.hoan_thanh), 'kế hoạch ' + tienGon(v.ke_hoach)), kpi('Đã thanh toán', tienGon(v.thanh_toan), x.tam_ung ? 'gồm tạm ứng ' + tienGon(x.tam_ung) : pt(tyLe(v.thanh_toan, v.phan_bo)) + ' vốn')),
    h('div', { class: 'the', style: { marginBottom: '14px' } }, h('div', { class: 'thong-tin' },
      h('table', null, h('tbody', null, ['danh_gia', 'phu_trach', 'chuong_trinh_id', 'loai_id'].map(hangTT))), h('table', null, h('tbody', null, ['nam', 'ngay_bat_dau', 'han_pac', 'tmdt'].map(hangTT))), h('table', null, h('tbody', null, ['ten_day_du', 'ghi_chu'].map(hangTT))))),
    the('Hạng mục và gói thầu', [h('a', { href: '#gantt', onclick: () => { S.tim = d.ma; S.mo.add('g' + id); }, class: 'nho' }, 'Xem Gantt'), h('button', { class: 'nut be', onclick: themHM }, 'Thêm')],
      h('div', { class: 'cuon' }, h('table', null, h('thead', null, h('tr', null, ['Mã', 'Tên', 'Trạng thái', 'Tiến độ', 'Phụ trách', 'Bắt đầu', 'Hạn', 'Hoàn thành', 'Nhà thầu/văn bản', 'KL kế hoạch', 'KL thực hiện', 'ĐVT', 'Hồ sơ còn thiếu', 'Giao kế toán', 'Ghi chú', ''].map(t => h('th', { class: t.startsWith('KL') ? 'so' : '' }, t)))),
        h('tbody', null, x.giai_doan.map(g => [h('tr', { class: 'gd' }, h('td', { colspan: 2 }, `${g.so}. ${g.ten}`), h('td', null, nhanTT(g.trang_thai)), h('td', null, thanhTD(g.tien_do)), h('td', { colspan: 12 })),
          hm.filter(m => m.giai_doan === g.so).map(m => h('tr', { class: 'hm' }, o('hang_muc', m, 'ma_con'), o('hang_muc', m, 'ten', { lop: 'ten-cot' }), o('hang_muc', m, 'trang_thai'), o('hang_muc', m, 'tien_do', { hien: thanhTD(m.tien_do) }), o('hang_muc', m, 'phu_trach', { lop: 'khong-ngat' }), o('hang_muc', m, 'ngay_bat_dau'), hanO(m, S.tinh.hang_muc[m.id]), o('hang_muc', m, 'ngay_xong'), o('hang_muc', m, 'nha_thau', { lop: 'dai' }), o('hang_muc', m, 'kl_ke_hoach'), o('hang_muc', m, 'kl_thuc_hien'), o('hang_muc', m, 'don_vi'), o('hang_muc', m, 'ho_so_thieu'), o('hang_muc', m, 'ngay_ban_giao'), o('hang_muc', m, 'ghi_chu'),
            h('td', null, h('button', { class: 'bieu-tuong khong-in', title: 'Xoá', 'aria-label': 'Xoá ' + m.ten, onclick: () => ghiXoa('hang_muc', m, m.ten) }, '✕'))))]), !hm.length && h('tr', null, h('td', { colspan: 16, class: 'mo' }, 'Chưa có hạng mục.')))))),
    h('div', { class: 'luoi', style: { marginTop: '14px' } },
      the('Vốn phân bổ', [h('span', { class: 'mo nho' }, donViTen()), h('button', { class: 'nut be', onclick: () => moForm('phan_bo', { du_an_id: id, nguon_id: x.nguon_id || null }, { an: ['du_an_id'], chu: 'Điều chỉnh giảm thì nhập số âm.' }) }, 'Thêm')], pb.length ? h('table', null, h('thead', null, h('tr', null, h('th', null, 'Đợt giao vốn'), h('th', null, 'Nguồn vốn'), h('th', { class: 'so' }, 'Số tiền'), h('th', null, 'Ghi chú'), h('th'))), h('tbody', null, pb.map(p => h('tr', { class: 'dong' }, o('phan_bo', p, 'quyet_dinh_id'), o('phan_bo', p, 'nguon_id'), o('phan_bo', p, 'so_tien'), o('phan_bo', p, 'ghi_chu'), h('td', null, h('button', { class: 'bieu-tuong khong-in', title: 'Xoá', 'aria-label': 'Xoá', onclick: () => ghiXoa('phan_bo', p, tenNoi('quyet_dinh_von', p.quyet_dinh_id) + ': ' + tienGon(p.so_tien)) }, '✕'))))), h('tfoot', null, h('tr', { class: 'dam' }, h('td', { colspan: 2 }, 'Cộng'), h('td', { class: 'so' }, tien(v.phan_bo)), h('td', { colspan: 2 })))) : h('p', { class: 'mo' }, 'Chưa phân bổ vốn.')),
      the('Hợp đồng và thanh toán', [h('button', { class: 'nut be', onclick: () => moForm('hop_dong', { du_an_id: id }, { an: ['du_an_id'] }) }, 'Thêm hợp đồng'), h('button', { class: 'nut be', onclick: () => moForm('thanh_toan', { du_an_id: id }, { an: ['du_an_id'] }) }, 'Thêm thanh toán')], bangHopDong(S.bang.hop_dong.filter(y => y.du_an_id === id), S.bang.thanh_toan.filter(y => y.du_an_id === id), false)),
      the('Giá trị hoàn thành theo tháng' + (S.nam ? ' năm ' + S.nam : ''), h('span', { class: 'mo nho' }, donViTen()), S.nam ? dongKeHoach(d) : h('p', { class: 'mo' }, 'Chọn một năm ở góc trên để nhập.')),
      the('Việc lãnh đạo giao', h('button', { class: 'nut be', onclick: () => moForm('viec', { du_an_id: id, phu_trach: d.phu_trach, ngay_giao: S.tinh.hom_nay }) }, 'Thêm'), viec.length ? bangViec(viec, false) : h('p', { class: 'mo' }, 'Không có.')),
      the('Nhật ký thay đổi', null, nk)),
  ];
}

// ================= Gantt
const G = { px: 3 };
const NGAY = 864e5, dl = x => Date.parse(x + 'T00:00:00Z');
export function gantt() {
  const ds = duAnLoc().filter(d => S.tinh.du_an[d.id].ket_thuc || d.han_pac), t = S.tinh, dong = [];
  for (const c of S.bang.chuong_trinh) {
    const con = ds.filter(d => d.chuong_trinh_id === c.id);
    if (!con.length) continue;
    dong.push({ ct: c });
    for (const d of con) { dong.push({ d }); if (S.mo.has('g' + d.id)) for (const m of coHM(d)) if (m.trang_thai !== 'Không áp dụng') dong.push({ m, d }); }
  }
  const dau = [h('div', { class: 'hang' }, h('h1', null, 'Biểu đồ Gantt'), thanhLoc(), h('span', { class: 'day' }),
    h('div', { class: 'nhom-nut' }, [['Năm', 1.6], ['Quý', 3], ['Tháng', 7], ['Tuần', 16]].map(([x, p]) => h('button', { 'aria-pressed': String(G.px === p), onclick: () => { G.px = p; G.cuon = true; veLai(); } }, x)))),
  h('div', { class: 'chu-giai', style: { marginBottom: '8px' } }, [['tot', 'Xong'], ['s1', 'Đang làm, phần đã làm'], ['dem', 'Còn lại'], ['do', 'Vướng mắc; vạch mảnh là số ngày quá hạn']].map(([m, x]) => h('span', null, h('i', { style: { background: `var(--${m})` } }), x)), h('span', null, '◆ Hạn nghiệm thu PAC'))];
  if (!dong.length) return [dau, h('div', { class: 'the mo' }, 'Không có dự án nào có ngày bắt đầu hoặc hạn để vẽ.')];
  const moc = [dl(t.hom_nay)];
  for (const { d, m } of dong) if (d && !m) { const x = t.du_an[d.id]; for (const y of [x.bat_dau, x.ket_thuc, d.han_pac]) if (y) moc.push(dl(y)); }
  moc.push(dl(t.hom_nay) + 260 / G.px * NGAY); // chừa chỗ bên phải ngày hôm nay
  const a = new Date(Math.min(...moc)), b = new Date(Math.max(...moc));
  const tu = Date.UTC(a.getUTCFullYear(), a.getUTCMonth(), 1), den = Date.UTC(b.getUTCFullYear(), b.getUTCMonth() + 1, 1);
  const px = G.px, X = z => (z - tu) / NGAY * px, W = X(den), hh = 30, H = dong.length * hh, moc0 = [];
  const tieu = s('svg', { width: W, height: 44, class: 'g-hinh' }), than = s('svg', { width: W, height: H });
  for (let z = tu, i = 0; z < den; i++) {
    const n = new Date(z), sau = Date.UTC(n.getUTCFullYear(), n.getUTCMonth() + 1, 1), rong = X(sau) - X(z);
    if (i % 2) than.append(s('rect', { class: 'g-soc', x: X(z), y: 0, width: rong, height: H }));
    if (n.getUTCMonth() === 0 || i === 0) moc0.push(X(z)), tieu.append(s('text', { x: X(z) + 5, y: 16, class: 'dam' }, 'Năm ' + n.getUTCFullYear()));
    tieu.append(s('line', { x1: X(z), x2: X(z), y1: 24, y2: 44, stroke: 'var(--vien)' }), s('text', { x: X(z) + 5, y: 38 }, rong > 60 ? 'Tháng ' + (n.getUTCMonth() + 1) : 'T' + (n.getUTCMonth() + 1)));
    if (px >= 7) for (let w = z + ((8 - n.getUTCDay()) % 7) * NGAY; w < sau; w += 7 * NGAY) { than.append(s('line', { x1: X(w), x2: X(w), y1: 0, y2: H, stroke: 'var(--luoi)' })); if (px >= 16) tieu.append(s('text', { x: X(w) + 3, y: 38, opacity: new Date(w).getUTCDate() < 6 ? 0 : 1 }, String(new Date(w).getUTCDate()))); }
    z = sau;
  }
  const ten = [], nay = X(dl(t.hom_nay));
  dong.forEach(({ ct, d, m }, i) => {
    const y = i * hh; than.append(s('line', { x1: 0, x2: W, y1: y + hh - .5, y2: y + hh - .5, stroke: 'var(--luoi)' }));
    if (ct) { ten.push(h('div', { class: 'g-ten dam', style: { background: 'var(--mat2)' } }, h('span', { class: 't' }, ct.ma + ' · ' + ct.ten))); return; }
    const x = t.du_an[d.id];
    if (!m) {
      ten.push(h('div', { class: 'g-ten', title: d.ma + ' · ' + d.ten }, h('button', { class: 'mo-dong', style: { margin: 0 }, 'aria-label': 'Mở hoặc gọn hạng mục', onclick: () => { const k = 'g' + d.id; S.mo.has(k) ? S.mo.delete(k) : S.mo.add(k); veLai(); } }, S.mo.has('g' + d.id) ? '▾' : '▸'), h('a', { href: '#du-an/' + d.id }, d.ten)));
      const x0 = x.bat_dau && X(dl(x.bat_dau)), x1 = x.ket_thuc && X(dl(x.ket_thuc) + NGAY);
      const g = s('g', { class: 'g-bam', tabindex: 0, onclick: () => { location.hash = '#du-an/' + d.id; } });
      if (x0 != null && x1) g.append(s('rect', { class: x.danh_gia === 'Hoàn thành' ? 'g-xong' : 'g-nen', x: x0, y: y + 9, width: Math.max(3, x1 - x0), height: 12, rx: 3 }), x.danh_gia !== 'Hoàn thành' && s('rect', { class: 'g-lam', x: x0, y: y + 9, width: Math.max(0, (x1 - x0) * x.tien_do / 100), height: 12, rx: 3 }));
      if (d.han_pac) { const p = X(dl(d.han_pac) + NGAY); g.append(s('path', { class: 'g-pac', d: `M${p} ${y + 7}l8 8l-8 8l-8-8z`, stroke: 'var(--mat)', 'stroke-width': 1.5 })); }
      than.append(chiu(g, () => [h('b', null, d.ten), cap('Đánh giá', x.danh_gia), x.ly_do && cap('Lý do', x.ly_do), cap('Tiến độ', pt(x.tien_do)), cap('Hạn PAC', ngay(d.han_pac) || 'chưa có'), cap('Đang ở', x.dang_o), x.vuong > 0 && cap('Vướng mắc', so(x.vuong))]));
    } else {
      const z = t.hang_muc[m.id];
      ten.push(h('div', { class: 'g-ten', style: { paddingLeft: '34px' }, title: m.ten }, h('span', { class: 'mo nho' }, m.ma_con), h('span', { class: 't' }, m.ten)));
      if (!z.het) { than.append(s('text', { x: nay + 6, y: y + 19 }, 'chưa có hạn')); return; }
      const x0 = X(dl(z.bat_dau)), x1 = X(dl(z.het) + NGAY), r = Math.max(3, x1 - x0), vuong = m.trang_thai === 'Vướng mắc';
      const g = s('g', { class: 'g-bam', tabindex: 0, onclick: () => moForm('hang_muc', m, { an: ['du_an_id', 'thu_tu', 'giai_doan'] }) }, s('rect', { class: m.trang_thai === 'Xong' ? 'g-xong' : 'g-nen', x: x0, y: y + 10, width: r, height: 10, rx: 3 }),
        m.trang_thai !== 'Xong' && (vuong || m.tien_do > 0) && s('rect', { class: vuong ? 'g-vuong' : 'g-lam', x: x0, y: y + 10, width: Math.max(4, r * m.tien_do / 100), height: 10, rx: 3 }), z.tre > 0 && s('line', { class: 'g-tre', x1, x2: nay, y1: y + 15, y2: y + 15 }));
      than.append(chiu(g, () => [h('b', null, m.ten), cap('Trạng thái', m.trang_thai), cap('Tiến độ', pt(m.tien_do)), cap('Hạn', ngay(m.han) || 'chưa có'), z.tre > 0 && cap('Quá hạn', z.tre + ' ngày'), m.phu_trach && cap('Phụ trách', m.phu_trach), h('div', { class: 'mo' }, 'Bấm để sửa')]));
    }
  });
  than.append(s('line', { class: 'g-nay', x1: nay, x2: nay, y1: 0, y2: H })); // Nhãn hôm nay né nhãn năm.
  const nam = moc0.find(z => z > nay - 60 && z < nay + 100);
  tieu.append(s('text', nam > nay ? { x: nay - 4, y: 16, class: 'dam', 'text-anchor': 'end' } : { x: Math.max(nay + 4, nam == null ? 0 : nam + 66), y: 16, class: 'dam' }, 'Hôm nay ' + ngay(t.hom_nay).slice(0, 5)));
  const cuon = h('div', { class: 'cuon cao', 'data-cuon': 'gantt' }, h('div', { class: 'gantt' }, h('div', { class: 'g-ten g-dau' }, 'Dự án'), h('div', { class: 'g-dau' }, tieu), h('div', { style: { position: 'sticky', left: 0, zIndex: 3 } }, ten), h('div', null, than)));
  if (G.cuon !== false) { G.cuon = false; requestAnimationFrame(() => { cuon.scrollLeft = Math.max(0, nay - (cuon.clientWidth - 330) * .75); }); }
  return [dau, cuon];
}

// ================= Đôn đốc
const NHOM = [['qua_han', 'Quá hạn'], ['sap_han', 'Sắp đến hạn'], ['vuong', 'Vướng mắc'], ['viec', 'Việc lãnh đạo giao'], ['hop_dong', 'Hợp đồng quá hạn'], ['ho_so', 'Chưa giao hồ sơ kế toán'], ['lau', 'Lâu chưa cập nhật']];
const D = { nhom: 'qua_han', nguoi: '' };
const soNgay = d => !d.han ? '' : d.nhom === 'ho_so' || d.nhom === 'lau' ? `${d.so_ngay} ngày` : d.so_ngay > 0 ? h('span', { class: 'tre' }, `quá ${d.so_ngay} ngày`) : d.so_ngay === 0 ? 'hôm nay' : `còn ${-d.so_ngay} ngày`;

function bangViec(ds, coDA = true) {
  const t = S.tinh.hom_nay;
  return h('div', { class: 'cuon' }, h('table', null, h('thead', null, h('tr', null, ['Nội dung', coDA && 'Dự án', 'Người giao', 'Phụ trách', 'Ngày giao', 'Hạn', 'Trạng thái', 'Kết quả', ''].filter(x => x !== false).map(x => h('th', null, x)))),
    h('tbody', null, ds.map(w => h('tr', { class: 'dong' }, o('viec', w, 'noi_dung'), coDA && o('viec', w, 'du_an_id', { hien: w.du_an_id && (S.idx.du_an.get(w.du_an_id)?.ten) }), o('viec', w, 'nguoi_giao'), o('viec', w, 'phu_trach'), o('viec', w, 'ngay_giao'), o('viec', w, 'han', { hien: w.han && h('span', { class: w.trang_thai !== 'Xong' && w.han < t ? 'tre' : '' }, ngay(w.han)) }), o('viec', w, 'trang_thai'), o('viec', w, 'ket_qua'), h('td', null, h('button', { class: 'bieu-tuong', title: 'Xoá', 'aria-label': 'Xoá việc', onclick: () => ghiXoa('viec', w, w.noi_dung) }, '✕')))))));
}
export function donDoc() {
  const loc = d => (!D.nguoi || (d.phu_trach || '') === (D.nguoi === '?' ? '' : D.nguoi)) && (!S.tim.trim() || khongDau([d.ten, d.ghi_chu, d.phu_trach, d.du_an_id && tenNoi('du_an', d.du_an_id)].join(' ')).includes(khongDau(S.tim.trim())));
  const tat = S.tinh.don_doc.filter(loc), ds = tat.filter(d => d.nhom === D.nhom), ten = Object.fromEntries(NHOM);
  const nguoi = [...new Set(S.tinh.don_doc.map(d => d.phu_trach || '?'))].sort((a, b) => a.localeCompare(b, 'vi'));
  const chepDS = () => {
    const theo = new Map();
    for (const d of ds) { const k = d.phu_trach || 'Chưa phân công'; theo.set(k, [...(theo.get(k) || []), d]); }
    chep(`${ten[D.nhom].toUpperCase()} – tính đến ${ngay(S.tinh.hom_nay)}\n` + [...theo].map(([k, x]) => `\n${k}:\n` + x.map(d => { const da = d.du_an_id && S.idx.du_an.get(d.du_an_id), n = soNgay(d); return `- ${da ? da.ten + ': ' : ''}${d.ten}${d.han ? ` (${d.nhom === 'lau' ? 'cập nhật lần cuối' : d.nhom === 'ho_so' ? 'xong' : 'hạn'} ${ngay(d.han)}, ${n.textContent ?? n})` : ''}${d.ghi_chu ? '. ' + d.ghi_chu : ''}`; }).join('\n')).join('\n'));
  };
  return [
    h('div', { class: 'hang' }, h('h1', null, 'Đôn đốc'), h('select', { 'aria-label': 'Người phụ trách', onchange: e => { D.nguoi = e.target.value; veLai(); } }, h('option', { value: '' }, 'Mọi người phụ trách'), nguoi.map(x => h('option', { value: x, selected: D.nguoi === x }, x === '?' ? 'Chưa phân công' : x))), h('span', { class: 'day' }),
      h('button', { class: 'nut', disabled: !ds.length, onclick: chepDS }, 'Chép để gửi Zalo'), h('button', { class: 'nut chinh', onclick: () => moForm('viec', { ngay_giao: S.tinh.hom_nay }) }, 'Giao việc')),
    h('div', { class: 'hang' }, h('div', { class: 'nhom-nut', style: { flexWrap: 'wrap' } }, NHOM.map(([k, t]) => h('button', { 'aria-pressed': String(D.nhom === k), onclick: () => { D.nhom = k; veLai(); } }, `${t} (${tat.filter(d => d.nhom === k).length})`)))),
    D.nhom === 'viec' ? bangViec(S.bang.viec.filter(w => loc({ ...w, ten: w.noi_dung, ghi_chu: w.ket_qua }))) :
      h('div', { class: 'cuon cao' }, h('table', null, h('thead', null, h('tr', null, h('th', null, 'Dự án'), h('th', null, 'Nội dung'), D.nhom !== 'lau' && D.nhom !== 'hop_dong' && h('th', null, 'Trạng thái'), h('th', null, { ho_so: 'Xong ngày', lau: 'Cập nhật cuối' }[D.nhom] || 'Hạn'), h('th', null, D.nhom === 'ho_so' ? 'Đã qua' : D.nhom === 'lau' ? 'Đã' : 'Còn / quá'), h('th', null, 'Phụ trách'), h('th', null, D.nhom === 'ho_so' ? 'Hồ sơ còn thiếu' : D.nhom === 'hop_dong' ? 'Nhà thầu' : 'Ghi chú'), D.nhom === 'ho_so' && h('th', null, 'Ngày giao kế toán'))),
        h('tbody', null, ds.length ? ds.map(d => {
          const da = S.idx.du_an.get(d.du_an_id), m = d.bang === 'hang_muc' && S.idx.hang_muc.get(d.id);
          return h('tr', { class: 'dong' }, h('td', { class: 'ten-cot' }, tenDA(da), h('div', { class: 'mo nho' }, da.ma)), h('td', null, d.ten),
            m && o('hang_muc', m, 'trang_thai'), m && D.nhom !== 'ho_so' ? o('hang_muc', m, 'han') : h('td', { class: 'khong-ngat' }, ngay(d.han)), h('td', { class: 'khong-ngat' }, soNgay(d)), h('td', null, d.phu_trach),
            m ? o('hang_muc', m, D.nhom === 'ho_so' ? 'ho_so_thieu' : 'ghi_chu') : h('td', { class: 'dai' }, d.ghi_chu), D.nhom === 'ho_so' && o('hang_muc', m, 'ngay_ban_giao'));
        }) : h('tr', null, h('td', { colspan: 8, class: 'mo' }, S.tim.trim() ? `Không có mục nào khớp “${S.tim.trim()}”. Xoá ô tìm kiếm để xem tất cả.` : 'Không có mục nào.'))))),
  ];
}

// ================= Nhật ký
const HD = { tao: 'Thêm', sua: 'Sửa', xoa: 'Xoá', khoi_phuc: 'Khôi phục', hoan_tac: 'Hoàn tác' };
export function bangNhatKy(ds, gon) {
  const giaTri = (b, k, v) => { const c = S.meta[b]?.cot.find(c => c.ten === k); if (v == null || v === '') return '(trống)'; if (!c) return String(v); return c.kieu === 'tien' ? so(v) + ' đ' : c.kieu === 'ngay' ? ngay(v) : c.kieu === 'noi' ? tenNoi(c.noi, v) || '#' + v : c.kieu === 'tyle' ? pt(v) : String(v); };
  const lui = async n => {
    if (!await canTen()) return;
    try { if (n.lo && !n.lo.startsWith('hoan-tac') && ['tao', 'sua'].includes(n.hanh_dong)) await goi('POST', '/api/hoan-tac-lo/' + encodeURIComponent(n.lo), {}); else await goi('POST', '/api/hoan-tac/' + n.id, {}); await taiLai(); } catch (e) { baoLoi(e); }
  };
  const daThay = new Set();
  return h('table', null, h('thead', null, h('tr', null, ['Lúc', 'Ai', 'Việc', 'Mục', 'Thay đổi', ''].map(x => h('th', null, x)))), h('tbody', null, ds.length ? ds.map(n => {
    const nhomLo = n.lo && !n.lo.startsWith('hoan-tac') && ['tao', 'sua'].includes(n.hanh_dong);
    if (nhomLo && !gon) { if (daThay.has(n.lo)) return null; daThay.add(n.lo); }
    const ca = nhomLo && !gon ? ds.filter(x => x.lo === n.lo).length : 1;
    const a = JSON.parse(n.truoc || '{}') || {}, b = JSON.parse(n.sau || '{}') || {};
    const doi = ['sua', 'hoan_tac'].includes(n.hanh_dong) ? Object.keys(b).map(k => h('div', null, h('span', { class: 'mo' }, (S.meta[n.bang]?.cot.find(c => c.ten === k)?.nhan || k) + ': '), giaTri(n.bang, k, a[k]), ' → ', h('b', null, giaTri(n.bang, k, b[k])))) : null;
    const tenLo = { 'nap-excel': 'Nạp Excel', 'du-an-moi': 'Thêm dự án theo mẫu', 'minh-hoa': 'Số liệu minh hoạ', 'khoi-tao': 'Cài đặt ban đầu' };
    const loai = n.lo && Object.keys(tenLo).find(k => n.lo.startsWith(k));
    return h('tr', { class: 'dong' }, h('td', { class: 'khong-ngat' }, gio(n.luc)), h('td', null, n.ai, h('div', { class: 'mo nho' }, n.ip)), h('td', { class: 'khong-ngat' }, HD[n.hanh_dong], n.hoan_tac_boi && h('div', { class: 'mo nho' }, 'đã hoàn tác')),
      h('td', null, h('span', { class: 'mo nho' }, S.meta[n.bang]?.nhan || n.bang), h('div', null, n.mo_ta), ca > 1 && h('div', { class: 'mo nho' }, `${tenLo[loai] || 'cùng lúc'}: ${ca}${ca >= 190 ? '+' : ''} thay đổi`)), h('td', { class: 'dai' }, doi),
      h('td', null, !n.hoan_tac_boi && loai !== 'khoi-tao' && !(gon && nhomLo) && h('button', { class: 'nut be', onclick: () => lui(n) }, n.hanh_dong === 'xoa' ? 'Khôi phục' : ca > 1 ? 'Hoàn tác cả lần này' : 'Hoàn tác')));
  }) : h('tr', null, h('td', { colspan: 6, class: 'mo' }, 'Chưa có thay đổi nào.'))));
}
