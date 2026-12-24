// Package domain chứa kiểu + quy tắc thuần của phát hành. KHÔNG import framework (DEV-01 §1).
package domain

import "time"

// Trạng thái phát hành (phat_hanh.trang_thai).
const (
	PHScheduled  = "SCHEDULED"
	PHProcessing = "PROCESSING"
	PHEffective  = "EFFECTIVE"
	PHSuperseded = "SUPERSEDED"
	PHRevoked    = "REVOKED"
	PHCancelled  = "CANCELLED"
)

// Trạng thái bộ hồ sơ liên quan.
const (
	BoWaitIssue = "WAIT_ISSUE"
	BoIssued    = "ISSUED"
	BoRevoked   = "REVOKED"
)

// PhatHanh là một phiếu phát hành.
type PhatHanh struct {
	ID          int64
	SoPhieu     *string
	BoHoSoID    int64
	DuAnID      int64
	TheHienID   int64
	Revision    int
	MucDich     string
	TrangThai   string
	CreatedBy   int64
	CreatedAt   time.Time
	PhatHanhLuc *time.Time
}

// DuDieuKienPhatHanh kiểm bộ ở trạng thái WAIT_ISSUE (đã duyệt xong).
func DuDieuKienPhatHanh(trangThaiBo string, soYKienMustFixMo int) (ok bool, ly string) {
	if trangThaiBo != BoWaitIssue {
		return false, "Bộ hồ sơ chưa duyệt xong (cần WAIT_ISSUE)"
	}
	if soYKienMustFixMo > 0 {
		return false, "Còn ý kiến bắt buộc sửa (MUST_FIX) chưa đóng"
	}
	return true, ""
}
