// Package errs khai báo kiểu lỗi miền dùng chung cho toàn hệ thống.
// Lỗi được ánh xạ sang RFC 9457 (application/problem+json) ở tầng presentation/platform.
package errs

import "fmt"

// LoiMien là lỗi nghiệp vụ có mã ổn định + mã HTTP tương ứng.
// Không chứa chi tiết nội bộ (SQL/stacktrace) để không lộ ra client.
type LoiMien struct {
	MaLoi  string // mã nội bộ ổn định, ví dụ COT_NGOAI_WHITELIST, PDP_DENY
	HTTP   int    // mã HTTP ánh xạ
	ThongD string // mô tả ngắn an toàn cho client
	ViPham []ViPhamTruong
}

// ViPhamTruong mô tả lỗi theo từng trường (400/validation).
type ViPhamTruong struct {
	Truong string
	Ly     string
}

func (e *LoiMien) Error() string {
	return fmt.Sprintf("%s: %s", e.MaLoi, e.ThongD)
}

// Moi tạo một lỗi miền mới.
func Moi(ma string, http int, thongD string) *LoiMien {
	return &LoiMien{MaLoi: ma, HTTP: http, ThongD: thongD}
}

// MoiViPham tạo lỗi 400 kèm danh sách vi phạm theo trường.
func MoiViPham(ma, thongD string, vp []ViPhamTruong) *LoiMien {
	return &LoiMien{MaLoi: ma, HTTP: 400, ThongD: thongD, ViPham: vp}
}

// Các mã lỗi dùng chung tối thiểu đợt 1 (SD-04 §1.5).
const (
	MaDuLieuSai      = "DU_LIEU_SAI"
	MaCotNgoaiWL     = "COT_NGOAI_WHITELIST"
	MaToanTuSai      = "TOAN_TU_KHONG_HOP_LE"
	MaChuaXacThuc    = "CHUA_XAC_THUC"
	MaPDPDeny        = "PDP_DENY"
	MaKhongTimThay   = "KHONG_TIM_THAY"
	MaTrungMa        = "TRUNG_MA"
	MaConThamChieu   = "CON_THAM_CHIEU"
	MaVongToChuc     = "VONG_TO_CHUC"
	MaQuaNhieuYeuCau = "QUA_NHIEU_YEU_CAU"
	MaLoiMayChu      = "LOI_MAY_CHU"
)

// Dựng nhanh các lỗi phổ biến.
func DuLieuSai(thongD string) *LoiMien    { return Moi(MaDuLieuSai, 400, thongD) }
func CotNgoaiWL(thongD string) *LoiMien   { return Moi(MaCotNgoaiWL, 400, thongD) }
func ToanTuSai(thongD string) *LoiMien    { return Moi(MaToanTuSai, 400, thongD) }
func ChuaXacThuc(thongD string) *LoiMien  { return Moi(MaChuaXacThuc, 401, thongD) }
func PDPDeny(thongD string) *LoiMien      { return Moi(MaPDPDeny, 403, thongD) }
func KhongTimThay(thongD string) *LoiMien { return Moi(MaKhongTimThay, 404, thongD) }
