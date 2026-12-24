package domain

import (
	"fmt"
	"strings"
	"time"
)

// LoiKhoa là lỗi làm sạch/sinh khoá đối tượng (path-traversal).
type LoiKhoa string

func (e LoiKhoa) Error() string { return string(e) }

const (
	ErrKhoaRong      = LoiKhoa("khoá đối tượng rỗng")
	ErrKhoaTraversal = LoiKhoa("khoá đối tượng chứa thành phần nguy hiểm (path traversal)")
)

// SinhKhoaDoiTuong sinh KHOÁ ĐỐI TƯỢNG kho lưu trữ TỪ ĐỊNH DANH MÁY CHỦ (uuid phiên) +
// đuôi đã làm sạch — TUYỆT ĐỐI KHÔNG ghép tên tệp do client cung cấp (chống Path Traversal,
// ATTT-01). Bố cục: tep/<yyyy>/<mm>/<uuid>[.<duoi>].
//
// uuid phải do máy chủ sinh (phien_tai_len.id). duoi lấy từ LOẠI THẬT (magic bytes) hoặc đuôi
// đã làm sạch; mọi ký tự ngoài [a-z0-9] bị loại.
func SinhKhoaDoiTuong(uuid string, duoi string, luc time.Time) (string, error) {
	uuid = strings.TrimSpace(uuid)
	if uuid == "" || !idAnToan(uuid) {
		return "", ErrKhoaRong
	}
	duoi = locDuoiAnToan(duoi)
	key := fmt.Sprintf("tep/%04d/%02d/%s", luc.Year(), int(luc.Month()), uuid)
	if duoi != "" {
		key += "." + duoi
	}
	if err := KiemKhoaAnToan(key); err != nil {
		return "", err
	}
	return key, nil
}

// KiemKhoaAnToan chặn khoá đối tượng nguy hiểm: rỗng, tuyệt đối, chứa "..", ký tự điều khiển,
// backslash, hoặc phân đoạn rỗng/"." — phòng thủ sâu dù khoá do máy chủ sinh.
func KiemKhoaAnToan(key string) error {
	if strings.TrimSpace(key) == "" {
		return ErrKhoaRong
	}
	if strings.HasPrefix(key, "/") || strings.Contains(key, "\\") {
		return ErrKhoaTraversal
	}
	for _, r := range key {
		if r < 0x20 || r == 0x7f {
			return ErrKhoaTraversal
		}
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.Contains(seg, "..") {
			return ErrKhoaTraversal
		}
	}
	return nil
}

// LamSachTenTep làm sạch TÊN TỆP HIỂN THỊ do client gửi để LƯU SIÊU DỮ LIỆU (tep_luu_tru.ten_tep)
// — KHÔNG bao giờ dùng để dựng đường dẫn hệ thống. Loại thành phần thư mục, ký tự điều khiển,
// cắt độ dài. Nếu rỗng sau khi làm sạch → "tep".
func LamSachTenTep(ten string) string {
	// Bỏ mọi thành phần đường dẫn (client có thể gửi "../../x" hoặc "a\\b").
	ten = strings.ReplaceAll(ten, "\\", "/")
	if i := strings.LastIndex(ten, "/"); i >= 0 {
		ten = ten[i+1:]
	}
	var b strings.Builder
	for _, r := range ten {
		if r < 0x20 || r == 0x7f {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	out = strings.TrimLeft(out, ".") // chặn tên bắt đầu bằng dấu chấm (ẩn/".." còn sót)
	if len(out) > 255 {
		out = out[:255]
	}
	if out == "" {
		return "tep"
	}
	return out
}

// DuoiTuTen trích đuôi (sau dấu chấm cuối) từ tên tệp đã làm sạch.
func DuoiTuTen(ten string) string {
	ten = LamSachTenTep(ten)
	if i := strings.LastIndex(ten, "."); i >= 0 && i < len(ten)-1 {
		return locDuoiAnToan(ten[i+1:])
	}
	return ""
}

func locDuoiAnToan(duoi string) string {
	duoi = strings.ToLower(strings.TrimSpace(duoi))
	duoi = strings.TrimPrefix(duoi, ".")
	var b strings.Builder
	for _, r := range duoi {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if len(s) > 12 {
		s = s[:12]
	}
	return s
}

// idAnToan cho phép uuid/định danh máy chủ: chỉ [a-z0-9-].
func idAnToan(s string) bool {
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-') {
			return false
		}
	}
	return true
}
