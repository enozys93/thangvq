import { S, h, s, tienGon, tien, pt, tyLe, so, chiu, cap } from './nen.js';

// Đi từ vốn giao tới thanh toán: một thước đo nên dùng một màu.
export function pheuVon(muc) {
  const lon = Math.max(1, ...muc.map(m => m[1]));
  return h('div', { class: 'pheu' }, muc.map(([ten, v, goc]) => [
    h('div', null, ten),
    chiu(h('div', { class: 'thanh', tabindex: 0 }, h('div', { style: { width: Math.max(0, v / lon * 100) + '%' } })),
      () => [h('b', null, ten), cap('Số tiền', tienGon(v)), goc > 0 && cap('So với vốn phân bổ', pt(tyLe(v, goc)))]),
    h('div', { class: 'so dam' }, tienGon(v)),
  ]));
}

const MAU = [['Nhanh hơn tiến độ', 'm-nhanh', '»'], ['Đúng tiến độ', 'm-lam', '●'], ['Hoàn thành', 'm-tot', '✓'], ['Có nguy cơ chậm', 'm-nhe', '▲'], ['Chậm tiến độ', 'm-do', '!'], ['Chưa rõ – cần cập nhật', 'm-xam', '?'], ['Tạm dừng', 'm-xam2', 'Ⅱ']];
export function thanhDanhGia(dem, bam) {
  const co = MAU.filter(m => dem[m[0]]);
  return h('div', null,
    h('div', { class: 'xep' }, co.map(([t, m]) => chiu(h('div', { class: m, style: { flex: dem[t] } }), () => [h('b', null, t), cap('Số dự án', so(dem[t]))]))),
    h('div', { class: 'chu-giai' }, co.map(([t, m, i]) => h('a', { href: '#du-an', onclick: () => bam(t) }, h('span', null, h('i', { class: m }), `${i} ${t}: `, h('b', null, so(dem[t])))))));
}

function moc(lon) { // vạch chia tròn số
  if (lon <= 0) return [0, 1];
  const b = 10 ** Math.floor(Math.log10(lon / 4)), k = [1, 2, 2.5, 5, 10].find(x => x * b * 4 >= lon) * b;
  const ds = []; for (let i = 0; i <= Math.ceil(lon / k - 1e-9); i++) ds.push(i * k);
  return ds;
}

// Kế hoạch / thực hiện / thanh toán theo tháng: cột từng tháng hoặc đường luỹ kế.
export function thangVon(thang, luyKe) {
  const chuoi = [['ke_hoach', 'Kế hoạch', 1], ['thuc_hien', 'Thực hiện', 2], ['thanh_toan', 'Thanh toán', 3]];
  const namNay = +S.tinh.hom_nay.slice(0, 4), thangNay = +S.tinh.hom_nay.slice(5, 7);
  // Đường luỹ kế thực hiện dừng ở tháng hiện tại, không kéo ngang sang tháng chưa tới.
  const het = !S.nam || S.nam < namNay ? 12 : S.nam > namNay ? 0 : thangNay;
  const cong = { ke_hoach: 0, thuc_hien: 0, thanh_toan: 0 };
  const dl = thang.map(t => { const r = { t: t.thang }; for (const [k] of chuoi) { cong[k] += t[k]; r[k] = luyKe ? (k !== 'ke_hoach' && t.thang > het ? null : cong[k]) : t[k]; } return r; });
  const W = 640, H = 250, L = 52, R = 14, T = 12, B = 26;
  const ms = moc(Math.max(0, ...dl.flatMap(r => chuoi.map(c => r[c[0]] || 0))));
  const y = v => T + (H - T - B) * (1 - v / ms.at(-1)), o = (W - L - R) / 12, x = i => L + o * (i + .5);
  const g = s('svg', { class: 'bd', viewBox: `0 0 ${W} ${H}`, role: 'img', 'aria-label': 'Giá trị hoàn thành theo tháng' });
  for (const m of ms) g.append(s('line', { class: m ? 'l' : 'truc', x1: L, x2: W - R, y1: y(m), y2: y(m) }), s('text', { x: L - 7, y: y(m) + 4, 'text-anchor': 'end' }, so(m / 1e9, 2)));
  dl.forEach((r, i) => g.append(s('text', { x: x(i), y: H - 8, 'text-anchor': 'middle' }, 'T' + r.t)));
  if (luyKe) for (const [k, , n] of chuoi) {
    const d = dl.filter(r => r[k] != null);
    if (!d.length) continue;
    g.append(s('path', { class: 'duong d' + n, d: d.map((r, i) => (i ? 'L' : 'M') + x(r.t - 1) + ' ' + y(r[k])).join('') }), s('circle', { class: 'cham f' + n, cx: x(d.at(-1).t - 1), cy: y(d.at(-1)[k]), r: 5 }));
  } else {
    const w = Math.min(12, (o - 12) / 3);
    dl.forEach((r, i) => chuoi.forEach(([k, , n], j) => {
      if (!r[k]) return;
      const x0 = x(i) - (w * 3 + 4) / 2 + j * (w + 2), y0 = y(r[k]), y1 = y(0), b = Math.min(4, w / 2, y1 - y0);
      g.append(s('path', { class: 'f' + n, d: `M${x0} ${y1}V${y0 + b}Q${x0} ${y0} ${x0 + b} ${y0}H${x0 + w - b}Q${x0 + w} ${y0} ${x0 + w} ${y0 + b}V${y1}Z` }));
    }));
  }
  dl.forEach((r, i) => g.append(chiu(s('rect', { x: L + o * i, y: T, width: o, height: H - T - B, fill: 'transparent' }),
    () => [h('b', null, (luyKe ? 'Luỹ kế đến tháng ' : 'Tháng ') + r.t), chuoi.map(([k, t]) => r[k] != null && cap(t, tienGon(r[k])))])));
  return h('div', null, h('div', { class: 'chu-giai' }, chuoi.map(([, t, n]) => h('span', null, h('i', { class: 'f' + n, style: { background: `var(--s${n})` } }), t)), h('span', { class: 'day' }), h('span', null, 'tỷ đồng')), g);
}
export function bangThang(thang) {
  return h('table', null, h('thead', null, h('tr', null, h('th', null, 'Tháng'), h('th', { class: 'so' }, 'Kế hoạch'), h('th', { class: 'so' }, 'Thực hiện'), h('th', { class: 'so' }, 'Thanh toán'), h('th', { class: 'so' }, 'TH/KH'))),
    h('tbody', null, thang.map(t => h('tr', null, h('td', null, t.thang), h('td', { class: 'so' }, tien(t.ke_hoach)), h('td', { class: 'so' }, tien(t.thuc_hien)), h('td', { class: 'so' }, tien(t.thanh_toan)), h('td', { class: 'so' }, t.ke_hoach ? pt(tyLe(t.thuc_hien, t.ke_hoach)) : '')))));
}
