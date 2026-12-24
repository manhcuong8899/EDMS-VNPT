package taikhoan

import (
	"context"
	"time"

	"edms/src/modules/taikhoan/internal/domain"
)

// BamMatKhau băm mật khẩu bằng argon2id (dùng cho CLI đặt mật khẩu admin — ADR-012).
func BamMatKhau(matKhau string) (string, error) { return domain.BamMatKhau(matKhau) }

// MaTOTPChuan sinh mã TOTP cấu hình chuẩn (SHA1/6 số/30s) cho bí mật thô tại thời điểm t.
// Phơi công khai phục vụ công cụ/kiểm thử; không dùng cho đường xác thực sản phẩm.
func MaTOTPChuan(biMat []byte, t time.Time) string {
	return domain.MaTOTP(biMat, domain.MacDinhTOTP(), t)
}

// TomTatNguoiDung là bản tóm tắt người dùng cho module khác (không rò domain nội bộ).
type TomTatNguoiDung struct {
	ID          int64
	TenDangNhap string
	HoTen       string
	LoaiTk      string
	Active      bool
}

// UserQuery — cổng công khai để module khác tra cứu người dùng (SD-02 §3.2).
type UserQuery interface {
	LayNguoiDung(ctx context.Context, id int64) (*TomTatNguoiDung, error)
	TonTaiVaHoatDong(ctx context.Context, id int64) (bool, error)
}

// LayNguoiDung trả tóm tắt người dùng theo id (nil nếu không có).
func (m *Module) LayNguoiDung(ctx context.Context, id int64) (*TomTatNguoiDung, error) {
	nd, err := m.ndRepo.TimTheoID(ctx, id)
	if err != nil || nd == nil {
		return nil, err
	}
	return &TomTatNguoiDung{
		ID: nd.ID, TenDangNhap: nd.TenDangNhap, HoTen: nd.HoTen, LoaiTk: nd.LoaiTk, Active: nd.Active,
	}, nil
}

// TonTaiVaHoatDong cho biết tài khoản tồn tại và còn hiệu lực (active, không khoá).
func (m *Module) TonTaiVaHoatDong(ctx context.Context, id int64) (bool, error) {
	nd, err := m.ndRepo.TimTheoID(ctx, id)
	if err != nil || nd == nil {
		return false, err
	}
	return nd.Active && !nd.BiKhoa, nil
}
