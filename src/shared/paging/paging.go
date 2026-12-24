// Package paging cung cấp kiểu phân trang dùng chung cho mọi cổng danh sách.
package paging

// Trang là kết quả phân trang tổng quát (SD-02 §0 "Trang[T]").
type Trang[T any] struct {
	Rows   []T   `json:"rows"`
	TongSo int64 `json:"tongSo"`
}

// KichThuocToiDa là trần số dòng một trang (SD-04 §2.1: kichThuoc ≤ 200).
const KichThuocToiDa = 200

// GioiHan chuẩn hoá (trang, kichThuoc) 1-based thành (limit, offset).
// Giá trị ngoài khoảng được kẹp về mặc định an toàn.
func GioiHan(trang, kichThuoc int) (limit, offset int) {
	if kichThuoc <= 0 {
		kichThuoc = 50
	}
	if kichThuoc > KichThuocToiDa {
		kichThuoc = KichThuocToiDa
	}
	if trang <= 0 {
		trang = 1
	}
	return kichThuoc, (trang - 1) * kichThuoc
}
