// Package secmw là Security Middleware Platform DÙNG CHUNG cho mọi ứng dụng/module
// trên nền EDMS. Nó gom chuỗi phòng thủ 10 lớp (ngoài→trong) thành một hàm lắp ráp
// duy nhất, để mọi ứng dụng mount và nhận cùng mức bảo đảm an toàn thông tin:
//
//  1. Request ID & Recovery   (httpx.RequestID + httpx.HoiLoi — giữ nguyên)
//  2. Security Headers        (SecurityHeaders)
//  3. Request Size & Timeout  (GioiHanThan + ThoiHan)
//  4. Rate Limiting           (GioiHanTanSuat theo IP + nhóm nhạy cảm)
//  5. Authentication          (middleware phiên của module tài khoản — truyền vào)
//  6. Authorization           (PDP ở handler qua can(); helper BuocQuyen tuỳ chọn)
//  7. Input Validation        (DocVaXacThuc[T] — DisallowUnknownFields chống Mass Assignment)
//  8. Business Handler        (ứng dụng)
//  9. Audit & Response Control (GhiNhatKy + KhongLuuTru + Masking)
//  10. HTTP Response           (RFC 9457 — httpx.GhiLoi)
//
// Gói KHÔNG import pgx/module nghiệp vụ: nó nhận các middleware xác thực/CSRF dưới
// kiểu trung lập func(http.Handler) http.Handler để tránh phụ thuộc vòng và giữ tính
// dùng chung (Clean Architecture — hạ tầng ngang không biết miền).
package secmw

import (
	"log/slog"
	"net/http"

	"edms/src/platform/httpx"
)

// CauHinh gom tham số chuỗi bảo mật (đọc từ platform/config, không gán cứng).
type CauHinh struct {
	CSP            string  // Content-Security-Policy (mặc định chặt)
	HSTS           bool    // bật Strict-Transport-Security (chỉ khi HTTPS/sau RP TLS)
	MaxBodyBytes   int64   // ngưỡng kích thước thân toàn cục
	RequestTimeout int     // thời hạn mỗi yêu cầu (giây)
	RateRPS        float64 // token bucket chung theo IP
	RateBurst      int
	RateAuthRPS    float64 // giới hạn chặt cho nhóm nhạy cảm
	RateAuthBurst  int
	SoProxyTinCay  int // số reverse proxy tin cậy phía trước (lấy IP an toàn)
}

// LapChuoi lắp Security Middleware Platform quanh handler nghiệp vụ theo đúng thứ tự
// 10 lớp. Tham số phien/csrf là middleware Authentication/CSRF do ứng dụng cung cấp
// (lớp 5); truyền nil để bỏ qua (ví dụ test hạ tầng). Trả handler đã bọc + bộ dọn rác
// của rate limiter (gọi khi tắt máy để dừng goroutine dọn rác).
func LapChuoi(mux http.Handler, log *slog.Logger, cfg CauHinh,
	phien, csrf func(http.Handler) http.Handler) (http.Handler, func()) {

	gh := NewGioiHanIP(cfg.RateRPS, cfg.RateBurst, cfg.SoProxyTinCay)
	ghAuth := NewGioiHanIP(cfg.RateAuthRPS, cfg.RateAuthBurst, cfg.SoProxyTinCay)

	// Thứ tự ngoài→trong. XauChuoi áp mws[0] ngoài cùng.
	mws := []func(http.Handler) http.Handler{
		httpx.RequestID,                       // 1. Request ID
		httpx.HoiLoi(log),                     // 1. Recovery (recover panic)
		SecurityHeaders(cfg.CSP, cfg.HSTS),    // 2. Security Headers
		GioiHanThan(cfg.MaxBodyBytes),         // 3. Request Size
		ThoiHan(cfg.RequestTimeout),           // 3. Timeout
		GioiHanTanSuat(gh, ghAuth, LaNhayCam), // 4. Rate Limiting
		httpx.GhiNhatKy(log),                  // 9. Audit (ghi nhật ký truy cập)
		KhongLuuTru,                           // 9. Response Control (no-store cho API)
	}
	if phien != nil {
		mws = append(mws, phien) // 5. Authentication
	}
	if csrf != nil {
		mws = append(mws, csrf) // 5b. CSRF (double-submit)
	}
	// 6. Authorization + 7. Input Validation + 8. Business nằm TRONG handler.

	return httpx.XauChuoi(mux, mws...), func() {
		gh.Dong()
		ghAuth.Dong()
	}
}
