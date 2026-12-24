// Package presentation phơi endpoint tải lên theo phần của File Storage Gateway (REQ-21).
// Tải xuống (kiểm quyền theo tài liệu) do module hồ sơ đảm nhiệm vì cần phạm vi tài liệu.
package presentation

import (
	"net/http"
	"strconv"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/tep/internal/application"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
)

// Handler xử lý HTTP cho phiên tải lên.
type Handler struct {
	gw  *application.Gateway
	pdp phanquyen.PDP
}

// New tạo handler.
func New(gw *application.Gateway, pdp phanquyen.PDP) *Handler { return &Handler{gw: gw, pdp: pdp} }

// can kiểm Lớp 1 (quyền chức năng) từ phiên.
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

type batDauDTO struct {
	TenTep        string `json:"tenTep" validate:"required,max=300"`
	DungLuong     int64  `json:"dungLuong" validate:"required,gt=0"`
	KichThuocPhan int    `json:"kichThuocPhan"`
	ContentType   string `json:"contentType" validate:"omitempty,max=150"`
}

// BatDau POST /tai-len — mở phiên tải lên theo phần (I.6.03).
func (h *Handler) BatDau(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.UPLOAD") {
		return
	}
	d, err := secmw.DocVaXacThuc[batDauDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	p, err := h.gw.BatDauPhien(r.Context(), d.TenTep, d.DungLuong, d.KichThuocPhan)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	soPhan := 0
	if p.KichThuocPhan > 0 {
		soPhan = int((p.DungLuong + int64(p.KichThuocPhan) - 1) / int64(p.KichThuocPhan))
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"phienId": p.ID, "soPhan": soPhan})
}

// GuiPhan PUT /tai-len/{phienId}/phan/{so} — nhận một phần (octet-stream).
func (h *Handler) GuiPhan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.UPLOAD") {
		return
	}
	phienID := r.PathValue("phienId")
	so, err := strconv.Atoi(r.PathValue("so"))
	if err != nil || so < 0 {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Số phần không hợp lệ"))
		return
	}
	// Thân là nhị phân; MaxBytesReader đã bọc ở secmw LỚP 3 cho route tải tệp (giới hạn phần).
	if err := h.gw.NhanPhan(r.Context(), phienID, so, r.Body); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HoanTat POST /tai-len/{phienId}/hoan-tat — kiểm magic bytes + SHA-256 + xếp quét.
func (h *Handler) HoanTat(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.UPLOAD") {
		return
	}
	phienID := r.PathValue("phienId")
	kq, err := h.gw.HoanTat(r.Context(), phienID, "")
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{
		"tepId": kq.TepID, "sha256": kq.SHA256, "loaiTep": kq.LoaiTep, "trangThaiQuet": kq.TrangThaiQuet,
	})
}
