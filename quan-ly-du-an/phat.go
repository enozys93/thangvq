package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Phat báo cho mọi trình duyệt đang mở biết có số liệu mới và ai đang xem.
type Phat struct {
	mu   sync.Mutex
	nghe map[chan string]string
}

func TaoPhat() *Phat { return &Phat{nghe: map[chan string]string{}} }

func (p *Phat) gui(s string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for c := range p.nghe {
		select {
		case c <- s:
		default: // máy chậm: bỏ qua, lần sau nó tải lại toàn bộ nên không mất gì
		}
	}
}

func (p *Phat) CoMoi(rev int64) { p.gui(fmt.Sprintf("event: moi\ndata: %d\n\n", rev)) }

func (p *Phat) baoNguoi() {
	p.mu.Lock()
	co := map[string]bool{}
	for _, t := range p.nghe {
		if t != "" {
			co[t] = true
		}
	}
	p.mu.Unlock()
	ds := []string{}
	for t := range co {
		ds = append(ds, t)
	}
	sort.Strings(ds)
	s, _ := json.Marshal(ds)
	p.gui("event: nguoi\ndata: " + string(s) + "\n\n")
}

func (p *Phat) ServeHTTP(w http.ResponseWriter, r *http.Request, rev int64, ten string) {
	rc := http.NewResponseController(w)
	rc.SetWriteDeadline(time.Time{})
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	c := make(chan string, 16)
	p.mu.Lock()
	p.nghe[c] = ten
	c <- "event: ban\ndata: " + phienBan + "\n\n" // khác bản đang mở thì trình duyệt tải lại trang
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		delete(p.nghe, c)
		p.mu.Unlock()
		p.baoNguoi()
	}()
	fmt.Fprintf(w, "retry: 3000\nevent: moi\ndata: %d\n\n", rev)
	if rc.Flush() != nil {
		return
	}
	p.baoNguoi()
	nhip := time.NewTicker(25 * time.Second)
	defer nhip.Stop()
	for {
		s := ": con-song\n\n"
		select {
		case <-r.Context().Done():
			return
		case s = <-c:
		case <-nhip.C:
		}
		if _, err := fmt.Fprint(w, s); err != nil {
			return
		}
		if rc.Flush() != nil {
			return
		}
	}
}
