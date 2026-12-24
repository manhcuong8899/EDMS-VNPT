// Package application chứa use case bình luận & ý kiến kiểm tra: thêm/sửa/xoá/đóng-mở bình
// luận trực tiếp trên tài liệu (gắn phiên bản + toạ độ), ý kiến kiểm tra gắn bước, và phát
// sự kiện SSE tức thời ĐÃ LỌC PHẠM VI ở máy chủ. Phụ thuộc lõi qua CỔNG (interface).
package application

import (
	"context"

	"edms/src/modules/binhluan/internal/domain"
)

// Notifier là cổng thông báo (thongbao.Module) — tuỳ chọn, dùng cho nhắc tên @.
type Notifier interface {
	Gui(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) error
}

// ThemBinhLuanInput là tham số thêm một bình luận.
type ThemBinhLuanInput struct {
	TaiLieuID  int64
	PhienBanID int64
	ChaID      *int64
	Loai       string
	NoiDung    string
	TrichDan   string
	Neo        []byte // jsonb toạ độ (đã xác thực là JSON hợp lệ ở presentation)
	PhamVi     string
	NhomNhin   []int64 // danh sách người thấy khi PhamVi=GROUP
	Nhac       []int64 // nhắc tên @ (II.6.04)
	NguoiTaoID int64
	IP         string
	TenDN      string
}

// ThemYKienInput là tham số thêm một ý kiến kiểm tra (II.4).
type ThemYKienInput struct {
	BoHoSoID   int64
	PhienBanID *int64
	MucDo      string
	NoiDung    string
	MaKetQua   string
	NguoiTaoID int64
	IP         string
	TenDN      string
}

// Repo là cổng dữ liệu bình luận & ý kiến (hiện thực bằng pgx ở infrastructure).
type Repo interface {
	// ---- Bình luận ----
	Them(ctx context.Context, in ThemBinhLuanInput) (domain.BinhLuan, error)
	ThongTin(ctx context.Context, binhLuanID int64) (*domain.BinhLuan, error)
	Sua(ctx context.Context, id, nguoiTaoID int64, noiDung string) error
	Xoa(ctx context.Context, id, nguoiTaoID int64) error
	DongMo(ctx context.Context, id int64, trangThai string, boi int64) error
	// DanhSach lọc TẠI MÁY CHỦ theo phạm vi nhìn thấy của người xem (ALL/INTERNAL/GROUP + người tạo).
	DanhSach(ctx context.Context, taiLieuID, nguoiXemID int64, laNoiBo bool, limit, offset int) ([]map[string]any, int, error)
	NhomNhin(ctx context.Context, binhLuanID int64) ([]int64, error)

	// ---- Ý kiến kiểm tra ----
	ThemYKien(ctx context.Context, in ThemYKienInput, theHienID int64) (int64, error)
	TheHienMoiNhat(ctx context.Context, boHoSoID int64) (int64, bool, error)
	DongMoYKien(ctx context.Context, id int64, trangThai string, boi int64) error

	// ---- Phạm vi (chống IDOR) ----
	TaiLieuTrongPhamVi(ctx context.Context, taiLieuID int64, pvSQL string, pvArgs []any) (bool, error)
	BoTrongPhamVi(ctx context.Context, boHoSoID int64, pvSQL string, pvArgs []any) (bool, error)
}
