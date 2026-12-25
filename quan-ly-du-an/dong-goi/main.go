// Lệnh dong-goi tạo khoá và ký gói cập nhật. Chỉ người phát hành dùng.
//
//	go run ./dong-goi -tao-khoa -khoa khoa-ky.txt
//	go run ./dong-goi -khoa khoa-ky.txt -exe qlda.exe -phien-ban 1.3 -noi-dung "..." -ra QLDA-cap-nhat-1.3.zip
package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"flag"
	"fmt"
	"os"
	"strings"

	"qlda/chuky"
)

func main() {
	khoa := flag.String("khoa", "", "tệp khoá bí mật")
	tao := flag.Bool("tao-khoa", false, "tạo khoá mới")
	exe := flag.String("exe", "", "tệp chạy cần đóng gói")
	pb := flag.String("phien-ban", "", "phiên bản")
	he := flag.String("he", "windows/amd64", "hệ điều hành/kiến trúc")
	nd := flag.String("noi-dung", "", "những gì mới, xuống dòng giữa các ý")
	ra := flag.String("ra", "", "tệp zip kết quả")
	flag.Parse()
	if err := chay(*khoa, *tao, *exe, *pb, *he, *nd, *ra); err != nil {
		fmt.Fprintln(os.Stderr, "LỖI:", err)
		os.Exit(1)
	}
}

func chay(khoa string, tao bool, exe, pb, he, nd, ra string) error {
	if khoa == "" {
		return fmt.Errorf("thiếu -khoa")
	}
	if tao {
		cong, bi, err := ed25519.GenerateKey(nil)
		if err != nil {
			return err
		}
		f, err := os.OpenFile(khoa, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) // không ghi đè khoá cũ
		if err != nil {
			return err
		}
		fmt.Fprintln(f, base64.StdEncoding.EncodeToString(bi.Seed()))
		fmt.Println(base64.StdEncoding.EncodeToString(cong))
		return f.Close()
	}
	b, err := os.ReadFile(khoa)
	if err != nil {
		return err
	}
	hat, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(hat) != ed25519.SeedSize {
		return fmt.Errorf("tệp khoá không đúng dạng")
	}
	if exe == "" || pb == "" || ra == "" {
		return fmt.Errorf("thiếu -exe, -phien-ban hoặc -ra")
	}
	e, err := os.ReadFile(exe)
	if err != nil {
		return err
	}
	z, err := chuky.Dong(ed25519.NewKeyFromSeed(hat), e, chuky.Phieu{PhienBan: pb, He: he, NoiDung: nd})
	if err != nil {
		return err
	}
	return os.WriteFile(ra, z, 0o644)
}
