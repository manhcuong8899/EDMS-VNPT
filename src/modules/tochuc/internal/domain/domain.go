// Package domain chứa thực thể + quy tắc nghiệp vụ thuần của module tổ chức.
// KHÔNG import pgx/http/framework (DEV-01 §1).
package domain

import "strings"

// Ltree là đường dẫn materialized path (id tổ tiên nối bằng '.').
type Ltree string

// LaTienToCua trả true nếu p là tiền tố (tổ tiên-hoặc-bằng) của con.
func (p Ltree) LaTienToCua(con Ltree) bool {
	if p == con {
		return true
	}
	return strings.HasPrefix(string(con), string(p)+".")
}

// LoaiCapToChuc — cấp tổ chức tuỳ biến (Tập đoàn/Tổng công ty/Phòng…).
type LoaiCapToChuc struct {
	ID        int64
	Ma        string
	Ten       string
	ThuTuCap  int
	ChoLamGoc bool
	Active    bool
}

// DonViToChuc — nút cây tổ chức.
type DonViToChuc struct {
	ID         int64
	Ma         string
	Ten        string
	LoaiCapID  int64
	ChaID      *int64
	DuongDan   Ltree
	LaPhapNhan bool
	ThuTu      int
	Active     bool
}

// ChucDanh — chức danh/vị trí dùng cho phân giải người ở quy trình động.
type ChucDanh struct {
	ID        int64
	Ma        string
	Ten       string
	LoaiViTri string // TRUONG_DON_VI/PHO_DON_VI/TRUONG_PHONG/NHAN_VIEN/KHAC
	Active    bool
}

// ThanhVienDonVi — người thuộc nút tổ chức.
type ThanhVienDonVi struct {
	ID          int64
	NguoiDungID int64
	DonViID     int64
	ChucDanhID  *int64
	LaChinh     bool
}

// KiemChonCha kiểm bất biến khi chọn cha mới cho một nút:
//   - không tự trỏ chính nó;
//   - cha mới không được là CON CHÁU của nút (chống vòng sâu) — so khớp tiền tố ltree.
//
// duongDanNut là đường dẫn hiện tại của nút; duongDanChaMoi là của cha dự kiến.
func KiemChonCha(nutID, chaMoiID int64, duongDanNut, duongDanChaMoi Ltree) error {
	if nutID == chaMoiID {
		return ErrTuTroCha
	}
	if duongDanNut.LaTienToCua(duongDanChaMoi) {
		return ErrVongToChuc
	}
	return nil
}
