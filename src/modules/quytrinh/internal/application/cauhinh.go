package application

import (
	"context"

	"edms/src/modules/quytrinh/internal/domain"
	"edms/src/shared/errs"
)

// ChiTietDinhNghiaKQ gom định nghĩa + bước + chuyển tiếp để UI tải lại/sửa (IV.1).
type ChiTietDinhNghiaKQ struct {
	DinhNghia  *domain.DinhNghia
	Buoc       []domain.Buoc
	ChuyenTiep []domain.ChuyenTiep
}

// guardDraft chặn sửa luồng khi định nghĩa KHÔNG còn ở DRAFT (đã dùng/kích hoạt). Người dùng
// phải nhân bản thành phiên bản mới trước khi sửa — giữ bất biến cho thể hiện đang chạy (ADR-014).
func (s *Service) guardDraft(ctx context.Context, quyTrinhID int64) error {
	tt, err := s.repo.TrangThaiDinhNghia(ctx, quyTrinhID)
	if err != nil {
		return err
	}
	if tt != domain.QTDraft {
		return errs.Moi("QT_DA_DUNG", 409, "Định nghĩa đã dùng/kích hoạt — hãy tạo phiên bản mới trước khi sửa")
	}
	return nil
}

// DanhSachDinhNghia tra danh sách định nghĩa qua lưới (IV.1.01).
func (s *Service) DanhSachDinhNghia(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	return s.repo.TraCuuDinhNghia(ctx, where, order, args, limit, offset)
}

// ChiTietDinhNghia trả định nghĩa + các bước + chuyển tiếp (IV.1 — UI tải lại/sửa).
func (s *Service) ChiTietDinhNghia(ctx context.Context, id int64) (*ChiTietDinhNghiaKQ, error) {
	dn, err := s.repo.LayDinhNghia(ctx, id)
	if err != nil {
		return nil, err
	}
	if dn == nil {
		return nil, errs.KhongTimThay("Không tìm thấy định nghĩa quy trình")
	}
	buoc, err := s.repo.BuocCua(ctx, id)
	if err != nil {
		return nil, err
	}
	cts, err := s.repo.ChuyenTiepCua(ctx, id)
	if err != nil {
		return nil, err
	}
	return &ChiTietDinhNghiaKQ{DinhNghia: dn, Buoc: buoc, ChuyenTiep: cts}, nil
}

// SuaBuoc sửa một bước của bản DRAFT (IV.2.02).
func (s *Service) SuaBuoc(ctx context.Context, b domain.Buoc) error {
	if b.LoaiBuoc != domain.BuocCheck && b.LoaiBuoc != domain.BuocApprove {
		return errs.DuLieuSai("loại bước không hợp lệ")
	}
	if b.CheDo != domain.CheDoAny && b.CheDo != domain.CheDoAll {
		return errs.DuLieuSai("chế độ không hợp lệ")
	}
	if b.HanNgay <= 0 {
		return errs.DuLieuSai("hạn ngày phải > 0")
	}
	if err := s.guardDraft(ctx, b.QuyTrinhID); err != nil {
		return err
	}
	return s.repo.SuaBuoc(ctx, b)
}

// XoaBuoc xoá một bước của bản DRAFT (IV.2.03).
func (s *Service) XoaBuoc(ctx context.Context, quyTrinhID, buocID int64) error {
	if err := s.guardDraft(ctx, quyTrinhID); err != nil {
		return err
	}
	return s.repo.XoaBuoc(ctx, quyTrinhID, buocID)
}

// XoaChuyenTiep xoá một tuyến của bản DRAFT.
func (s *Service) XoaChuyenTiep(ctx context.Context, quyTrinhID, ctID int64) error {
	if err := s.guardDraft(ctx, quyTrinhID); err != nil {
		return err
	}
	return s.repo.XoaChuyenTiep(ctx, quyTrinhID, ctID)
}

// NhanBanDinhNghia tạo phiên bản mới DRAFT từ một định nghĩa (để sửa khi đã dùng) — IV.1.03.
func (s *Service) NhanBanDinhNghia(ctx context.Context, id int64, nk NhatKy) (int64, error) {
	return s.repo.NhanBanDinhNghia(ctx, id, nk)
}

// GanQuyTrinhDuAn đặt quy trình mặc định cho dự án (IV.3). Chỉ cho gán định nghĩa ACTIVE.
func (s *Service) GanQuyTrinhDuAn(ctx context.Context, duAnID, quyTrinhID int64, nk NhatKy) error {
	if err := s.kiemGanDuoc(ctx, quyTrinhID); err != nil {
		return err
	}
	return s.repo.GanQuyTrinhDuAn(ctx, duAnID, quyTrinhID, nk)
}

// GanQuyTrinhBo đặt quy trình cho bộ hồ sơ (IV.3).
func (s *Service) GanQuyTrinhBo(ctx context.Context, boHoSoID, quyTrinhID int64, nk NhatKy) error {
	if err := s.kiemGanDuoc(ctx, quyTrinhID); err != nil {
		return err
	}
	return s.repo.GanQuyTrinhBo(ctx, boHoSoID, quyTrinhID, nk)
}

// kiemGanDuoc chỉ cho gán định nghĩa đang ACTIVE (tránh gán bản nháp/đã ngừng).
func (s *Service) kiemGanDuoc(ctx context.Context, quyTrinhID int64) error {
	tt, err := s.repo.TrangThaiDinhNghia(ctx, quyTrinhID)
	if err != nil {
		return err
	}
	if tt != domain.QTActive {
		return errs.Moi("QT_CHUA_ACTIVE", 409, "Chỉ gán được định nghĩa quy trình đang ACTIVE")
	}
	return nil
}

// TienTrinhBo trả tiến trình các thể hiện của một bộ (II.2 theo dõi).
func (s *Service) TienTrinhBo(ctx context.Context, boHoSoID int64) ([]map[string]any, error) {
	return s.repo.TheHienTheoBo(ctx, boHoSoID)
}
