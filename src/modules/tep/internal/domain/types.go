package domain

import "time"

// Trạng thái quét mã độc của tệp (tep_luu_tru.trang_thai_quet).
const (
	QuetChua  = "CHUA_QUET" // chưa quét được (chưa có/đang chờ ClamAV)
	QuetSach  = "SACH"      // đã quét, không phát hiện mã độc
	QuetNhiem = "NHIEM"     // phát hiện mã độc → chặn
	QuetLoi   = "LOI_QUET"  // quét lỗi
)

// Tep là siêu dữ liệu một tệp đã lưu trên kho đối tượng (tep_luu_tru).
type Tep struct {
	ID            int64
	StorageKey    string
	TenTep        string
	Duoi          string
	ContentType   string
	DungLuong     int64
	SHA256        string
	TrangThaiQuet string
	CreatedBy     int64
	CreatedAt     time.Time
}

// Phien là một phiên tải lên theo phần (phien_tai_len).
type Phien struct {
	ID            string // uuid máy chủ sinh
	NguoiDungID   int64
	TenTep        string
	DungLuong     int64
	KichThuocPhan int
	CreatedAt     time.Time
	TepHoanTatID  *int64
}

// GioiHan dung lượng tệp (REQ-21: tối đa 2 GB).
const DungLuongToiDa int64 = 2 << 30
