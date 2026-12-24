package presentation

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"edms/src/modules/hethong/internal/application"
	"edms/src/modules/hethong/internal/domain"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
)

// Handler phục vụ endpoint quản trị hệ thống (tham số, danh mục, vai trò, nhật ký).
type Handler struct {
	param   *application.ParamService
	catalog *application.CatalogService
	role    *application.RoleAdmin
	audit   *application.AuditService
	pdp     phanquyen.PDP
	laDev   bool
}

// New tạo Handler.
func New(param *application.ParamService, catalog *application.CatalogService, role *application.RoleAdmin,
	auditSvc *application.AuditService, pdp phanquyen.PDP, laDev bool) *Handler {
	return &Handler{param: param, catalog: catalog, role: role, audit: auditSvc, pdp: pdp, laDev: laDev}
}

// ===== Grid whitelist =====

var LuoiThamSo = grid.LuoiDef{
	Bang: "tham_so",
	Cols: map[string]grid.CotDef{
		"khoa": {Col: "khoa", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"nhom": {Col: "nhom", Loai: "set", Ops: []string{"in"}},
		"kieu": {Col: "kieu", Loai: "set", Ops: []string{"in"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "khoa", Chieu: "asc"}},
}

var LuoiDanhMuc = grid.LuoiDef{
	Bang: "danh_muc",
	Cols: map[string]grid.CotDef{
		"loai":   {Col: "loai", Loai: "set", Ops: []string{"in"}},
		"ma":     {Col: "ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":    {Col: "ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
		"active": {Col: "active", Loai: "set", Ops: []string{"in"}},
	},
	TuKhoaCols: []string{"ten_kd"},
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

var LuoiVaiTro = grid.LuoiDef{
	Bang: "vai_tro",
	Cols: map[string]grid.CotDef{
		"ma":       {Col: "ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":      {Col: "ten", Loai: "text", Ops: []string{"contains", "equals"}},
		"he_thong": {Col: "he_thong", Loai: "set", Ops: []string{"in"}},
		"active":   {Col: "active", Loai: "set", Ops: []string{"in"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

var LuoiNhatKyThaoTac = grid.LuoiDef{
	Bang: "nhat_ky_thao_tac",
	Cols: map[string]grid.CotDef{
		"hanh_dong":      {Col: "hanh_dong", Loai: "text", Ops: []string{"contains", "equals"}},
		"loai_doi_tuong": {Col: "loai_doi_tuong", Loai: "text", Ops: []string{"equals"}},
		"ten_dang_nhap":  {Col: "ten_dang_nhap", Loai: "text", Ops: []string{"contains", "equals"}},
		"thoi_diem":      {Col: "thoi_diem", Loai: "date", Ops: []string{"inRange", "lt", "gt", "ge", "le"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "thoi_diem", Chieu: "desc"}},
}

var LuoiTruyCap = grid.LuoiDef{
	Bang: "nhat_ky_truy_cap",
	Cols: map[string]grid.CotDef{
		"hanh_dong":     {Col: "hanh_dong", Loai: "text", Ops: []string{"contains", "equals"}},
		"ten_dang_nhap": {Col: "ten_dang_nhap", Loai: "text", Ops: []string{"contains", "equals"}},
		"thoi_diem":     {Col: "thoi_diem", Loai: "date", Ops: []string{"inRange", "lt", "gt", "ge", "le"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "thoi_diem", Chieu: "desc"}},
}

var LuoiTacVu = grid.LuoiDef{
	Bang: "hang_doi_tac_vu",
	Cols: map[string]grid.CotDef{
		"loai":       {Col: "loai", Loai: "text", Ops: []string{"contains", "equals"}},
		"trang_thai": {Col: "trang_thai", Loai: "set", Ops: []string{"in"}},
	},
	MacDinhSap: []grid.SapCot{{Cot: "updated_at", Chieu: "desc"}},
}

// ===== Tham số (VII.5) =====

func (h *Handler) TraCuuThamSo(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.5.VIEW") {
		return
	}
	kq, limit, offset, err := dungLuoi(w, r, LuoiThamSo)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.param.TraCuu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		out = append(out, map[string]any{"khoa": t.Khoa, "giaTri": t.GiaTri, "moTa": t.MoTa, "nhom": t.Nhom, "kieu": t.Kieu})
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

func (h *Handler) CapNhatThamSo(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.5.UPDATE") {
		return
	}
	khoa := r.PathValue("khoa")
	// LỚP 7 Input Validation dùng chung (secmw): chống Mass Assignment + validate.
	type thamSoGhiDTO struct {
		GiaTri string `json:"giaTri" validate:"required,max=4096"`
	}
	yc, err := secmw.DocVaXacThuc[thamSoGhiDTO](r)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if err := h.param.CapNhat(r.Context(), khoa, yc.GiaTri, nguoiDungHienTai(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ===== Danh mục dùng chung (danh_muc) — guard VI.8.* (lệch OpenAPI: xem báo cáo) =====

func (h *Handler) TraCuuDanhMuc(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VI.8.VIEW") {
		return
	}
	kq, limit, offset, err := dungLuoi(w, r, LuoiDanhMuc)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.catalog.TraCuu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		out = append(out, map[string]any{
			"id": d.ID, "loai": d.Loai, "ma": d.Ma, "ten": d.Ten, "chaId": d.ChaID,
			"active": d.Active, "thuTu": d.ThuTu, "thuocTinh": json.RawMessage(d.ThuocTinh),
		})
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

type danhMucGhiDTO struct {
	Loai      string          `json:"loai"`
	Ma        string          `json:"ma"`
	Ten       string          `json:"ten"`
	ChaID     *int64          `json:"chaId"`
	Active    *bool           `json:"active"`
	ThuTu     int             `json:"thuTu"`
	ThuocTinh json.RawMessage `json:"thuocTinh"`
}

func (d danhMucGhiDTO) toGhi() domain.DanhMucGhi {
	active := true
	if d.Active != nil {
		active = *d.Active
	}
	return domain.DanhMucGhi{
		Loai: d.Loai, Ma: d.Ma, Ten: d.Ten, ChaID: d.ChaID,
		Active: active, ThuTu: d.ThuTu, ThuocTinh: d.ThuocTinh,
	}
}

func (h *Handler) TaoDanhMuc(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VI.8.CREATE") {
		return
	}
	var d danhMucGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	id, err := h.catalog.Tao(r.Context(), d.toGhi())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) SuaDanhMuc(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VI.8.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var d danhMucGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	if err := h.catalog.Sua(r.Context(), id, d.toGhi()); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) XoaDanhMuc(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VI.8.DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.catalog.Xoa(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ===== Vai trò & quyền (VII.3 / VII.8) =====

func (h *Handler) TraCuuVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.VIEW") {
		return
	}
	kq, limit, offset, err := dungLuoi(w, r, LuoiVaiTro)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := h.role.TraCuu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, v := range rows {
		out = append(out, vaiTroMap(v))
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": tong})
}

func (h *Handler) XemVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	vt, quyen, err := h.role.ChiTiet(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	m := vaiTroMap(*vt)
	m["quyen"] = quyen
	httpx.GhiJSON(w, http.StatusOK, m)
}

type vaiTroGhiDTO struct {
	Ma     string  `json:"ma"`
	Ten    string  `json:"ten"`
	MoTa   *string `json:"moTa"`
	Active *bool   `json:"active"`
}

func (d vaiTroGhiDTO) active() bool {
	if d.Active != nil {
		return *d.Active
	}
	return true
}

func (h *Handler) TaoVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.CREATE") {
		return
	}
	var d vaiTroGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	id, err := h.role.Tao(r.Context(), d.Ma, d.Ten, d.MoTa, d.active())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id, "ma": d.Ma, "ten": d.Ten, "active": d.active()})
}

func (h *Handler) SuaVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.UPDATE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var d vaiTroGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	if err := h.role.Sua(r.Context(), id, d.Ma, d.Ten, d.MoTa, d.active()); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"id": id, "ma": d.Ma, "ten": d.Ten, "active": d.active()})
}

func (h *Handler) XoaVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.DELETE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.role.Xoa(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DatQuyenVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.EDIT_MATRIX") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	var yc struct {
		PermMa []string `json:"permMa"`
	}
	if !docJSON(w, r, &yc) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thiếu permMa"))
		return
	}
	// M-2: sửa ma trận quyền của VAI TRÒ HỆ THỐNG chỉ dành cho quản trị phạm vi SYSTEM.
	heThong, ton, err := h.role.LaVaiTroHeThong(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if !ton {
		httpx.GhiLoi(w, r, errs.KhongTimThay("Không tìm thấy vai trò"))
		return
	}
	if heThong && !h.coScopeSystem(r, "PERM.VII.3.EDIT_MATRIX") {
		httpx.GhiLoi(w, r, errs.PDPDeny("Chỉ quản trị phạm vi SYSTEM mới được sửa ma trận vai trò hệ thống"))
		return
	}
	if err := h.role.DatQuyen(r.Context(), id, yc.PermMa); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DanhMucQuyen(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.8.VIEW") {
		return
	}
	phanHe := r.URL.Query().Get("phanHe")
	conKhaiBao := r.URL.Query().Get("conKhaiBao") != "false"
	ds, err := h.role.DanhMucQuyen(r.Context(), phanHe, conKhaiBao)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(ds))
	for _, q := range ds {
		out = append(out, map[string]any{
			"ma": q.Ma, "phanHe": q.PhanHe, "nhom": q.Nhom, "thaoTac": q.ThaoTac, "moTa": q.MoTa, "module": q.Module,
		})
	}
	httpx.GhiJSON(w, http.StatusOK, out)
}

// ===== Gán vai trò theo phạm vi (Lớp 2) =====

type ganVaiTroGhiDTO struct {
	LoaiChuThe  string  `json:"loaiChuThe"`
	NguoiDungID *int64  `json:"nguoiDungId"`
	NhomID      *int64  `json:"nhomId"`
	VaiTroID    int64   `json:"vaiTroId"`
	ScopeType   string  `json:"scopeType"`
	ScopeID     *int64  `json:"scopeId"`
	KeThua      *bool   `json:"keThua"`
	HieuLucTu   *string `json:"hieuLucTu"`
	HieuLucDen  *string `json:"hieuLucDen"`
}

func (h *Handler) GanVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.ASSIGN_ROLE") {
		return
	}
	var d ganVaiTroGhiDTO
	if !docJSON(w, r, &d) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	keThua := true
	if d.KeThua != nil {
		keThua = *d.KeThua
	}
	// M-2: chống leo thang đặc quyền — phạm vi ĐÍCH phải ⊆ phạm vi người gán; vai trò hệ
	// thống / phạm vi SYSTEM chỉ người gán thực sự có SCOPE.SYSTEM mới được cấp.
	if err := h.pdp.Authorize(r.Context(), "PERM.VII.3.ASSIGN_ROLE", scopeRefTu(d.ScopeType, d.ScopeID)); err != nil {
		httpx.GhiLoi(w, r, errs.PDPDeny("Phạm vi gán vượt quá phạm vi được cấp của bạn"))
		return
	}
	heThong, ton, err := h.role.LaVaiTroHeThong(r.Context(), d.VaiTroID)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	if !ton {
		httpx.GhiLoi(w, r, errs.KhongTimThay("Không tìm thấy vai trò"))
		return
	}
	if heThong && !h.coScopeSystem(r, "PERM.VII.3.ASSIGN_ROLE") {
		httpx.GhiLoi(w, r, errs.PDPDeny("Chỉ quản trị phạm vi SYSTEM mới được gán vai trò hệ thống"))
		return
	}
	g := application.GanVaiTroGhi{
		LoaiChuThe: d.LoaiChuThe, NguoiDungID: d.NguoiDungID, NhomID: d.NhomID,
		VaiTroID: d.VaiTroID, ScopeType: d.ScopeType, ScopeID: d.ScopeID, KeThua: keThua,
		HieuLucTu: ngay(d.HieuLucTu), HieuLucDen: ngay(d.HieuLucDen),
	}
	id, err := h.role.GanVaiTro(r.Context(), g, nguoiDungHienTai(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusCreated, map[string]any{"id": id})
}

func (h *Handler) ThuVaiTro(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.REVOKE_ROLE") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.role.ThuVaiTro(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) QuyenHieuLuc(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.3.VIEW") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	quyen, phamVi, err := h.role.QuyenHieuLuc(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv := make([]map[string]any, 0, len(phamVi))
	for _, p := range phamVi {
		pv = append(pv, map[string]any{"vaiTro": p.VaiTro, "scopeType": p.ScopeType, "scopeId": p.ScopeID, "keThua": p.KeThua})
	}
	if quyen == nil {
		quyen = []string{}
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"quyen": quyen, "phamVi": pv})
}

// ===== Nhật ký (VII.4) =====

func (h *Handler) TraCuuNhatKyThaoTac(w http.ResponseWriter, r *http.Request) {
	h.luoiNhatKy(w, r, LuoiNhatKyThaoTac, h.audit.TraCuuThaoTac)
}
func (h *Handler) TraCuuNhatKyTruyCap(w http.ResponseWriter, r *http.Request) {
	h.luoiNhatKy(w, r, LuoiTruyCap, h.audit.TraCuuTruyCap)
}
func (h *Handler) TraCuuTacVu(w http.ResponseWriter, r *http.Request) {
	h.luoiNhatKy(w, r, LuoiTacVu, h.audit.TraCuuTacVu)
}

func (h *Handler) luoiNhatKy(w http.ResponseWriter, r *http.Request, def grid.LuoiDef,
	truyVan func(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error)) {
	if !can(h.pdp, w, r, "PERM.VII.4.VIEW") {
		return
	}
	kq, limit, offset, err := dungLuoi(w, r, def)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, tong, err := truyVan(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, limit, offset)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": rows, "tongSo": tong})
}

func (h *Handler) ChayLaiTacVu(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.4.RETRY") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.audit.ChayLaiTacVu(r.Context(), id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) KiemToanVen(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.4.VIEW") {
		return
	}
	var yc struct {
		Tu  *string `json:"tu"`
		Den *string `json:"den"`
	}
	_ = docJSON(w, r, &yc)
	kq, err := h.audit.KiemToanVen(r.Context(), thoiDiem(yc.Tu), thoiDiem(yc.Den))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{
		"toanVen": kq.ToanVen, "soBanGhi": kq.SoBanGhi, "viTriLech": kq.ViTriLech, "lyDo": kq.LyDo,
	})
}

func (h *Handler) NeoNhatKy(w http.ResponseWriter, r *http.Request) {
	if !can(h.pdp, w, r, "PERM.VII.4.RETRY") {
		return
	}
	bang := r.URL.Query().Get("bang")
	if bang == "" {
		bang = "nhat_ky_thao_tac"
	}
	coNeo, err := h.audit.Neo(r.Context(), bang, nguoiDungHienTai(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"daNeo": coNeo})
}

// ===== Phiên đăng nhập (VII.5.19) — do bootstrap nối từ taikhoan.SessionManager =====

// (Endpoint /phien-dang-nhap đặt ở taikhoan vì cần SessionManager; xem module taikhoan.)

// ===== phụ trợ =====

func vaiTroMap(v application.VaiTroRow) map[string]any {
	return map[string]any{
		"id": v.ID, "ma": v.Ma, "ten": v.Ten, "heThong": v.HeThong,
		"batBuoc2yt": v.Buoc2YT, "moTa": v.MoTa, "active": v.Active,
	}
}

func ngay(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil
	}
	return &t
}

func thoiDiem(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse(time.RFC3339, *s)
	if err != nil {
		return nil
	}
	return &t
}
