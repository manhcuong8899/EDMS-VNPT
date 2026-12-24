package presentation

import (
	"net/http"
	"strconv"

	"edms/src/modules/tochuc/internal/application"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
)

// nhatKy dựng bản ghi nhật ký từ phiên hiện tại.
func nhatKy(r *http.Request) application.NhatKy {
	dt, _ := danhtinh.Tu(r.Context())
	return application.NhatKy{NguoiDungID: dt.NguoiDungID, TenDangNhap: dt.TenDangNhap, IP: r.RemoteAddr}
}

// phamVi dựng mảnh phạm vi ORG từ phiên (Lớp 2 — không nhận từ client).
func (h *Handler) phamVi(r *http.Request) (application.PhamViORG, error) {
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), "ORG")
	if err != nil {
		return application.PhamViORG{}, err
	}
	return application.PhamViORG{SQL: f.SQL, Args: f.Args, AllowAll: f.AllowAll}, nil
}

// can kiểm xác thực + quyền (Lớp 1).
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

func idDuong(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// Tao POST /api/to-chuc — tạo đơn vị tổ chức trực tiếp (VI.14.02).
func (h *Handler) Tao(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VI.14.CREATE") {
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		Ma         string `json:"ma" validate:"required,max=50"`
		Ten        string `json:"ten" validate:"required,max=300"`
		LoaiCapID  int64  `json:"loaiCapId" validate:"required,gt=0"`
		ChaID      *int64 `json:"chaId"`
		LaPhapNhan bool   `json:"laPhapNhan"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv, err := h.phamVi(r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	id, err := h.svc.TaoDonVi(r.Context(), application.DonViGhiMoi{
		Ma: d.Ma, Ten: d.Ten, LoaiCapID: d.LoaiCapID, ChaID: d.ChaID, LaPhapNhan: d.LaPhapNhan,
	}, pv, nhatKy(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// Sua PUT /api/to-chuc/{id} — sửa tên/mã/loại cấp (VI.14.03).
func (h *Handler) Sua(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VI.14.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		Ma        string `json:"ma" validate:"required,max=50"`
		Ten       string `json:"ten" validate:"required,max=300"`
		LoaiCapID int64  `json:"loaiCapId" validate:"required,gt=0"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv, err := h.phamVi(r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.SuaDonVi(r.Context(), id, d.Ten, d.Ma, d.LoaiCapID, pv, nhatKy(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DiChuyen POST /api/to-chuc/{id}/di-chuyen — di chuyển nhánh (đổi cha) (VI.14.04).
func (h *Handler) DiChuyen(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VI.14.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		ChaMoiID int64 `json:"chaMoiId" validate:"required,gt=0"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv, err := h.phamVi(r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.DiChuyenDonVi(r.Context(), id, d.ChaMoiID, pv, nhatKy(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Ngung POST /api/to-chuc/{id}/ngung — ngừng/khôi phục hoạt động (VI.14 TOGGLE_ACTIVE).
func (h *Handler) Ngung(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.VI.14.TOGGLE_ACTIVE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		Active bool `json:"active"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv, err := h.phamVi(r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.DoiHieuLuc(r.Context(), id, d.Active, pv, nhatKy(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
