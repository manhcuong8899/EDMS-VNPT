// Package presentation hiện thực controller HTTP cho bình luận & ý kiến kiểm tra (II.4/II.6)
// + luồng SSE một chiều máy chủ→client. Kiểm quyền máy chủ mọi thao tác + SSE (Lớp 1 PERM +
// Lớp 2 phạm vi tài liệu); lọc phạm vi nhìn thấy ở máy chủ; KHÔNG nhận đặc quyền từ client.
package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"

	"edms/src/modules/binhluan/internal/application"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/platform/sse"
	"edms/src/shared/errs"
)

// Handler xử lý HTTP cho module bình luận.
type Handler struct {
	svc *application.Service
	pdp phanquyen.PDP
}

// New tạo handler.
func New(svc *application.Service, pdp phanquyen.PDP) *Handler { return &Handler{svc: svc, pdp: pdp} }

// ============================= BÌNH LUẬN (II.6) =============================

// ThemBinhLuan (II.6.01) thêm bình luận trực tiếp trên tài liệu.
func (h *Handler) ThemBinhLuan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.6.COMMENT_ADD") {
		return
	}
	taiLieuID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, taiLieuID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		PhienBanID int64           `json:"phienBanId" validate:"required,gt=0"`
		ChaID      *int64          `json:"chaId"`
		Loai       string          `json:"loai" validate:"omitempty,oneof=TEXT PIN AREA"`
		NoiDung    string          `json:"noiDung" validate:"required,max=4000"`
		TrichDan   string          `json:"trichDan" validate:"omitempty,max=2000"`
		Neo        json.RawMessage `json:"neo"`
		PhamVi     string          `json:"phamVi" validate:"omitempty,oneof=INTERNAL GROUP ALL"`
		NhomNhin   []int64         `json:"nhomNhin"`
		Nhac       []int64         `json:"nhac"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	bl, err := h.svc.ThemBinhLuan(r.Context(), application.ThemBinhLuanInput{
		TaiLieuID: taiLieuID, PhienBanID: d.PhienBanID, ChaID: d.ChaID, Loai: d.Loai,
		NoiDung: d.NoiDung, TrichDan: d.TrichDan, Neo: d.Neo, PhamVi: d.PhamVi,
		NhomNhin: d.NhomNhin, Nhac: d.Nhac, NguoiTaoID: dt.NguoiDungID, IP: ip(r), TenDN: dt.TenDangNhap,
	})
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{
		"id": bl.ID, "taiLieuId": bl.TaiLieuID, "phienBanId": bl.PhienBanID, "phamVi": bl.PhamVi,
	})
}

// DanhSach (II.6.09) liệt kê bình luận nhìn thấy được của người xem trên một tài liệu.
func (h *Handler) DanhSach(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.6.COMMENT_VIEW") {
		return
	}
	taiLieuID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, taiLieuID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	rows, tong, err := h.svc.DanhSach(r.Context(), taiLieuID, dt.NguoiDungID, laNoiBo(dt), 50, 0)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
}

// SuaBinhLuan (II.6.07) sửa bình luận của chính mình.
func (h *Handler) SuaBinhLuan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.6.COMMENT_EDIT") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		NoiDung string `json:"noiDung" validate:"required,max=4000"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.SuaBinhLuan(r.Context(), id, dt.NguoiDungID, d.NoiDung); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// XoaBinhLuan (II.6.07) xoá bình luận của chính mình.
func (h *Handler) XoaBinhLuan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.6.COMMENT_DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.XoaBinhLuan(r.Context(), id, dt.NguoiDungID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DongMoBinhLuan (II.6.08) đóng / mở lại một bình luận.
func (h *Handler) DongMoBinhLuan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.6.COMMENT_CLOSE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		TrangThai string `json:"trangThai" validate:"required,oneof=OPEN ANSWERED CLOSED"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.DongMoBinhLuan(r.Context(), id, d.TrangThai, dt.NguoiDungID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Stream (II.6.10) phục vụ SSE một chiều: bình luận mới tức thời của tài liệu — CHỈ nhận sự
// kiện của đối tượng mình CÓ QUYỀN XEM (kiểm quyền + phạm vi trước khi đăng ký kênh; kênh
// đã lọc phạm vi nhìn thấy ALL/INTERNAL/GROUP ở máy chủ).
func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.6.COMMENT_LIVE") {
		return
	}
	taiLieuID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, taiLieuID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if !sse.KiemOrigin(r) {
		httpx.GhiLoi(w, r, errs.PDPDeny("Origin không hợp lệ"))
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	kenhs := h.svc.KenhCuaPhien(taiLieuID, dt.NguoiDungID, laNoiBo(dt))
	ch, huy := h.svc.Hub().DangKyNhieu(kenhs...)
	defer huy()
	sse.PhucVu(w, r, ch)
}

// ============================= Ý KIẾN KIỂM TRA (II.4) =============================

// ThemYKien (II.4.01/03) thêm ý kiến kiểm tra gắn bộ hồ sơ + vòng trình gần nhất.
func (h *Handler) ThemYKien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.4.REVIEW_ADD") {
		return
	}
	boID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViBo(r, boID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		PhienBanID *int64 `json:"phienBanId"`
		MucDo      string `json:"mucDo" validate:"required,oneof=MUST_FIX NOTE"`
		NoiDung    string `json:"noiDung" validate:"required,max=4000"`
		MaKetQua   string `json:"maKetQua" validate:"omitempty,max=50"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	id, err := h.svc.ThemYKien(r.Context(), application.ThemYKienInput{
		BoHoSoID: boID, PhienBanID: d.PhienBanID, MucDo: d.MucDo, NoiDung: d.NoiDung,
		MaKetQua: d.MaKetQua, NguoiTaoID: dt.NguoiDungID, IP: ip(r), TenDN: dt.TenDangNhap,
	})
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// DongMoYKien (II.4.07) đóng / mở lại một ý kiến kiểm tra.
func (h *Handler) DongMoYKien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.4.REVIEW_CLOSE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		TrangThai string `json:"trangThai" validate:"required,oneof=OPEN ANSWERED CLOSED"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.DongMoYKien(r.Context(), id, d.TrangThai, dt.NguoiDungID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ============================= HỖ TRỢ =============================

func (h *Handler) can(w http.ResponseWriter, r *http.Request, perm string) bool {
	if _, ok := danhtinh.Tu(r.Context()); !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return false
	}
	if !h.pdp.Can(r.Context(), perm) {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền "+perm))
		return false
	}
	return true
}

// kiemPhamViTaiLieu kiểm tài liệu trong phạm vi DOC của người dùng (chống IDOR/BOLA).
func (h *Handler) kiemPhamViTaiLieu(r *http.Request, taiLieuID int64) error {
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), "DOC")
	if err != nil {
		return err
	}
	if f.AllowAll {
		return nil
	}
	ok, err := h.svc.TaiLieuTrongPhamVi(r.Context(), taiLieuID, f.SQL, f.Args)
	if err != nil {
		return err
	}
	if !ok {
		return errs.PDPDeny("Ngoài phạm vi được cấp")
	}
	return nil
}

func (h *Handler) kiemPhamViBo(r *http.Request, boID int64) error {
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), "FOLDER")
	if err != nil {
		return err
	}
	if f.AllowAll {
		return nil
	}
	ok, err := h.svc.BoTrongPhamVi(r.Context(), boID, f.SQL, f.Args)
	if err != nil {
		return err
	}
	if !ok {
		return errs.PDPDeny("Ngoài phạm vi được cấp")
	}
	return nil
}

func laNoiBo(dt *danhtinh.DanhTinh) bool { return dt.LoaiTk == "NOI_BO" }

func idDuong(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func ip(r *http.Request) string { return r.RemoteAddr }
