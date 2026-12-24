package application

import (
	"context"
	"time"

	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/audit"
	"edms/src/platform/baomat"
	"edms/src/shared/errs"
)

// KetQuaDangNhap là kết quả một bước đăng nhập (khớp OpenAPI KetQuaDangNhap).
type KetQuaDangNhap struct {
	TrangThai     string
	CanOTP        bool
	Can2YT        bool
	GhiDanh2YT    bool
	PhuongThuc2YT []string
	ThachThuc     string
	PhaiDoiMK     bool
	NguoiDung     *domain.NguoiDung
	// TokenPhien != "" khi đã MỞ PHIÊN (presentation đặt cookie __Host-).
	TokenPhien string
}

// AuthService điều phối đăng nhập hai bước, OTP đối tác, đổi mật khẩu.
type AuthService struct {
	ndRepo    NguoiDungRepo
	otpRepo   OTPRepo
	thachThuc ThachThucRepo
	twoFA     *TwoFactorService
	session   *SessionManager
	params    ThamSoDoc
	kiem      KiemToan
	khoa      *baomat.Khoa
	now       func() time.Time
	// bamGia dùng để so khớp GIẢ khi không tìm thấy tài khoản (chống dò qua thời gian).
	bamGia string
}

// NewAuth tạo AuthService.
func NewAuth(ndRepo NguoiDungRepo, otpRepo OTPRepo, thachThuc ThachThucRepo, twoFA *TwoFactorService, session *SessionManager,
	params ThamSoDoc, kiem KiemToan, khoa *baomat.Khoa) *AuthService {
	gia, _ := domain.BamMatKhau("khong-bao-gio-khop-" + string(baomat.NgauNhien(8)))
	return &AuthService{ndRepo: ndRepo, otpRepo: otpRepo, thachThuc: thachThuc, twoFA: twoFA, session: session,
		params: params, kiem: kiem, khoa: khoa, now: time.Now, bamGia: gia}
}

// DangNhap thực hiện BƯỚC 1: kiểm mật khẩu Argon2id, áp chính sách 2FA/OTP.
// quaInternet suy ở máy chủ (RP-01), KHÔNG nhận từ client.
func (a *AuthService) DangNhap(ctx context.Context, tenDangNhap, matKhau string, quaInternet bool, ua, ip string) (*KetQuaDangNhap, error) {
	au, err := a.ndRepo.TimTheoTen(ctx, tenDangNhap)
	if err != nil {
		return nil, err
	}
	if au == nil {
		_ = domain.KiemMatKhau(matKhau, a.bamGia) // cân bằng thời gian
		a.ghiTruyCap(ctx, nil, tenDangNhap, "LOGIN_FAIL", ip, ua)
		return nil, domain.XacThucThatBai()
	}
	nd := au.ND
	if !nd.Active || nd.BiKhoa {
		a.ghiTruyCap(ctx, &nd.ID, nd.TenDangNhap, "LOGIN_FAIL", ip, ua)
		return nil, domain.TaiKhoanKhoa()
	}
	if domain.KiemMatKhau(matKhau, au.MatKhauBam) != nil {
		nguong := a.params.LayInt(ctx, "dang_nhap.khoa_sau_so_lan_sai", 5)
		_ = a.ndRepo.TangSoLanSaiVaKhoaNeuCan(ctx, nd.ID, nguong)
		a.ghiTruyCap(ctx, &nd.ID, nd.TenDangNhap, "LOGIN_FAIL", ip, ua)
		return nil, domain.XacThucThatBai()
	}
	_ = a.ndRepo.DatLaiSoLanSai(ctx, nd.ID)

	// Đối tác → OTP email (sinh ngay, gắn ngữ cảnh tài khoản).
	if nd.LaDoiTac() {
		if _, err := a.phatOTP(ctx, nd.ID, domain.OTPLogin); err != nil {
			return nil, err
		}
		return &KetQuaDangNhap{TrangThai: domain.TrangThaiCanOTP, CanOTP: true, NguoiDung: &nd}, nil
	}

	// Nội bộ → chính sách 2FA.
	buoc, err := a.twoFA.BatBuoc2YT(ctx, nd.ID, quaInternet)
	if err != nil {
		return nil, err
	}
	if buoc {
		co, err := a.twoFA.CoYeuToHieuLuc(ctx, nd.ID)
		if err != nil {
			return nil, err
		}
		if !co {
			return &KetQuaDangNhap{
				TrangThai: domain.TrangThaiGhiDanh2YT, Can2YT: true, GhiDanh2YT: true,
				ThachThuc: TaoThachThuc(a.khoa, nd.ID, MucThachThucGhiDanh), NguoiDung: &nd,
			}, nil
		}
		pts, err := a.twoFA.DaGhiDanh(ctx, nd.ID)
		if err != nil {
			return nil, err
		}
		loai := make([]string, 0, len(pts))
		for _, p := range pts {
			loai = append(loai, p.Loai)
		}
		return &KetQuaDangNhap{
			TrangThai: domain.TrangThaiCan2YT, Can2YT: true, PhuongThuc2YT: loai,
			ThachThuc: TaoThachThuc(a.khoa, nd.ID, MucThachThuc2YT), NguoiDung: &nd,
		}, nil
	}

	// Không buộc 2FA (nội bộ, mạng nội bộ) → mở phiên ngay.
	return a.moPhienThanhCong(ctx, nd, "LOGIN", ua, ip)
}

// XacMinh2YT thực hiện BƯỚC 2: xác minh yếu tố thứ hai theo thách thức rồi mở phiên.
//
// Chống dò/brute-force 2FA (H-1):
//   - Thách thức DÙNG-MỘT-LẦN + giới hạn số lần thử THEO thách thức (lan_thu_2yt): mỗi
//     lần gọi claim một lượt; vượt ngưỡng hoặc đã dùng → từ chối (kể cả tái dùng).
//   - Mỗi lần sai cũng TĂNG bộ đếm sai + KHOÁ tài khoản như bước mật khẩu → mật khẩu lộ
//     vẫn không dò được TOTP trực tuyến.
func (a *AuthService) XacMinh2YT(ctx context.Context, thachThuc, phuongThuc, code string, ua, ip string) (*KetQuaDangNhap, error) {
	uid, muc, jti, ok := MoThachThuc(a.khoa, thachThuc)
	if !ok || muc != MucThachThuc2YT {
		return nil, domain.ThachThucSai()
	}
	nd, err := a.ndRepo.TimTheoID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if nd == nil || !nd.Active || nd.BiKhoa {
		return nil, domain.TaiKhoanKhoa()
	}
	// Claim một lượt thử của thách thức này (nguyên tử). Hết lượt/đã dùng → từ chối.
	soLanTheoThach := a.params.LayInt(ctx, "2yt.so_lan_thu_moi_thach_thuc", 5)
	choPhep, err := a.thachThuc.BatDauThu(ctx, jti, uid, HetHanThachThuc(a.now()), soLanTheoThach)
	if err != nil {
		return nil, err
	}
	if !choPhep {
		a.ghiTruyCap(ctx, &uid, nd.TenDangNhap, "2FA_FAIL", ip, ua)
		return nil, domain.ThachThucSai()
	}
	if err := a.twoFA.XacMinh(ctx, uid, phuongThuc, code); err != nil {
		// Khoá tài khoản theo ngưỡng chung (như bước mật khẩu).
		nguong := a.params.LayInt(ctx, "dang_nhap.khoa_sau_so_lan_sai", 5)
		_ = a.ndRepo.TangSoLanSaiVaKhoaNeuCan(ctx, uid, nguong)
		a.ghiTruyCap(ctx, &uid, nd.TenDangNhap, "2FA_FAIL", ip, ua)
		return nil, err
	}
	// Thành công → huỷ thách thức (không tái dùng) + đặt lại bộ đếm sai.
	_ = a.thachThuc.VoHieu(ctx, jti)
	_ = a.ndRepo.DatLaiSoLanSai(ctx, uid)
	return a.moPhienThanhCong(ctx, *nd, "LOGIN_2FA", ua, ip)
}

// HoanTatGhiDanhBuoc2YT dùng cho luồng GHI_DANH_2YT: sau khi kích hoạt yếu tố, mở phiên.
func (a *AuthService) HoanTatGhiDanhBuoc2YT(ctx context.Context, thachThuc string, ua, ip string) (*KetQuaDangNhap, error) {
	uid, muc, _, ok := MoThachThuc(a.khoa, thachThuc)
	if !ok || muc != MucThachThucGhiDanh {
		return nil, domain.ThachThucSai()
	}
	nd, err := a.ndRepo.TimTheoID(ctx, uid)
	if err != nil || nd == nil {
		return nil, domain.ThachThucSai()
	}
	return a.moPhienThanhCong(ctx, *nd, "LOGIN_2FA", ua, ip)
}

// YeuCauOTP phát (lại) OTP cho tài khoản đối tác. KHÔNG tiết lộ tồn tại tài khoản.
// Trả mã OTP sinh ra; presentation CHỈ phơi mã khi laDev (môi trường thật gửi qua email).
func (a *AuthService) YeuCauOTP(ctx context.Context, tenDangNhap string) (string, error) {
	au, err := a.ndRepo.TimTheoTen(ctx, tenDangNhap)
	if err != nil {
		return "", err
	}
	if au == nil || !au.ND.LaDoiTac() || !au.ND.Active || au.ND.BiKhoa {
		return "", nil // im lặng
	}
	return a.phatOTP(ctx, au.ND.ID, domain.OTPLogin)
}

// XacThucOTP kiểm OTP đối tác (nguyên tử, dùng-một-lần) rồi mở phiên.
func (a *AuthService) XacThucOTP(ctx context.Context, tenDangNhap, code string, ua, ip string) (*KetQuaDangNhap, error) {
	au, err := a.ndRepo.TimTheoTen(ctx, tenDangNhap)
	if err != nil {
		return nil, err
	}
	if au == nil || !au.ND.LaDoiTac() {
		return nil, domain.OTPSai()
	}
	nd := au.ND
	if !nd.Active || nd.BiKhoa {
		return nil, domain.TaiKhoanKhoa()
	}
	soLanToiDa := a.params.LayInt(ctx, "otp.so_lan_thu_toi_da", 5)
	codeBam := a.khoa.HMACHex([]byte(code))
	nguCanh := a.nguCanhOTP(nd.ID)
	ok, err := a.otpRepo.XacThucNguyenTu(ctx, nd.ID, domain.OTPLogin, codeBam, nguCanh, soLanToiDa)
	if err != nil {
		return nil, err
	}
	if !ok {
		_ = a.otpRepo.GhiThuSai(ctx, nd.ID, domain.OTPLogin)
		a.ghiTruyCap(ctx, &nd.ID, nd.TenDangNhap, "OTP_FAIL", ip, ua)
		return nil, domain.OTPSai()
	}
	return a.moPhienThanhCong(ctx, nd, "LOGIN", ua, ip)
}

// DoiMatKhau đổi mật khẩu của chính mình: kiểm mật khẩu cũ + chính sách độ dài, rồi ĐÓNG
// MỌI PHIÊN KHÁC (giữ phiên hiện tại tokenHienTai) — ASVS V3.3.3 (L-2). tokenHienTai là
// mã phiên THƯỜNG (chưa băm) của phiên đang gọi; "" → đóng tất cả.
func (a *AuthService) DoiMatKhau(ctx context.Context, nguoiDungID int64, cu, moi, tokenHienTai string) error {
	au, err := a.ndRepo.TimAuthTheoID(ctx, nguoiDungID)
	if err != nil {
		return err
	}
	if au == nil {
		return errs.KhongTimThay("Không tìm thấy tài khoản")
	}
	if domain.KiemMatKhau(cu, au.MatKhauBam) != nil {
		return domain.XacThucThatBai()
	}
	if err := a.kiemMatKhauManh(ctx, moi); err != nil {
		return err
	}
	bam, err := domain.BamMatKhau(moi)
	if err != nil {
		return err
	}
	if err := a.ndRepo.DatMatKhau(ctx, nguoiDungID, bam, false, false); err != nil {
		return err
	}
	// Vô hiệu hoá mọi phiên khác sau khi đổi mật khẩu (giữ phiên hiện tại).
	return a.session.DongPhienKhac(ctx, nguoiDungID, tokenHienTai)
}

func (a *AuthService) kiemMatKhauManh(ctx context.Context, mk string) error {
	toiThieu := a.params.LayInt(ctx, "mat_khau.do_dai_toi_thieu", 10)
	if len([]rune(mk)) < toiThieu {
		return domain.MatKhauYeu("Mật khẩu phải dài ít nhất " + itoa(toiThieu) + " ký tự")
	}
	return nil
}

// --- nội bộ ---

func (a *AuthService) phatOTP(ctx context.Context, nguoiDungID int64, mucDich string) (string, error) {
	soChuSo := 6
	code := domain.SinhMaOTP(soChuSo)
	hetHanPhut := a.params.LayInt(ctx, "otp.het_han_phut", 5)
	codeBam := a.khoa.HMACHex([]byte(code))
	nguCanh := a.nguCanhOTP(nguoiDungID)
	// Đợt 1: OTP gửi qua kênh cấu hình (thông báo/hiển thị). KHÔNG log mã rõ.
	if err := a.otpRepo.Luu(ctx, nguoiDungID, mucDich, codeBam, nguCanh,
		a.now().Add(time.Duration(hetHanPhut)*time.Minute)); err != nil {
		return "", err
	}
	return code, nil
}

// nguCanhOTP băm ngữ cảnh gắn OTP với đúng tài khoản/luồng đăng nhập (F-S2-02).
func (a *AuthService) nguCanhOTP(nguoiDungID int64) string {
	return a.khoa.HMACHex([]byte("otp-ctx:" + itoa64(nguoiDungID)))
}

func (a *AuthService) moPhienThanhCong(ctx context.Context, nd domain.NguoiDung, hanhDong, ua, ip string) (*KetQuaDangNhap, error) {
	token, err := a.session.MoPhien(ctx, nd.ID, ua, ip)
	if err != nil {
		return nil, err
	}
	a.ghiTruyCap(ctx, &nd.ID, nd.TenDangNhap, hanhDong, ip, ua)
	tt := domain.TrangThaiDaDangNhap
	if nd.PhaiDoiMK {
		tt = domain.TrangThaiPhaiDoiMK
	}
	return &KetQuaDangNhap{TrangThai: tt, PhaiDoiMK: nd.PhaiDoiMK, NguoiDung: &nd, TokenPhien: token}, nil
}

func (a *AuthService) ghiTruyCap(ctx context.Context, uid *int64, ten, hanhDong, ip, ua string) {
	if a.kiem == nil {
		return
	}
	_ = a.kiem.GhiTruyCap(ctx, audit.BanGhiTruyCap{
		NguoiDungID: uid, TenDangNhap: ten, HanhDong: hanhDong, IP: ip, UserAgent: ua,
	})
}
