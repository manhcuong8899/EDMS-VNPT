package application

import (
	"context"
	"time"

	"edms/src/modules/hethong/internal/domain"
	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

// ParamService — quản trị tham số hệ thống (VII.5).
type ParamService struct{ repo ThamSoRepo }

// NewParam tạo dịch vụ tham số.
func NewParam(repo ThamSoRepo) *ParamService { return &ParamService{repo: repo} }

// TraCuu danh sách tham số (lưới).
func (s *ParamService) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]ThamSoRow, int, error) {
	return s.repo.TraCuu(ctx, where, order, args, limit, offset)
}

// CapNhat cập nhật giá trị tham số sau khi HỢP LỆ HOÁ theo kiểu khai báo.
func (s *ParamService) CapNhat(ctx context.Context, khoa, giaTri string, updatedBy *int64) error {
	kieu, ton, err := s.repo.LayKieu(ctx, khoa)
	if err != nil {
		return err
	}
	if !ton {
		return errs.KhongTimThay("Không tìm thấy tham số")
	}
	if err := domain.HopLeGiaTriThamSo(kieu, giaTri); err != nil {
		return err
	}
	return s.repo.CapNhat(ctx, khoa, giaTri, updatedBy)
}

// CatalogService — quản trị danh mục dùng chung (danh_muc).
type CatalogService struct{ repo DanhMucRepo }

// NewCatalog tạo dịch vụ danh mục.
func NewCatalog(repo DanhMucRepo) *CatalogService { return &CatalogService{repo: repo} }

func (s *CatalogService) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]DanhMucRow, int, error) {
	return s.repo.TraCuu(ctx, where, order, args, limit, offset)
}
func (s *CatalogService) Tao(ctx context.Context, g domain.DanhMucGhi) (int64, error) {
	if err := g.HopLe(); err != nil {
		return 0, err
	}
	return s.repo.Tao(ctx, g)
}
func (s *CatalogService) Sua(ctx context.Context, id int64, g domain.DanhMucGhi) error {
	if err := g.HopLe(); err != nil {
		return err
	}
	return s.repo.Sua(ctx, id, g)
}
func (s *CatalogService) Xoa(ctx context.Context, id int64) error { return s.repo.Xoa(ctx, id) }

// RoleAdmin — quản trị vai trò/ma trận quyền/gán phạm vi (VII.3). Uỷ tra cứu quyền cho
// bảng registry (quyen). Mọi quyết định enforcement vẫn qua PDP ở presentation.
type RoleAdmin struct{ repo VaiTroRepo }

// NewRoleAdmin tạo dịch vụ.
func NewRoleAdmin(repo VaiTroRepo) *RoleAdmin { return &RoleAdmin{repo: repo} }

func (s *RoleAdmin) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]VaiTroRow, int, error) {
	return s.repo.TraCuu(ctx, where, order, args, limit, offset)
}
func (s *RoleAdmin) ChiTiet(ctx context.Context, id int64) (*VaiTroRow, []string, error) {
	vt, err := s.repo.Lay(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	if vt == nil {
		return nil, nil, errs.KhongTimThay("Không tìm thấy vai trò")
	}
	quyen, err := s.repo.QuyenCuaVaiTro(ctx, id)
	return vt, quyen, err
}
func (s *RoleAdmin) Tao(ctx context.Context, ma, ten string, moTa *string, active bool) (int64, error) {
	if ma == "" || ten == "" {
		return 0, errs.DuLieuSai("ma và ten vai trò bắt buộc")
	}
	return s.repo.Tao(ctx, ma, ten, moTa, active)
}
func (s *RoleAdmin) Sua(ctx context.Context, id int64, ma, ten string, moTa *string, active bool) error {
	return s.repo.Sua(ctx, id, ma, ten, moTa, active)
}
func (s *RoleAdmin) Xoa(ctx context.Context, id int64) error {
	heThong, err := s.repo.Xoa(ctx, id)
	if err != nil {
		return err
	}
	if heThong {
		return errs.Moi("VAI_TRO_HE_THONG", 409, "Vai trò hệ thống không được xoá")
	}
	return nil
}

// DatQuyen thay toàn bộ ma trận quyền Lớp 1 của vai trò (EDIT_MATRIX).
func (s *RoleAdmin) DatQuyen(ctx context.Context, id int64, permMa []string) error {
	_, err := s.repo.DatQuyen(ctx, id, permMa)
	return err
}

// GanVaiTro gán vai trò theo phạm vi (ASSIGN_ROLE). Hợp lệ hoá chủ thể/phạm vi trước khi ghi.
func (s *RoleAdmin) GanVaiTro(ctx context.Context, g GanVaiTroGhi, createdBy *int64) (int64, error) {
	if err := domain.HopLeGanVaiTro(g.LoaiChuThe, g.NguoiDungID, g.NhomID, g.ScopeType, g.ScopeID); err != nil {
		return 0, err
	}
	return s.repo.GanVaiTro(ctx, g, createdBy)
}
func (s *RoleAdmin) ThuVaiTro(ctx context.Context, ganID int64) error {
	return s.repo.ThuVaiTro(ctx, ganID)
}

// LaVaiTroHeThong cho biết vai trò có phải vai trò HỆ THỐNG không (phục vụ chặn leo thang
// đặc quyền khi gán/sửa — M-2). ton=false nếu vai trò không tồn tại.
func (s *RoleAdmin) LaVaiTroHeThong(ctx context.Context, vaiTroID int64) (heThong, ton bool, err error) {
	vt, err := s.repo.Lay(ctx, vaiTroID)
	if err != nil {
		return false, false, err
	}
	if vt == nil {
		return false, false, nil
	}
	return vt.HeThong, true, nil
}
func (s *RoleAdmin) QuyenHieuLuc(ctx context.Context, nguoiDungID int64) ([]string, []PhamViRow, error) {
	return s.repo.QuyenHieuLuc(ctx, nguoiDungID)
}
func (s *RoleAdmin) DanhMucQuyen(ctx context.Context, phanHe string, conKhaiBao bool) ([]QuyenRow, error) {
	return s.repo.DanhMucQuyen(ctx, phanHe, conKhaiBao)
}

// AuditService — xem nhật ký + KIỂM TOÀN VẸN chuỗi băm móc xích + neo (VII.4; REQ-53).
type AuditService struct {
	logs NhatKyRepo
	bam  ChuoiBam
}

// NewAudit tạo dịch vụ nhật ký.
func NewAudit(logs NhatKyRepo, bam ChuoiBam) *AuditService {
	return &AuditService{logs: logs, bam: bam}
}

func (s *AuditService) TraCuuThaoTac(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	return s.logs.TraCuuThaoTac(ctx, where, order, args, limit, offset)
}
func (s *AuditService) TraCuuTruyCap(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	return s.logs.TraCuuTruyCap(ctx, where, order, args, limit, offset)
}
func (s *AuditService) TraCuuTacVu(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	return s.logs.TraCuuTacVu(ctx, where, order, args, limit, offset)
}
func (s *AuditService) ChayLaiTacVu(ctx context.Context, id int64) error {
	return s.logs.ChayLaiTacVu(ctx, id)
}

// KiemToanVen chạy kiểm tra toàn vẹn chuỗi băm nhật ký thao tác trong [tu,den].
func (s *AuditService) KiemToanVen(ctx context.Context, tu, den *time.Time) (audit.KetQuaKiemToan, error) {
	return s.bam.KiemThaoTac(ctx, tu, den)
}

// Neo chốt điểm neo (anchor) cho bảng nhật ký (định kỳ; TSA mô phỏng).
func (s *AuditService) Neo(ctx context.Context, bang string, nguoiTaoID *int64) (bool, error) {
	return s.bam.Neo(ctx, bang, "TSA_MO_PHONG", nguoiTaoID)
}
