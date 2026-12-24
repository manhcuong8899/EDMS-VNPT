// Package domain chứa kiểu + quy tắc THUẦN của bình luận & ý kiến kiểm tra (SD-02 §4).
// KHÔNG import framework/pgx/http (DEV-01 §1). Quy tắc lọc phạm vi nhìn thấy nằm ở đây
// để kiểm thử độc lập — lọc TẠI MÁY CHỦ TRƯỚC khi đẩy SSE (BR-06, REQ-38).
package domain

import "time"

// Phạm vi nhìn thấy của một bình luận (binh_luan.pham_vi).
const (
	PhamViInternal = "INTERNAL" // chỉ tài khoản nội bộ có quyền xem
	PhamViGroup    = "GROUP"    // chỉ người trong binh_luan_nhom_nhin (+ người tạo)
	PhamViAll      = "ALL"      // mọi người có quyền xem tài liệu
)

// Loại bình luận (binh_luan.loai) — toạ độ ghim ở cột neo (jsonb).
const (
	LoaiText = "TEXT"
	LoaiPin  = "PIN"
	LoaiArea = "AREA"
)

// Trạng thái bình luận / ý kiến.
const (
	TTOpen     = "OPEN"
	TTAnswered = "ANSWERED"
	TTClosed   = "CLOSED"
)

// Mức độ ý kiến kiểm tra (y_kien_kiem_tra.muc_do).
const (
	MucDoMustFix = "MUST_FIX"
	MucDoNote    = "NOTE"
)

// BinhLuan là một bình luận trực tiếp trên tài liệu (tách khỏi tệp, gắn phiên bản — REQ-37).
type BinhLuan struct {
	ID          int64
	TaiLieuID   int64
	PhienBanID  int64
	ChaID       *int64
	Loai        string
	NoiDung     string
	TrichDan    *string
	Neo         []byte // jsonb toạ độ ghim/vùng
	PhamVi      string
	TrangThai   string
	NguoiTaoID  int64
	NguoiXuLyID *int64
	CreatedAt   time.Time
}

// YKienKiemTra là ý kiến kiểm tra chính thức (thẩm định — II.4), gắn vòng trình.
type YKienKiemTra struct {
	ID         int64
	BoHoSoID   int64
	TheHienID  int64
	PhienBanID *int64
	MucDo      string
	NoiDung    string
	MaKetQua   *string
	TrangThai  string
	NguoiTaoID int64
	CreatedAt  time.Time
}

// ------------------------- QUY TẮC THUẦN -------------------------

// PhamViHopLe kiểm phạm vi nhìn thấy có thuộc tập cho phép không.
func PhamViHopLe(pv string) bool {
	return pv == PhamViInternal || pv == PhamViGroup || pv == PhamViAll
}

// LoaiHopLe kiểm loại bình luận có hợp lệ không.
func LoaiHopLe(l string) bool {
	return l == LoaiText || l == LoaiPin || l == LoaiArea
}

// NhinThayDuoc quyết định một phiên CÓ được thấy bình luận không — LỌC TẠI MÁY CHỦ, không
// tin client (BR-06). Điều kiện tiên quyết: phiên đã có quyền XEM tài liệu (kiểm ở tầng gọi).
//   - ALL        → mọi người có quyền xem tài liệu.
//   - INTERNAL   → chỉ tài khoản nội bộ (laNoiBo).
//   - GROUP      → chỉ người trong danh sách nhìn (laThanhVienNhom).
//   - Người tạo  → luôn thấy bình luận của chính mình.
func NhinThayDuoc(phamVi string, laNoiBo, laThanhVienNhom, laNguoiTao bool) bool {
	if laNguoiTao {
		return true
	}
	switch phamVi {
	case PhamViAll:
		return true
	case PhamViInternal:
		return laNoiBo
	case PhamViGroup:
		return laThanhVienNhom
	default:
		return false
	}
}
