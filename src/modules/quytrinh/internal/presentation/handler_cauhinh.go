package presentation

import (
	"net/http"
	"strconv"

	"edms/src/modules/quytrinh/internal/application"
	"edms/src/modules/quytrinh/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
	"edms/src/shared/paging"
)

// nhatKy dựng bản ghi nhật ký từ phiên.
func (h *Handler) nhatKy(r *http.Request) application.NhatKy {
	dt, _ := danhtinh.Tu(r.Context())
	return application.NhatKy{NguoiDungID: dt.NguoiDungID, TenDangNhap: dt.TenDangNhap, IP: ip(r)}
}

// idDuong2 đọc path value thứ hai (buocId/ctId).
func idDuong2(r *http.Request, ten string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(ten), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// DanhSachDinhNghia POST /quy-trinh/tra-cuu — tra danh sách định nghĩa (IV.1.01).
func (h *Handler) DanhSachDinhNghia(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.1.VIEW") {
		return
	}
	var yc grid.YeuCauLuoi
	_ = docJSON(r, &yc)
	pv := &grid.MenhDePhamVi{AllowAll: true}
	kq, err := grid.Dung(yc, LuoiDinhNghia, pv)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	limit, offset := paging.GioiHan(yc.Trang, yc.KichThuoc)
	rows, tong, err := h.svc.DanhSachDinhNghia(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
}

// ChiTietDinhNghia GET /quy-trinh/{id} — định nghĩa + bước + chuyển tiếp (IV.1 — tải lại/sửa).
func (h *Handler) ChiTietDinhNghia(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.1.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	kq, err := h.svc.ChiTietDinhNghia(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{
		"dinhNghia":  dinhNghiaDTO(kq.DinhNghia),
		"buoc":       buocDTOs(kq.Buoc),
		"chuyenTiep": chuyenTiepDTOs(kq.ChuyenTiep),
	})
}

// SuaBuoc PUT /quy-trinh/{id}/buoc/{buocId} — sửa một bước (IV.2.02, chỉ DRAFT).
func (h *Handler) SuaBuoc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.2.UPDATE") {
		return
	}
	qtID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	buocID, ok := idDuong2(r, "buocId")
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("buocId không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		ThuTu          int     `json:"thuTu" validate:"required,gt=0"`
		Ten            string  `json:"ten" validate:"required,max=200"`
		LoaiBuoc       string  `json:"loaiBuoc" validate:"required,oneof=CHECK APPROVE"`
		CheDo          string  `json:"cheDo" validate:"required,oneof=ANY ALL"`
		HanNgay        int     `json:"hanNgay" validate:"required,gt=0"`
		KieuPhanGiai   string  `json:"kieuPhanGiai" validate:"required,oneof=ROLE USER ORG_POSITION REL_TO_SUBMITTER PROJECT_ORG"`
		VaiTroDuAnID   *int64  `json:"vaiTroDuAnId"`
		NguoiDungID    *int64  `json:"nguoiDungId"`
		ChucDanhID     *int64  `json:"chucDanhId"`
		DonViID        *int64  `json:"donViId"`
		QuyenMa        *string `json:"quyenMa"`
		NguoiDuPhongID *int64  `json:"nguoiDuPhongId"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.SuaBuoc(r.Context(), domain.Buoc{
		ID: buocID, QuyTrinhID: qtID, ThuTu: d.ThuTu, Ten: d.Ten, LoaiBuoc: d.LoaiBuoc, CheDo: d.CheDo,
		HanNgay: d.HanNgay, KieuPhanGiai: d.KieuPhanGiai, VaiTroDuAnID: d.VaiTroDuAnID,
		NguoiDungID: d.NguoiDungID, ChucDanhID: d.ChucDanhID, DonViID: d.DonViID,
		QuyenMa: d.QuyenMa, NguoiDuPhongID: d.NguoiDuPhongID,
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// XoaBuoc DELETE /quy-trinh/{id}/buoc/{buocId} — xoá một bước (IV.2.03, chỉ DRAFT).
func (h *Handler) XoaBuoc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.2.DELETE") {
		return
	}
	qtID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	buocID, ok := idDuong2(r, "buocId")
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("buocId không hợp lệ"))
		return
	}
	if err := h.svc.XoaBuoc(r.Context(), qtID, buocID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// XoaChuyenTiep DELETE /quy-trinh/{id}/chuyen-tiep/{ctId} — xoá một tuyến (chỉ DRAFT).
func (h *Handler) XoaChuyenTiep(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.2.DELETE") {
		return
	}
	qtID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	ctID, ok := idDuong2(r, "ctId")
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("ctId không hợp lệ"))
		return
	}
	if err := h.svc.XoaChuyenTiep(r.Context(), qtID, ctID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// NhanBanDinhNghia POST /quy-trinh/{id}/phien-ban-moi — tạo phiên bản mới DRAFT để sửa (IV.1.03).
func (h *Handler) NhanBanDinhNghia(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.1.CREATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	moiID, err := h.svc.NhanBanDinhNghia(r.Context(), id, h.nhatKy(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": moiID})
}

// GanQuyTrinhDuAn PUT /du-an/{id}/quy-trinh — đặt quy trình mặc định cho dự án (IV.3).
func (h *Handler) GanQuyTrinhDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.3.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		QuyTrinhID int64 `json:"quyTrinhId" validate:"required,gt=0"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.GanQuyTrinhDuAn(r.Context(), id, d.QuyTrinhID, h.nhatKy(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GanQuyTrinhBo PUT /bo-ho-so/{id}/quy-trinh — đặt quy trình cho bộ hồ sơ (IV.3).
func (h *Handler) GanQuyTrinhBo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.3.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViBo(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		QuyTrinhID int64 `json:"quyTrinhId" validate:"required,gt=0"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.GanQuyTrinhBo(r.Context(), id, d.QuyTrinhID, h.nhatKy(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// TienTrinhBo GET /bo-ho-so/{id}/the-hien — tiến trình các thể hiện của bộ (II.2 theo dõi).
func (h *Handler) TienTrinhBo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.2.TRACK") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	// Kiểm quyền xem theo đối tượng (bộ trong phạm vi FOLDER — chống IDOR/BOLA).
	if err := h.kiemPhamViBo(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, err := h.svc.TienTrinhBo(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

// ---- DTO ----

func dinhNghiaDTO(d *domain.DinhNghia) map[string]any {
	return map[string]any{
		"id": d.ID, "ma": d.Ma, "ten": d.Ten, "phienBan": d.PhienBan,
		"trangThai": d.TrangThai, "trinhLaiTu": d.TrinhLaiTu,
	}
}

func buocDTOs(bs []domain.Buoc) []map[string]any {
	out := make([]map[string]any, 0, len(bs))
	for _, b := range bs {
		out = append(out, map[string]any{
			"id": b.ID, "thuTu": b.ThuTu, "ten": b.Ten, "loaiBuoc": b.LoaiBuoc,
			"cheDo": b.CheDo, "hanNgay": b.HanNgay, "kieuPhanGiai": b.KieuPhanGiai,
			"vaiTroDuAnId": b.VaiTroDuAnID, "nguoiDungId": b.NguoiDungID,
			"chucDanhId": b.ChucDanhID, "donViId": b.DonViID,
			"quyenMa": b.QuyenMa, "nguoiDuPhongId": b.NguoiDuPhongID,
		})
	}
	return out
}

func chuyenTiepDTOs(cts []domain.ChuyenTiep) []map[string]any {
	out := make([]map[string]any, 0, len(cts))
	for _, c := range cts {
		out = append(out, map[string]any{
			"id": c.ID, "tuBuocId": c.TuBuocID, "denBuocId": c.DenBuocID, "ketQua": c.KetQua,
		})
	}
	return out
}
