// Package application chứa use case của File Storage Gateway: mở phiên tải lên theo phần,
// nhận phần, hoàn tất (kiểm magic bytes + SHA-256 + xếp quét), và mở luồng tải xuống.
// Chỉ phụ thuộc domain + port (interface); KHÔNG import pgx/http (DEV-01 §1).
package application

import (
	"context"
	"io"

	"edms/src/modules/tep/internal/domain"
)

// KhoDoiTuong là cổng lưu trữ đối tượng (SeaweedFS/bộ nhớ cục bộ). Khoá do máy chủ sinh.
type KhoDoiTuong interface {
	// Ghi lưu toàn bộ dữ liệu từ r vào khoá key; trả số byte đã ghi.
	Ghi(ctx context.Context, key string, r io.Reader) (int64, error)
	// Doc mở luồng đọc đối tượng theo khoá (caller phải Close).
	Doc(ctx context.Context, key string) (io.ReadCloser, error)
	// Xoa xoá đối tượng (dọn phần dở/huỷ phiên).
	Xoa(ctx context.Context, key string) error
}

// KhoPhan lưu trữ TẠM các phần tải lên theo phienId trước khi hợp nhất khi hoàn tất.
type KhoPhan interface {
	GhiPhan(ctx context.Context, phienID string, so int, r io.Reader) (int64, error)
	// GhepVaDoc trả luồng đọc hợp nhất các phần theo thứ tự số phần (caller Close).
	GhepVaDoc(ctx context.Context, phienID string) (io.ReadCloser, error)
	DonPhan(ctx context.Context, phienID string) error
}

// TepRepository lưu/đọc siêu dữ liệu tệp (tep_luu_tru).
type TepRepository interface {
	Luu(ctx context.Context, t domain.Tep) (int64, error)
	Lay(ctx context.Context, id int64) (*domain.Tep, error)
	CapNhatTrangThaiQuet(ctx context.Context, id int64, trangThai string) error
}

// PhienRepository lưu/đọc phiên tải lên (phien_tai_len).
type PhienRepository interface {
	MoPhien(ctx context.Context, p domain.Phien) error
	LayPhien(ctx context.Context, id string) (*domain.Phien, error)
	GanTepHoanTat(ctx context.Context, id string, tepID int64) error
	Xoa(ctx context.Context, id string) error
}

// DanhMucDinhDang nạp DANH SÁCH TRẮNG định dạng (VI.15 — danh_muc loai=FILE_FORMAT).
type DanhMucDinhDang interface {
	NapWhitelist(ctx context.Context) ([]domain.DinhDang, error)
}

// BoQuet là cổng quét mã độc (ClamAV). Trả trạng thái quét (domain.Quet*).
// Nếu không cấu hình ClamAV → dùng QuetKhongCau (đánh dấu CHUA_QUET, không chặn cứng).
type BoQuet interface {
	Quet(ctx context.Context, r io.Reader) (string, error)
}

// ThamSoDoc đọc tham số hệ thống (ví dụ tep.bat_buoc_kiem_dinh_dang).
type ThamSoDoc interface {
	LayBool(ctx context.Context, khoa string, macDinh bool) bool
}

// QuetKhongCau là BoQuet mặc định khi CHƯA tích hợp ClamAV: không quét, trả CHUA_QUET.
type QuetKhongCau struct{}

func (QuetKhongCau) Quet(_ context.Context, _ io.Reader) (string, error) {
	return domain.QuetChua, nil
}
