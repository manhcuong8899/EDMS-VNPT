package secmw

import (
	"net/http"
	"time"

	"edms/src/shared/errs"
)

// GioiHanThan (LỚP 3 — Request Size) bọc r.Body bằng http.MaxBytesReader để chặn thân
// yêu cầu quá lớn (chống DoS theo bộ nhớ). Khi vượt ngưỡng, lần Read đầu tiên của handler
// trả lỗi và MaxBytesReader đã ghi 413; handler nên ánh xạ về problem+json 413.
// Route tải tệp có thể override bằng cách tự bọc MaxBytesReader với ngưỡng lớn hơn.
func GioiHanThan(max int64) func(http.Handler) http.Handler {
	if max <= 0 {
		max = 1 << 20 // 1 MiB mặc định an toàn
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Body != nil {
				r.Body = http.MaxBytesReader(w, r.Body, max)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ThoiHan (LỚP 3 — Timeout) áp thời hạn xử lý mỗi yêu cầu qua http.TimeoutHandler:
// khi quá hạn, trả 503 problem+json và huỷ context để handler dừng công việc nền.
// Giữ Read/WriteTimeout ở tầng *http.Server (httpx.MayChuMoi) cho phòng thủ theo lớp.
func ThoiHan(giay int) func(http.Handler) http.Handler {
	if giay <= 0 {
		giay = 30
	}
	d := time.Duration(giay) * time.Second
	return func(next http.Handler) http.Handler {
		// Thân lỗi quá hạn theo RFC 9457 (TimeoutHandler ghi nguyên văn chuỗi này).
		msg := `{"type":"about:blank","title":"Hết thời gian xử lý","status":503,"maLoi":"QUA_HAN"}`
		th := http.TimeoutHandler(next, d, msg)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			th.ServeHTTP(w, r)
		})
	}
}

// LoiThanQuaLon là lỗi miền 413 dùng khi handler phát hiện MaxBytesReader đã chặn thân.
// Dùng trong helper DocVaXacThuc để trả mã đúng thay vì 400/500 chung chung.
func LoiThanQuaLon() *errs.LoiMien {
	return errs.Moi("THAN_QUA_LON", http.StatusRequestEntityTooLarge, "Thân yêu cầu vượt ngưỡng cho phép")
}
