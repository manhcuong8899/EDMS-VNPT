package application

import (
	"context"
	"time"

	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/baomat"
	"edms/src/shared/errs"
)

// TwoFactorService hiện thực yếu tố thứ hai (ADR-009 F-03). Bí mật TOTP mã hoá AEAD bằng
// KEK ngoài CSDL (baomat.Khoa); mã khôi phục/OTP chỉ lưu BĂM; so sánh hằng thời gian.
type TwoFactorService struct {
	repo     YeuToRepo
	ndRepo   NguoiDungRepo
	params   ThamSoDoc
	khoa     *baomat.Khoa
	phatHanh string // issuer hiển thị trên app xác thực
	now      func() time.Time
}

// NewTwoFactor tạo dịch vụ 2FA.
func NewTwoFactor(repo YeuToRepo, ndRepo NguoiDungRepo, params ThamSoDoc, khoa *baomat.Khoa, phatHanh string) *TwoFactorService {
	return &TwoFactorService{repo: repo, ndRepo: ndRepo, params: params, khoa: khoa, phatHanh: phatHanh, now: time.Now}
}

// BatBuoc2YT áp CHÍNH SÁCH buộc 2FA: đăng nhập qua Internet (RP-01) buộc 2FA theo tham số
// toàn cục; hoặc tài khoản có vai trò bat_buoc_2yt khi tham số admin bật. quaInternet suy
// ở máy chủ (không nhận từ client).
func (s *TwoFactorService) BatBuoc2YT(ctx context.Context, nguoiDungID int64, quaInternet bool) (bool, error) {
	if quaInternet && s.params.LayBool(ctx, "2yt.bat_buoc_dang_nhap_internet", true) {
		return true, nil
	}
	if s.params.LayBool(ctx, "2yt.bat_buoc_quan_tri", true) {
		buoc, err := s.ndRepo.BuocBatBuoc2YT(ctx, nguoiDungID)
		if err != nil {
			return false, err
		}
		if buoc {
			return true, nil
		}
	}
	return false, nil
}

// DaGhiDanh liệt kê phương thức 2FA đã ghi danh (không chứa bí mật).
func (s *TwoFactorService) DaGhiDanh(ctx context.Context, nguoiDungID int64) ([]domain.PhuongThuc2YT, error) {
	return s.repo.LietKe(ctx, nguoiDungID)
}

// CoYeuToHieuLuc cho biết người dùng đã có yếu tố 2FA kích hoạt chưa.
func (s *TwoFactorService) CoYeuToHieuLuc(ctx context.Context, nguoiDungID int64) (bool, error) {
	n, err := s.repo.DemHieuLuc(ctx, nguoiDungID)
	return n > 0, err
}

// GhiDanhTOTP sinh bí mật TOTP (CSPRNG), mã hoá AEAD lưu CSDL (chưa kích hoạt) và trả URI
// otpauth để hiển thị QR. Bí mật dạng rõ CHỈ trả một lần cho người dùng ghi danh.
func (s *TwoFactorService) GhiDanhTOTP(ctx context.Context, nguoiDungID int64, tenDangNhap string, nhan *string) (otpauthURI string, yeuToID int64, err error) {
	cfg := domain.MacDinhTOTP()
	biMat, b32 := domain.SinhBiMatTOTP(baomat.NgauNhien)
	maHoa := s.khoa.Seal(biMat)
	yeuToID, err = s.repo.GhiDanhTOTP(ctx, nguoiDungID, nhan, maHoa, cfg)
	if err != nil {
		return "", 0, err
	}
	return domain.URIOtpauth(s.phatHanh, tenDangNhap, b32, cfg), yeuToID, nil
}

// XacNhanGhiDanhTOTP kiểm mã đầu tiên; đúng → kích hoạt + sinh mã khôi phục (một lần).
func (s *TwoFactorService) XacNhanGhiDanhTOTP(ctx context.Context, nguoiDungID, yeuToID int64, code string) ([]string, error) {
	uid, maHoa, cfg, _, err := s.repo.LayTOTP(ctx, yeuToID)
	if err != nil {
		return nil, err
	}
	if uid != nguoiDungID {
		return nil, errs.PDPDeny("Yếu tố không thuộc tài khoản")
	}
	biMat, err := s.khoa.Open(maHoa)
	if err != nil {
		return nil, err
	}
	if !domain.KiemTOTP(biMat, cfg, code, s.now(), 1) {
		return nil, domain.YeuToThuHaiSai()
	}
	if err := s.repo.KichHoatTOTP(ctx, yeuToID); err != nil {
		return nil, err
	}
	return s.sinhVaLuuMaKhoiPhuc(ctx, nguoiDungID)
}

func (s *TwoFactorService) sinhVaLuuMaKhoiPhuc(ctx context.Context, nguoiDungID int64) ([]string, error) {
	ma := domain.SinhMaKhoiPhuc(10)
	bam := make([]string, 0, len(ma))
	for _, m := range ma {
		bam = append(bam, s.khoa.HMACHex([]byte(domain.ChuanHoaMaKhoiPhuc(m))))
	}
	if err := s.repo.LuuMaKhoiPhuc(ctx, nguoiDungID, bam); err != nil {
		return nil, err
	}
	return ma, nil
}

// XacMinh kiểm yếu tố thứ hai ở bước 2 đăng nhập. TOTP: so với mọi yếu tố hiệu lực;
// RECOVERY: dùng-một-lần (nguyên tử); PASSKEY: KHUNG (chưa hiện thực đầy đủ WebAuthn).
func (s *TwoFactorService) XacMinh(ctx context.Context, nguoiDungID int64, phuongThuc, code string) error {
	switch phuongThuc {
	case domain.PT2YTTOTP:
		return s.xacMinhTOTP(ctx, nguoiDungID, code)
	case domain.PT2YTRecovery:
		bam := s.khoa.HMACHex([]byte(domain.ChuanHoaMaKhoiPhuc(code)))
		ok, err := s.repo.DungMaKhoiPhucNguyenTu(ctx, nguoiDungID, bam)
		if err != nil {
			return err
		}
		if !ok {
			return domain.YeuToThuHaiSai()
		}
		return nil
	case domain.PT2YTPasskey:
		return errs.Moi("PASSKEY_CHUA_HO_TRO", 501, "Xác minh passkey/WebAuthn để lại (khung) — đợt này dùng TOTP/mã khôi phục")
	}
	return domain.YeuToThuHaiSai()
}

func (s *TwoFactorService) xacMinhTOTP(ctx context.Context, nguoiDungID int64, code string) error {
	yeuTos, err := s.repo.TOTPHieuLuc(ctx, nguoiDungID)
	if err != nil {
		return err
	}
	for _, y := range yeuTos {
		biMat, err := s.khoa.Open(y.BiMatMaHoa)
		if err != nil {
			continue
		}
		buoc, ok := domain.KiemTOTPBuoc(biMat, y.Cfg, code, s.now(), 1)
		if !ok {
			continue
		}
		// m2: mỗi BƯỚC chỉ dùng MỘT LẦN — chống phát lại mã trong cửa sổ hiệu lực.
		daDung, err := s.repo.BuocTOTPNguyenTu(ctx, y.ID, buoc)
		if err != nil {
			return err
		}
		if daDung {
			return nil
		}
		// Mã đúng nhưng BƯỚC đã dùng (phát lại) → từ chối như mã sai.
		return domain.YeuToThuHaiSai()
	}
	return domain.YeuToThuHaiSai()
}

// ThuHoi thu hồi một yếu tố; chặn thu hồi yếu tố CUỐI nếu tài khoản buộc 2FA.
func (s *TwoFactorService) ThuHoi(ctx context.Context, nguoiDungID, yeuToID int64, quaInternet bool) error {
	dem, err := s.repo.DemHieuLuc(ctx, nguoiDungID)
	if err != nil {
		return err
	}
	if dem <= 1 {
		buoc, err := s.BatBuoc2YT(ctx, nguoiDungID, quaInternet)
		if err != nil {
			return err
		}
		if buoc {
			return domain.YeuToCuoiCung()
		}
	}
	// M-1: lọc chủ sở hữu NGAY trong UPDATE; không mutate rồi mới kiểm. daThuHoi=false →
	// sai chủ/không tồn tại → 404 (không tiết lộ tồn tại yếu tố của người khác).
	daThuHoi, err := s.repo.ThuHoiYeuTo(ctx, yeuToID, nguoiDungID)
	if err != nil {
		return err
	}
	if !daThuHoi {
		return errs.KhongTimThay("Không tìm thấy yếu tố")
	}
	return nil
}
