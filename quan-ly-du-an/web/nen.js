// Phần nền: dựng thẻ HTML, định dạng số/ngày, gọi máy chủ, sửa trực tiếp trong bảng, hộp thoại.
// Mọi nội dung từ dữ liệu đều vào trang qua textContent, không ghép chuỗi HTML.

export const S = {
  bang: {}, tinh: null, meta: {}, idx: {}, rev: 0, nam: null,
  tim: '', loc: { ct: '', pt: '', dg: '' }, mo: new Set(), nguoi: [], dangSua: null, sauKhiVe: null,
  donVi: localStorage.qldaDonVi || 'trieu', ten: localStorage.qldaTen || '',
};

const SVG = 'http://www.w3.org/2000/svg';
function dung(el, tt, con) {
  for (const [k, v] of Object.entries(tt || {})) {
    if (v == null || v === false) continue;
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'style') Object.assign(el.style, v);
    else if (k === 'value') el.value = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  el.append(...con.flat(9).filter(x => x != null && x !== false && x !== ''));
  return el;
}
export const h = (ten, tt, ...con) => dung(document.createElement(ten), tt, con);
export const s = (ten, tt, ...con) => dung(document.createElementNS(SVG, ten), tt, con);

// ---------- định dạng ----------
const nf = le => new Intl.NumberFormat('vi-VN', { maximumFractionDigits: le });
const nf0 = nf(0), nf1 = nf(1), nf2 = nf(2);
export const so = (n, le = 0) => n == null ? '' : (le === 0 ? nf0 : le === 1 ? nf1 : nf2).format(n);
export const donViTen = () => S.donVi === 'trieu' ? 'triệu đồng' : 'đồng';
export const tien = n => n == null ? '' : S.donVi === 'trieu' ? nf1.format(n / 1e6) : nf0.format(n);
export const tienGon = n => Math.abs(n) >= 1e9 ? nf2.format(n / 1e9) + ' tỷ' : nf1.format(n / 1e6) + ' tr';
// Làm tròn xuống để 99,6% không hiện thành 100% khi việc chưa xong hẳn.
export const pt = n => nf0.format(n > 99 && n < 99.99 ? 99 : Math.round(n)) + '%'; // chưa xong hẳn thì không hiện 100%
export const tyLe = (a, b) => b > 0 ? a / b * 100 : 0;
export const ngay = x => x ? x.slice(8, 10) + '/' + x.slice(5, 7) + '/' + x.slice(0, 4) : '';
export const gio = x => x ? x.slice(11, 16) + ' ' + ngay(x) : '';
export const khongDau = x => (x || '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').replace(/đ/g, 'd').replace(/Đ/g, 'D').toLowerCase();
export const cong = (ds, f) => ds.reduce((t, x) => t + (f(x) || 0), 0);

// ---------- đọc giá trị người dùng gõ ----------
function docSo(x) {
  x = x.trim().replace(/[\s\u00a0]/g, '').replace(/\u2212/g, '-');
  if (/^-?\d{1,3}(\.\d{3})+(,\d+)?$/.test(x) || /^-?\d+(,\d+)?$/.test(x)) return +x.replace(/\./g, '').replace(',', '.');
  if (/^-?\d+\.\d{1,2}$/.test(x)) return +x; // 12.5
  throw Error('Số không hợp lệ. Dùng dấu phẩy cho phần lẻ, ví dụ 1.250,5');
}
export function docTien(x) {
  const m = x.trim().toLowerCase().match(/^(.*?)\s*(tỷ|ty|tỉ|triệu|trieu|tr|đồng|đ|d)?$/);
  if (!m[1]) return null;
  const dv = m[2], n = docSo(m[1]);
  const he = !dv ? (S.donVi === 'trieu' ? 1e6 : 1) : /^t[yỷỉ]/.test(dv) ? 1e9 : dv.startsWith('tr') ? 1e6 : 1;
  return Math.round(n * he);
}
export function docNgay(x) {
  x = x.trim();
  if (!x) return null;
  let m = x.match(/^(\d{1,2})[\/.\-](\d{1,2})(?:[\/.\-](\d{2}|\d{4}))?$/) || x.match(/^(\d{2})(\d{2})(\d{4})$/);
  const iso = x.match(/^(\d{4})-(\d\d)-(\d\d)$/);
  if (iso) m = [0, iso[3], iso[2], iso[1]];
  if (!m) throw Error('Ngày viết dạng ngày/tháng/năm, ví dụ 05/09/2026');
  const n = m[3] ? (m[3].length === 2 ? 2000 + +m[3] : +m[3]) : (S.nam || +S.tinh.hom_nay.slice(0, 4));
  const d = new Date(Date.UTC(n, m[2] - 1, m[1]));
  if (d.getUTCMonth() !== m[2] - 1 || d.getUTCDate() !== +m[1]) throw Error('Không có ngày này');
  return d.toISOString().slice(0, 10);
}
function doc(c, x) {
  x = x.trim();
  if (x === '') return null;
  switch (c.kieu) {
    case 'tien': return docTien(x);
    case 'ngay': return docNgay(x);
    case 'nguyen': case 'noi': { const n = docSo(x); if (!Number.isInteger(n)) throw Error('Phải là số nguyên'); return n; }
    case 'thuc': return docSo(x);
    case 'tyle': { const n = docSo(x.replace('%', '')); if (n < 0 || n > 100) throw Error('Phải từ 0 đến 100'); return n; }
  }
  return x;
}
function raChu(c, v) {
  if (v == null) return '';
  switch (c.kieu) {
    case 'tien': return S.donVi === 'trieu' ? nf(6).format(v / 1e6) : nf0.format(v);
    case 'ngay': return ngay(v);
    case 'thuc': case 'tyle': return nf(3).format(v);
  }
  return String(v);
}
export const cotMeta = (bang, ten) => S.meta[bang].cot.find(c => c.ten === ten);

// ---------- nhắc ----------
export function nhac(chu, { hong, nut, bam } = {}) {
  const d = h('div', { class: hong ? 'hong' : '' }, chu, nut && h('button', { type: 'button', onclick: () => { d.remove(); bam(); } }, nut));
  const o = document.getElementById('nhac');
  o.append(d);
  while (o.children.length > 3) o.firstChild.remove();
  setTimeout(() => d.remove(), hong ? 9000 : nut ? 7000 : 3000);
}

// ---------- máy chủ ----------
export class LoiMay extends Error { constructor(j, ma) { super(j.loi || 'Lỗi ' + ma); this.ma = ma; this.xungDot = j.xung_dot; } }
export async function goi(pp, dg, than, tho) {
  const dau = { 'X-QLDA': '1', 'X-Nguoi-Dung': encodeURIComponent(S.ten) };
  if (than !== undefined && !tho) { dau['Content-Type'] = 'application/json'; than = JSON.stringify(than); }
  let r;
  try { r = await fetch(dg, { method: pp, headers: dau, body: than }); }
  catch { throw new LoiMay({ loi: 'Mất kết nối tới máy chủ. Kiểm tra máy chủ còn chạy và mạng LAN.' }, 0); }
  const ct = r.headers.get('content-type') || '';
  const j = ct.includes('json') ? await r.json() : { loi: await r.text() };
  if (!r.ok) throw new LoiMay(j, r.status);
  return j;
}
let ve = () => {};
export const datVe = f => { ve = f; };
let choTai = null;
export async function taiLai() {
  if (choTai) return choTai.then(taiLai0);
  return taiLai0();
}
function taiLai0() {
  choTai = goi('GET', '/api/all?nam=' + (S.nam ?? 0)).then(j => {
    S.bang = j.bang; S.tinh = j.tinh; S.rev = j.rev;
    S.meta = Object.fromEntries(j.meta.map(b => [b.ten, b]));
    S.idx = Object.fromEntries(Object.entries(j.bang).map(([b, ds]) => [b, new Map(ds.map(d => [d.id, d]))]));
    if (!S.dangSua) ve();
  }).finally(() => { choTai = null; });
  return choTai;
}
export const baoLoi = e => nhac(e.message, { hong: true });

export async function canTen() {
  if (S.ten) return true;
  const v = await hoiChu('Bạn tên là gì?', 'Chương trình không có mật khẩu. Tên này chỉ dùng để ghi vào nhật ký ai đã sửa gì.', localStorage.qldaTen || '');
  if (!v) return false;
  S.ten = localStorage.qldaTen = v;
  document.dispatchEvent(new Event('doi-ten'));
  return true;
}

// Ghi thay đổi. Người khác vừa sửa đúng ô này thì hỏi, không tự đè.
export async function ghiSua(bang, d, moi) {
  if (!await canTen()) return false;
  const cu = Object.fromEntries(Object.keys(moi).map(k => [k, d[k] ?? null]));
  try { await goi('PATCH', `/api/b/${bang}/${d.id}`, { moi, cu }); }
  catch (e) {
    if (!e.xungDot) { baoLoi(e); return false; }
    const x = e.xungDot, ht = x.hien_tai;
    const hien = (k, v) => hienGiaTri(bang, cotMeta(bang, k), v) || '(trống)';
    const deLen = await hopThoai('Người khác vừa sửa ô này', [
      h('p', null, `${x.nguoi_sua || 'Có người'} sửa lúc ${gio(x.luc)}. Chọn giá trị muốn giữ:`),
      h('table', null, h('tr', null, h('th', null, 'Ô'), h('th', null, 'Đang có'), h('th', null, 'Bạn vừa nhập')),
        x.truong.map(k => h('tr', null, h('td', null, cotMeta(bang, k).nhan), h('td', { class: 'dai' }, hien(k, ht[k])), h('td', { class: 'dai' }, hien(k, moi[k]))))),
    ], [['Giữ giá trị đang có', false], ['Dùng giá trị của tôi', true, 'chinh']]);
    if (!deLen) { await taiLai(); return false; }
    return ghiSua(bang, ht, moi);
  }
  await taiLai();
  return true;
}
export async function ghiTao(bang, moi) {
  if (!await canTen()) return null;
  const r = await goi('POST', '/api/b/' + bang, moi);
  await taiLai();
  return r;
}
export async function ghiXoa(bang, d, ten) {
  if (!await hopThoai(`Xoá ${S.meta[bang].nhan.toLowerCase()}?`, [h('p', null, ten || d.ten || ''), h('p', { class: 'mo' }, 'Lấy lại được ở màn hình Nhật ký.')], [['Không xoá', false], ['Xoá', true, 'nguy']])) return false;
  if (!await canTen()) return false;
  try { await goi('DELETE', `/api/b/${bang}/${d.id}`); } catch (e) { baoLoi(e); return false; }
  const nk = await goi('GET', `/api/nhat-ky?bang=${bang}&ban_ghi=${d.id}&hanh_dong=xoa`);
  await taiLai();
  nhac('Đã xoá', { nut: 'Hoàn tác', bam: () => goi('POST', '/api/hoan-tac/' + nk[0].id, {}).then(taiLai).catch(baoLoi) });
  return true;
}

// ---------- hiển thị ----------
export const TT = {
  'Chưa làm': ['', '○'], 'Đang làm': ['lam', '◐'], 'Vướng mắc': ['do', '!'], 'Xong': ['tot', '✓'], 'Chưa rõ': ['', '?'], 'Không áp dụng': ['', '–'],
  'Tự động': ['', 'A'], 'Nhanh hơn tiến độ': ['tot', '»'], 'Đúng tiến độ': ['lam', '●'], 'Có nguy cơ chậm': ['nhe', '▲'], 'Chậm tiến độ': ['do', '!'], 'Chưa rõ – cần cập nhật': ['', '?'], 'Tạm dừng': ['', 'Ⅱ'], 'Hoàn thành': ['tot', '✓'],
  'Đang thực hiện': ['lam', '◐'], 'Đã nghiệm thu': ['tot', '✓'], 'Đã thanh lý': ['tot', '✓'],
};
export const nhanTT = t => { if (!t) return null; const [k, i] = TT[t] || ['', '•']; return h('span', { class: 'tt ' + k }, h('i', { 'aria-hidden': 'true' }, i), t); };
export const thanhTD = v => h('div', { class: 'td' }, h('div', { class: 'ranh' }, h('div', { style: { width: Math.min(100, v) + '%' } })), h('span', null, pt(v)));

export function tenNoi(bang, id) {
  const d = S.idx[bang]?.get(id);
  if (!d) return '';
  switch (bang) {
    case 'du_an': return d.ma + ' · ' + d.ten;
    case 'chuong_trinh': return d.ma + ' · ' + d.ten;
    case 'hang_muc': return d.ma_con + ' ' + d.ten;
    case 'hop_dong': return d.so_hieu + (d.nha_thau ? ' · ' + d.nha_thau : '');
    case 'quyet_dinh_von': return `${d.ten} (${d.nam})`;
  }
  return d.ten;
}
export function hienGiaTri(bang, c, v) {
  if (v == null) return '';
  switch (c.kieu) {
    case 'tien': return tien(v);
    case 'ngay': return ngay(v);
    case 'tyle': return pt(v);
    case 'thuc': return so(v, 2);
    case 'noi': return tenNoi(c.noi, v) || '#' + v;
  }
  return String(v);
}
export const goiY = bangCot => {
  const co = new Set();
  for (const [b, c] of bangCot) for (const d of S.bang[b]) if (d[c]) co.add(d[c]);
  return [...co].sort((a, b) => a.localeCompare(b, 'vi'));
};
const goiYCua = ten => ten === 'phu_trach' ? goiY([['du_an', 'phu_trach'], ['hang_muc', 'phu_trach'], ['viec', 'phu_trach']])
  : ten === 'nha_thau' ? goiY([['hop_dong', 'nha_thau']]) : ten === 'don_vi' ? goiY([['hang_muc', 'don_vi']]) : null;
let soDS = 0;
function gan(input, ten) {
  const ds = goiYCua(ten);
  if (!ds?.length) return null;
  const id = 'ds' + ++soDS;
  input.setAttribute('list', id);
  return h('datalist', { id }, ds.map(x => h('option', { value: x })));
}

// oNhap tạo ô nhập cho một cột. Trả { el, lay() }.
export function oNhap(c, v, { chon, luon } = {}) {
  if (chon || c.kieu === 'chon' || c.kieu === 'noi') {
    const ds = chon || (c.kieu === 'chon' ? c.chon.map(x => [x, x]) : S.bang[c.noi].map(d => [d.id, tenNoi(c.noi, d.id)]));
    const el = h('select', null, (!c.bat_buoc && c.kieu === 'noi' || v == null) && h('option', { value: '' }, luon || '— chọn —'), ds.map(([k, t]) => h('option', { value: k }, t)));
    el.value = v ?? '';
    return { el, nhap: el, lay: () => el.value === '' ? null : c.kieu === 'noi' ? +el.value : el.value };
  }
  if (c.kieu === 'dai') { const el = h('textarea', { value: v ?? '' }); return { el, nhap: el, lay: () => el.value.trim() || null }; }
  const el = h('input', { type: 'text', value: raChu(c, v), autocomplete: 'off', inputmode: ['tien', 'thuc', 'tyle', 'nguyen'].includes(c.kieu) ? 'decimal' : null });
  if (c.kieu === 'ngay') {
    const lich = h('input', { type: 'date', tabindex: -1, 'aria-hidden': 'true', onchange: () => { el.value = ngay(lich.value); el.dispatchEvent(new Event('chon-ngay')); el.focus(); } });
    el.placeholder = 'ngày/tháng/năm';
    const nut = h('button', { type: 'button', class: 'bieu-tuong', tabindex: -1, title: 'Chọn trên lịch', onmousedown: e => e.preventDefault(), onclick: () => { try { lich.value = docNgay(el.value) || S.tinh.hom_nay; } catch { lich.value = S.tinh.hom_nay; } try { lich.showPicker(); } catch { lich.focus(); } } }, '▾');
    return { el: h('div', { class: 'ngay-nhap' }, el, nut, lich), nhap: el, lay: () => doc(c, el.value) };
  }
  const dl = gan(el, c.ten);
  return { el: dl ? h('div', null, el, dl) : el, nhap: el, lay: () => doc(c, el.value) };
}
const nhacTien = el => { try { const n = docTien(el.value); return n == null ? '' : '= ' + nf0.format(n) + ' đồng'; } catch (e) { return e.message; } };

// ---------- ô bảng sửa trực tiếp ----------
// Bấm hoặc gõ để sửa; Enter lưu, Esc bỏ, Tab lưu và sang ô kế.
export function oBang({ khoa, cot, giaTri, hien, luu, lop = '', chon }) {
  const td = h('td', { class: `o ${lop} ${['tien', 'thuc', 'nguyen'].includes(cot.kieu) ? 'so' : ''} ${giaTri == null || giaTri === '' ? 'trong' : ''}`, tabindex: 0, 'data-o': khoa, title: cot.nhan }, hien ?? null);
  const mo = kyTu => {
    if (S.dangSua) return;
    const o = oNhap(cot, giaTri, { chon });
    const dem = cot.kieu === 'tien' ? h('div', { class: 'goi-y' }) : null;
    const capNhatDem = () => { if (dem) dem.textContent = nhacTien(o.nhap) || 'nhập theo ' + donViTen(); };
    td.replaceChildren(o.el, ...(dem ? [dem] : []));
    td.classList.add('dang'); td.classList.remove('trong');
    S.dangSua = td;
    if (kyTu != null && o.nhap.tagName === 'INPUT') { o.nhap.value = kyTu; } else o.nhap.select?.();
    capNhatDem();
    o.nhap.focus();
    if (o.nhap.tagName === 'SELECT') try { o.nhap.showPicker(); } catch { /* trình duyệt cũ */ }
    let xong = false;
    const dong = async (ghi, ke) => {
      if (xong) return;
      let v;
      if (ghi) { try { v = o.lay(); } catch (e) { if (ghi === 'blur') { nhac(`${cot.nhan}: ${e.message}. Chưa lưu.`, { hong: true }); ghi = false; } else { nhac(e.message, { hong: true }); return; } } }
      xong = true; S.dangSua = null;
      S.sauKhiVe = ke ? { khoa: ke, mo: ghi === 'tab' } : { khoa };
      if (ghi === 'blur') S.sauKhiVe = null;
      if (ghi && (v ?? null) !== (giaTri ?? null)) { try { if (await luu(v) === false) ve(); } catch (e) { baoLoi(e); ve(); } } else ve();
    };
    o.nhap.addEventListener('input', capNhatDem);
    o.nhap.addEventListener('chon-ngay', () => dong('enter'));
    o.nhap.addEventListener('blur', () => setTimeout(() => { if (!td.contains(document.activeElement)) dong('blur'); }, 120));
    if (o.nhap.tagName === 'SELECT') o.nhap.addEventListener('change', () => dong('enter'));
    o.nhap.addEventListener('keydown', e => {
      e.stopPropagation();
      if (e.key === 'Escape') { e.preventDefault(); dong(false); }
      else if (e.key === 'Enter' && !(e.shiftKey && cot.kieu === 'dai') && !e.isComposing) { e.preventDefault(); dong('enter'); }
      else if (e.key === 'Tab') {
        const ds = [...document.querySelectorAll('#man td.o')], i = ds.indexOf(td) + (e.shiftKey ? -1 : 1);
        if (ds[i]) { e.preventDefault(); dong('tab', ds[i].dataset.o); }
      }
    });
  };
  td.addEventListener('click', e => { if (!e.target.closest('a,button') && S.dangSua !== td) mo(); });
  td.addEventListener('keydown', e => {
    if (S.dangSua || e.target !== td) return;
    if (e.key === 'Enter' || e.key === 'F2') { e.preventDefault(); mo(); }
    else if (e.key.length === 1 && !e.ctrlKey && !e.metaKey && !e.altKey) { e.preventDefault(); mo(e.key); }
    else if (e.key.startsWith('Arrow')) {
      const tr = td.parentElement, i = [...tr.children].indexOf(td);
      let k = null;
      if (e.key === 'ArrowRight') { k = td.nextElementSibling; while (k && !k.matches('.o')) k = k.nextElementSibling; }
      if (e.key === 'ArrowLeft') { k = td.previousElementSibling; while (k && !k.matches('.o')) k = k.previousElementSibling; }
      if (e.key === 'ArrowDown') { let r = tr.nextElementSibling; while (r && !r.children[i]?.matches('.o')) r = r.nextElementSibling; k = r?.children[i]; }
      if (e.key === 'ArrowUp') { let r = tr.previousElementSibling; while (r && !r.children[i]?.matches('.o')) r = r.previousElementSibling; k = r?.children[i]; }
      if (k) { e.preventDefault(); k.focus(); }
    }
  });
  td.moSua = mo;
  return td;
}
export function o(bang, d, ten, { hien, lop, chon } = {}) {
  const c = cotMeta(bang, ten), v = d[ten];
  let x = hien;
  if (x === undefined) {
    if (c.kieu === 'chon' && TT[v]) x = nhanTT(v);
    else if (c.kieu === 'dai') x = v && h('div', { class: 'gon', title: v }, v);
    else x = hienGiaTri(bang, c, v);
  }
  return oBang({ khoa: `${bang}:${d.id}:${ten}`, cot: c, giaTri: v, hien: x, chon, lop: (c.kieu === 'dai' ? 'dai ' : '') + (lop || ''), luu: m => ghiSua(bang, d, { [ten]: m }) });
}

// ---------- hộp thoại ----------
export function hopThoai(tieuDe, than, nut, { hep = true } = {}) {
  return new Promise(xong => {
    const d = h('dialog', { class: hep ? 'hep' : '' });
    const tra = v => { d.close(); d.remove(); xong(v); };
    d.append(h('div', { class: 'hop' },
      h('div', { class: 'd-dau' }, h('h2', null, tieuDe), h('button', { class: 'bieu-tuong', type: 'button', 'aria-label': 'Đóng', onclick: () => tra(undefined) }, '✕')),
      h('div', { class: 'd-than' }, than),
      nut?.length ? h('div', { class: 'd-chan' }, nut.map(([t, v, l]) => h('button', { type: 'button', class: 'nut ' + (l || ''), onclick: () => tra(v) }, t))) : null));
    d.addEventListener('cancel', e => { e.preventDefault(); tra(undefined); });
    document.body.append(d); d.showModal();
    d.querySelector('.d-chan .chinh')?.focus();
  });
}
export function hoiChu(tieuDe, moTa, mac = '') {
  return new Promise(xong => {
    const i = h('input', { type: 'text', value: mac, maxlength: 60, required: true });
    const d = h('dialog', { class: 'hep' }, h('form', { method: 'dialog', onsubmit: e => { e.preventDefault(); const v = i.value.trim(); if (v) { d.close(); d.remove(); xong(v); } } },
      h('div', { class: 'd-dau' }, h('h2', null, tieuDe)), h('div', { class: 'd-than luoi' }, h('p', { class: 'mo' }, moTa), i),
      h('div', { class: 'd-chan' }, h('button', { type: 'button', class: 'nut', onclick: () => { d.close(); d.remove(); xong(null); } }, 'Để sau'), h('button', { class: 'nut chinh' }, 'Lưu'))));
    d.addEventListener('cancel', () => { d.remove(); xong(null); });
    document.body.append(d); d.showModal(); i.focus();
  });
}

// moForm mở biểu mẫu thêm/sửa một bản ghi, dựng theo khai báo cột của máy chủ.
export function moForm(bang, giaTri = {}, { tieuDe, cot, an = [], khoa = [], gui, chu, sauDoi } = {}) {
  const b = S.meta[bang], id = giaTri.id;
  const ds = (cot ? cot.map(t => cotMeta(bang, t)) : b.cot).filter(c => !an.includes(c.ten));
  const o1 = {};
  const chonCua = c => {
    if (c.kieu !== 'noi') return null;
    const da = o1.du_an_id ? o1.du_an_id.lay() : giaTri.du_an_id;
    let ds = S.bang[c.noi];
    if (['hang_muc', 'hop_dong'].includes(c.noi)) ds = ds.filter(d => d.du_an_id === da);
    if (c.noi === 'du_an') ds = ds.filter(d => S.tinh.du_an[d.id].trong_nam || d.id === giaTri.du_an_id);
    return ds.map(d => [d.id, tenNoi(c.noi, d.id)]);
  };
  const than = h('div', { class: 'o-nhap' });
  const loi = h('div', { class: 'loi', role: 'alert' });
  const dungO = c => {
    const v = id || giaTri[c.ten] != null ? giaTri[c.ten] : c.mac;
    const x = oNhap(c, v, { chon: chonCua(c), luon: c.kieu === 'noi' && !c.bat_buoc ? '— không —' : null });
    if (khoa.includes(c.ten)) x.nhap.disabled = true;
    const phu = c.kieu === 'tien' ? h('span', { class: 'phu' }, 'Nhập theo ' + donViTen()) : null;
    if (phu) x.nhap.addEventListener('input', () => { phu.textContent = nhacTien(x.nhap) || 'Nhập theo ' + donViTen(); });
    o1[c.ten] = x;
    return h('label', { class: c.kieu === 'dai' || c.noi === 'du_an' ? 'rong' : '', 'data-c': c.ten }, h('span', null, c.nhan + (c.bat_buoc ? ' *' : '')), x.el, phu);
  };
  than.append(...ds.map(dungO));
  if (o1.du_an_id) o1.du_an_id.nhap.addEventListener('change', () => {
    for (const c of ds) if (['hang_muc', 'hop_dong'].includes(c.noi)) { giaTri = { ...giaTri, [c.ten]: null }; than.querySelector(`[data-c=${c.ten}]`).replaceWith(dungO(c)); }
  });
  const f = h('form', { onsubmit: async e => {
    e.preventDefault(); loi.textContent = '';
    const moi = {};
    for (const c of ds) { try { moi[c.ten] = o1[c.ten].lay(); } catch (x) { loi.textContent = `${c.nhan}: ${x.message}`; o1[c.ten].nhap.focus(); return; } }
    const thieu = ds.find(c => c.bat_buoc && moi[c.ten] == null);
    if (thieu) { loi.textContent = 'Chưa nhập ' + thieu.nhan; o1[thieu.ten].nhap.focus(); return; }
    luu.disabled = true;
    try {
      if (id) {
        const doi = Object.fromEntries(Object.entries(moi).filter(([k, v]) => (v ?? null) !== (giaTri[k] ?? null)));
        if (Object.keys(doi).length) { d.close(); if (!await ghiSua(bang, giaTri, doi)) { if (d.isConnected) d.showModal(); return; } }
      } else {
        if (!await canTen()) return;
        const r = gui ? await gui({ ...giaTri, ...moi }) : await ghiTao(bang, { ...giaTri, ...moi });
        if (!r) return;
        nhac('Đã thêm ' + b.nhan.toLowerCase());
      }
      d.close(); d.remove();
    } catch (x) { loi.textContent = x.message; } finally { luu.disabled = false; }
  } });
  const luu = h('button', { class: 'nut chinh' }, id ? 'Lưu' : 'Thêm');
  const d = h('dialog', null, f);
  f.append(h('div', { class: 'd-dau' }, h('h2', null, tieuDe || (id ? 'Sửa ' : 'Thêm ') + b.nhan.toLowerCase()), h('button', { class: 'bieu-tuong', type: 'button', 'aria-label': 'Đóng', onclick: () => { d.close(); d.remove(); } }, '✕')),
    h('div', { class: 'd-than' }, chu && h('p', { class: 'mo' }, chu), than, loi),
    h('div', { class: 'd-chan' }, id && h('button', { type: 'button', class: 'nut nguy', onclick: async () => { d.close(); if (await ghiXoa(bang, giaTri, giaTri.ten || giaTri.so_hieu || giaTri.noi_dung)) d.remove(); else d.showModal(); } }, 'Xoá'), h('span', { class: 'day' }),
      h('button', { type: 'button', class: 'nut', onclick: () => { d.close(); d.remove(); } }, 'Bỏ qua'), luu));
  d.addEventListener('cancel', () => d.remove());
  document.body.append(d); d.showModal();
  sauDoi?.(o1);
  Object.values(o1).find(x => !x.nhap.disabled && !x.nhap.value)?.nhap.focus();
}

// ---------- chú thích khi rê chuột ----------
let meo;
export function chiu(el, noiDung) {
  const hien = e => {
    meo ??= document.body.appendChild(h('div', { id: 'meo' }));
    meo.replaceChildren(...[noiDung()].flat(9)); meo.hidden = false;
    const r = meo.getBoundingClientRect(), b = el.getBoundingClientRect();
    const x = e.clientX ?? b.left, y = e.clientY ?? b.top;
    meo.style.left = Math.max(6, Math.min(x + 14, innerWidth - r.width - 8)) + 'px';
    meo.style.top = (y + 18 + r.height > innerHeight ? y - r.height - 12 : y + 18) + 'px';
  };
  el.addEventListener('pointermove', hien); el.addEventListener('focus', hien);
  for (const t of ['pointerleave', 'blur', 'click']) el.addEventListener(t, () => { if (meo) meo.hidden = true; });
  return el;
}
export const anMeo = () => { if (meo) meo.hidden = true; };
export const cap = (a, b) => h('div', { class: 'cap' }, h('span', null, a), h('span', null, b));

// Chép vào bộ nhớ tạm. Trang mở qua http://ip nên trình duyệt không cho navigator.clipboard.
export function chep(chu) {
  const t = h('textarea', { value: chu, style: { position: 'fixed', opacity: 0 } });
  document.body.append(t); t.select();
  const ok = document.execCommand('copy'); t.remove();
  nhac(ok ? 'Đã chép, dán vào Zalo hoặc thư' : 'Trình duyệt không cho chép', { hong: !ok });
}

// Danh sách dự án theo năm, ô tìm kiếm và bộ lọc chung.
export function duAnLoc() {
  const t = khongDau(S.tim.trim()), l = S.loc;
  return S.bang.du_an.filter(d => {
    const x = S.tinh.du_an[d.id];
    if (!x.trong_nam || l.ct && d.chuong_trinh_id !== +l.ct || l.pt && d.phu_trach !== l.pt) return false;
    if (l.dg === '!' ? !(x.qua_han || x.vuong) : l.dg && x.danh_gia !== l.dg) return false;
    return !t || khongDau([d.ma, d.ten, d.ten_day_du, d.phu_trach, d.ghi_chu].join(' ')).includes(t);
  });
}
export function thanhLoc() {
  const chon = (k, tat, ds) => h('select', { 'aria-label': tat, onchange: e => { S.loc[k] = e.target.value; ve(); } }, h('option', { value: '' }, tat), ds.map(([v, t]) => h('option', { value: v, selected: String(S.loc[k]) === String(v) }, t)));
  const co = S.loc.ct || S.loc.pt || S.loc.dg;
  return [
    chon('ct', 'Mọi chương trình', S.bang.chuong_trinh.map(c => [c.id, c.ma + ' · ' + c.ten])),
    chon('pt', 'Mọi người phụ trách', goiY([['du_an', 'phu_trach']]).map(x => [x, x])),
    chon('dg', 'Mọi đánh giá', [['!', 'Có quá hạn hoặc vướng mắc'], ...cotMeta('du_an', 'danh_gia').chon.filter(x => x !== 'Tự động').map(x => [x, x])]),
    co && h('button', { class: 'nut', onclick: () => { S.loc = { ct: '', pt: '', dg: '' }; ve(); } }, 'Bỏ lọc'),
  ];
}
export const bao = c => h('div', { class: 'bao ' + c.muc }, h('i', { 'aria-hidden': 'true' }, c.muc === 'do' ? '!' : '▲'), h('span', null, c.chu));
