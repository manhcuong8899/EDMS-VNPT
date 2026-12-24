package application

import (
	"bytes"
	"context"
	"testing"
	"time"

	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/baomat"
)

func khoaTest(t *testing.T) *baomat.Khoa {
	t.Helper()
	k, err := baomat.MoiKhoa(bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// --- fakes ---

type fakeParams struct {
	ints  map[string]int
	bools map[string]bool
}

func (f fakeParams) LayInt(_ context.Context, k string, def int) int {
	if v, ok := f.ints[k]; ok {
		return v
	}
	return def
}
func (f fakeParams) LayBool(_ context.Context, k string, def bool) bool {
	if v, ok := f.bools[k]; ok {
		return v
	}
	return def
}

// fakeND cài tối thiểu NguoiDungRepo cho test chính sách 2FA.
type fakeND struct {
	buoc2yt bool
}

func (f *fakeND) TimTheoTen(context.Context, string) (*AuthNguoiDung, error)   { return nil, nil }
func (f *fakeND) TimTheoID(context.Context, int64) (*domain.NguoiDung, error)  { return nil, nil }
func (f *fakeND) TimAuthTheoID(context.Context, int64) (*AuthNguoiDung, error) { return nil, nil }
func (f *fakeND) Tao(context.Context, NguoiDungGhi, string, bool) (int64, error) {
	return 0, nil
}
func (f *fakeND) CapNhat(context.Context, int64, NguoiDungGhi) error          { return nil }
func (f *fakeND) DatActive(context.Context, int64, bool) error                { return nil }
func (f *fakeND) DatMatKhau(context.Context, int64, string, bool, bool) error { return nil }
func (f *fakeND) TangSoLanSaiVaKhoaNeuCan(context.Context, int64, int) error  { return nil }
func (f *fakeND) DatLaiSoLanSai(context.Context, int64) error                 { return nil }
func (f *fakeND) TraCuu(context.Context, string, string, []any, int, int) ([]domain.NguoiDung, int, error) {
	return nil, 0, nil
}
func (f *fakeND) BuocBatBuoc2YT(context.Context, int64) (bool, error) { return f.buoc2yt, nil }

// fakeYeuTo cài tối thiểu YeuToRepo.
type fakeYeuTo struct{ dem int }

func (f *fakeYeuTo) GhiDanhTOTP(context.Context, int64, *string, []byte, domain.CauHinhTOTP) (int64, error) {
	return 1, nil
}
func (f *fakeYeuTo) LayTOTP(context.Context, int64) (int64, []byte, domain.CauHinhTOTP, bool, error) {
	return 0, nil, domain.CauHinhTOTP{}, false, nil
}
func (f *fakeYeuTo) TOTPHieuLuc(context.Context, int64) ([]TOTPBiMat, error) { return nil, nil }
func (f *fakeYeuTo) KichHoatTOTP(context.Context, int64) error               { return nil }
func (f *fakeYeuTo) ThuHoiYeuTo(_ context.Context, _, _ int64) (bool, error) { return true, nil }
func (f *fakeYeuTo) BuocTOTPNguyenTu(_ context.Context, _, _ int64) (bool, error) {
	return true, nil
}
func (f *fakeYeuTo) LietKe(context.Context, int64) ([]domain.PhuongThuc2YT, error) { return nil, nil }
func (f *fakeYeuTo) DemHieuLuc(context.Context, int64) (int, error)                { return f.dem, nil }
func (f *fakeYeuTo) LuuMaKhoiPhuc(context.Context, int64, []string) error          { return nil }
func (f *fakeYeuTo) DungMaKhoiPhucNguyenTu(context.Context, int64, string) (bool, error) {
	return false, nil
}

// fakeYeuToTOTP là YeuToRepo trạng thái cho test chống phát lại TOTP (m2): giữ last_step.
type fakeYeuToTOTP struct {
	bimat    []byte
	cfg      domain.CauHinhTOTP
	lastStep int64
	coStep   bool
}

func (f *fakeYeuToTOTP) GhiDanhTOTP(context.Context, int64, *string, []byte, domain.CauHinhTOTP) (int64, error) {
	return 1, nil
}
func (f *fakeYeuToTOTP) LayTOTP(context.Context, int64) (int64, []byte, domain.CauHinhTOTP, bool, error) {
	return 0, nil, domain.CauHinhTOTP{}, false, nil
}
func (f *fakeYeuToTOTP) TOTPHieuLuc(context.Context, int64) ([]TOTPBiMat, error) {
	return []TOTPBiMat{{ID: 1, BiMatMaHoa: f.bimat, Cfg: f.cfg}}, nil
}
func (f *fakeYeuToTOTP) KichHoatTOTP(context.Context, int64) error               { return nil }
func (f *fakeYeuToTOTP) ThuHoiYeuTo(_ context.Context, _, _ int64) (bool, error) { return true, nil }
func (f *fakeYeuToTOTP) BuocTOTPNguyenTu(_ context.Context, _, buoc int64) (bool, error) {
	if f.coStep && buoc <= f.lastStep {
		return false, nil // bước đã dùng → phát lại
	}
	f.lastStep, f.coStep = buoc, true
	return true, nil
}
func (f *fakeYeuToTOTP) LietKe(context.Context, int64) ([]domain.PhuongThuc2YT, error) {
	return nil, nil
}
func (f *fakeYeuToTOTP) DemHieuLuc(context.Context, int64) (int, error) { return 1, nil }
func (f *fakeYeuToTOTP) LuuMaKhoiPhuc(context.Context, int64, []string) error {
	return nil
}
func (f *fakeYeuToTOTP) DungMaKhoiPhucNguyenTu(context.Context, int64, string) (bool, error) {
	return false, nil
}

func TestTOTPChongPhatLaiTheoBuoc(t *testing.T) {
	ctx := context.Background()
	khoa := khoaTest(t)
	biMat, _ := domain.SinhBiMatTOTP(baomat.NgauNhien)
	cfg := domain.MacDinhTOTP()
	repo := &fakeYeuToTOTP{bimat: khoa.Seal(biMat), cfg: cfg}
	tf := NewTwoFactor(repo, &fakeND{}, fakeParams{}, khoa, "EDMS")

	now := time.Now()
	tf.now = func() time.Time { return now }
	code := domain.MaTOTP(biMat, cfg, now)

	// Lần đầu đúng mã → chấp nhận.
	if err := tf.XacMinh(ctx, 7, domain.PT2YTTOTP, code); err != nil {
		t.Fatalf("lần đầu phải hợp lệ: %v", err)
	}
	// Phát lại CÙNG mã (cùng bước) → từ chối (chống replay trong cửa sổ).
	if err := tf.XacMinh(ctx, 7, domain.PT2YTTOTP, code); err == nil {
		t.Fatal("phát lại mã cùng bước phải bị từ chối")
	}
}

func TestChinhSachBatBuoc2YT(t *testing.T) {
	ctx := context.Background()
	khoa := khoaTest(t)
	params := fakeParams{bools: map[string]bool{
		"2yt.bat_buoc_quan_tri":           true,
		"2yt.bat_buoc_dang_nhap_internet": true,
	}}

	// (a) Người thường, mạng nội bộ → KHÔNG buộc.
	tf := NewTwoFactor(&fakeYeuTo{}, &fakeND{buoc2yt: false}, params, khoa, "EDMS")
	if buoc, _ := tf.BatBuoc2YT(ctx, 1, false); buoc {
		t.Fatal("người thường, mạng nội bộ không được buộc 2FA")
	}
	// (b) Người thường NHƯNG đăng nhập qua Internet → buộc.
	if buoc, _ := tf.BatBuoc2YT(ctx, 1, true); !buoc {
		t.Fatal("đăng nhập Internet phải buộc 2FA")
	}
	// (c) Tài khoản có vai trò buộc 2FA, mạng nội bộ → buộc.
	tfAdmin := NewTwoFactor(&fakeYeuTo{}, &fakeND{buoc2yt: true}, params, khoa, "EDMS")
	if buoc, _ := tfAdmin.BatBuoc2YT(ctx, 1, false); !buoc {
		t.Fatal("vai trò quản trị phải buộc 2FA")
	}
	// (d) Tắt tham số → không buộc.
	paramsTat := fakeParams{bools: map[string]bool{
		"2yt.bat_buoc_quan_tri": false, "2yt.bat_buoc_dang_nhap_internet": false,
	}}
	tfTat := NewTwoFactor(&fakeYeuTo{}, &fakeND{buoc2yt: true}, paramsTat, khoa, "EDMS")
	if buoc, _ := tfTat.BatBuoc2YT(ctx, 1, true); buoc {
		t.Fatal("tắt tham số → không buộc 2FA")
	}
}

func TestThachThucPhiTrangThai(t *testing.T) {
	khoa := khoaTest(t)
	tt := TaoThachThuc(khoa, 42, MucThachThuc2YT)
	uid, muc, jti, ok := MoThachThuc(khoa, tt)
	if !ok || uid != 42 || muc != MucThachThuc2YT {
		t.Fatalf("mở thách thức sai: uid=%d muc=%s ok=%v", uid, muc, ok)
	}
	if jti == "" {
		t.Fatal("thách thức phải có jti để theo dõi dùng-một-lần")
	}
	// Hai thách thức khác nhau phải có jti khác nhau (ngẫu nhiên).
	_, _, jti2, _ := MoThachThuc(khoa, TaoThachThuc(khoa, 42, MucThachThuc2YT))
	if jti == jti2 {
		t.Fatal("mỗi thách thức phải có jti riêng")
	}
	// Sửa một ký tự → chữ ký hỏng → từ chối.
	if _, _, _, ok := MoThachThuc(khoa, tt+"x"); ok {
		t.Fatal("thách thức bị sửa phải bị từ chối")
	}
	// Khoá khác → không mở được (ràng bí mật máy chủ).
	khoa2, _ := baomat.MoiKhoa(bytes.Repeat([]byte{9}, 32), bytes.Repeat([]byte{8}, 32))
	if _, _, _, ok := MoThachThuc(khoa2, tt); ok {
		t.Fatal("khoá khác không được mở thách thức")
	}
}

func TestCSRFTokenRangPhien(t *testing.T) {
	khoa := khoaTest(t)
	s := NewSession(nil, nil, fakeParams{}, khoa)
	tok := "abc123"
	csrf := s.CSRFToken(tok)
	if !s.KiemCSRF(tok, csrf) {
		t.Fatal("CSRF token tính lại phải khớp")
	}
	if s.KiemCSRF(tok, csrf+"x") {
		t.Fatal("CSRF token sai phải bị từ chối")
	}
	if s.KiemCSRF("token-khac", csrf) {
		t.Fatal("CSRF token của phiên khác phải bị từ chối")
	}
	_ = time.Now
}
