package main

import (
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"sort"
	"strings"
)

// Chương trình không có đăng nhập, nên lớp bảo vệ là: chỉ máy trong mạng nội bộ
// mới vào được, và trang web lạ mở trên máy trong mạng không mượn được trình duyệt
// để gọi vào đây.

var mangNoiBo = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "169.254.0.0/16", "fe80::/10", "fc00::/7"}

type BaoVe struct {
	mang []netip.Prefix
	host map[string]bool // tên máy được phép thêm
}

// TaoBaoVe: mang rỗng thì cho mọi dải địa chỉ nội bộ; có thì chỉ các dải đó và chính máy chủ.
func TaoBaoVe(mang, host string) (*BaoVe, error) {
	ds := mangNoiBo
	if strings.TrimSpace(mang) != "" {
		ds = append([]string{"127.0.0.0/8", "::1/128"}, strings.Split(mang, ",")...)
	}
	b := &BaoVe{host: map[string]bool{}}
	for _, s := range ds {
		p, err := netip.ParsePrefix(strings.TrimSpace(s))
		if err != nil {
			return nil, fmt.Errorf("dải mạng %q không đúng, ví dụ đúng: 192.168.1.0/24", s)
		}
		b.mang = append(b.mang, p.Masked())
	}
	for _, h := range strings.Split(host, ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h != "" {
			b.host[h] = true
		}
	}
	return b, nil
}

func (b *BaoVe) diaChiDuoc(s string) bool {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return false
	}
	a = a.Unmap().WithZone("")
	for _, p := range b.mang {
		if p.Contains(a) {
			return true
		}
	}
	return false
}

func tachHost(h string) string {
	if x, _, err := net.SplitHostPort(h); err == nil {
		h = x
	}
	return strings.ToLower(strings.TrimSuffix(strings.Trim(h, "[]"), "."))
}

// hostDuoc chặn kiểu tấn công trỏ một tên miền ngoài Internet về địa chỉ nội bộ.
func (b *BaoVe) hostDuoc(h string) bool {
	h = tachHost(h)
	if h == "" {
		return false
	}
	if b.host[h] || h == "localhost" {
		return true
	}
	if a, err := netip.ParseAddr(h); err == nil {
		a = a.Unmap().WithZone("")
		return a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast()
	}
	if !strings.Contains(h, ".") {
		return true // tên máy Windows, ví dụ http://may-phong-dt:8080
	}
	return strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".lan")
}

func ipCua(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (b *BaoVe) Boc(tiep http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Cố ý không đọc X-Forwarded-For: ai cũng tự ghi được tiêu đề đó.
		if !b.diaChiDuoc(ipCua(r)) {
			http.Error(w, "Chương trình chỉ dùng trong mạng nội bộ.", http.StatusForbidden)
			return
		}
		if !b.hostDuoc(r.Host) {
			http.Error(w, "Địa chỉ truy cập không được phép. Hãy mở bằng địa chỉ IP nội bộ của máy chủ.", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" {
			u, err := url.Parse(o)
			if err != nil || !strings.EqualFold(u.Host, r.Host) {
				http.Error(w, "Yêu cầu đến từ trang khác, đã từ chối.", http.StatusForbidden)
				return
			}
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-QLDA") != "1" {
			http.Error(w, "Yêu cầu không đến từ chương trình, đã từ chối.", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		tiep.ServeHTTP(w, r)
	})
}

// diaChiMay liệt kê các địa chỉ để máy khác trong mạng mở.
func diaChiMay(b *BaoVe, cong string) []string {
	ds := []string{}
	as, _ := net.InterfaceAddrs()
	for _, a := range as {
		n, ok := a.(*net.IPNet)
		if !ok || n.IP.To4() == nil || n.IP.IsLoopback() || n.IP.IsLinkLocalUnicast() || !b.diaChiDuoc(n.IP.String()) {
			continue
		}
		ds = append(ds, "http://"+n.IP.String()+":"+cong)
	}
	sort.Strings(ds)
	return ds
}
