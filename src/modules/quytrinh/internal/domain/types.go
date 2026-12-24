// Package domain chứa kiểu dữ liệu + quy tắc THUẦN của máy quy trình tự xây (ADR-014).
// KHÔNG import framework/pgx/http (DEV-01 §1). Máy trạng thái phê duyệt (SD-02 §2.3)
// và điều kiện chuyển bước nằm ở đây để kiểm thử độc lập.
package domain

import "time"

// Kiểu phân giải người thực hiện cho một bước (buoc_quy_trinh.kieu_phan_giai).
const (
	KieuROLE           = "ROLE"             // vai trò dự án (vai_tro_du_an) — máy quy trình tự phân giải
	KieuUSER           = "USER"             // gán cứng người
	KieuORGPosition    = "ORG_POSITION"     // theo nút tổ chức + chức danh (OrgResolver)
	KieuRelToSubmitter = "REL_TO_SUBMITTER" // theo quan hệ với người trình (OrgResolver)
	KieuProjectOrg     = "PROJECT_ORG"      // theo nút tổ chức gắn dự án (OrgResolver)
)

// Loại bước.
const (
	BuocCheck   = "CHECK"
	BuocApprove = "APPROVE"
)

// Chế độ xử lý nhiều người.
const (
	CheDoAny = "ANY" // một người kết luận là đủ
	CheDoAll = "ALL" // phải đủ mọi người
)

// Kết luận một nhiệm vụ (nhiem_vu.ket_luan).
const (
	KLPass     = "PASS"
	KLPassNote = "PASS_NOTE"
	KLReturn   = "RETURN"
)

// Trạng thái thể hiện quy trình (the_hien_quy_trinh.trang_thai).
const (
	TheHienRunning   = "RUNNING"
	TheHienReturned  = "RETURNED"
	TheHienApproved  = "APPROVED"
	TheHienWithdrawn = "WITHDRAWN"
)

// Trạng thái nhiệm vụ (nhiem_vu.trang_thai).
const (
	NVOpen      = "OPEN"
	NVDone      = "DONE"
	NVCancelled = "CANCELLED"
)

// Trạng thái định nghĩa quy trình.
const (
	QTDraft    = "DRAFT"
	QTActive   = "ACTIVE"
	QTInactive = "INACTIVE"
)

// Cách quay lại khi RETURN (dinh_nghia_quy_trinh.trinh_lai_tu).
const (
	TrinhLaiReturnedStep = "RETURNED_STEP"
	TrinhLaiStart        = "START"
)

// Trạng thái bộ hồ sơ liên quan (bo_ho_so.trang_thai) — máy quy trình điều khiển.
const (
	QTTrangThaiDraft    = "DRAFT"
	QTTrangThaiInReview = "IN_REVIEW"
	QTTrangThaiReturned = "RETURNED"
	QTTrangThaiWaitIss  = "WAIT_ISSUE"
)

// Kết quả tổng hợp của một bước.
const (
	BuocPass    = "PASS"
	BuocReturn  = "RETURN"
	BuocPending = "PENDING"
)

// DinhNghia là một định nghĩa quy trình CÓ PHIÊN BẢN (dinh_nghia_quy_trinh).
type DinhNghia struct {
	ID         int64
	Ma         string
	Ten        string
	PhienBan   int
	TrangThai  string
	TrinhLaiTu string
	CreatedAt  time.Time
}

// Buoc là một bước duyệt gắn PERM + quy tắc phân giải người (buoc_quy_trinh).
type Buoc struct {
	ID             int64
	QuyTrinhID     int64
	ThuTu          int
	Ten            string
	LoaiBuoc       string
	CheDo          string
	HanNgay        int
	KieuPhanGiai   string
	VaiTroDuAnID   *int64
	NguoiDungID    *int64
	ChucDanhID     *int64
	DonViID        *int64
	QuyenMa        *string
	NguoiDuPhongID *int64
}

// ChuyenTiep là một tuyến chuyển bước (chuyen_tiep). TuBuocID nil = điểm bắt đầu;
// DenBuocID nil = kết thúc (chờ phát hành).
type ChuyenTiep struct {
	ID         int64
	QuyTrinhID int64
	TuBuocID   *int64
	DenBuocID  *int64
	KetQua     string // PASS | RETURN
}

// TheHien là một thể hiện quy trình (instance) — GHIM phiên bản định nghĩa lúc khởi tạo.
type TheHien struct {
	ID           int64
	BoHoSoID     int64
	QuyTrinhID   int64 // ghim đúng phiên bản (ADR-014, REQ-62)
	Vong         int
	MucDich      *string
	TrangThai    string
	BuocHienTai  int
	NguoiTrinhID int64
	SubmittedAt  time.Time
	FinishedAt   *time.Time
}

// NhiemVu là một việc giao cho người xử lý (nhiem_vu).
type NhiemVu struct {
	ID          int64
	TheHienID   int64
	BuocThuTu   int
	TenBuoc     string
	CheDo       string
	NguoiXuLyID int64
	NguoiGocID  int64
	TrangThai   string
	KetLuan     *string
	MaKetQua    *string
	GhiChu      *string
	HanXuLy     time.Time
	CreatedAt   time.Time
	DoneAt      *time.Time
}

// UyQuyen là một bản ghi uỷ quyền xử lý (uy_quyen).
type UyQuyen struct {
	ID       int64
	TuNguoi  int64
	DenNguoi int64
	TuNgay   time.Time
	DenNgay  time.Time
	LyDo     *string
	DaHuy    bool
}

// ------------------------- QUY TẮC THUẦN (máy trạng thái) -------------------------

// KetLuanHopLe kiểm một kết luận có thuộc tập cho phép không (BR-05).
func KetLuanHopLe(kl string) bool {
	return kl == KLPass || kl == KLPassNote || kl == KLReturn
}

// KetQuaBuoc tổng hợp kết quả một bước theo che_do (SD-02 §2.3):
//   - RETURN bất kỳ → trả lại NGAY (huỷ các nhiệm vụ OPEN còn lại).
//   - ANY: một PASS/PASS_NOTE là đủ để chuyển tiếp.
//   - ALL: phải đủ MỌI nhiệm vụ kết luận PASS/PASS_NOTE.
//
// klDaCo là kết luận của các nhiệm vụ ĐÃ xử lý của bước; tong là tổng số nhiệm vụ của bước.
// Trả (BuocPass|BuocReturn|BuocPending, xong).
func KetQuaBuoc(cheDo string, klDaCo []string, tong int) (string, bool) {
	soPass := 0
	for _, kl := range klDaCo {
		if kl == KLReturn {
			return BuocReturn, true
		}
		if kl == KLPass || kl == KLPassNote {
			soPass++
		}
	}
	switch cheDo {
	case CheDoAll:
		if tong > 0 && soPass >= tong {
			return BuocPass, true
		}
		return BuocPending, false
	default: // ANY
		if soPass > 0 {
			return BuocPass, true
		}
		return BuocPending, false
	}
}

// BuocKeTiep tìm bước kế tiếp theo tuyến chuyen_tiep (điều kiện đơn giản đợt 1: khớp
// tu_buoc + ket_qua). tuBuocID nil = từ điểm bắt đầu. Trả (denBuocID, laKetThuc, tim).
// laKetThuc=true khi den_buoc_id NULL (hết bước → chờ phát hành).
func BuocKeTiep(cts []ChuyenTiep, tuBuocID *int64, ketQua string) (denBuocID *int64, laKetThuc bool, tim bool) {
	for _, ct := range cts {
		if ct.KetQua != ketQua {
			continue
		}
		if !bangConTro(ct.TuBuocID, tuBuocID) {
			continue
		}
		return ct.DenBuocID, ct.DenBuocID == nil, true
	}
	return nil, false, false
}

// LocTachBach loại người trình khỏi danh sách người xử lý khi bước yêu cầu tách bạch
// (người thực hiện ≠ người kiểm tra/phê duyệt — BR-05). CHECK/APPROVE luôn tách bạch.
func LocTachBach(assignees []int64, nguoiTrinhID int64) []int64 {
	out := make([]int64, 0, len(assignees))
	seen := map[int64]struct{}{}
	for _, id := range assignees {
		if id == nguoiTrinhID {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// CanTachBach trả true nếu loại bước đòi hỏi tách bạch với người trình.
func CanTachBach(loaiBuoc string) bool {
	return loaiBuoc == BuocCheck || loaiBuoc == BuocApprove
}

func bangConTro(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}
