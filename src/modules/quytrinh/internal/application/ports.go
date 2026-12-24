// Package application chứa use case máy quy trình: cấu hình định nghĩa (có phiên bản),
// khởi tạo thể hiện (ghim phiên bản), phân giải người thực hiện động, kết luận bước.
// Phụ thuộc lõi qua CỔNG (interface), không viết SQL ở đây (DEV-01 §2).
package application

import (
	"context"

	"edms/src/modules/quytrinh/internal/domain"
)

// OrgResolver là cổng phân giải người theo tổ chức (tochuc.Module thoả cấu trúc này —
// chữ ký kiểu cơ bản để không phụ thuộc kiểu nội bộ của tổ chức). Chỉ 3 kiểu tổ chức.
type OrgResolver interface {
	NguoiTheoViTri(ctx context.Context, kieu string, chucDanhID, donViID, nguoiTrinhID, duAnDonViID *int64, loaiViTri string) ([]int64, error)
}

// Notifier là cổng thông báo (gửi hộp thông báo + có thể phát SSE). Tuỳ chọn.
type Notifier interface {
	Gui(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) error
}

// ThongTinBo gom bối cảnh một bộ hồ sơ cần để trình.
type ThongTinBo struct {
	BoHoSoID     int64
	DuAnID       int64
	DuAnDonViID  *int64
	NguoiLapID   int64
	TrangThai    string
	SoVongHienCo int
}

// KhoiTaoParams là tham số khởi tạo thể hiện (một giao dịch ở repo).
type KhoiTaoParams struct {
	BoHoSoID     int64
	QuyTrinhID   int64 // đã GHIM phiên bản ACTIVE
	Vong         int
	MucDich      string
	NguoiTrinhID int64
	BuocDau      domain.Buoc
	Assignees    []int64
	PhienBanIDs  []int64
	IP           string
	TenDangNhap  string
}

// KetLuanParams là tham số kết luận một nhiệm vụ.
type KetLuanParams struct {
	NhiemVuID   int64
	NguoiXuLyID int64
	KetLuan     string
	MaKetQua    string
	GhiChu      string
	IP          string
	TenDangNhap string
}

// Loại kết quả sau kết luận.
const (
	KQWaiting  = "WAITING"  // che_do ALL còn chờ người khác
	KQAdvanced = "ADVANCED" // đã sang bước kế
	KQApproved = "APPROVED" // hết bước → chờ phát hành
	KQReturned = "RETURNED" // trả lại người lập
)

// KetLuanKetQua là kết quả trả về sau kết luận.
type KetLuanKetQua struct {
	Loai        string
	TheHienID   int64
	NguoiCanBao []int64 // người cần thông báo (bước kế / người lập)
}

// ChiTietNhiemVu gom nhiệm vụ + ngữ cảnh để kiểm quyền/hiển thị + phân giải bước kế.
type ChiTietNhiemVu struct {
	NhiemVu      domain.NhiemVu
	BoHoSoID     int64
	DuAnID       int64
	DuAnDonViID  *int64
	QuyTrinhID   int64
	NguoiTrinhID int64
	TheHienTT    string // trạng thái thể hiện (RUNNING…)
	LoaiBuoc     string // loại bước (CHECK/APPROVE) — UI hiển thị nhãn hành động đúng
}

// Repo là cổng dữ liệu máy quy trình (hiện thực bằng pgx ở infrastructure).
type Repo interface {
	// ---- Định nghĩa / cấu hình ----
	TaoDinhNghia(ctx context.Context, ma, ten, trinhLaiTu string) (int64, error)
	TaoBuoc(ctx context.Context, b domain.Buoc) (int64, error)
	TaoChuyenTiep(ctx context.Context, ct domain.ChuyenTiep) (int64, error)
	KichHoat(ctx context.Context, id int64) error
	LayDinhNghia(ctx context.Context, id int64) (*domain.DinhNghia, error)
	DinhNghiaActive(ctx context.Context, ma string) (*domain.DinhNghia, error)
	BuocCua(ctx context.Context, quyTrinhID int64) ([]domain.Buoc, error)
	ChuyenTiepCua(ctx context.Context, quyTrinhID int64) ([]domain.ChuyenTiep, error)

	// ---- Phân giải người (ROLE/REL phụ trợ) ----
	NguoiTheoVaiTroDuAn(ctx context.Context, duAnID, vaiTroDuAnID int64) ([]int64, error)
	LoaiViTriChucDanh(ctx context.Context, chucDanhID int64) (string, error)

	// ---- Thực thi ----
	ThongTinBo(ctx context.Context, boHoSoID int64) (*ThongTinBo, error)
	// QuyTrinhApDung trả định nghĩa ACTIVE áp dụng cho bộ (ghim lúc trình).
	QuyTrinhApDung(ctx context.Context, boHoSoID int64) (*domain.DinhNghia, error)
	KhoiTao(ctx context.Context, p KhoiTaoParams) (int64, error)
	ChiTietNhiemVu(ctx context.Context, nhiemVuID int64) (*ChiTietNhiemVu, error)
	// KetLuan ghi kết luận + điều khiển máy trạng thái trong MỘT giao dịch; phanGiaiKe
	// phân giải người cho bước kế (gọi trong giao dịch khi cần sang bước mới).
	KetLuan(ctx context.Context, p KetLuanParams, nguoiTrinhID *int64,
		phanGiaiKe func(ctx context.Context, b domain.Buoc) ([]int64, error)) (KetLuanKetQua, error)

	// ---- Uỷ quyền / điều phối ----
	TaoUyQuyen(ctx context.Context, tuNguoi, denNguoi int64, tuNgay, denNgay, lyDo string) (int64, error)
	HuyUyQuyen(ctx context.Context, id, tuNguoi int64) error
	ChuyenNguoiXuLy(ctx context.Context, nhiemVuID, nguoiMoi, boi int64) error

	// ---- Phạm vi (chống IDOR) ----
	BoTrongPhamVi(ctx context.Context, boHoSoID int64, pvSQL string, pvArgs []any) (bool, error)

	// ---- Lưới ----
	TraCuuNhiemVu(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)

	// ---- Đọc / sửa / gán định nghĩa (IV.1/IV.3) ----
	// TraCuuDinhNghia tra danh sách định nghĩa qua lưới (where/order do grid dựng).
	TraCuuDinhNghia(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)
	// TrangThaiDinhNghia trả trạng thái (DRAFT/ACTIVE/INACTIVE) của một định nghĩa.
	TrangThaiDinhNghia(ctx context.Context, id int64) (string, error)
	// SuaBuoc sửa một bước (chỉ cho bản DRAFT — kiểm ở service).
	SuaBuoc(ctx context.Context, b domain.Buoc) error
	// XoaBuoc xoá một bước thuộc định nghĩa (DRAFT).
	XoaBuoc(ctx context.Context, quyTrinhID, buocID int64) error
	// XoaChuyenTiep xoá một tuyến chuyển tiếp thuộc định nghĩa (DRAFT).
	XoaChuyenTiep(ctx context.Context, quyTrinhID, chuyenTiepID int64) error
	// NhanBanDinhNghia nhân bản một định nghĩa thành phiên bản mới DRAFT (giữ bất biến thể
	// hiện đang chạy): sao chép bước + chuyển tiếp, trả id bản mới.
	NhanBanDinhNghia(ctx context.Context, id int64, nk NhatKy) (int64, error)
	// QuyTrinhHienHanh phân giải định nghĩa ACTIVE theo MÃ của một định nghĩa (bất kỳ phiên bản).
	// GanQuyTrinhDuAn đặt quy trình mặc định cho dự án (IV.3).
	GanQuyTrinhDuAn(ctx context.Context, duAnID, quyTrinhID int64, nk NhatKy) error
	// GanQuyTrinhBo đặt quy trình cho bộ hồ sơ (IV.3).
	GanQuyTrinhBo(ctx context.Context, boHoSoID, quyTrinhID int64, nk NhatKy) error
	// DuAnTonTai / BoTonTai kiểm tồn tại trước khi gán.
	DuAnTonTai(ctx context.Context, duAnID int64) (bool, error)
	// TheHienTheoBo trả tiến trình các thể hiện của một bộ: trạng thái + bước hiện tại +
	// nhiệm vụ (ai đang xử lý).
	TheHienTheoBo(ctx context.Context, boHoSoID int64) ([]map[string]any, error)
}

// NhatKy mang thông tin phiên để ghi nhật ký thao tác cấu hình.
type NhatKy struct {
	NguoiDungID int64
	TenDangNhap string
	IP          string
}
