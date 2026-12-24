// Package presentation hiện thực controller HTTP cho phát hành theo OpenAPI (phân hệ III).
// Kiểm quyền máy chủ mọi thao tác (Lớp 1 PERM + Lớp 2 phạm vi/chủ sở hữu); validation + lỗi
// RFC 9457; KHÔNG nhận đặc quyền từ client (số phiếu/Revision sinh ở máy chủ).
package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/phathanh/internal/application"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
	"edms/src/shared/paging"
)

// Handler xử lý HTTP cho module phát hành.
type Handler struct {
	svc *application.Service
	pdp phanquyen.PDP
}

// New tạo handler.
func New(svc *application.Service, pdp phanquyen.PDP) *Handler { return &Handler{svc: svc, pdp: pdp} }

// KiemDieuKien (III.1.02) kiểm điều kiện phát hành của một bộ hồ sơ.
func (h *Handler) KiemDieuKien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.1.PRECHECK_RELEASE") {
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
	if err := h.svc.KiemTraDieuKien(r.Context(), boID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"duDieuKien": true})
}

// PhatHanh (III.2.01) phát hành ngay một bộ hồ sơ đã duyệt.
func (h *Handler) PhatHanh(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.2.RELEASE") {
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
		MucDich     string  `json:"mucDich" validate:"omitempty,max=50"`
		GhiChu      string  `json:"ghiChu" validate:"omitempty,max=2000"`
		PhienBanIDs []int64 `json:"phienBanIds"`
		NguoiNhan   []int64 `json:"nguoiNhan"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	id, err := h.svc.PhatHanhNgay(r.Context(), application.YeuCauPhatHanh{
		BoHoSoID: boID, MucDich: d.MucDich, GhiChu: d.GhiChu, PhienBanIDs: d.PhienBanIDs,
		NguoiNhan: d.NguoiNhan, CreatedBy: dt.NguoiDungID, IP: ip(r), TenDangNhap: dt.TenDangNhap,
	})
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// HuyHieuLuc (III.2.05) huỷ hiệu lực một phiếu phát hành.
func (h *Handler) HuyHieuLuc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.2.REVOKE_RELEASE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		LyDo string `json:"lyDo" validate:"required,max=1000"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.HuyHieuLuc(r.Context(), id, d.LyDo, dt.NguoiDungID, ip(r), dt.TenDangNhap); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// XacNhanDaNhan (III.3.03) người nhận xác nhận đã nhận hồ sơ (chỉ của chính mình).
func (h *Handler) XacNhanDaNhan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.3.ACK_RECEIPT") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.XacNhanDaNhan(r.Context(), id, dt.NguoiDungID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// TraSoPhatHanh (III.4.01) tra cứu sổ phát hành qua lưới, AND mảnh phạm vi FOLDER.
func (h *Handler) TraSoPhatHanh(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.4.VIEW") {
		return
	}
	var yc grid.YeuCauLuoi
	_ = docJSON(r, &yc)
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), "FOLDER")
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv := &grid.MenhDePhamVi{SQL: f.SQL, Args: f.Args, AllowAll: f.AllowAll}
	kq, err := grid.Dung(yc, LuoiSoPhatHanh, pv)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	limit, offset := paging.GioiHan(yc.Trang, yc.KichThuoc)
	rows, tong, err := h.svc.TraSoPhatHanh(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
}

// HenPhatHanh (III.2.02) hẹn giờ phát hành một bộ hồ sơ đã duyệt.
func (h *Handler) HenPhatHanh(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.2.SCHEDULE_RELEASE") {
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
		HenLuc      string  `json:"henLuc" validate:"required"`
		MucDich     string  `json:"mucDich" validate:"omitempty,max=50"`
		GhiChu      string  `json:"ghiChu" validate:"omitempty,max=2000"`
		PhienBanIDs []int64 `json:"phienBanIds"`
		NguoiNhan   []int64 `json:"nguoiNhan"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	henLuc, err := time.Parse(time.RFC3339, d.HenLuc)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("henLuc phải theo định dạng RFC3339"))
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	id, err := h.svc.HenPhatHanh(r.Context(), application.YeuCauPhatHanh{
		BoHoSoID: boID, MucDich: d.MucDich, GhiChu: d.GhiChu, PhienBanIDs: d.PhienBanIDs,
		NguoiNhan: d.NguoiNhan, CreatedBy: dt.NguoiDungID, IP: ip(r), TenDangNhap: dt.TenDangNhap,
	}, henLuc)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

// HuyHen (III.2.03) huỷ một phiếu đã hẹn giờ (SCHEDULED).
func (h *Handler) HuyHen(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.2.CANCEL_SCHEDULE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.HuyHen(r.Context(), id, dt.NguoiDungID, ip(r), dt.TenDangNhap); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PhatHanhChoToi (III.3.01) tra danh sách phiếu phát hành cho người dùng hiện tại.
func (h *Handler) PhatHanhChoToi(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.3.VIEW") {
		return
	}
	var yc grid.YeuCauLuoi
	_ = docJSON(r, &yc)
	// Phạm vi CÁ NHÂN áp ở repo (nguoi_dung_id = phiên). Lưới chỉ dựng where/order whitelist.
	kq, err := grid.Dung(yc, LuoiPhatHanhChoToi, &grid.MenhDePhamVi{AllowAll: true})
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	limit, offset := paging.GioiHan(yc.Trang, yc.KichThuoc)
	dt, _ := danhtinh.Tu(r.Context())
	rows, tong, err := h.svc.PhatHanhChoToi(r.Context(), dt.NguoiDungID, kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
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

// kiemPhamViBo kiểm bộ hồ sơ trong phạm vi FOLDER của người dùng (chống IDOR/BOLA).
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

func idDuong(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func docJSON(r *http.Request, v any) bool {
	if r.Body == nil {
		return false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v) == nil
}

func ip(r *http.Request) string { return r.RemoteAddr }
