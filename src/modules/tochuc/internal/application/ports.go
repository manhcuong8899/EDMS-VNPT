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

	// ---- CRUD trực tiếp cây tổ chức (VI.14.02/03/04) ----
	// MaTonTai kiểm mã đã tồn tại (dùng khi tạo).
	MaTonTai(ctx context.Context, ma string) (bool, error)
	// MaTonTaiTruID kiểm mã đã tồn tại ở nút KHÁC id (dùng khi sửa).
	MaTonTaiTruID(ctx context.Context, ma string, truID int64) (bool, error)
	// LoaiCapTonTai kiểm loại cấp tổ chức có tồn tại + active.
	LoaiCapTonTai(ctx context.Context, loaiCapID int64) (bool, error)
	// NutTrongPhamVi kiểm một nút nằm trong mảnh phạm vi ORG (Lớp 2).
	NutTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error)
	// TaoNut chèn một nút, tính duong_dan ltree từ cha trong giao dịch; trả id.
	TaoNut(ctx context.Context, g DonViGhiMoi, nhatKy NhatKy) (int64, error)
	// CapNhatNut sửa tên/mã/loại cấp của một nút.
	CapNhatNut(ctx context.Context, id int64, ten, ma string, loaiCapID int64, nhatKy NhatKy) error
	// DiChuyenNhanh đổi cha của nút + cập nhật ltree toàn bộ hậu duệ trong một giao dịch.
	DiChuyenNhanh(ctx context.Context, id, chaMoiID int64, duongDanNut, duongDanChaMoi domain.Ltree, nhatKy NhatKy) error
	// DoiActive bật/tắt hiệu lực một nút.
	DoiActive(ctx context.Context, id int64, active bool, nhatKy NhatKy) error
	// CoRangBuoc trả true nếu nút (hoặc hậu duệ) còn người/dự án gắn.
	CoRangBuoc(ctx context.Context, duongDan domain.Ltree) (bool, error)
}

// DonViGhiMoi là tham số tạo một nút tổ chức trực tiếp (VI.14.02).
type DonViGhiMoi struct {
	Ma         string
	Ten        string
	LoaiCapID  int64
	ChaID      *int64 // nil = nút gốc (chỉ cho phép khi AllowAll)
	LaPhapNhan bool
}

// NhatKy mang thông tin phiên để ghi nhật ký thao tác (DEV-01 §5).
type NhatKy struct {
	NguoiDungID int64
	TenDangNhap string
	IP          string
}
