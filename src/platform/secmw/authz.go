package secmw

import (
	"context"
	"net/http"

	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
)

// KiemQuyen là cổng kiểm quyền chức năng (Lớp 1 PDP) dưới kiểu trung lập để secmw không
// phụ thuộc module phanquyen. Khớp chữ ký phanquyen.PDP.Can.
type KiemQuyen interface {
	Can(ctx context.Context, perm string) bool
}

// BuocQuyen (LỚP 6 — Authorization, TUỲ CHỌN) là middleware gắn một PERM TĨNH cho route.
//
// LƯU Ý THIẾT KẾ: phân quyền chính của EDMS đặt ở TỪNG handler qua can()/PDP, vì nhiều thao
// tác cần kiểm quyền theo ĐỐI TƯỢNG (Lớp 2 — chống IDOR/BOLA) mà middleware route-tĩnh không
// thấy được tham số/đối tượng. BuocQuyen chỉ dành cho route mà quyền KHÔNG phụ thuộc đối
// tượng (ví dụ trang quản trị tĩnh). KHÔNG dùng thay cho kiểm quyền theo đối tượng ở handler.
func BuocQuyen(pdp KiemQuyen, perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := danhtinh.Tu(r.Context()); !ok {
				httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
				return
			}
			if !pdp.Can(r.Context(), perm) {
				httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền "+perm))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
