package domain

import "errors"

var (
	// ErrTuTroCha — nút tự trỏ chính nó làm cha.
	ErrTuTroCha = errors.New("nut tu tro cha")
	// ErrVongToChuc — cha mới là con cháu của nút (tạo vòng).
	ErrVongToChuc = errors.New("vong to chuc")
	// ErrMaTrung — mã đơn vị đã tồn tại.
	ErrMaTrung = errors.New("ma don vi da ton tai")
	// ErrKhongTonTai — nút không tồn tại (hoặc ngoài phạm vi).
	ErrKhongTonTai = errors.New("don vi khong ton tai")
	// ErrNgoaiPhamVi — nút nằm ngoài phạm vi ORG được cấp.
	ErrNgoaiPhamVi = errors.New("don vi ngoai pham vi")
	// ErrLoaiCapSai — loại cấp tổ chức không tồn tại.
	ErrLoaiCapSai = errors.New("loai cap khong ton tai")
	// ErrConRangBuoc — còn người/dự án gắn → không cho ngừng hoạt động.
	ErrConRangBuoc = errors.New("don vi con rang buoc")
	// ErrThieuCha — tạo nút gốc (không cha) nhưng không đủ quyền (không AllowAll).
	ErrThieuCha = errors.New("thieu don vi cha")
)
