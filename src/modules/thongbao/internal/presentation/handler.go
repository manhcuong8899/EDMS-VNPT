// Package presentation hiện thực HTTP cho hộp thông báo + luồng SSE per-user.
package presentation

import (
	"net/http"
	"strconv"

	"edms/src/modules/thongbao/internal/application"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/sse"
	"edms/src/shared/errs"
)

// Handler xử lý HTTP cho module thông báo.
type Handler struct{ svc *application.Service }

// New tạo handler.
func New(svc *application.Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) DanhSach(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	chuaDoc := r.URL.Query().Get("chuaDoc") == "true"
	rows, tong, err := h.svc.LietKe(r.Context(), dt.NguoiDungID, chuaDoc, 50, 0)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
}

func (h *Handler) DanhDauDoc(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.svc.DanhDauDoc(r.Context(), id, dt.NguoiDungID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DanhDauDocHet(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	n, err := h.svc.DanhDauDocHet(r.Context(), dt.NguoiDungID)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"soDaDoc": n})
}

// Stream phục vụ SSE thông báo của CHÍNH người đang đăng nhập (chỉ kênh của mình).
func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	if !sse.KiemOrigin(r) {
		httpx.GhiLoi(w, r, errs.PDPDeny("Origin không hợp lệ"))
		return
	}
	ch, huy := h.svc.Hub().DangKy(application.KenhNguoi(dt.NguoiDungID))
	defer huy()
	sse.PhucVu(w, r, ch)
}
