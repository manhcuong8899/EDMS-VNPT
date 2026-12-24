package domain

import "time"

// Loại tài khoản.
const (
	LoaiNoiBo  = "NOI_BO"
	LoaiDoiTac = "DOI_TAC"
)

// Trạng thái kết quả đăng nhập (KetQuaDangNhap.trangThai — khớp OpenAPI).
const (
	TrangThaiDaDangNhap = "DA_DANG_NHAP"
	TrangThaiCanOTP     = "CAN_OTP"
	TrangThaiCan2YT     = "CAN_2YT"
	TrangThaiGhiDanh2YT = "GHI_DANH_2YT"
	TrangThaiPhaiDoiMK  = "PHAI_DOI_MK"
)

// Phương thức yếu tố thứ hai.
const (
	PT2YTTOTP     = "TOTP"
	PT2YTPasskey  = "PASSKEY"
	PT2YTRecovery = "RECOVERY"
)

// Mục đích OTP (ma_otp.muc_dich).
const (
	OTPLogin = "LOGIN"
	OTP2FA   = "2FA"
	OTPReset = "RESET"
)

// NguoiDung là tài khoản người dùng (siêu dữ liệu, không gồm băm mật khẩu khi trả ra).
type NguoiDung struct {
	ID          int64
	TenDangNhap string
	HoTen       string
	Email       *string
	LoaiTk      string
	Active      bool
	SoLanSai    int
	BiKhoa      bool
	PhaiDoiMK   bool
	NgonNgu     string
}

// LaDoiTac cho biết tài khoản thuộc diện đăng nhập OTP email.
func (n NguoiDung) LaDoiTac() bool { return n.LoaiTk == LoaiDoiTac }

// YeuToTOTP là một yếu tố TOTP đã ghi danh (không chứa bí mật khi liệt kê).
type YeuToTOTP struct {
	ID          int64
	NguoiDungID int64
	Nhan        *string
	ThuatToan   string
	SoChuSo     int
	ChuKyGiay   int
	DaKichHoat  bool
	GhiDanhLuc  time.Time
}

// Cfg trả cấu hình TOTP của yếu tố.
func (y YeuToTOTP) Cfg() CauHinhTOTP {
	return CauHinhTOTP{ThuatToan: y.ThuatToan, SoChuSo: y.SoChuSo, ChuKyGiay: y.ChuKyGiay}
}

// PhuongThuc2YT mô tả một phương thức 2FA đã ghi danh (để Web App chọn bước xác minh).
type PhuongThuc2YT struct {
	ID         int64
	Loai       string // TOTP | PASSKEY
	Nhan       *string
	DaKichHoat bool
	GhiDanhLuc time.Time
}
