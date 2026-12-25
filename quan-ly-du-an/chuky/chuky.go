// Package chuky định dạng gói cập nhật: một tệp zip gồm tệp chạy và chu-ky.json.
package chuky

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	TepChay = "qlda.exe"
	TepKy   = "chu-ky.json"
	toiDa   = 120 << 20
)

type Phieu struct {
	PhienBan string `json:"phien_ban"`
	He       string `json:"he"` // ví dụ windows/amd64
	SHA256   string `json:"sha256"`
	NoiDung  string `json:"noi_dung"` // những gì mới, mỗi dòng một ý
	ChuKy    string `json:"chu_ky"`
}

// thongDiep là phần được ký: đổi bất kỳ trường nào thì chữ ký sai.
func (p Phieu) thongDiep() []byte {
	b, _ := json.Marshal([]string{"qlda-cap-nhat-1", p.PhienBan, p.He, p.SHA256, p.NoiDung})
	return b
}

func bam(b []byte) string { x := sha256.Sum256(b); return hex.EncodeToString(x[:]) }

// Dong ký tệp chạy và đóng thành zip.
func Dong(khoa ed25519.PrivateKey, exe []byte, p Phieu) ([]byte, error) {
	p.SHA256 = bam(exe)
	p.ChuKy = base64.StdEncoding.EncodeToString(ed25519.Sign(khoa, p.thongDiep()))
	kj, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for _, t := range []struct {
		ten string
		nd  []byte
	}{{TepChay, exe}, {TepKy, kj}} {
		w, err := z.Create(t.ten)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(t.nd); err != nil {
			return nil, err
		}
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Mo đọc gói và chỉ trả về tệp chạy khi chữ ký đúng.
func Mo(khoaCongKhai string, goi []byte) (exe []byte, p Phieu, err error) {
	kc, err := base64.StdEncoding.DecodeString(khoaCongKhai)
	if err != nil || len(kc) != ed25519.PublicKeySize {
		return nil, p, errors.New("chương trình không có khoá kiểm chữ ký")
	}
	z, err := zip.NewReader(bytes.NewReader(goi), int64(len(goi)))
	if err != nil {
		return nil, p, errors.New("đây không phải tệp zip cập nhật")
	}
	doc := func(ten string, gioiHan int64) ([]byte, error) {
		for _, f := range z.File {
			if f.Name != ten {
				continue
			}
			r, err := f.Open()
			if err != nil {
				return nil, err
			}
			defer r.Close()
			b, err := io.ReadAll(io.LimitReader(r, gioiHan+1))
			if err == nil && int64(len(b)) > gioiHan {
				err = fmt.Errorf("%s quá lớn", ten)
			}
			return b, err
		}
		return nil, fmt.Errorf("gói cập nhật thiếu %s, hãy chọn đúng tệp zip cập nhật", ten)
	}
	kj, err := doc(TepKy, 1<<20)
	if err != nil {
		return nil, p, err
	}
	if err := json.Unmarshal(kj, &p); err != nil {
		return nil, p, errors.New("không đọc được phiếu chữ ký")
	}
	ky, err := base64.StdEncoding.DecodeString(p.ChuKy)
	if err != nil || !ed25519.Verify(kc, p.thongDiep(), ky) {
		return nil, p, errors.New("chữ ký không đúng: tệp này không phải bản cập nhật chính thức")
	}
	if exe, err = doc(TepChay, toiDa); err != nil {
		return nil, p, err
	}
	if bam(exe) != p.SHA256 {
		return nil, p, errors.New("tệp chạy không khớp chữ ký: gói bị hỏng hoặc bị sửa")
	}
	return exe, p, nil
}
