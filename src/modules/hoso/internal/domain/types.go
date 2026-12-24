// Package domain chứa kiểu dữ liệu + quy tắc thuần của nghiệp vụ hồ sơ/tài liệu.
// KHÔNG import framework/pgx/http (DEV-01 §1).
package domain

import "time"

// Loại đối tượng phạm vi (khớp phanquyen) — dùng cho PDP.BuildDataScopeFilter.
const (
	ScopeProjectType = "PROJECT"
	ScopeFolderType  = "FOLDER"
	ScopeDocType     = "DOC"
)

// Trạng thái dự án (du_an.trang_thai).
const (
	DuAnPreparing = "PREPARING"
	DuAnActive    = "ACTIVE"
	DuAnPaused    = "PAUSED"
	DuAnClosed    = "CLOSED"
)

// TrangThaiDuAnHopLe kiểm giá trị trạng thái dự án.
func TrangThaiDuAnHopLe(s string) bool {
	switch s {
	case DuAnPreparing, DuAnActive, DuAnPaused, DuAnClosed:
		return true
	}
	return false
}

// Trạng thái bộ hồ sơ (bo_ho_so.trang_thai).
const (
	BHSDraft    = "DRAFT"
	BHSInReview = "IN_REVIEW"
	BHSReturned = "RETURNED"
	BHSWaitIss  = "WAIT_ISSUE"
	BHSIssued   = "ISSUED"
	BHSRevoked  = "REVOKED"
)

// DuAn là một dự án trên EDMS.
type DuAn struct {
	ID          int64
	Ma          string
	Ten         string
	MoTa        *string
	TrangThai   string
	DonViID     *int64
	ChoBinhLuan bool
	BatXacNhan  bool
	CreatedBy   int64
	CreatedAt   time.Time
}

// ThuMuc là một nút trong cây thư mục dự án (materialized path ltree).
type ThuMuc struct {
	ID          int64
	DuAnID      int64
	ChaID       *int64
	DuongDan    string
	Ten         string
	ThuTu       int
	KeThuaQuyen bool
}

// BoHoSo là một bộ hồ sơ trong thư mục.
type BoHoSo struct {
	ID         int64
	DuAnID     int64
	ThuMucID   int64
	Ma         string
	Ten        string
	MoTa       *string
	LoaiHoSo   string
	GiaiDoan   string
	BoMon      string
	TrangThai  string
	Revision   int
	NguoiLapID int64
}

// TaiLieu là một tài liệu trong bộ hồ sơ.
type TaiLieu struct {
	ID                int64
	BoHoSoID          int64
	Ma                string
	Ten               string
	LoaiTaiLieu       string
	PhienBanHienTaiID *int64
	KhoaBoi           *int64
	KhoaLuc           *time.Time
}

// PhienBan là một phiên bản của tài liệu, gắn một tệp.
type PhienBan struct {
	ID         int64
	TaiLieuID  int64
	SoPhienBan int
	Revision   int
	TepID      int64
	GhiChu     *string
	CreatedBy  int64
	CreatedAt  time.Time
}
