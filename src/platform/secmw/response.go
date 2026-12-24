package secmw

import (
	"net/http"
	"strings"
)

// KhongLuuTru (LỚP 9 — Response Control) đặt Cache-Control: no-store cho phản hồi API để
// tránh lưu dữ liệu nhạy cảm ở trình duyệt/proxy trung gian (Sensitive Data Exposure).
// Chỉ áp cho đường dẫn KHÔNG phải tài nguyên tĩnh; UI tĩnh có thể được cache riêng.
func KhongLuuTru(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !laTinh(r.URL.Path) {
			h := w.Header()
			h.Set("Cache-Control", "no-store")
			h.Set("Pragma", "no-cache")
		}
		next.ServeHTTP(w, r)
	})
}

func laTinh(p string) bool {
	return strings.HasPrefix(p, "/static/") || strings.HasPrefix(p, "/assets/")
}

// Che che (masking) dữ liệu nhạy cảm khi ghi log/trace: giữ vài ký tự đầu/cuối, thay phần
// giữa bằng dấu sao. Dùng cho email/điện thoại/định danh — KHÔNG để lộ giá trị rõ ở nhật ký.
// Chuỗi quá ngắn (≤ giuDau+giuCuoi) được che TOÀN BỘ để không lộ phần lớn giá trị.
func Che(s string, giuDau, giuCuoi int) string {
	if s == "" {
		return ""
	}
	r := []rune(s)
	if giuDau < 0 {
		giuDau = 0
	}
	if giuCuoi < 0 {
		giuCuoi = 0
	}
	if len(r) <= giuDau+giuCuoi {
		return strings.Repeat("*", len(r))
	}
	return string(r[:giuDau]) + strings.Repeat("*", len(r)-giuDau-giuCuoi) + string(r[len(r)-giuCuoi:])
}

// CheEmail che phần cục bộ của email, giữ ký tự đầu + tên miền: a****@vd.com.
func CheEmail(email string) string {
	at := strings.LastIndex(email, "@")
	if at <= 0 {
		return Che(email, 1, 0)
	}
	cuc := email[:at]
	mien := email[at:]
	return Che(cuc, 1, 0) + mien
}
