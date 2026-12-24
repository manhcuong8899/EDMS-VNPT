package application

import (
	"context"

	"edms/src/modules/tochuc/internal/domain"
)

// OrgRepository là cổng dữ liệu tổ chức (hiện thực ở infrastructure bằng pgx).
// Lớp application chỉ làm việc với interface, KHÔNG viết SQL trực tiếp (DEV-01 §2).
type OrgRepository interface {
	TimNut(ctx context.Context, id int64) (*domain.DonViToChuc, error)
	TimCon(ctx context.Context, chaID int64) ([]domain.DonViToChuc, error)
	// DuongDanCacNut trả đường dẫn ltree theo từng id (bỏ qua id không tồn tại).
	DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]domain.Ltree, error)
	// TraCuuNhanh trả các nút theo mệnh đề WHERE/ORDER đã dựng (tham số hoá) + phạm vi.
	TraCuuNhanh(ctx context.Context, where, order string, args []any) ([]domain.DonViToChuc, error)
	// NutGoc trả các nút không có cha (dùng khi không ràng buộc phạm vi).
	// MembershipChinh trả nút chính (la_chinh) của một người, nil nếu không có.
	MembershipChinh(ctx context.Context, nguoiID int64) (*domain.ThanhVienDonVi, error)
	// NguoiTaiNhanh trả id người có chức danh (loai_vi_tri) trong các nút thuộc nhánh.
	NguoiTheoLoaiViTriTrenNhanh(ctx context.Context, duongDan domain.Ltree, loaiViTri string) ([]int64, error)
	// NguoiTaiNut trả id người ở một nút, lọc theo chức danh nếu có.
	NguoiTaiNut(ctx context.Context, donViID int64, chucDanhID *int64) ([]int64, error)
}
