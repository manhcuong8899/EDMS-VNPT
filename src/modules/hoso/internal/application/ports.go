// Package application chứa use case nghiệp vụ hồ sơ/tài liệu + cổng (port) phụ thuộc.
// Chỉ phụ thuộc domain + interface; KHÔNG import pgx/http (DEV-01 §1).
package application

import (
	"context"
	"io"

	"edms/src/modules/hoso/internal/domain"
)

// DuAnGhi là dữ liệu GHI dự án (DTO riêng — chống Mass Assignment).
type DuAnGhi struct {
	Ma          string
	Ten         string
	MoTa        *string
	DonViID     *int64
	ChoBinhLuan bool
	BatXacNhan  bool
}

// DuAnRepository truy xuất dự án (du_an).
type DuAnRepository interface {
	Tao(ctx context.Context, d DuAnGhi, createdBy int64) (int64, error)
	Lay(ctx context.Context, id int64) (*domain.DuAn, error)
	CapNhat(ctx context.Context, id int64, d DuAnGhi) error
	DoiTrangThai(ctx context.Context, id int64, trangThai string) error
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.DuAn, int, error)
	TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error)
}

// ThuMucGhi là dữ liệu GHI thư mục.
type ThuMucGhi struct {
	DuAnID int64
	ChaID  *int64
	Ten    string
	ThuTu  int
}

// ThuMucRepository truy xuất cây thư mục (thu_muc) — materialized path ltree.
type ThuMucRepository interface {
	Tao(ctx context.Context, g ThuMucGhi) (*domain.ThuMuc, error)
	Lay(ctx context.Context, id int64) (*domain.ThuMuc, error)
	DoiTen(ctx context.Context, id int64, ten string, thuTu int) error
	XoaMem(ctx context.Context, id int64, boi int64) error
	DatKeThua(ctx context.Context, id int64, keThua bool) error
	// Cay trả cây thư mục của dự án đã AND mảnh phạm vi FOLDER (pvSQL/pvArgs; rỗng=không lọc).
	Cay(ctx context.Context, duAnID int64, pvSQL string, pvArgs []any) ([]domain.ThuMuc, error)
	// DuongDanThuMuc phân giải đường dẫn ltree theo id (cho PDP — phạm vi FOLDER/DOC).
	DuongDanThuMuc(ctx context.Context, ids []int64) (map[int64]string, error)
	TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error)
}

// BoHoSoGhi là dữ liệu GHI bộ hồ sơ.
type BoHoSoGhi struct {
	DuAnID   int64
	ThuMucID int64
	Ma       string
	Ten      string
	MoTa     *string
	LoaiHoSo string
	GiaiDoan string
	BoMon    string
}

// BoHoSoRepository truy xuất bộ hồ sơ (bo_ho_so).
type BoHoSoRepository interface {
	Tao(ctx context.Context, g BoHoSoGhi, nguoiLapID int64) (int64, error)
	Lay(ctx context.Context, id int64) (*domain.BoHoSo, error)
	CapNhat(ctx context.Context, id int64, g BoHoSoGhi) error
	XoaMem(ctx context.Context, id int64, boi int64) error
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.BoHoSo, int, error)
	TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error)
}

// TaiLieuGhi là dữ liệu GHI tài liệu.
type TaiLieuGhi struct {
	BoHoSoID    int64
	Ma          string
	Ten         string
	LoaiTaiLieu string
	TepID       *int64 // tệp đã hoàn tất tải lên cho phiên bản đầu
}

// TaiLieuRepository truy xuất tài liệu + phiên bản.
type TaiLieuRepository interface {
	Tao(ctx context.Context, g TaiLieuGhi, createdBy int64) (int64, error)
	Lay(ctx context.Context, id int64) (*domain.TaiLieu, error)
	CapNhat(ctx context.Context, id int64, ten, loai string) error
	XoaMem(ctx context.Context, id int64, boi int64) error
	TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.TaiLieu, int, error)
	ThemPhienBan(ctx context.Context, taiLieuID, tepID, createdBy int64, ghiChu *string) (*domain.PhienBan, error)
	DanhSachPhienBan(ctx context.Context, taiLieuID int64) ([]domain.PhienBan, error)
	Khoa(ctx context.Context, id, boi int64) error
	MoKhoa(ctx context.Context, id int64, buoc bool, boi int64) error
	TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error)
	// TepCuaPhienBanHienTai trả tep_id của phiên bản hiện tại (cho tải xuống).
	TepCuaTaiLieu(ctx context.Context, id int64) (tepID int64, err error)
}

// TepGateway — cổng tải xuống tệp (thoả bởi tep.DichVuTep). Chữ ký trung lập (không rò domain tep).
type TepGateway interface {
	MoLuong(ctx context.Context, tepID int64) (tenTep, contentType string, rc io.ReadCloser, err error)
	TonTai(ctx context.Context, tepID int64) (bool, error)
}
