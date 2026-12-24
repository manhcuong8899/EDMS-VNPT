package secmw

import "net/http"

// SecurityHeaders (LỚP 2) đặt các tiêu đề bảo mật cho MỌI phản hồi: chống MIME sniffing
// (XSS/drive-by), chống clickjacking (framing), rò rỉ referrer, và áp CSP chặt mặc định.
// Tham số csp cho phép cấu hình; hsts chỉ nên bật khi phục vụ qua HTTPS (hoặc sau RP TLS)
// để tránh tự khoá khỏi HTTP khi thử cục bộ.
func SecurityHeaders(csp string, hsts bool) func(http.Handler) http.Handler {
	if csp == "" {
		csp = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'"
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")            // chống MIME sniffing
			h.Set("X-Frame-Options", "DENY")                      // chống clickjacking (trình duyệt cũ)
			h.Set("Referrer-Policy", "no-referrer")               // không rò rỉ URL nội bộ
			h.Set("Content-Security-Policy", csp)                 // chống XSS/injection tài nguyên
			h.Set("Cross-Origin-Opener-Policy", "same-origin")    // cách ly ngữ cảnh duyệt
			h.Set("Cross-Origin-Resource-Policy", "same-origin")  // chống nhúng tài nguyên chéo
			h.Set("Cross-Origin-Embedder-Policy", "require-corp") // siết nhúng tài nguyên
			h.Set("X-Permitted-Cross-Domain-Policies", "none")    // chặn Flash/PDF cross-domain
			if hsts {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			// Bỏ header lộ phiên bản/hạ tầng (fingerprinting).
			h.Del("Server")
			h.Del("X-Powered-By")
			next.ServeHTTP(w, r)
		})
	}
}
