// Package application chứa use case/dịch vụ của module tài khoản: đăng nhập hai bước,
// OTP, 2FA (TOTP/passkey), phiên, quản trị tài khoản. Phụ thuộc repository qua interface
// (DIP) — hiện thực ở infrastructure, lắp ráp ở bootstrap.
package application

import (
	"context"
	"time"

	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/audit"
)

// AuthNguoiDung là bản ghi tài khoản kèm BĂM mật khẩu (chỉ dùng nội bộ khi xác thực).
type AuthNguoiDung struct {
	ND         domain.NguoiDung
	MatKhauBam string
}

// NguoiDungGhi là dữ liệu tạo/sửa tài khoản (không gồm mật khẩu — đặt lại qua luồng riêng).
type NguoiDungGhi struct {
	TenDangNhap string
	HoTen       string
	Email       *string
	LoaiTk      string
	Active      bool
	NgonNgu     string
}

// NguoiDungRepo — vòng đời + tra cứu tài khoản.
type NguoiDungRepo interface {
	TimTheoTen(ctx context.Context, tenDangNhap string) (*AuthNguoiDung, error) // nil,nil nếu không có
	TimTheoID(ctx context.Context, id int64) (*domain.NguoiDung, error)
	TimAuthTheoID(ctx context.Context, id int64) (*AuthNguoiDung, error) // kèm băm mật khẩu
	Tao(ctx context.Context, g NguoiDungGhi, matKhauBam string, phaiDoiMK bool) (int64, error)
	CapNhat(ctx context.Context, id int64, g NguoiDungGhi) error
	DatActive(ctx context.Context, id int64, active bool) error
	DatMatKhau(ctx context.Context, id int64, matKhauBam string, phaiDoiMK, moKhoa bool) error
	TangSoLanSaiVaKhoaNeuCan(ctx context.Context, id int64, nguong int) error
	DatLaiSoLanSai(ctx context.Context, id int64) error
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.NguoiDung, int, error)
	// BuocBatBuoc2YT: true nếu người dùng có ÍT NHẤT một vai trò hiệu lực bat_buoc_2yt.
	BuocBatBuoc2YT(ctx context.Context, id int64) (bool, error)
}

// OTPRepo — mã OTP đối tác (ma_otp), dùng-một-lần, hết hạn.
type OTPRepo interface {
	// Luu ghi một OTP (băm) với hạn + ngữ cảnh phiên.
	Luu(ctx context.Context, nguoiDungID int64, mucDich, codeBam, nguCanh string, hetHan time.Time) error
	// XacThucNguyenTu đổi trạng thái OTP sang ĐÃ DÙNG nguyên tử: chỉ thành công nếu còn
	// hiệu lực (chưa dùng, chưa hết hạn, chưa quá số lần thử) và băm khớp. Trả ok.
	XacThucNguyenTu(ctx context.Context, nguoiDungID int64, mucDich, codeBam, nguCanh string, soLanToiDa int) (bool, error)
	// GhiThuSai tăng so_lan_thu của OTP hiệu lực mới nhất (khi nhập sai).
	GhiThuSai(ctx context.Context, nguoiDungID int64, mucDich string) error
}

// YeuToRepo — yếu tố thứ hai (TOTP/passkey) + mã khôi phục.
type YeuToRepo interface {
	GhiDanhTOTP(ctx context.Context, nguoiDungID int64, nhan *string, biMatMaHoa []byte, cfg domain.CauHinhTOTP) (int64, error)
	LayTOTP(ctx context.Context, yeuToID int64) (nguoiDungID int64, biMatMaHoa []byte, cfg domain.CauHinhTOTP, daKichHoat bool, err error)
	TOTPHieuLuc(ctx context.Context, nguoiDungID int64) ([]TOTPBiMat, error) // đã kích hoạt, chưa thu hồi
	KichHoatTOTP(ctx context.Context, yeuToID int64) error
	// ThuHoiYeuTo thu hồi yếu tố CHỈ khi thuộc nguoiDungID (lọc chủ sở hữu trong UPDATE —
	// chống IDOR/M-1): daThuHoi=false nếu không có bản ghi nào bị đổi (sai chủ/không tồn tại).
	ThuHoiYeuTo(ctx context.Context, yeuToID, nguoiDungID int64) (daThuHoi bool, err error)
	LietKe(ctx context.Context, nguoiDungID int64) ([]domain.PhuongThuc2YT, error)
	DemHieuLuc(ctx context.Context, nguoiDungID int64) (int, error)
	// BuocTOTPNguyenTu đặt last_step của yếu tố TOTP khi buoc > last_step (chống phát lại
	// trong cửa sổ — m2). daDung=true nếu cập nhật thành công (bước chưa dùng).
	BuocTOTPNguyenTu(ctx context.Context, yeuToID, buoc int64) (daDung bool, err error)
	// Mã khôi phục (dùng-một-lần, lưu băm).
	LuuMaKhoiPhuc(ctx context.Context, nguoiDungID int64, bam []string) error
	DungMaKhoiPhucNguyenTu(ctx context.Context, nguoiDungID int64, bam string) (bool, error)
}

// TOTPBiMat là một yếu tố TOTP hiệu lực kèm bí mật đã mã hoá (để giải mã khi xác minh).
type TOTPBiMat struct {
	ID         int64
	BiMatMaHoa []byte
	Cfg        domain.CauHinhTOTP
}

// PhienRepo — phiên làm việc (phien_lam_viec), lưu BĂM token.
type PhienRepo interface {
	MoPhien(ctx context.Context, tokenBam string, nguoiDungID int64, ua, ip string) error
	// LayPhien trả nguoiDungID + mốc thời gian để lớp trên áp hạn trượt/tuyệt đối.
	LayPhien(ctx context.Context, tokenBam string) (nguoiDungID int64, createdAt, lastSeen time.Time, ok bool, err error)
	ChamPhien(ctx context.Context, tokenBam string) error
	DongPhien(ctx context.Context, tokenBam string) error
	DongTheoNguoi(ctx context.Context, nguoiDungID int64) error
	// DongTheoNguoiTru đóng mọi phiên của người dùng TRỪ phiên có băm token giuBam (giữ
	// phiên hiện tại khi đổi mật khẩu — ASVS V3.3.3 / L-2).
	DongTheoNguoiTru(ctx context.Context, nguoiDungID int64, giuBam string) error
	LietKeHoatDong(ctx context.Context, khongDungPhut int) ([]PhienTomTat, error)
}

// ThachThucRepo — theo dõi số lần thử theo TỪNG thách thức 2FA (jti) để KHOÁ thử sai và
// bảo đảm thách thức DÙNG-MỘT-LẦN (H-1). Bảng lan_thu_2yt.
type ThachThucRepo interface {
	// BatDauThu claims một lượt thử của thách thức jti (nguyên tử): tăng so_lan_thu, trả
	// choPhep=false nếu thách thức đã vô hiệu (đã dùng/đã vượt) hoặc quá soLanToiDa lượt.
	BatDauThu(ctx context.Context, jti string, nguoiDungID int64, hetHan time.Time, soLanToiDa int) (choPhep bool, err error)
	// VoHieu huỷ thách thức (sau khi xác minh thành công → không tái dùng được).
	VoHieu(ctx context.Context, jti string) error
}

// PhienTomTat tóm tắt một phiên đang hoạt động (VII.5.19).
type PhienTomTat struct {
	NguoiDungID int64
	CreatedAt   time.Time
	LastSeen    time.Time
	IP          *string
	UserAgent   *string
}

// ThamSoDoc — đọc tham số hệ thống (tham_so) phục vụ chính sách phiên/OTP/2FA.
type ThamSoDoc interface {
	LayInt(ctx context.Context, khoa string, macDinh int) int
	LayBool(ctx context.Context, khoa string, macDinh bool) bool
}

// KiemToan — ghi nhật ký truy cập băm móc xích (đăng nhập/đăng xuất/OTP/2FA).
type KiemToan interface {
	GhiTruyCap(ctx context.Context, b audit.BanGhiTruyCap) error
}
