package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"

	"edms/src/platform/danhtinh"
)

// TraNguoiDung phân giải tên đăng nhập → danh tính (dùng cho middleware phiên TẠM).
type TraNguoiDung func(ctx context.Context, tenDangNhap string) (*danhtinh.DanhTinh, error)

type khoaReqID struct{}

// MaYeuCau trả mã yêu cầu (X-Request-Id) gắn trong ctx, "" nếu chưa có.
func MaYeuCau(ctx context.Context) string {
	id, _ := ctx.Value(khoaReqID{}).(string)
	return id
}

// RequestID gắn mã yêu cầu để truy vết nhật ký kỹ thuật.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := maNgauNhien()
		w.Header().Set("X-Request-Id", id)
		ctx := context.WithValue(r.Context(), khoaReqID{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GhiNhatKy ghi nhật ký kỹ thuật mỗi yêu cầu (slog) — KHÔNG ghi bí mật/PII rõ.
func GhiNhatKy(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &ghiMa{ResponseWriter: w, ma: 200}
			next.ServeHTTP(sw, r)
			reqID, _ := r.Context().Value(khoaReqID{}).(string)
			log.Info("http",
				"request_id", reqID,
				"method", r.Method,
				"path", r.URL.Path,
				"status", sw.ma,
				"ms", time.Since(start).Milliseconds(),
			)
		})
	}
}

// HoiLoi bắt panic, trả 500 problem+json thay vì làm sập tiến trình.
func HoiLoi(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					log.Error("panic", "err", rec, "path", r.URL.Path)
					GhiLoi(w, r, nil)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// KiemCSRF kiểm token CSRF cho mọi thao tác ghi (POST/PUT/DELETE/PATCH).
// Middleware phiên TẠM đợt 1 dùng cơ chế tối giản; phiên/CSRF đầy đủ ở slice sau.
func KiemCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
			// Chỉ yêu cầu khi đã có phiên (middleware phiên tạm gắn danh tính).
			if _, ok := danhtinh.Tu(r.Context()); ok {
				if r.Header.Get("X-CSRF-Token") == "" {
					GhiLoi(w, r, nil)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// PhienTam là middleware phiên TẠM (chỉ để thử stack đợt 1): đọc tên đăng nhập từ
// header cấu hình được và gắn danh tính. KHÔNG dùng ở môi trường thật — slice sau
// thay bằng cookie __Host- + phiên băm SHA-256 + 2FA (SD-02 §3.3).
func PhienTam(header string, tra TraNguoiDung) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ten := r.Header.Get(header)
			if ten != "" {
				if dt, err := tra(r.Context(), ten); err == nil && dt != nil {
					r = r.WithContext(danhtinh.Gan(r.Context(), dt))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

type ghiMa struct {
	http.ResponseWriter
	ma int
}

func (g *ghiMa) WriteHeader(code int) {
	g.ma = code
	g.ResponseWriter.WriteHeader(code)
}

func maNgauNhien() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
