// Package presentation hiện thực controller HTTP cho máy quy trình theo OpenAPI.
// Kiểm quyền máy chủ mọi thao tác (Lớp 1 PERM + Lớp 2 phạm vi / chủ sở hữu nhiệm vụ);
// validation + lỗi RFC 9457; KHÔNG nhận người-thực-hiện/đặc-quyền từ client.
package presentation

import (
	"net/http"
	"strconv"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/quytrinh/internal/application"
	"edms/src/modules/quytrinh/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
	"edms/src/shared/paging"
)

// Handler xử lý HTTP cho module quy trình.
type Handler struct {
	svc *application.Service
	pdp phanquyen.PDP
}

// New tạo handler.
func New(svc *application.Service, pdp phanquyen.PDP) *Handler { return &Handler{svc: svc, pdp: pdp} }

// ============================= CẤU HÌNH ĐỊNH NGHĨA (IV) =============================

func (h *Handler) TaoDinhNghia(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.1.CREATE") {
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		Ma         string `json:"ma" validate:"required,max=50"`
		Ten        string `json:"ten" validate:"required,max=200"`
		TrinhLaiTu string `json:"trinhLaiTu" validate:"omitempty,oneof=RETURNED_STEP START"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	id, err := h.svc.TaoDinhNghia(r.Context(), d.Ma, d.Ten, d.TrinhLaiTu)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) ThemBuoc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.2.CREATE") {
		return
	}
	qtID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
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
	id, err := h.svc.ThemBuoc(r.Context(), domain.Buoc{
		QuyTrinhID: qtID, ThuTu: d.ThuTu, Ten: d.Ten, LoaiBuoc: d.LoaiBuoc, CheDo: d.CheDo,
		HanNgay: d.HanNgay, KieuPhanGiai: d.KieuPhanGiai, VaiTroDuAnID: d.VaiTroDuAnID,
		NguoiDungID: d.NguoiDungID, ChucDanhID: d.ChucDanhID, DonViID: d.DonViID,
		QuyenMa: d.QuyenMa, NguoiDuPhongID: d.NguoiDuPhongID,
	})
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) ThemChuyenTiep(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.2.CREATE") {
		return
	}
	qtID, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		TuBuocID  *int64 `json:"tuBuocId"`
		DenBuocID *int64 `json:"denBuocId"`
		KetQua    string `json:"ketQua" validate:"required,oneof=PASS RETURN"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	id, err := h.svc.ThemChuyenTiep(r.Context(), domain.ChuyenTiep{
		QuyTrinhID: qtID, TuBuocID: d.TuBuocID, DenBuocID: d.DenBuocID, KetQua: d.KetQua,
	})
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) KichHoat(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.IV.1.TOGGLE_ACTIVE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.svc.KichHoat(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ============================= TRÌNH / TRÌNH LẠI (II.1) =============================

func (h *Handler) Trinh(w http.ResponseWriter, r *http.Request) { h.trinh(w, r, "PERM.II.1.SUBMIT") }
func (h *Handler) TrinhLai(w http.ResponseWriter, r *http.Request) {
	h.trinh(w, r, "PERM.II.1.RESUBMIT")
}

func (h *Handler) trinh(w http.ResponseWriter, r *http.Request, perm string) {
	if !h.can(w, r, perm) {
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
		PhienBanIDs []int64 `json:"phienBanIds"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	theHienID, err := h.svc.Trinh(r.Context(), boID, d.MucDich, d.PhienBanIDs, dt.NguoiDungID, ip(r), dt.TenDangNhap)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"theHienId": theHienID})
}

// ============================= VIỆC CỦA TÔI (II.2) =============================

func (h *Handler) ViecCuaToi(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.2.VIEW") {
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	var yc grid.YeuCauLuoi
	_ = docJSON(r, &yc)
	// Phạm vi CÁ NHÂN (máy chủ áp): nhiệm vụ của tôi + nhiệm vụ của người đã uỷ quyền cho tôi.
	pv := &grid.MenhDePhamVi{
		SQL: `(nhiem_vu.nguoi_xu_ly_id = $1 or nhiem_vu.nguoi_xu_ly_id in (
			select tu_nguoi from uy_quyen where den_nguoi=$1 and da_huy=false
			and current_date between tu_ngay and den_ngay))`,
		Args: []any{dt.NguoiDungID},
	}
	kq, err := grid.Dung(yc, LuoiNhiemVu, pv)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	limit, offset := paging.GioiHan(yc.Trang, yc.KichThuoc)
	rows, tong, err := h.svc.TraCuuNhiemVu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
}

// ============================= MỞ / KẾT LUẬN NHIỆM VỤ (II.3) =============================

func (h *Handler) MoNhiemVu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.3.OPEN_TASK") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	ct, err := h.svc.MoNhiemVu(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	// Chỉ người được giao (hoặc người được uỷ quyền) mới mở — kiểm chủ sở hữu.
	if ct.NhiemVu.NguoiXuLyID != dt.NguoiDungID {
		httpx.GhiLoi(w, r, errs.PDPDeny("Không phải nhiệm vụ của bạn"))
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{
		"id": ct.NhiemVu.ID, "tenBuoc": ct.NhiemVu.TenBuoc, "trangThai": ct.NhiemVu.TrangThai,
		"boHoSoId": ct.BoHoSoID, "theHienId": ct.NhiemVu.TheHienID,
		"loaiBuoc": ct.LoaiBuoc, "cheDo": ct.NhiemVu.CheDo, "buocThuTu": ct.NhiemVu.BuocThuTu,
	})
}

func (h *Handler) KetLuan(w http.ResponseWriter, r *http.Request) {
	// PERM theo kết luận: RETURN cần II.3.RETURN; PASS/PASS_NOTE cần II.3.APPROVE_PASS.
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		KetLuan  string `json:"ketLuan" validate:"required,oneof=PASS PASS_NOTE RETURN"`
		MaKetQua string `json:"maKetQua" validate:"omitempty,max=50"`
		GhiChu   string `json:"ghiChu" validate:"omitempty,max=2000"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	perm := "PERM.II.3.APPROVE_PASS"
	if d.KetLuan == domain.KLReturn {
		perm = "PERM.II.3.RETURN"
	}
	if !h.can(w, r, perm) {
		return
	}
	ct, err := h.svc.MoNhiemVu(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	kq, err := h.svc.KetLuan(r.Context(), application.KetLuanParams{
		NhiemVuID: id, NguoiXuLyID: dt.NguoiDungID, KetLuan: d.KetLuan,
		MaKetQua: d.MaKetQua, GhiChu: d.GhiChu, IP: ip(r), TenDangNhap: dt.TenDangNhap,
	}, ct)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"ketQua": kq.Loai, "theHienId": kq.TheHienID})
}

// ============================= UỶ QUYỀN / ĐIỀU PHỐI (II.5) =============================

func (h *Handler) TaoUyQuyen(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.5.DELEGATE_CREATE") {
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		DenNguoi int64  `json:"denNguoi" validate:"required,gt=0"`
		TuNgay   string `json:"tuNgay" validate:"required"`
		DenNgay  string `json:"denNgay" validate:"required"`
		LyDo     string `json:"lyDo" validate:"omitempty,max=500"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	// Người uỷ quyền LUÔN là người đang đăng nhập (không nhận từ client — BR-06).
	id, err := h.svc.TaoUyQuyen(r.Context(), dt.NguoiDungID, d.DenNguoi, d.TuNgay, d.DenNgay, d.LyDo)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) HuyUyQuyen(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.5.DELEGATE_MANAGE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.HuyUyQuyen(r.Context(), id, dt.NguoiDungID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ChuyenNguoiXuLy(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.II.5.REASSIGN") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		NguoiMoi int64 `json:"nguoiMoi" validate:"required,gt=0"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	dt, _ := danhtinh.Tu(r.Context())
	if err := h.svc.ChuyenNguoiXuLy(r.Context(), id, d.NguoiMoi, dt.NguoiDungID); err != nil {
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

func ip(r *http.Request) string { return r.RemoteAddr }
