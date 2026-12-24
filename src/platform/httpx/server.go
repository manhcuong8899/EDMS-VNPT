package httpx

import (
	"log/slog"
	"net/http"
	"time"
)

// XauChuoi bọc handler qua danh sách middleware (áp theo thứ tự ngoài→trong).
func XauChuoi(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

// MayChuMoi tạo *http.Server với timeout an toàn.
func MayChuMoi(diaChi string, handler http.Handler, log *slog.Logger) *http.Server {
	return &http.Server{
		Addr:              diaChi,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}
}
