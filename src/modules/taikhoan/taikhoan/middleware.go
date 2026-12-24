package taikhoan

import (
	"net/http"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/taikhoan/internal/presentation"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
)

// MiddlewarePhien là middleware PHIÊN THẬT (thay PhienTam của slice 1): phân giải cookie
// __Host-edms_session → băm SHA-256 → tra phien_lam_viec, áp hạn trượt + tuyệt đối, gắn
// danh tính vào context. KHÔNG nhận danh tính/đặc quyền từ client (BR-06).
func (m *Module) MiddlewarePhien() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			c, err := r.Cookie(presentation.CookiePhien)
			if err == nil && c.Value != "" {
				if dt, e := m.session.XacThuc(r.Context(), c.Value); e == nil && dt != nil {
					// Gắn danh tính + bộ nhớ grant theo-yêu-cầu cho PDP (m4).
					ctx := phanquyen.VoiBoNhoGrant(danhtinh.Gan(r.Context(), dt))
					r = r.WithContext(ctx)
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// MiddlewareCSRF kiểm token CSRF double-submit cho MỌI thao tác GHI khi đã có phiên: so
// header X-CSRF-Token với HMAC(khoá, bamToken) tính lại từ cookie phiên (hằng thời gian).
func (m *Module) MiddlewareCSRF() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
				if _, coPhien := danhtinh.Tu(r.Context()); coPhien {
					c, err := r.Cookie(presentation.CookiePhien)
					if err != nil || !m.session.KiemCSRF(c.Value, r.Header.Get("X-CSRF-Token")) {
						httpx.GhiLoi(w, r, errs.Moi("CSRF_SAI", 403, "Thiếu hoặc sai token CSRF"))
						return
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
