// Các màn hình về nguồn vốn.
import { S, h, so, tien, tienGon, donViTen, pt, tyLe, ngay, cong, o, oBang, cotMeta, moForm, ghiXoa, ghiSua, ghiTao, duAnLoc, thanhLoc, tenNoi, thanhTD, bao } from './nen.js';

let veLai; export const datVe3 = f => { veLai = f; };
const TAB = [['', 'Theo dự án'], ['giao', 'Giao và phân bổ'], ['hop-dong', 'Hợp đồng, thanh toán'], ['thang', 'Kế hoạch tháng']];
const V = { loai: 'ke_hoach' };
const tenDA = d => [h('a', { href: '#du-an/' + d.id }, d.ten), h('div', { class: 'mo nho' }, d.ma)];

export function nguonVon(tab) {
  const nut = {
    giao: () => [h('button', { class: 'nut', onclick: () => moForm('nguon_von') }, 'Thêm nguồn vốn'), h('button', { class: 'nut', onclick: () => moForm('phan_bo') }, 'Phân bổ cho dự án'), h('button', { class: 'nut chinh', onclick: () => moForm('quyet_dinh_von', { nam: S.nam || +S.tinh.hom_nay.slice(0, 4), ngay: S.tinh.hom_nay }) }, 'Thêm đợt giao vốn')],
    'hop-dong': () => [h('button', { class: 'nut', onclick: () => moForm('thanh_toan', { ngay: S.tinh.hom_nay }) }, 'Thêm thanh toán'), h('button', { class: 'nut chinh', onclick: () => moForm('hop_dong') }, 'Thêm hợp đồng')],
    thang: () => h('div', { class: 'nhom-nut' }, [['ke_hoach', 'Kế hoạch'], ['thuc_hien', 'Thực hiện']].map(([k, t]) => h('button', { 'aria-pressed': String(V.loai === k), onclick: () => { V.loai = k; veLai(); } }, t))),
  }[tab];
  return [
    h('div', { class: 'hang' }, h('h1', null, 'Nguồn vốn'), h('div', { class: 'nhom-nut' }, TAB.map(([k, t]) => h('button', { 'aria-pressed': String((tab || '') === k), onclick: () => { location.hash = '#von' + (k && '/' + k); } }, t))), h('span', { class: 'mo' }, donViTen()), h('span', { class: 'day' }), nut?.()),
    tab !== 'giao' && h('div', { class: 'hang' }, thanhLoc()),
    S.tinh.canh_bao.length > 0 && h('div', { class: 'the the-bao ' + (S.tinh.canh_bao.some(c => c.muc === 'do') ? 'do' : ''), style: { marginBottom: '12px' } }, S.tinh.canh_bao.map(bao)),
    ({ giao: giaoVon, 'hop-dong': hopDong, thang: keHoach }[tab] || theoDuAn)(),
  ];
}

// ---- Theo dự án, gom theo nguồn vốn
function theoDuAn() {
  const ds = duAnLoc(), t = S.tinh;
  const nguon = [...S.bang.nguon_von, { id: 0, ten: 'Chưa phân bổ vốn' }];
  const so4 = v => ['phan_bo', 'hop_dong', 'hoan_thanh', 'thanh_toan'].map(k => h('td', { class: 'so' }, tien(v[k])));
  const gop = x => ({ phan_bo: cong(x, d => t.du_an[d.id].nam.phan_bo), hop_dong: cong(x, d => t.du_an[d.id].nam.hop_dong), hoan_thanh: cong(x, d => t.du_an[d.id].nam.hoan_thanh), thanh_toan: cong(x, d => t.du_an[d.id].nam.thanh_toan) });
  const cuoi = v => [h('td', { class: 'so' }, tien(v.phan_bo - v.thanh_toan)), h('td', null, thanhTD(tyLe(v.thanh_toan, v.phan_bo)))];
  return h('div', { class: 'cuon cao' }, h('table', null,
    h('thead', null, h('tr', null, h('th', { class: 'co-dinh' }, 'Nguồn vốn / dự án'), ['Tổng mức đầu tư', 'Phân bổ', 'Hợp đồng', 'Hoàn thành', 'Đã thanh toán', 'Chưa thanh toán'].map(x => h('th', { class: 'so' }, x)), h('th', null, 'Thanh toán/vốn'), h('th', null, 'Cảnh báo'))),
    h('tbody', null, nguon.map(n => {
      const con = ds.filter(d => (t.du_an[d.id].nguon_id || 0) === n.id);
      if (!con.length) return null;
      const g = gop(con);
      return [h('tr', { class: 'ct' }, h('td', { class: 'co-dinh' }, `${n.ten} (${con.length})`), h('td', { class: 'so' }, tien(cong(con, d => d.tmdt))), so4(g), cuoi(g), h('td')),
        con.map(d => { const x = t.du_an[d.id]; return h('tr', { class: 'dong' }, h('td', { class: 'co-dinh ten-cot thut1' }, tenDA(d)), o('du_an', d, 'tmdt'), so4(x.nam), cuoi(x.nam), h('td', { class: 'dai nho' }, x.canh_bao.filter(c => c.muc === 'do').map(c => h('div', { class: 'tre' }, '! ' + c.chu)))); })];
    })),
    h('tfoot', null, h('tr', null, h('td', { class: 'co-dinh' }, `Cộng ${ds.length} dự án`), h('td', { class: 'so' }, tien(cong(ds, d => d.tmdt))), so4(gop(ds)), cuoi(gop(ds)), h('td')))));
}

// ---- Đợt giao vốn × nguồn, đợt giao vốn × dự án
function giaoVon() {
  const t = S.tinh, dot = S.bang.quyet_dinh_von.filter(q => !S.nam || q.nam === S.nam).sort((a, b) => a.nam - b.nam || (a.ngay || '9').localeCompare(b.ngay || '9'));
  if (!dot.length) return h('div', { class: 'the' }, h('h2', null, 'Chưa có đợt giao vốn nào'), h('p', { class: 'mo' }, 'Thêm nguồn vốn, rồi thêm đợt giao vốn (giao đầu năm, bổ sung, điều chỉnh). Sau đó nhập số tiền vào từng ô.'));
  const dau = goc => h('thead', null, h('tr', null, h('th', { class: 'co-dinh' }, goc), dot.map(q => h('th', { class: 'so', title: [q.so_hieu, ngay(q.ngay), q.ghi_chu].filter(Boolean).join(' · ') }, h('a', { href: '#von/giao', onclick: e => { e.preventDefault(); moForm('quyet_dinh_von', q); } }, q.ten), h('div', { class: 'nho' }, [q.so_hieu, ngay(q.ngay)].filter(Boolean).join(' · ') || q.loai))), goc === 'Nguồn vốn' ? ['Tổng được giao', 'Đã phân bổ', 'Còn chưa phân bổ'].map(x => h('th', { class: 'so' }, x)) : h('th', { class: 'so' }, 'Tổng phân bổ')));
  const oTien = (bang, dk, ds) => { // ô có thể chưa có bản ghi: nhập số thì tạo mới
    const d = ds.find(x => Object.entries(dk).every(([k, v]) => x[k] === v)), c = cotMeta(bang, 'so_tien');
    return oBang({ khoa: bang + ':' + Object.values(dk).join('-'), cot: c, giaTri: d?.so_tien ?? null, hien: d && tien(d.so_tien), luu: v => d ? (v == null ? ghiXoa(bang, d, tienGon(d.so_tien)) : ghiSua(bang, d, { so_tien: v })) : v == null ? false : ghiTao(bang, { ...dk, so_tien: v }) });
  };
  const pb = S.bang.phan_bo.filter(p => dot.some(q => q.id === p.quyet_dinh_id));
  const loc = new Set(duAnLoc().map(d => d.id)), dong = [];
  for (const n of S.bang.nguon_von) {
    const ds = [...new Set(pb.filter(p => p.nguon_id === n.id).map(p => p.du_an_id))].filter(i => loc.has(i)).map(i => S.idx.du_an.get(i)).sort((a, b) => a.ma.localeCompare(b.ma));
    if (!ds.length) continue;
    const g = pb.filter(p => p.nguon_id === n.id);
    dong.push(h('tr', { class: 'ct' }, h('td', { class: 'co-dinh' }, n.ten), dot.map(q => h('td', { class: 'so' }, tien(cong(g.filter(p => p.quyet_dinh_id === q.id), p => p.so_tien)))), h('td', { class: 'so' }, tien(cong(g, p => p.so_tien)))));
    for (const d of ds) dong.push(h('tr', { class: 'dong' }, h('td', { class: 'co-dinh ten-cot thut1' }, tenDA(d)), dot.map(q => oTien('phan_bo', { quyet_dinh_id: q.id, du_an_id: d.id, nguon_id: n.id }, pb)), h('td', { class: 'so dam' }, tien(cong(g.filter(p => p.du_an_id === d.id), p => p.so_tien)))));
  }
  const chua = duAnLoc().filter(d => !pb.some(p => p.du_an_id === d.id));
  return [
    h('h2', { style: { margin: '4px 0 8px' } }, 'Vốn được giao'),
    h('div', { class: 'cuon', style: { marginBottom: '18px' } }, h('table', null, dau('Nguồn vốn'), h('tbody', null, S.bang.nguon_von.map(n => { const g = t.nguon[n.id], con = g.giao - g.von.phan_bo; return h('tr', { class: 'dong' }, h('td', { class: 'co-dinh' }, h('a', { href: '#von/giao', onclick: e => { e.preventDefault(); moForm('nguon_von', n); } }, n.ten)), dot.map(q => oTien('giao_von', { quyet_dinh_id: q.id, nguon_id: n.id }, S.bang.giao_von)), h('td', { class: 'so dam' }, tien(g.giao)), h('td', { class: 'so' }, tien(g.von.phan_bo)), h('td', { class: 'so' }, h('span', { class: con + g.chua_giao < 0 ? 'tre' : '' }, tien(con)))); })),
      h('tfoot', null, h('tr', null, h('td', { class: 'co-dinh' }, 'Cộng'), dot.map(q => h('td', { class: 'so' }, tien(t.dot[q.id].giao))), h('td', { class: 'so' }, tien(t.tong.giao)), h('td', { class: 'so' }, tien(cong(Object.values(t.nguon), g => g.von.phan_bo))), h('td', { class: 'so' }, tien(t.tong.giao - cong(Object.values(t.nguon), g => g.von.phan_bo))))))),
    h('h2', { style: { margin: '4px 0 8px' } }, 'Phân bổ cho dự án'),
    h('div', { class: 'cuon cao' }, h('table', null, dau('Dự án'), h('tbody', null, dong.length ? dong : h('tr', null, h('td', { colspan: dot.length + 2, class: 'mo' }, 'Chưa phân bổ cho dự án nào.'))),
      h('tfoot', null, h('tr', null, h('td', { class: 'co-dinh' }, 'Cộng'), dot.map(q => h('td', { class: 'so' }, tien(cong(pb.filter(p => p.quyet_dinh_id === q.id && loc.has(p.du_an_id)), p => p.so_tien)))), h('td', { class: 'so' }, tien(cong(pb.filter(p => loc.has(p.du_an_id)), p => p.so_tien))))))),
    chua.length > 0 && h('div', { class: 'the', style: { marginTop: '12px' } }, h('div', { class: 'dam' }, `${chua.length} dự án chưa được phân bổ vốn`), h('div', { class: 'hang', style: { margin: '8px 0 0' } }, chua.map(d => h('button', { class: 'nut be', title: d.ma, onclick: () => moForm('phan_bo', { du_an_id: d.id, quyet_dinh_id: dot.at(-1).id }) }, d.ten)))),
  ];
}

// ---- Hợp đồng và thanh toán
export function bangHopDong(hd, tt, coDA = true) {
  if (!hd.length && !tt.length) return h('p', { class: 'mo' }, 'Chưa có hợp đồng nào.');
  const t = S.tinh, rong = coDA ? 11 : 10;
  const dongTT = p => h('tr', { class: 'dong nho' }, h('td', { class: 'thut2', colspan: 2 }, o_('thanh_toan', p, p.loai), ' ', p.chung_tu), coDA && h('td'), h('td', { class: 'mo', colspan: 1 }, p.ghi_chu), h('td'), h('td', null, ngay(p.ngay)), h('td'), h('td'), h('td', { class: 'so' }, tien(p.so_tien)), h('td'), h('td'));
  const le = tt.filter(p => !p.hop_dong_id);
  return h('div', { class: 'cuon' + (coDA ? ' cao' : '') }, h('table', null, h('thead', null, h('tr', null, h('th', null, 'Số hợp đồng'), h('th', null, 'Nội dung'), coDA && h('th', null, 'Dự án'), h('th', null, 'Nhà thầu'), h('th', { class: 'so' }, 'Giá trị'), h('th', null, 'Ngày ký'), h('th', { class: 'so' }, 'Số ngày'), h('th', null, 'Hết hạn'), h('th', { class: 'so' }, 'Đã trả'), h('th', null, 'Tỷ lệ'), h('th', null, 'Trạng thái'))),
    h('tbody', null, hd.map(x => { const y = t.hop_dong[x.id]; return [h('tr', { class: 'dong dam' }, h('td', null, h('a', { href: location.hash, onclick: e => { e.preventDefault(); moForm('hop_dong', x, { an: ['du_an_id'] }); } }, x.so_hieu)), o('hop_dong', x, 'ten', { lop: 'vua' }), coDA && h('td', { class: 'vua' }, tenDA(S.idx.du_an.get(x.du_an_id))), o('hop_dong', x, 'nha_thau', { lop: 'vua' }), o('hop_dong', x, 'gia_tri'), o('hop_dong', x, 'ngay_ky'), o('hop_dong', x, 'so_ngay'),
      h('td', { class: 'khong-ngat' }, h('span', { class: y.qua_han ? 'tre' : '' }, ngay(y.het_han), y.qua_han > 0 && ` (−${y.qua_han})`)), h('td', { class: 'so' }, h('span', { class: y.vuot_tra ? 'tre' : '' }, tien(y.da_tra))), h('td', null, thanhTD(tyLe(y.da_tra, x.gia_tri))), o('hop_dong', x, 'trang_thai')), tt.filter(p => p.hop_dong_id === x.id).map(dongTT)]; }),
    le.length > 0 && [h('tr', { class: 'ct' }, h('td', { colspan: rong }, 'Khoản chi không gắn hợp đồng')), le.map(dongTT)]),
    h('tfoot', null, h('tr', null, h('td', { colspan: coDA ? 4 : 3 }, 'Cộng'), h('td', { class: 'so' }, tien(cong(hd, x => x.gia_tri))), h('td', { colspan: 3 }), h('td', { class: 'so' }, tien(cong(tt, x => x.so_tien))), h('td', { colspan: 2 })))));
}
const o_ = (bang, d, chu) => h('a', { href: location.hash, onclick: e => { e.preventDefault(); moForm(bang, d, { an: ['du_an_id'] }); } }, chu);
function hopDong() {
  const loc = new Set(duAnLoc().map(d => d.id));
  return [bangHopDong(S.bang.hop_dong.filter(x => loc.has(x.du_an_id)), S.bang.thanh_toan.filter(x => loc.has(x.du_an_id))), h('p', { class: 'mo nho', style: { marginTop: '8px' } }, 'Bảng này liệt kê mọi hợp đồng của các dự án đang xem, kể cả hợp đồng ký ở năm khác.')];
}

// ---- Kế hoạch tháng
function oThang(d, th, loai) {
  const r = S.bang.ke_hoach_von.find(k => k.du_an_id === d.id && k.nam === S.nam && k.thang === th);
  return oBang({ khoa: `kh:${d.id}:${th}:${loai}`, cot: cotMeta('ke_hoach_von', loai), giaTri: r?.[loai] ?? null, hien: r?.[loai] != null && tien(r[loai]), luu: v => r ? ghiSua('ke_hoach_von', r, { [loai]: v }) : v == null ? false : ghiTao('ke_hoach_von', { du_an_id: d.id, nam: S.nam, thang: th, [loai]: v }) });
}
const T12 = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12];
export function dongKeHoach(d) {
  const x = S.tinh.du_an[d.id].nam;
  return h('div', { class: 'cuon' }, h('table', null, h('thead', null, h('tr', null, h('th'), T12.map(t => h('th', { class: 'so' }, 'T' + t)), h('th', { class: 'so' }, 'Cả năm'))), h('tbody', null, [['ke_hoach', 'Kế hoạch', x.ke_hoach], ['thuc_hien', 'Thực hiện', x.hoan_thanh]].map(([k, t, v]) => h('tr', null, h('td', { class: 'dam khong-ngat' }, t), T12.map(th => oThang(d, th, k)), h('td', { class: 'so dam' }, tien(v)))))));
}
function keHoach() {
  if (!S.nam) return h('div', { class: 'the mo' }, 'Chọn một năm ở góc trên để nhập kế hoạch theo tháng.');
  const ds = duAnLoc(), k = V.loai, id = new Set(ds.map(d => d.id)), r = S.bang.ke_hoach_von.filter(x => x.nam === S.nam && id.has(x.du_an_id)), t = S.tinh;
  return [h('div', { class: 'cuon cao' }, h('table', null, h('thead', null, h('tr', null, h('th', { class: 'co-dinh' }, 'Dự án'), h('th', { class: 'so' }, 'Vốn phân bổ'), T12.map(x => h('th', { class: 'so' }, 'T' + x)), h('th', { class: 'so' }, 'Cả năm'), h('th', { class: 'so' }, 'So với vốn'))),
    h('tbody', null, ds.map(d => { const x = t.du_an[d.id].nam, v = k === 'ke_hoach' ? x.ke_hoach : x.hoan_thanh; return h('tr', { class: 'dong' }, h('td', { class: 'co-dinh ten-cot' }, tenDA(d)), h('td', { class: 'so' }, tien(x.phan_bo)), T12.map(th => oThang(d, th, k)), h('td', { class: 'so dam' }, tien(v)), h('td', { class: 'so' }, x.phan_bo ? pt(tyLe(v, x.phan_bo)) : '')); })),
    h('tfoot', null, h('tr', null, h('td', { class: 'co-dinh' }, 'Cộng'), h('td', { class: 'so' }, tien(cong(ds, d => t.du_an[d.id].nam.phan_bo))), T12.map(th => h('td', { class: 'so' }, tien(cong(r.filter(x => x.thang === th), x => x[k])))), h('td', { class: 'so' }, tien(cong(r, x => x[k]))), h('td'))))),
  h('p', { class: 'mo nho', style: { marginTop: '8px' } }, 'Giá trị hoàn thành (khối lượng đã làm) theo tháng, không phải tiền đã trả nhà thầu.')];
}
