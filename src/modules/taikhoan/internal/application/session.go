package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"edms/src/platform/baomat"
	"edms/src/platform/danhtinh"
)

// SessionManager quản lý phiên: cookie __Host- (ở presentation), CSDL chỉ lưu BĂM token;
// hết hạn TRƯỢT (không dùng 15 phút) + TUYỆT ĐỐI (12 giờ). Tham số đọc từ tham_so (VII.5).
type SessionManager struct {
	repo   PhienRepo
	ndRepo NguoiDungRepo
	params ThamSoDoc
	khoa   *baomat.Khoa
	now    func() time.Time
}

// NewSession tạo SessionManager.
func NewSession(repo PhienRepo, ndRepo NguoiDungRepo, params ThamSoDoc, khoa *baomat.Khoa) *SessionManager {
	return &SessionManager{repo: repo, ndRepo: ndRepo, params: params, khoa: khoa, now: time.Now}
}

// BamToken băm token phiên (SHA-256 hex) — giá trị lưu/khoá tra ở phien_lam_viec.
func BamToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// MoPhien sinh mã phiên ≥128 bit (CSPRNG), lưu BĂM, trả token THƯỜNG để đặt cookie.
// Gọi KHI đăng nhập thành công (đổi mã phiên).
func (s *SessionManager) MoPhien(ctx context.Context, nguoiDungID int64, ua, ip string) (string, error) {
	token := hex.EncodeToString(baomat.NgauNhien(32)) // 256-bit
	if err := s.repo.MoPhien(ctx, BamToken(token), nguoiDungID, ua, ip); err != nil {
		return "", err
	}
	return token, nil
}

// XacThuc phân giải token → danh tính; áp hạn TRƯỢT + TUYỆT ĐỐI; chạm last_seen.
// Trả nil,nil nếu phiên không tồn tại/hết hạn (đóng phiên hết hạn).
func (s *SessionManager) XacThuc(ctx context.Context, token string) (*danhtinh.DanhTinh, error) {
	bam := BamToken(token)
	uid, createdAt, lastSeen, ok, err := s.repo.LayPhien(ctx, bam)
	if err != nil || !ok {
		return nil, err
	}
	truotPhut := s.params.LayInt(ctx, "phien.het_han_khong_dung_phut", 15)
	tuyetDoiGio := s.params.LayInt(ctx, "phien.het_han_tuyet_doi_gio", 12)
	now := s.now()
	if now.Sub(lastSeen) > time.Duration(truotPhut)*time.Minute ||
		now.Sub(createdAt) > time.Duration(tuyetDoiGio)*time.Hour {
		_ = s.repo.DongPhien(ctx, bam) // dọn phiên hết hạn
		return nil, nil
	}
	nd, err := s.ndRepo.TimTheoID(ctx, uid)
	if err != nil || nd == nil || !nd.Active || nd.BiKhoa {
		return nil, err
	}
	if err := s.repo.ChamPhien(ctx, bam); err != nil {
		return nil, err
	}
	return &danhtinh.DanhTinh{NguoiDungID: nd.ID, TenDangNhap: nd.TenDangNhap, LoaiTk: nd.LoaiTk}, nil
}

// CSRFToken dựng token CSRF double-submit = HMAC(khoá, bamToken) — ràng token với phiên.
func (s *SessionManager) CSRFToken(token string) string {
	return s.khoa.HMACHex([]byte("csrf:" + BamToken(token)))
}

// KiemCSRF so khớp token CSRF client gửi với token tính lại (hằng thời gian).
func (s *SessionManager) KiemCSRF(token, csrfGui string) bool {
	return baomat.BangNhauHex(s.CSRFToken(token), csrfGui)
}

// DongPhien đóng phiên hiện tại (đăng xuất).
func (s *SessionManager) DongPhien(ctx context.Context, token string) error {
	return s.repo.DongPhien(ctx, BamToken(token))
}

// DongTatCaPhien buộc kết thúc mọi phiên của một người dùng (VII.5.19).
func (s *SessionManager) DongTatCaPhien(ctx context.Context, nguoiDungID int64) error {
	return s.repo.DongTheoNguoi(ctx, nguoiDungID)
}

// DongPhienKhac đóng mọi phiên của người dùng TRỪ phiên có token hiện tại (giữ phiên đang
// gọi khi đổi mật khẩu — L-2). tokenHienTai="" → đóng tất cả.
func (s *SessionManager) DongPhienKhac(ctx context.Context, nguoiDungID int64, tokenHienTai string) error {
	giuBam := ""
	if tokenHienTai != "" {
		giuBam = BamToken(tokenHienTai)
	}
	return s.repo.DongTheoNguoiTru(ctx, nguoiDungID, giuBam)
}

// PhienHoatDong liệt kê phiên còn trong hạn trượt (VII.5.19).
func (s *SessionManager) PhienHoatDong(ctx context.Context) ([]PhienTomTat, error) {
	truotPhut := s.params.LayInt(ctx, "phien.het_han_khong_dung_phut", 15)
	return s.repo.LietKeHoatDong(ctx, truotPhut)
}
