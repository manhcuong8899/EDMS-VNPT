package presentation

import (
	"net/http"

	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/excel"
)

var cotNguoiDungXuat = []excel.Cot{
	{Khoa: "tenDangNhap", TieuDe: "Tên đăng nhập"},
	{Khoa: "hoTen", TieuDe: "Họ tên"},
	{Khoa: "email", TieuDe: "Email"},
	{Khoa: "loaiTk", TieuDe: "Loại tài khoản"},
	{Khoa: "active", TieuDe: "Hiệu lực", Loai: excel.LoaiBool},
	{Khoa: "biKhoa", TieuDe: "Bị khoá", Loai: excel.LoaiBool},
}

// XuatNguoiDung POST /nguoi-dung/xuat — xuất danh sách tài khoản theo bộ lọc lưới (VII.1.08).
// KHÔNG lộ hash mật khẩu / bí mật 2FA; chỉ các cột an toàn.
func (h *Handler) XuatNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.EXPORT_EXCEL") {
		return
	}
	kq, _, _, err := dungLuoi(w, r, LuoiNguoiDung)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, _, err := h.admin.TraCuu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, excel.TranDongXuat, 0)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, n := range rows {
		email := ""
		if n.Email != nil {
			email = *n.Email
		}
		data = append(data, map[string]any{
			"tenDangNhap": n.TenDangNhap, "hoTen": n.HoTen, "email": email,
			"loaiTk": n.LoaiTk, "active": n.Active, "biKhoa": n.BiKhoa,
		})
	}
	b, err := excel.XuatXlsx("tai-khoan", cotNguoiDungXuat, data)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Không dựng được tệp Excel"))
		return
	}
	httpx.GhiXlsx(w, "tai-khoan.xlsx", b)
}
