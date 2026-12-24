package domain

import "edms/src/shared/errs"

// Mã lỗi miền của module tài khoản (ánh xạ RFC 9457 ở presentation/platform).
const (
	MaXacThucThatBai = "XAC_THUC_THAT_BAI"
	MaTaiKhoanKhoa   = "TAI_KHOAN_KHOA"
	MaOTPSai         = "OTP_SAI"
	Ma2YTSai         = "YEU_TO_THU_HAI_SAI"
	MaThachThucSai   = "THACH_THUC_SAI"
	MaMatKhauYeu     = "MAT_KHAU_YEU"
	MaYeuToCuoi      = "YEU_TO_CUOI_CUNG"
)

// Các dựng lỗi phổ biến (thông điệp an toàn, không lộ tồn tại tài khoản ở đăng nhập).
func XacThucThatBai() *errs.LoiMien {
	return errs.Moi(MaXacThucThatBai, 401, "Tên đăng nhập hoặc mật khẩu không đúng")
}
func TaiKhoanKhoa() *errs.LoiMien {
	return errs.Moi(MaTaiKhoanKhoa, 401, "Tài khoản đang bị khoá hoặc chưa kích hoạt")
}
func OTPSai() *errs.LoiMien {
	return errs.Moi(MaOTPSai, 401, "Mã OTP không đúng hoặc đã hết hạn")
}
func YeuToThuHaiSai() *errs.LoiMien {
	return errs.Moi(Ma2YTSai, 401, "Yếu tố thứ hai không hợp lệ")
}
func ThachThucSai() *errs.LoiMien {
	return errs.Moi(MaThachThucSai, 401, "Thách thức đăng nhập không hợp lệ hoặc đã hết hạn")
}
func MatKhauYeu(ly string) *errs.LoiMien { return errs.Moi(MaMatKhauYeu, 400, ly) }
func YeuToCuoiCung() *errs.LoiMien {
	return errs.Moi(MaYeuToCuoi, 409, "Không thể thu hồi yếu tố thứ hai cuối cùng khi tài khoản buộc 2FA")
}
