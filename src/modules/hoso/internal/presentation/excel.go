package presentation

import (
	"context"
	"net/http"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/excel"
)

// ---- Khai báo cột xuất/nhập (tiêu đề ánh xạ khoá logic) ----

var cotTaiLieuXuat = []excel.Cot{
	{Khoa: "ma", TieuDe: "Mã tài liệu"},
	{Khoa: "ten", TieuDe: "Tên tài liệu"},
	{Khoa: "loaiTaiLieu", TieuDe: "Loại tài liệu"},
	{Khoa: "boHoSoId", TieuDe: "Mã bộ hồ sơ", Loai: excel.LoaiSo},
}

var cotTaiLieuNhap = []excel.Cot{
	{Khoa: "boHoSoId", TieuDe: "Mã bộ hồ sơ", Loai: excel.LoaiSo, BatBuoc: true},
	{Khoa: "ma", TieuDe: "Mã tài liệu", BatBuoc: true},
	{Khoa: "ten", TieuDe: "Tên tài liệu", BatBuoc: true},
	{Khoa: "loaiTaiLieu", TieuDe: "Loại tài liệu", BatBuoc: true},
}

var cotBoHoSoXuat = []excel.Cot{
	{Khoa: "ma", TieuDe: "Mã bộ hồ sơ"},
	{Khoa: "ten", TieuDe: "Tên bộ hồ sơ"},
	{Khoa: "loaiHoSo", TieuDe: "Loại hồ sơ"},
	{Khoa: "giaiDoan", TieuDe: "Giai đoạn"},
	{Khoa: "boMon", TieuDe: "Bộ môn"},
	{Khoa: "trangThai", TieuDe: "Trạng thái"},
}

var cotDuAnXuat = []excel.Cot{
	{Khoa: "ma", TieuDe: "Mã dự án"},
	{Khoa: "ten", TieuDe: "Tên dự án"},
	{Khoa: "trangThai", TieuDe: "Trạng thái"},
}

var cotThanhVienXuat = []excel.Cot{
	{Khoa: "tenDangNhap", TieuDe: "Tên đăng nhập"},
	{Khoa: "hoTen", TieuDe: "Họ tên"},
	{Khoa: "vaiTroMa", TieuDe: "Mã vai trò"},
	{Khoa: "vaiTroTen", TieuDe: "Tên vai trò"},
}

var cotThanhVienNhap = []excel.Cot{
	{Khoa: "tenDangNhap", TieuDe: "Tên đăng nhập", BatBuoc: true},
	{Khoa: "vaiTroDuAn", TieuDe: "Mã vai trò", BatBuoc: true},
}

// ============================= XUẤT EXCEL =============================

// XuatTaiLieu POST /tai-lieu/xuat — xuất danh sách tài liệu theo bộ lọc + phạm vi (I.6.08).
func (h *Handler) XuatTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.EXPORT_EXCEL") {
		return
	}
	kq, err := h.dungLuoiXuat(w, r, LuoiTaiLieu)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, err := h.svc.XuatTaiLieu(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		data = append(data, map[string]any{
			"ma": t.Ma, "ten": t.Ten, "loaiTaiLieu": t.LoaiTaiLieu, "boHoSoId": t.BoHoSoID,
		})
	}
	h.ghiXlsx(w, r, "tai-lieu", cotTaiLieuXuat, data)
}

// XuatBoHoSo POST /bo-ho-so/xuat — xuất danh sách bộ hồ sơ (I.5.02).
func (h *Handler) XuatBoHoSo(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.5.EXPORT_EXCEL") {
		return
	}
	kq, err := h.dungLuoiXuat(w, r, LuoiBoHoSo)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, err := h.svc.XuatBoHoSo(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, b := range rows {
		data = append(data, map[string]any{
			"ma": b.Ma, "ten": b.Ten, "loaiHoSo": b.LoaiHoSo, "giaiDoan": b.GiaiDoan,
			"boMon": b.BoMon, "trangThai": b.TrangThai,
		})
	}
	h.ghiXlsx(w, r, "bo-ho-so", cotBoHoSoXuat, data)
}

// XuatDuAn POST /du-an/xuat — xuất danh sách dự án (I.1.07).
func (h *Handler) XuatDuAn(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.1.EXPORT_EXCEL") {
		return
	}
	kq, err := h.dungLuoiXuat(w, r, LuoiDuAn)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, err := h.svc.XuatDuAn(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		data = append(data, map[string]any{"ma": d.Ma, "ten": d.Ten, "trangThai": d.TrangThai})
	}
	h.ghiXlsx(w, r, "du-an", cotDuAnXuat, data)
}

// XuatThanhVien GET /du-an/{id}/thanh-vien/xuat — xuất danh sách thành viên dự án (I.2.06).
func (h *Handler) XuatThanhVien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.2.EXPORT_EXCEL") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	// Phạm vi: dự án đích phải thuộc phạm vi người dùng (Lớp 2) — chống xuất vượt quyền.
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, id, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), id, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	rows, err := h.svc.XuatThanhVien(r.Context(), h.tv, id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		data = append(data, map[string]any{
			"tenDangNhap": t.TenDangNhap, "hoTen": t.HoTen, "vaiTroMa": t.VaiTroMa, "vaiTroTen": t.VaiTroTen,
		})
	}
	h.ghiXlsx(w, r, "thanh-vien-du-an", cotThanhVienXuat, data)
}

// ghiXlsx dựng tệp .xlsx (CÓ escape chống injection trong gói excel) và ghi response tải xuống.
func (h *Handler) ghiXlsx(w http.ResponseWriter, r *http.Request, ten string, cols []excel.Cot, rows []map[string]any) {
	data, err := excel.XuatXlsx(ten, cols, rows)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Không dựng được tệp Excel"))
		return
	}
	httpx.GhiXlsx(w, ten+".xlsx", data)
}

// ============================= MẪU (TEMPLATE) =============================

// MauThanhVien GET /du-an/thanh-vien/mau — tải tệp mẫu nhập thành viên.
func (h *Handler) MauThanhVien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.2.IMPORT_EXCEL") {
		return
	}
	h.mau(w, r, "mau-thanh-vien", cotThanhVienNhap)
}

// MauTaiLieu GET /tai-lieu/mau — tải tệp mẫu nhập tài liệu.
func (h *Handler) MauTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.IMPORT_EXCEL") {
		return
	}
	h.mau(w, r, "mau-tai-lieu", cotTaiLieuNhap)
}

func (h *Handler) mau(w http.ResponseWriter, r *http.Request, ten string, cols []excel.Cot) {
	data, err := excel.MauXlsx(ten, cols)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Không dựng được tệp mẫu"))
		return
	}
	httpx.GhiXlsx(w, ten+".xlsx", data)
}

// ============================= NHẬP EXCEL =============================

// NhapThanhVien POST /du-an/{id}/thanh-vien/nhap?dryRun=1 — nhập thành viên dự án (I.2.05).
func (h *Handler) NhapThanhVien(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.2.IMPORT_EXCEL") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	// Phạm vi: dự án đích phải thuộc phạm vi người dùng (Lớp 2) — chống ghi vượt quyền.
	if err := h.kiemPhamVi(r, domain.ScopeProjectType, id, func(sql string, args []any) (bool, error) {
		return h.svc.DuAnTrongPhamVi(r.Context(), id, sql, args)
	}); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	kqDoc, err := excel.DocXlsx(r.Body, cotThanhVienNhap)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Tệp Excel không hợp lệ: "+err.Error()))
		return
	}
	rows := make([]application.DongThanhVienNhap, 0, len(kqDoc.Dong))
	for _, d := range kqDoc.Dong {
		rows = append(rows, application.DongThanhVienNhap{
			SoDong: d.SoDong, TenDangNhap: d.O["tenDangNhap"], VaiTroMa: d.O["vaiTroDuAn"],
		})
	}
	kq, err := h.svc.NhapThanhVien(r.Context(), h.tv, id, rows, dryRun(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, kq)
}

// NhapTaiLieu POST /tai-lieu/nhap?dryRun=1 — nhập metadata tài liệu (I.6.08).
func (h *Handler) NhapTaiLieu(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.IMPORT_EXCEL") {
		return
	}
	kqDoc, err := excel.DocXlsx(r.Body, cotTaiLieuNhap)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Tệp Excel không hợp lệ: "+err.Error()))
		return
	}
	rows := make([]application.DongTaiLieuNhap, 0, len(kqDoc.Dong))
	for _, d := range kqDoc.Dong {
		rows = append(rows, application.DongTaiLieuNhap{
			SoDong: d.SoDong, BoHoSoID: d.O["boHoSoId"], Ma: d.O["ma"], Ten: d.O["ten"], Loai: d.O["loaiTaiLieu"],
		})
	}
	// Dựng mảnh phạm vi FOLDER một lần; closure kiểm từng bộ hồ sơ tồn tại + trong phạm vi.
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), domain.ScopeFolderType)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	kiemBHS := func(ctx context.Context, boHoSoID int64) (bool, error) {
		if f.AllowAll {
			// Vẫn phải tồn tại: kiểm với mảnh phạm vi rỗng (chỉ tồn tại).
			return h.svc.BoHoSoTrongPhamVi(ctx, boHoSoID, "", nil)
		}
		return h.svc.BoHoSoTrongPhamVi(ctx, boHoSoID, f.SQL, f.Args)
	}
	kq, err := h.svc.NhapTaiLieu(r.Context(), rows, uid(r), dryRun(r), kiemBHS)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, kq)
}

// dryRun đọc cờ xem trước (dry-run) từ query (?dryRun=1|true).
func dryRun(r *http.Request) bool {
	v := r.URL.Query().Get("dryRun")
	return v == "1" || v == "true"
}
