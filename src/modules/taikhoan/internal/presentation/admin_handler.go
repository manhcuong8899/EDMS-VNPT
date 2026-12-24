package presentation

import (
	"net/http"
	"strconv"

	"edms/src/modules/taikhoan/internal/application"
	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
)

// LuoiNguoiDung là whitelist cột/toán tử cho lưới nguoi_dung (VII.1).
var LuoiNguoiDung = grid.LuoiDef{
	Bang: "nguoi_dung",
	Cols: map[string]grid.CotDef{
		"ten_dang_nhap": {Col: "ten_dang_nhap", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ho_ten":        {Col: "ho_ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
		"loai_tk":       {Col: "loai_tk", Loai: "set", Ops: []string{"in"}},
		"active":        {Col: "active", Loai: "set", Ops: []string{"in"}},
		"bi_khoa":       {Col: "bi_khoa", Loai: "set", Ops: []string{"in"}},
	},
	TuKhoaCols: []string{"ho_ten_kd"},
	MacDinhSap: []grid.SapCot{{Cot: "ten_dang_nhap", Chieu: "asc"}},
}

// LuoiNhom là whitelist cho lưới nhom_nguoi_dung (VII.2).
var LuoiNhom = grid.LuoiDef{
	Bang: "nhom_nguoi_dung",
	Cols: map[string]grid.CotDef{
		"ma":     {Col: "ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":    {Col: "ten", Loai: "text", Ops: []string{"contains", "equals"}},
		"active": {Col: "active", Loai: "set", Ops: []string{"in"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

// TraCuuNguoiDung POST /nguoi-dung/tra-cuu.
func (h *Handler) TraCuuNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.VIEW") {
		return
	}
	kq, limit, offset, err := dungLuoi(w, r, LuoiNguoiDung)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.admin.TraCuu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]nguoiDungDTO, 0, len(rows))
	for _, n := range rows {
		out = append(out, toNguoiDungDTO(n))
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

// nguoiDungGhiDTO là DTO GHI RIÊNG (chống Mass Assignment — SD): chỉ các trường được phép
// client đặt; không có id/loại quyền/trạng thái khoá. Tag validate siết dữ liệu đầu vào.
type nguoiDungGhiDTO struct {
	TenDangNhap string  `json:"tenDangNhap" validate:"required,min=3,max=64"`
	HoTen       string  `json:"hoTen" validate:"required,max=128"`
	Email       *string `json:"email" validate:"omitempty,email,max=128"`
	LoaiTk      string  `json:"loaiTk" validate:"required,oneof=NOI_BO DOI_TAC"`
	Active      *bool   `json:"active"`
	NgonNgu     string  `json:"ngonNgu" validate:"omitempty,max=8"`
}

func (d nguoiDungGhiDTO) toGhi() application.NguoiDungGhi {
	active := true
	if d.Active != nil {
		active = *d.Active
	}
	return application.NguoiDungGhi{
		TenDangNhap: d.TenDangNhap, HoTen: d.HoTen, Email: d.Email,
		LoaiTk: d.LoaiTk, Active: active, NgonNgu: d.NgonNgu,
	}
}

// TaoNguoiDung POST /nguoi-dung.
func (h *Handler) TaoNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.CREATE") {
		return
	}
	// LỚP 7 Input Validation dùng chung: DisallowUnknownFields (chống Mass Assignment) +
	// validate struct tag; lỗi → 422 problem+json với danh sách viPham theo trường.
	d, err := secmw.DocVaXacThuc[nguoiDungGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	id, matKhauTam, err := h.admin.TaoTaiKhoan(r.Context(), d.toGhi())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	nd, _ := h.admin.LayTheoID(r.Context(), id)
	resp := map[string]any{"nguoiDung": nilDTO(nd)}
	// Mật khẩu tạm: cấp cho admin phát qua kênh an toàn; chỉ trả khi dev để thử nghiệm.
	if h.laDev {
		resp["matKhauTam_dev"] = matKhauTam
	}
	httpx.GhiJSON(w, http.StatusCreated, resp)
}

// XemNguoiDung GET /nguoi-dung/{id}.
func (h *Handler) XemNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	nd, err := h.admin.LayTheoID(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, toNguoiDungDTO(*nd))
}

// CapNhatNguoiDung PUT /nguoi-dung/{id}.
func (h *Handler) CapNhatNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[nguoiDungGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.admin.CapNhat(r.Context(), id, d.toGhi()); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	nd, _ := h.admin.LayTheoID(r.Context(), id)
	httpx.GhiJSON(w, http.StatusOK, nilDTO(nd))
}

// KhoaMoNguoiDung POST /nguoi-dung/{id}/khoa-mo.
func (h *Handler) KhoaMoNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.TOGGLE_ACCOUNT") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var yc struct {
		Active bool `json:"active"`
	}
	if !docJSON(w, r, &yc) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thiếu trường active"))
		return
	}
	if err := h.admin.DatActive(r.Context(), id, yc.Active); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DatLaiMatKhauNguoiDung POST /nguoi-dung/{id}/dat-lai-mat-khau.
func (h *Handler) DatLaiMatKhauNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.1.RESET_PWD") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	matKhauTam, err := h.admin.DatLaiMatKhau(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if h.laDev {
		httpx.GhiJSON(w, http.StatusOK, map[string]string{"matKhauTam_dev": matKhauTam})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DongPhienNguoiDung POST /nguoi-dung/{id}/dong-phien (VII.5.19).
func (h *Handler) DongPhienNguoiDung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.5.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.admin.DongTatCaPhien(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// --- Nhóm người dùng (VII.2) ---

// TraCuuNhom POST /nhom/tra-cuu.
func (h *Handler) TraCuuNhom(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.2.VIEW") {
		return
	}
	kq, limit, offset, err := dungLuoi(w, r, LuoiNhom)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.admin.TraCuuNhom(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, n := range rows {
		out = append(out, map[string]any{"id": n.ID, "ma": n.Ma, "ten": n.Ten, "active": n.Active})
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

type nhomGhiDTO struct {
	Ma     string `json:"ma"`
	Ten    string `json:"ten"`
	Active *bool  `json:"active"`
}

func (d nhomGhiDTO) active() bool {
	if d.Active != nil {
		return *d.Active
	}
	return true
}

// TaoNhom POST /nhom.
func (h *Handler) TaoNhom(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.2.CREATE") {
		return
	}
	var d nhomGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	id, err := h.admin.TaoNhom(r.Context(), d.Ma, d.Ten, d.active())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id, "ma": d.Ma, "ten": d.Ten, "active": d.active()})
}

// SuaNhom PUT /nhom/{id}.
func (h *Handler) SuaNhom(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.2.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var d nhomGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	if err := h.admin.SuaNhom(r.Context(), id, d.Ma, d.Ten, d.active()); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"id": id, "ma": d.Ma, "ten": d.Ten, "active": d.active()})
}

// XoaNhom DELETE /nhom/{id}.
func (h *Handler) XoaNhom(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.2.DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.admin.XoaNhom(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ThemThanhVien POST /nhom/{id}/thanh-vien.
func (h *Handler) ThemThanhVien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.2.CREATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var yc struct {
		NguoiDungIds []int64 `json:"nguoiDungIds"`
	}
	if !docJSON(w, r, &yc) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thiếu nguoiDungIds"))
		return
	}
	if err := h.admin.ThemThanhVien(r.Context(), id, yc.NguoiDungIds); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GoThanhVien DELETE /nhom/{id}/thanh-vien?nguoiDungId=.
func (h *Handler) GoThanhVien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.2.DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var uid int64
	if v := r.URL.Query().Get("nguoiDungId"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			httpx.GhiLoi(w, r, errs.DuLieuSai("nguoiDungId không hợp lệ"))
			return
		}
		uid = n
	}
	if err := h.admin.GoThanhVien(r.Context(), id, uid); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PhienDangNhap GET /phien-dang-nhap — danh sách phiên đang hoạt động (VII.5.19).
func (h *Handler) PhienDangNhap(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VII.5.VIEW") {
		return
	}
	ps, err := h.session.PhienHoatDong(r.Context())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(ps))
	for _, p := range ps {
		out = append(out, map[string]any{
			"nguoiDungId": p.NguoiDungID, "createdAt": p.CreatedAt, "lastSeenAt": p.LastSeen,
			"ip": p.IP, "userAgent": p.UserAgent,
		})
	}
	httpx.GhiJSON(w, http.StatusOK, out)
}

func nilDTO(n *domain.NguoiDung) any {
	if n == nil {
		return nil
	}
	d := toNguoiDungDTO(*n)
	return d
}
