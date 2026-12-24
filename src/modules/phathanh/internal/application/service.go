// Package application chứa use case phát hành: kiểm điều kiện, phát hành (khoá sửa + đánh
// số + Revision + chuyển bản cũ SUPERSEDED), huỷ hiệu lực, sổ phát hành. Phụ thuộc lõi qua cổng.
package application

import (
	"context"

	"edms/src/modules/phathanh/internal/domain"
	"edms/src/shared/errs"
)

// Notifier là cổng thông báo (thongbao.Module).
type Notifier interface {
	Gui(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) error
}

// ThongTinBo gom bối cảnh bộ hồ sơ khi phát hành.
type ThongTinBo struct {
	BoHoSoID       int64
	DuAnID         int64
	Ma             string
	TrangThai      string
	Revision       int
	TheHienID      int64 // thể hiện APPROVED gần nhất
	SoYKienMustFix int
}

// YeuCauPhatHanh là tham số phát hành ngay.
type YeuCauPhatHanh struct {
	BoHoSoID    int64
	MucDich     string
	GhiChu      string
	PhienBanIDs []int64
	NguoiNhan   []int64
	CreatedBy   int64
	IP          string
	TenDangNhap string
}

// Repo là cổng dữ liệu phát hành.
type Repo interface {
	ThongTinBo(ctx context.Context, boHoSoID int64) (*ThongTinBo, error)
	PhatHanhNgay(ctx context.Context, in YeuCauPhatHanh, soPhieu string, revision int, theHienID, duAnID int64) (int64, error)
	HuyHieuLuc(ctx context.Context, phatHanhID int64, lyDo string, boi int64, ip, ten string) error
	XacNhanDaNhan(ctx context.Context, phatHanhID, nguoiDungID int64) error
	BoTrongPhamVi(ctx context.Context, boHoSoID int64, pvSQL string, pvArgs []any) (bool, error)
	TraSoPhatHanh(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)
}

// Service điều phối phát hành.
type Service struct {
	repo Repo
	tb   Notifier
}

// New tạo service.
func New(repo Repo, tb Notifier) *Service { return &Service{repo: repo, tb: tb} }

// KiemTraDieuKien (III.1.02) trả nil nếu đủ điều kiện phát hành.
func (s *Service) KiemTraDieuKien(ctx context.Context, boHoSoID int64) error {
	bo, err := s.repo.ThongTinBo(ctx, boHoSoID)
	if err != nil {
		return err
	}
	if bo == nil {
		return errs.KhongTimThay("Không tìm thấy bộ hồ sơ")
	}
	if ok, ly := domain.DuDieuKienPhatHanh(bo.TrangThai, bo.SoYKienMustFix); !ok {
		return errs.Moi("CHUA_DU_DIEU_KIEN", 409, ly)
	}
	if bo.TheHienID == 0 {
		return errs.Moi("CHUA_DUYET", 409, "Chưa có vòng trình được duyệt")
	}
	return nil
}

// PhatHanhNgay (III.2.01) phát hành ngay: khoá sửa + đánh số + Revision + chuyển bản cũ
// SUPERSEDED (cùng giao dịch). Đợt 1 không đóng dấu PDF nền (xem ghi chú lệch thiết kế).
func (s *Service) PhatHanhNgay(ctx context.Context, in YeuCauPhatHanh) (int64, error) {
	bo, err := s.repo.ThongTinBo(ctx, in.BoHoSoID)
	if err != nil {
		return 0, err
	}
	if bo == nil {
		return 0, errs.KhongTimThay("Không tìm thấy bộ hồ sơ")
	}
	if ok, ly := domain.DuDieuKienPhatHanh(bo.TrangThai, bo.SoYKienMustFix); !ok {
		return 0, errs.Moi("CHUA_DU_DIEU_KIEN", 409, ly)
	}
	if bo.TheHienID == 0 {
		return 0, errs.Moi("CHUA_DUYET", 409, "Chưa có vòng trình được duyệt")
	}
	rev := bo.Revision + 1
	soPhieu := "PH-" + bo.Ma + "-R" + itoa(rev)
	if in.MucDich == "" {
		in.MucDich = "PHAT_HANH"
	}
	id, err := s.repo.PhatHanhNgay(ctx, in, soPhieu, rev, bo.TheHienID, bo.DuAnID)
	if err != nil {
		return 0, err
	}
	if s.tb != nil {
		for _, n := range in.NguoiNhan {
			_ = s.tb.Gui(ctx, n, "Hồ sơ được phát hành", "Bạn nhận được hồ sơ "+bo.Ma, "")
		}
	}
	return id, nil
}

// HuyHieuLuc (III.2.05) huỷ hiệu lực một phiếu EFFECTIVE → REVOKED.
func (s *Service) HuyHieuLuc(ctx context.Context, phatHanhID int64, lyDo string, boi int64, ip, ten string) error {
	if lyDo == "" {
		return errs.DuLieuSai("cần lý do huỷ hiệu lực")
	}
	return s.repo.HuyHieuLuc(ctx, phatHanhID, lyDo, boi, ip, ten)
}

// XacNhanDaNhan (III.3.03) người nhận xác nhận đã nhận.
func (s *Service) XacNhanDaNhan(ctx context.Context, phatHanhID, nguoiDungID int64) error {
	return s.repo.XacNhanDaNhan(ctx, phatHanhID, nguoiDungID)
}

// BoTrongPhamVi kiểm bộ trong phạm vi (chống IDOR) — uỷ repo.
func (s *Service) BoTrongPhamVi(ctx context.Context, boHoSoID int64, sql string, args []any) (bool, error) {
	return s.repo.BoTrongPhamVi(ctx, boHoSoID, sql, args)
}

// TraSoPhatHanh (III.4.01) tra cứu sổ phát hành qua lưới.
func (s *Service) TraSoPhatHanh(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	return s.repo.TraSoPhatHanh(ctx, where, order, args, limit, offset)
}
