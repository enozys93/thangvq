// Quản lý dự án đầu tư trong mạng LAN: theo dõi tiến độ và nguồn vốn.
// Một tệp chạy, một tệp dữ liệu, không cần cài thêm gì.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"
)

var phienBan = "1.2"

func main() {
	exe, _ := os.Executable()
	macDinh := filepath.Join(filepath.Dir(exe), "du-lieu", "qlda.db")
	tep := flag.String("du-lieu", macDinh, "tệp dữ liệu")
	cong := flag.Int("cong", 8080, "cổng")
	mang := flag.String("mang", "", "chỉ cho các dải mạng này vào, ví dụ 192.168.1.0/24,10.20.0.0/16 (bỏ trống: mọi dải nội bộ)")
	host := flag.String("host", "", "tên miền nội bộ được dùng để mở chương trình, cách nhau dấu phẩy")
	minhHoa := flag.Bool("minh-hoa", false, "nạp số liệu minh hoạ vào tệp dữ liệu mới")
	khongMo := flag.Bool("khong-mo", false, "không tự mở trình duyệt")
	inBan := flag.Bool("phien-ban", false, "in phiên bản rồi thoát")
	flag.Parse()
	if *inBan {
		fmt.Println(phienBan)
		return
	}
	if err := chay(*tep, *cong, *mang, *host, *minhHoa, *khongMo); err != nil {
		fmt.Println("\nKHÔNG CHẠY ĐƯỢC:", err)
		if runtime.GOOS == "windows" && os.Getenv(bienDangCapNhat) == "" {
			fmt.Println("\nBấm Enter để đóng.")
			fmt.Scanln()
		}
		os.Exit(1)
	}
}

func chay(tep string, cong int, mang, host string, minhHoa, khongMo bool) error {
	bv, err := TaoBaoVe(mang, host)
	if err != nil {
		return err
	}
	// Giữ cổng trước khi mở dữ liệu: bấm đúp hai lần thì bản thứ hai chỉ mở trình duyệt.
	so := strconv.Itoa(cong)
	l, err := net.Listen("tcp", ":"+so)
	if err != nil {
		if dangChay(so) {
			fmt.Println("Chương trình đang chạy sẵn, mở trình duyệt...")
			if !khongMo {
				moTrinhDuyet("http://localhost:" + so)
			}
			return nil
		}
		return fmt.Errorf("cổng %s đang có phần mềm khác dùng, hãy chạy lại với -cong 8090 (%w)", so, err)
	}
	k, err := MoKho(tep)
	if err != nil {
		return fmt.Errorf("mở tệp dữ liệu %s: %w", tep, err)
	}
	defer k.Dong()
	if err := k.KhoiTao(); err != nil {
		return err
	}
	if minhHoa {
		if err := k.NapMinhHoa(); err != nil {
			return err
		}
	}
	go func() {
		for {
			if err := k.SaoLuuNgay(); err != nil {
				log.Println("KHÔNG SAO LƯU ĐƯỢC:", err)
			}
			time.Sleep(time.Hour)
		}
	}()
	m := TaoMay(k, bv, so)
	m.loiCapNhat.Store(os.Getenv(bienLoiCapNhat))
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	s := m.MayChu("")

	fmt.Println("==============================================================")
	fmt.Println("  QUẢN LÝ DỰ ÁN - đang chạy. Đóng cửa sổ này là dừng chương trình.")
	fmt.Println("==============================================================")
	fmt.Println("  Trên máy này:            http://localhost:" + so)
	for _, d := range diaChiMay(bv, so) {
		fmt.Println("  Máy khác trong mạng:     " + d)
	}
	fmt.Println("  Tệp dữ liệu:             " + tep)
	fmt.Println()

	dung, huy := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM) // SIGTERM: trên Windows là lúc đóng cửa sổ
	defer huy()
	loi := make(chan error, 1)
	go func() { loi <- s.Serve(l) }()
	if !khongMo {
		moTrinhDuyet("http://localhost:" + so)
	}
	select {
	case err := <-loi:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case bm := <-m.capNhat:
		m.phat.gui("event: cap-nhat\ndata: " + bm.phieu.PhienBan + "\n\n")
		time.Sleep(time.Second) // để trình duyệt nhận xong câu trả lời
		s.Close()
		if err := k.DongHan(); err != nil {
			return err
		}
		return thayBan(exe, tep, so, thamSoMoLai(os.Args[1:]), bm)
	case <-dung.Done():
		fmt.Println("Đang dừng...")
		return s.Close()
	}
}

func dangChay(cong string) bool { return banDangChay(cong) != "" }

func moTrinhDuyet(u string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	case "darwin":
		exec.Command("open", u).Start()
	}
}
