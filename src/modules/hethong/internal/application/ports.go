// Package application chứa use case của quản trị hệ thống: tham số, danh mục dùng chung,
// quản trị vai trò/phân quyền (uỷ PDP/registry của phanquyen), xem nhật ký + kiểm toàn vẹn.
package application

import (
	"context"
	"time"

	"edms/src/modules/hethong/internal/domain"
	"edms/src/platform/audit"
)

// ThamSoRepo — tham số hệ thống (tham_so).
type ThamSoRepo interface {
	LayKieu(ctx context.Context, khoa string) (kieu string, ton bool, err error)
	CapNhat(ctx context.Context, khoa, giaTri string, updatedBy *int64) error
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]ThamSoRow, int, error)
}

// ThamSoRow là một dòng tham số.
type ThamSoRow struct {
	Khoa   string
	GiaTri string
	MoTa   string
	Nhom   string
	Kieu   string
}

// DanhMucRepo — danh mục dùng chung (danh_muc).
type DanhMucRepo interface {
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]DanhMucRow, int, error)
	Tao(ctx context.Context, g domain.DanhMucGhi) (int64, error)
	Sua(ctx context.Context, id int64, g domain.DanhMucGhi) error
	Xoa(ctx context.Context, id int64) error
}

// DanhMucRow là một dòng danh mục.
type DanhMucRow struct {
	ID        int64
	Loai      string
	Ma        string
	Ten       string
	ChaID     *int64
	Active    bool
	ThuTu     int
	ThuocTinh []byte
}

// VaiTroRepo — vai trò, ma trận quyền, gán vai trò theo phạm vi (VII.3).
type VaiTroRepo interface {
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]VaiTroRow, int, error)
	Lay(ctx context.Context, id int64) (*VaiTroRow, error)
	QuyenCuaVaiTro(ctx context.Context, id int64) ([]string, error)
	Tao(ctx context.Context, ma, ten string, moTa *string, active bool) (int64, error)
	Sua(ctx context.Context, id int64, ma, ten string, moTa *string, active bool) error
	Xoa(ctx context.Context, id int64) (heThong bool, err error) // không xoá vai trò hệ thống
	// DatQuyen thay toàn bộ tập quyền của vai trò (chỉ nhận mã PERM.* đang khai báo).
	DatQuyen(ctx context.Context, id int64, permMa []string) (soBoQua int, err error)
	// GanVaiTro ghi một bản gán theo phạm vi; trả id.
	GanVaiTro(ctx context.Context, g GanVaiTroGhi, createdBy *int64) (int64, error)
	ThuVaiTro(ctx context.Context, ganID int64) error
	QuyenHieuLuc(ctx context.Context, nguoiDungID int64) (quyen []string, phamVi []PhamViRow, err error)
	DanhMucQuyen(ctx context.Context, phanHe string, conKhaiBao bool) ([]QuyenRow, error)
}

// VaiTroRow là một dòng vai trò.
type VaiTroRow struct {
	ID      int64
	Ma      string
	Ten     string
	HeThong bool
	Buoc2YT bool
	MoTa    *string
	Active  bool
}

// GanVaiTroGhi là dữ liệu gán vai trò theo phạm vi (Lớp 2).
type GanVaiTroGhi struct {
	LoaiChuThe  string
	NguoiDungID *int64
	NhomID      *int64
	VaiTroID    int64
	ScopeType   string
	ScopeID     *int64
	KeThua      bool
	HieuLucTu   *time.Time
	HieuLucDen  *time.Time
}

// PhamViRow mô tả một phạm vi hiệu lực (Lớp 2) của người dùng.
type PhamViRow struct {
	VaiTro    string
	ScopeType string
	ScopeID   *int64
	KeThua    bool
}

// QuyenRow là một mục danh mục quyền (registry).
type QuyenRow struct {
	Ma      string
	PhanHe  string
	Nhom    string
	ThaoTac string
	MoTa    string
	Module  string
}

// NhatKyRepo — tra cứu nhật ký + hàng đợi tác vụ nền.
type NhatKyRepo interface {
	TraCuuThaoTac(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)
	TraCuuTruyCap(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)
	TraCuuTacVu(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)
	ChayLaiTacVu(ctx context.Context, id int64) error
}

// ChuoiBam — kiểm toàn vẹn chuỗi băm móc xích + neo (AuditVerifier/AuditAnchor).
type ChuoiBam interface {
	KiemThaoTac(ctx context.Context, tu, den *time.Time) (audit.KetQuaKiemToan, error)
	KiemTruyCap(ctx context.Context, tu, den *time.Time) (audit.KetQuaKiemToan, error)
	Neo(ctx context.Context, bang, nguon string, nguoiTaoID *int64) (bool, error)
}
