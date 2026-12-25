import { S, h, s, goi, taiLai, datVe, nhac, baoLoi, canTen, hopThoai, moForm, o, so, ghiXoa, chep, anMeo } from './nen.js';
import { tongQuan, duAn, chiTiet, gantt, donDoc, bangNhatKy, datVe2 } from './man-tien-do.js';
import { nguonVon, datVe3 } from './man-von.js';

const man = document.getElementById('man'), menu = document.getElementById('menu'), dau = document.getElementById('dau');
const ICON = {
  'tong-quan': 'M4 13h6V4H4zM14 20h6V4h-6zM4 20h6v-3H4z', 'du-an': 'M4 6h16M8 12h12M8 18h12M4 12h.01M4 18h.01', gantt: 'M4 6h9M8 12h9M12 18h8', von: 'M3 7h18v11H3zM3 11h18M7 15h3',
  'don-doc': 'M12 4a6 6 0 0 1 6 6c0 5 2 6 2 6H4s2-1 2-6a6 6 0 0 1 6-6zM10 20h4', 'nhat-ky': 'M12 7v5l3 2M4 12a8 8 0 1 0 2.5-5.8M4 4v4h4', 'cai-dat': 'M4 7h10M18 7h2M4 17h2M10 17h10M16 5v4M8 15v4',
};
const MAN = [['tong-quan', 'Tổng quan'], ['du-an', 'Dự án'], ['gantt', 'Gantt'], ['von', 'Nguồn vốn'], ['don-doc', 'Đôn đốc'], ['nhat-ky', 'Nhật ký'], ['cai-dat', 'Cài đặt']];
const duong = () => { const [a, b] = location.hash.slice(1).split('/'); return [MAN.some(m => m[0] === a) ? a : 'tong-quan', b]; };
const cauHinh = k => S.bang.cau_hinh.find(c => c.khoa === k)?.gia_tri || '';
let truoc = '';

function veDau() {
  const ten = cauHinh('ten_don_vi') || 'Quản lý dự án';
  document.title = ten;
  const coTim = dau.contains(document.activeElement) && document.activeElement.type === 'search';
  if (coTim) { // đang gõ tìm kiếm: chỉ đổi phần khác, giữ nguyên ô
    dau.querySelector('.nguoi').replaceWith(veNguoi()); return;
  }
  dau.replaceChildren(h('div', { class: 'ten' }, ten), h('span', { class: 'day' }), h('span', { class: 'mat-noi an', id: 'mat-noi' }, 'Mất kết nối, đang thử lại…'),
    h('input', { type: 'search', class: 'tim', placeholder: 'Tìm mã, tên, người phụ trách ( / )', 'aria-label': 'Tìm kiếm', value: S.tim, oninput: e => { S.tim = e.target.value; clearTimeout(veDau.hen); veDau.hen = setTimeout(() => { if (['tong-quan', 'nhat-ky', 'cai-dat'].includes(duong()[0]) || duong()[1] && duong()[0] === 'du-an') location.hash = '#du-an'; else ve(); }, 180); } }),
    h('select', { 'aria-label': 'Năm kế hoạch', onchange: e => { S.nam = +e.target.value; localStorage.qldaNam = S.nam; taiLai().catch(baoLoi); } }, S.tinh.ds_nam.map(n => h('option', { value: n, selected: n === S.nam }, 'Năm ' + n)), h('option', { value: 0, selected: !S.nam }, 'Mọi năm')),
    h('select', { 'aria-label': 'Đơn vị tiền', onchange: e => { S.donVi = localStorage.qldaDonVi = e.target.value; ve(); } }, h('option', { value: 'trieu', selected: S.donVi === 'trieu' }, 'Triệu đồng'), h('option', { value: 'dong', selected: S.donVi === 'dong' }, 'Đồng')),
    veNguoi(), h('button', { class: 'nut be', title: 'Tên ghi vào nhật ký khi bạn sửa. Bấm để đổi.', onclick: async () => { S.ten = ''; if (!await canTen()) S.ten = localStorage.qldaTen || ''; ve(); } }, S.ten || 'Nhập tên'));
}
const chuDau = t => t.trim().split(/\s+/).slice(-2).map(x => x[0]).join('').toUpperCase();
const veNguoi = () => { const ds = S.nguoi.filter(t => t !== S.ten); return h('div', { class: 'nguoi', title: ds.length ? 'Đang mở chương trình: ' + ds.join(', ') : '' }, ds.slice(0, 5).map(t => h('span', { title: t + ' đang mở chương trình' }, chuDau(t))), ds.length > 5 && h('span', null, '+' + (ds.length - 5))); };

function ve() {
  const [m, b] = duong(), khoa = location.hash;
  anMeo();
  const cuon = khoa === truoc ? [man.scrollTop, ...[...man.querySelectorAll('.cuon')].map(x => [x.scrollLeft, x.scrollTop])] : null;
  veDau();
  const quaHan = S.tinh.qua_han;
  menu.replaceChildren(...MAN.map(([k, t]) => h('a', { href: '#' + k, 'aria-current': k === m ? 'page' : null }, s('svg', { viewBox: '0 0 24 24', 'aria-hidden': 'true' }, s('path', { d: ICON[k] })), t, k === 'don-doc' && quaHan > 0 && h('b', { title: quaHan + ' hạng mục quá hạn' }, so(quaHan)))));
  let than;
  try {
    than = { 'tong-quan': tongQuan, 'du-an': () => b ? chiTiet(+b) : duAn(napExcel), gantt, von: () => nguonVon(b), 'don-doc': donDoc, 'nhat-ky': nhatKy, 'cai-dat': caiDat }[m]();
  } catch (e) { console.error(e); than = h('div', { class: 'the loi' }, 'Màn hình này bị lỗi: ' + e.message); }
  man.replaceChildren(...[than].flat(9).filter(Boolean));
  if (cuon) { man.scrollTop = cuon[0]; [...man.querySelectorAll('.cuon')].forEach((x, i) => { if (cuon[i + 1]) [x.scrollLeft, x.scrollTop] = cuon[i + 1]; }); } else man.scrollTop = 0;
  truoc = khoa;
  if (S.sauKhiVe) {
    const { khoa: k, mo } = S.sauKhiVe; S.sauKhiVe = null;
    const td = [...man.querySelectorAll('td.o')].find(x => x.dataset.o === k);
    td?.focus({ preventScroll: true }); td?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
    if (mo) td?.moSua();
  }
}
datVe(ve); datVe2(ve); datVe3(ve);

// ---------- Nhật ký
const NK = { tim: '', hd: '' };
function nhatKy() {
  const khung = h('div', { class: 'cuon cao' }, h('p', { class: 'mo', style: { padding: '12px' } }, 'Đang tải…'));
  let ds = [];
  const nap = async (tiep) => {
    try {
      const r = await goi('GET', `/api/nhat-ky?tim=${encodeURIComponent(NK.tim)}&hanh_dong=${NK.hd}` + (tiep ? '&truoc=' + ds.at(-1).id : ''));
      ds = tiep ? ds.concat(r) : r;
      khung.replaceChildren(bangNhatKy(ds), ...(r.length === 200 ? [h('button', { class: 'nut', style: { margin: '10px' }, onclick: () => nap(true) }, 'Xem thêm')] : []));
    } catch (e) { baoLoi(e); }
  };
  nap();
  let hen;
  return [h('div', { class: 'hang' }, h('h1', null, 'Nhật ký'), h('input', { type: 'search', placeholder: 'Tìm người sửa, mã, tên', value: NK.tim, oninput: e => { NK.tim = e.target.value; clearTimeout(hen); hen = setTimeout(nap, 250); } }),
    h('div', { class: 'nhom-nut' }, [['', 'Tất cả'], ['sua', 'Sửa'], ['tao', 'Thêm'], ['xoa', 'Đã xoá']].map(([k, t]) => h('button', { 'aria-pressed': String(NK.hd === k), onclick: () => { NK.hd = k; ve(); } }, t)))), khung];
}

// ---------- Cài đặt
function caiDat() {
  const the = (tieu, nut, ...than) => h('section', { class: 'the' }, h('div', { class: 'dau-the' }, h('h2', null, tieu), h('span', { class: 'day' }), nut), than);
  const xoa = (b, d, t) => h('td', null, h('button', { class: 'bieu-tuong', title: 'Xoá', 'aria-label': 'Xoá ' + t, onclick: () => ghiXoa(b, d, t) }, '✕'));
  const bang = (b, cot) => h('table', null, h('thead', null, h('tr', null, cot.map(c => h('th', null, S.meta[b].cot.find(x => x.ten === c).nhan)), h('th'))), h('tbody', null, S.bang[b].map(d => h('tr', { class: 'dong' }, cot.map(c => o(b, d, c)), xoa(b, d, d.ten)))));
  const mc = h('div', null, h('p', { class: 'mo' }, 'Đang tải…'));
  goi('GET', '/api/may-chu').then(j => mc.replaceChildren(
    h('p', null, 'Gửi địa chỉ này cho các máy khác trong mạng:'), h('div', { class: 'hang', style: { margin: '6px 0 12px' } }, (j.dia_chi.length ? j.dia_chi : [location.origin]).map(u => h('button', { class: 'nut', title: 'Bấm để chép', onclick: () => chep(u) }, h('b', null, u)))),
    h('p', null, h('span', { class: 'mo' }, 'Tệp dữ liệu: '), j.tep), h('p', { class: 'mo' }, j.sao_luu.length ? `Tự sao lưu mỗi ngày vào thư mục sao-luu, giữ 30 bản. Mới nhất: ${j.sao_luu[0].ten} (${so(j.sao_luu[0].kb)} KB).` : 'Chưa có bản sao lưu nào.'),
    h('div', { class: 'hang', style: { marginTop: '10px' } }, h('a', { class: 'nut', href: '/api/sao-luu' }, 'Tải bản sao dữ liệu'), h('a', { class: 'nut', href: '/api/xuat.xlsx?nam=0' }, 'Xuất tất cả ra Excel'), h('button', { class: 'nut', onclick: napExcel }, 'Nạp Excel')),
    h('div', { class: 'hang', style: { marginTop: '14px' } }, h('b', null, 'Phiên bản ' + j.phien_ban), j.tai_cho ? h('button', { class: 'nut', onclick: capNhatBan }, 'Cập nhật chương trình') : h('span', { class: 'mo' }, 'Cập nhật chương trình: mở trang này trên máy chủ bằng địa chỉ http://localhost' + (location.port ? ':' + location.port : ''))),
    j.loi_cap_nhat && h('p', { class: 'loi' }, 'Lần cập nhật vừa rồi chưa thành, đang dùng lại bản cũ: ' + j.loi_cap_nhat))).catch(baoLoi);
  const giaoDien = localStorage.qldaMau || '';
  return [h('div', { class: 'hang' }, h('h1', null, 'Cài đặt'), h('span', { class: 'day' }), h('select', { 'aria-label': 'Nền sáng hoặc tối', onchange: e => { localStorage.qldaMau = e.target.value; datMau(); } }, [['', 'Nền theo máy'], ['light', 'Nền sáng'], ['dark', 'Nền tối']].map(([k, t]) => h('option', { value: k, selected: giaoDien === k }, t)))),
    h('div', { class: 'luoi' }, the('Máy chủ và sao lưu', null, mc),
      the('Chung', null, h('table', null, h('tbody', null, S.bang.cau_hinh.map(c => h('tr', { class: 'dong' }, h('td', null, c.mo_ta || c.khoa), o('cau_hinh', c, 'gia_tri')))))),
      h('div', { class: 'luoi hai', style: { margin: 0 } }, the('Chương trình đầu tư', h('button', { class: 'nut be', onclick: () => moForm('chuong_trinh', { ma: 'CT' + (S.bang.chuong_trinh.length + 1), thu_tu: S.bang.chuong_trinh.length + 1 }) }, 'Thêm'), bang('chuong_trinh', ['ma', 'ten', 'thu_tu'])), the('Nguồn vốn', h('button', { class: 'nut be', onclick: () => moForm('nguon_von', { thu_tu: S.bang.nguon_von.length + 1 }) }, 'Thêm'), bang('nguon_von', ['ten', 'thu_tu']))),
      the('Loại dự án và mẫu hạng mục', h('button', { class: 'nut be', onclick: () => moForm('loai_du_an') }, 'Thêm loại'), h('p', { class: 'mo' }, 'Khi thêm dự án, chương trình tạo các hạng mục dưới đây và tính hạn = ngày bắt đầu + số ngày. Sửa mẫu không ảnh hưởng dự án đã có.'),
        S.bang.loai_du_an.map(l => h('details', { style: { marginTop: '8px' }, open: S.mo.has('l' + l.id), ontoggle: e => { e.target.open ? S.mo.add('l' + l.id) : S.mo.delete('l' + l.id); } }, h('summary', { class: 'dam' }, l.ten), h('table', null, h('thead', null, h('tr', null, ['Mã con', 'Tên', 'Cấp', 'Xong ở ngày thứ', 'Căn cứ', ''].map(x => h('th', null, x)))), h('tbody', null, S.bang.mau_hang_muc.filter(x => x.loai_id === l.id).map(x => h('tr', { class: 'dong' }, ['ma_con', 'ten', 'cap', 'ngay_thu', 'ghi_chu'].map(c => o('mau_hang_muc', x, c)), xoa('mau_hang_muc', x, x.ten))))), h('div', { class: 'hang', style: { marginTop: '6px' } }, h('button', { class: 'nut be', onclick: () => moForm('mau_hang_muc', { loai_id: l.id }, { an: ['loai_id'] }) }, 'Thêm hạng mục mẫu'), h('button', { class: 'nut be', onclick: () => moForm('loai_du_an', l) }, 'Đổi tên, xoá loại'))))))];
}

// ---------- Cập nhật chương trình: chỉ trên máy chủ, tệp phải có chữ ký
let dangCapNhat = false;
function capNhatBan() {
  const chon = h('input', { type: 'file', accept: '.zip' });
  chon.onchange = async () => {
    const f = chon.files[0];
    if (!f) return;
    nhac('Đang kiểm tra tệp…');
    try {
      const k = await goi('POST', '/api/cap-nhat', f, true);
      const than = [h('p', null, `Đang dùng bản ${k.dang_dung}. Tệp này là bản `, h('b', null, k.phien_ban), ', chữ ký đúng.'),
        k.noi_dung && h('ul', null, k.noi_dung.split('\n').filter(Boolean).map(x => h('li', null, x))),
        h('p', { class: 'mo' }, 'Mọi máy sẽ mất kết nối khoảng nửa phút rồi tự vào lại. Báo đồng nghiệp lưu ô đang sửa. Số liệu được sao lưu trước; bản mới không chạy được thì tự quay lại bản cũ.')];
      if (!await hopThoai('Cập nhật chương trình', than, [['Để sau', false], ['Cập nhật ngay', true, 'chinh']])) return;
      dangCapNhat = true;
      await goi('POST', '/api/cap-nhat?ghi=1', f, true);
      hopThoai('Đang cập nhật…', [h('p', null, 'Đừng đóng cửa sổ màu đen. Trang này tự tải lại khi xong.')], []);
      for (let i = 0; i < 180; i++) {
        await new Promise(x => setTimeout(x, 1000));
        const j = await goi('GET', '/api/may-chu').catch(() => null);
        if (j && (j.phien_ban === k.phien_ban || j.loi_cap_nhat)) return location.reload();
      }
      throw new Error('Chưa thấy chương trình chạy lại. Hãy xem cửa sổ màu đen trên máy chủ, hoặc bấm đúp qlda.exe.');
    } catch (e) { dangCapNhat = false; document.querySelectorAll('dialog').forEach(d => d.remove()); baoLoi(e); }
  };
  chon.click();
}

// ---------- Nạp Excel: xem trước rồi mới ghi
async function napExcel() {
  const chon = h('input', { type: 'file', accept: '.xlsx' });
  chon.onchange = async () => {
    const f = chon.files[0];
    if (!f || !await canTen()) return;
    nhac('Đang đọc tệp…');
    try {
      const k = await goi('POST', '/api/nap-excel', f, true);
      const ds = (tieu, x, cot) => x.length > 0 && h('details', { open: x.length < 30, style: { marginTop: '10px' } }, h('summary', { class: 'dam' }, `${tieu} (${so(x.length)})`), h('table', null, h('tbody', null, x.slice(0, 300).map(d => h('tr', null, h('td', { class: 'mo nho' }, d.noi), h('td', null, d.cot), h('td', { class: 'dai' }, cot && (d.cu || d.moi) ? [d.cu || '(trống)', ' → ', h('b', null, d.moi)] : d.moi))))));
      const coDoi = k.them.length + k.sua.length;
      const than = [h('p', null, k.loi.length ? 'Tệp có lỗi, sửa trong Excel rồi nạp lại. Chưa có gì được ghi.' : coDoi ? 'Chưa ghi gì. Kiểm tra rồi bấm Ghi vào chương trình.' : 'Tệp giống hệt số liệu đang có, không có gì để ghi.'), ds('Lỗi', k.loi), ds('Sửa', k.sua, true), ds('Thêm mới', k.them), ds('Bỏ qua', k.bo_qua, true)];
      if (await hopThoai('Nạp ' + f.name, than, k.loi.length || !coDoi ? [['Đóng', false]] : [['Không ghi', false], ['Ghi vào chương trình', true, 'chinh']], { hep: false })) {
        const r = await goi('POST', '/api/nap-excel?ghi=1', f, true);
        await taiLai();
        nhac(`Đã thêm ${so(r.them.length)}, sửa ${so(r.sua.length)} ô`, { nut: 'Hoàn tác cả lần nạp', bam: () => goi('POST', '/api/hoan-tac-lo/' + r.lo, {}).then(taiLai).catch(baoLoi) });
      }
    } catch (e) { baoLoi(e); }
  };
  chon.click();
}

// ---------- khởi động
const datMau = () => { const m = localStorage.qldaMau; if (m) document.documentElement.dataset.theme = m; else delete document.documentElement.dataset.theme; };
datMau();
let nguon, banDangMo;
function nghe() {
  nguon?.close();
  nguon = new EventSource('/api/su-kien?ten=' + encodeURIComponent(S.ten));
  const noi = ok => document.getElementById('mat-noi')?.classList.toggle('an', ok);
  let hen;
  nguon.addEventListener('moi', e => { noi(true); if (+e.data !== S.rev) { clearTimeout(hen); hen = setTimeout(() => taiLai().catch(() => {}), 120); } });
  nguon.addEventListener('nguoi', e => { S.nguoi = JSON.parse(e.data); dau.querySelector('.nguoi')?.replaceWith(veNguoi()); });
  // Máy chủ vừa lên bản khác: tải lại trang để dùng giao diện mới, chờ nếu đang sửa dở.
  nguon.addEventListener('ban', e => {
    banDangMo ??= e.data;
    const tai = () => { if (e.data === banDangMo || dangCapNhat) return; S.dangSua || document.querySelector('dialog[open]') ? setTimeout(tai, 2000) : location.reload(); };
    tai();
  });
  nguon.addEventListener('cap-nhat', e => { if (!dangCapNhat) nhac('Chương trình đang lên bản ' + e.data + ', chờ khoảng nửa phút.'); });
  nguon.onerror = () => { noi(false); if (nguon.readyState === 2) setTimeout(nghe, 5000); };
}
document.addEventListener('doi-ten', nghe);
addEventListener('hashchange', () => { S.dangSua = null; ve(); });
addEventListener('keydown', e => { if (e.key === '/' && !/INPUT|TEXTAREA|SELECT/.test(e.target.tagName) && !e.target.closest('td.o,dialog')) { e.preventDefault(); dau.querySelector('.tim').focus(); } });
// Qua nửa đêm: tính lại số ngày còn/quá hạn dù không ai sửa.
setInterval(() => { const d = new Date(), x = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`; if (S.tinh && x !== S.tinh.hom_nay && !S.dangSua) taiLai().catch(() => {}); }, 10 * 60e3);

(async () => {
  try {
    const luu = localStorage.qldaNam;
    S.nam = luu != null ? +luu : new Date().getFullYear();
    await taiLai();
    if (luu == null && !S.tinh.tong.so_du_an) { S.nam = 0; await taiLai(); }
    nghe();
  } catch (e) { man.replaceChildren(h('div', { class: 'the loi' }, e.message, h('p', null, h('button', { class: 'nut', onclick: () => location.reload() }, 'Thử lại')))); }
})();
