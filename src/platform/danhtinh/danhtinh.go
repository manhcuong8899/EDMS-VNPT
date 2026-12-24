// Package danhtinh giữ danh tính phiên trong context.Context.
// Mọi quyết định phân quyền/phạm vi suy TỪ ĐÂY (máy chủ), KHÔNG nhận từ client (BR-06).
package danhtinh

import "context"

// DanhTinh là danh tính người dùng của phiên hiện tại.
type DanhTinh struct {
	NguoiDungID int64
	TenDangNhap string
	LoaiTk      string // NOI_BO | DOI_TAC
}

type khoaCtx struct{}

// Gan gắn danh tính vào context.
func Gan(ctx context.Context, dt *DanhTinh) context.Context {
	return context.WithValue(ctx, khoaCtx{}, dt)
}

// Tu lấy danh tính từ context; ok=false nếu chưa xác thực.
func Tu(ctx context.Context) (*DanhTinh, bool) {
	dt, ok := ctx.Value(khoaCtx{}).(*DanhTinh)
	return dt, ok && dt != nil
}
