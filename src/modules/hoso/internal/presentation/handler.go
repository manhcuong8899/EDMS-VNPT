// Package presentation hiện thực controller HTTP cho nghiệp vụ hồ sơ/tài liệu/tải xuống
// theo OpenAPI; validation + lỗi RFC 9457; mọi thao tác kiểm quyền máy chủ (Lớp 1 + Lớp 2).
package presentation

import (
	"net/http"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/platform/baomat"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
)

// Handler xử lý HTTP cho module hồ sơ.
type Handler struct {
	svc  *application.Service
	pdp  phanquyen.PDP
	tep  application.TepGateway
	khoa *baomat.Khoa
	tv   application.ThanhVienRepo
}

// New tạo handler.
func New(svc *application.Service, pdp phanquyen.PDP, tep application.TepGateway, khoa *baomat.Khoa, tv application.ThanhVienRepo) *Handler {
	return &Handler{svc: svc, pdp: pdp, tep: tep, khoa: khoa, tv: tv}
}

// ============================= DỰ ÁN (I.1) =============================

func (h *Handler) TraCuuDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.1.VIEW") {
		return
	}
	kq, limit, offset, err := h.dungLuoiPV(w, r, LuoiDuAn)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.svc.TraCuuDuAn(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		out = append(out, duAnDTO(d))
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

func (h *Handler) TaoDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.1.CREATE_PROJECT") {
		return
	}
	d, err := secmw.DocVaXacThuc[duAnGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	da, err := h.svc.TaoDuAn(r.Context(), d.toGhi(), uid(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, duAnDTO(*da))
}

func (h *Handler) XemDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.1.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, id, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), id, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	da, err := h.svc.XemDuAn(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, duAnDTO(*da))
}

func (h *Handler) CapNhatDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.1.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, id, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), id, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[duAnGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	da, err := h.svc.CapNhatDuAn(r.Context(), id, d.toGhi())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, duAnDTO(*da))
}

func (h *Handler) DoiTrangThaiDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.1.CHANGE_STATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, id, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), id, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		TrangThai string `json:"trangThai" validate:"required"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.DoiTrangThaiDuAn(r.Context(), id, d.TrangThai); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ============================= THƯ MỤC (I.3/I.4) =============================

func (h *Handler) CayThuMuc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.3.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	// Kiểm dự án trong phạm vi trước khi liệt kê cây (IDOR).
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, id, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), id, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	// Cây đã AND mảnh phạm vi FOLDER (chỉ nhánh được cấp).
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), domain.ScopeFolderType)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pvSQL, pvArgs := "", []any(nil)
	if !f.AllowAll {
		pvSQL, pvArgs = f.SQL, f.Args
	}
	rows, err := h.svc.CayThuMuc(r.Context(), id, pvSQL, pvArgs)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		out = append(out, thuMucDTO(t))
	}
	httpx.GhiJSON(w, http.StatusOK, out)
}

func (h *Handler) TaoThuMuc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.3.CREATE") {
		return
	}
	d, err := secmw.DocVaXacThuc[thuMucGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	// Dự án chứa thư mục phải nằm trong phạm vi người dùng.
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, d.DuAnID, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), d.DuAnID, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	t, err := h.svc.TaoThuMuc(r.Context(), d.toGhi())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, thuMucDTO(*t))
}

func (h *Handler) SuaThuMuc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.3.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViThuMuc(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		DuAnID int64  `json:"duAnId"`
		ChaID  *int64 `json:"chaId"`
		Ten    string `json:"ten" validate:"required,max=200"`
		ThuTu  int    `json:"thuTu"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	t, err := h.svc.SuaThuMuc(r.Context(), id, d.Ten, d.ThuTu)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, thuMucDTO(*t))
}

func (h *Handler) XoaThuMuc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.3.DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViThuMuc(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.XoaThuMuc(r.Context(), id, uid(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) KeThuaThuMuc(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.4.INHERIT_TOGGLE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViThuMuc(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		KeThua bool `json:"keThua"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.DatKeThuaThuMuc(r.Context(), id, d.KeThua); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) kiemPhamViThuMuc(r *http.Request, id int64) error {
	return h.kiemPhamVi(r, domain.ScopeFolderType, id, func(sql string, args []any) (bool, error) {
		return h.svc.ThuMucTrongPhamVi(r.Context(), id, sql, args)
	})
}

// ============================= BỘ HỒ SƠ (I.5) =============================

func (h *Handler) TraCuuBoHoSo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.5.VIEW") {
		return
	}
	kq, limit, offset, err := h.dungLuoiPV(w, r, LuoiBoHoSo)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.svc.TraCuuBoHoSo(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		out = append(out, boHoSoDTO(b))
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

func (h *Handler) TaoBoHoSo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.5.CREATE") {
		return
	}
	d, err := secmw.DocVaXacThuc[boHoSoGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.kiemPhamViThuMuc(r, d.ThuMucID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	b, err := h.svc.TaoBoHoSo(r.Context(), d.toGhi(), uid(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, boHoSoDTO(*b))
}

func (h *Handler) XemBoHoSo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.5.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViBoHoSo(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	b, err := h.svc.XemBoHoSo(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, boHoSoDTO(*b))
}

func (h *Handler) CapNhatBoHoSo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.5.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViBoHoSo(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[boHoSoGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	b, err := h.svc.CapNhatBoHoSo(r.Context(), id, d.toGhi())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, boHoSoDTO(*b))
}

func (h *Handler) XoaBoHoSo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.5.DISCARD") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViBoHoSo(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.XoaBoHoSo(r.Context(), id, uid(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) kiemPhamViBoHoSo(r *http.Request, id int64) error {
	return h.kiemPhamVi(r, domain.ScopeFolderType, id, func(sql string, args []any) (bool, error) {
		return h.svc.BoHoSoTrongPhamVi(r.Context(), id, sql, args)
	})
}

// ============================= TÀI LIỆU (I.6/I.7) =============================

func (h *Handler) TraCuuTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.VIEW") {
		return
	}
	kq, limit, offset, err := h.dungLuoiPV(w, r, LuoiTaiLieu)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.svc.TraCuuTaiLieu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		out = append(out, taiLieuDTO(t))
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

func (h *Handler) TaoTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.UPLOAD") {
		return
	}
	d, err := secmw.DocVaXacThuc[taiLieuGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	// Bộ hồ sơ chứa tài liệu phải trong phạm vi (DOCSET ~ FOLDER của bộ hồ sơ).
	if err := h.kiemPhamViBoHoSo(r, d.BoHoSoID); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	t, err := h.svc.TaoTaiLieu(r.Context(), d.toGhi(), uid(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, taiLieuDTO(*t))
}

func (h *Handler) XemTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	t, err := h.svc.XemTaiLieu(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, taiLieuDTO(*t))
}

func (h *Handler) CapNhatTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		BoHoSoID    int64  `json:"boHoSoId"`
		Ma          string `json:"ma"`
		Ten         string `json:"ten" validate:"required,max=300"`
		LoaiTaiLieu string `json:"loaiTaiLieu" validate:"required,max=50"`
		TepID       *int64 `json:"tepId"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	t, err := h.svc.CapNhatTaiLieu(r.Context(), id, d.Ten, d.LoaiTaiLieu)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, taiLieuDTO(*t))
}

func (h *Handler) XoaTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.XoaTaiLieu(r.Context(), id, uid(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DanhSachPhienBan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.7.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, err := h.svc.DanhSachPhienBan(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		out = append(out, phienBanDTO(p))
	}
	httpx.GhiJSON(w, http.StatusOK, out)
}

func (h *Handler) ThemPhienBan(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.UPLOAD") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	d, err := secmw.DocVaXacThuc[struct {
		TepID  int64   `json:"tepId" validate:"required,gt=0"`
		GhiChu *string `json:"ghiChu" validate:"omitempty,max=1000"`
	}](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	p, err := h.svc.ThemPhienBan(r.Context(), id, d.TepID, uid(r), d.GhiChu)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, phienBanDTO(*p))
}

func (h *Handler) KhoaTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.CHECKOUT") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.KhoaTaiLieu(r.Context(), id, uid(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) MoKhoaTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.FORCE_UNLOCK") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.svc.MoKhoaTaiLieu(r.Context(), id, true, uid(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) kiemPhamViTaiLieu(r *http.Request, id int64) error {
	return h.kiemPhamVi(r, domain.ScopeDocType, id, func(sql string, args []any) (bool, error) {
		return h.svc.TaiLieuTrongPhamVi(r.Context(), id, sql, args)
	})
}
