package presentation

import (
	"net/http"

	"edms/src/modules/tochuc/internal/application"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/excel"
	"edms/src/shared/grid"
)

var cotDonViXuat = []excel.Cot{
	{Khoa: "ma", TieuDe: "Mã đơn vị"},
	{Khoa: "ten", TieuDe: "Tên đơn vị"},
	{Khoa: "loaiCapId", TieuDe: "Loại cấp", Loai: excel.LoaiSo},
	{Khoa: "chaId", TieuDe: "Mã cha", Loai: excel.LoaiSo},
	{Khoa: "duongDan", TieuDe: "Đường dẫn"},
	{Khoa: "laPhapNhan", TieuDe: "Là pháp nhân", Loai: excel.LoaiBool},
	{Khoa: "active", TieuDe: "Hiệu lực", Loai: excel.LoaiBool},
}

var cotDonViNhap = []excel.Cot{
	{Khoa: "ma", TieuDe: "Mã đơn vị", BatBuoc: true},
	{Khoa: "ten", TieuDe: "Tên đơn vị", BatBuoc: true},
	{Khoa: "maLoaiCap", TieuDe: "Mã loại cấp", BatBuoc: true},
	{Khoa: "maCha", TieuDe: "Mã đơn vị cha"},
	{Khoa: "laPhapNhan", TieuDe: "Là pháp nhân", Loai: excel.LoaiBool},
}

// kiemXacThuc trả danh tính phiên; ghi lỗi 401 nếu chưa xác thực.
func (h *Handler) kiemXacThuc(w http.ResponseWriter, r *http.Request) bool {
	if _, ok := danhtinh.Tu(r.Context()); !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return false
	}
	return true
}

// Xuat GET /api/to-chuc/xuat — xuất cây đơn vị theo PHẠM VI ORG (VI.14.05).
func (h *Handler) Xuat(w http.ResponseWriter, r *http.Request) {
	if !h.kiemXacThuc(w, r) {
		return
	}
	if !h.pdp.Can(r.Context(), "PERM.VI.14.EXPORT_EXCEL") {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền xuất cơ cấu tổ chức"))
		return
	}
	pv, err := h.pdp.BuildDataScopeFilter(r.Context(), "ORG")
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	mpv := grid.MenhDePhamVi{SQL: pv.SQL, Args: pv.Args, AllowAll: pv.AllowAll}
	kq, err := grid.Dung(grid.YeuCauLuoi{}, LuoiDonVi, &mpv)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	nuts, err := h.svc.TraCuuCay(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(nuts))
	for _, n := range nuts {
		var cha any
		if n.ChaID != nil {
			cha = *n.ChaID
		}
		data = append(data, map[string]any{
			"ma": n.Ma, "ten": n.Ten, "loaiCapId": n.LoaiCapID, "chaId": cha,
			"duongDan": string(n.DuongDan), "laPhapNhan": n.LaPhapNhan, "active": n.Active,
		})
	}
	b, err := excel.XuatXlsx("don-vi", cotDonViXuat, data)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Không dựng được tệp Excel"))
		return
	}
	httpx.GhiXlsx(w, "co-cau-to-chuc.xlsx", b)
}

// Mau GET /api/to-chuc/mau — tải tệp mẫu nhập cơ cấu tổ chức.
func (h *Handler) Mau(w http.ResponseWriter, r *http.Request) {
	if !h.kiemXacThuc(w, r) {
		return
	}
	if !h.pdp.Can(r.Context(), "PERM.VI.14.IMPORT_EXCEL") {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền nhập cơ cấu tổ chức"))
		return
	}
	b, err := excel.MauXlsx("mau-don-vi", cotDonViNhap)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Không dựng được tệp mẫu"))
		return
	}
	httpx.GhiXlsx(w, "mau-co-cau-to-chuc.xlsx", b)
}

// Nhap POST /api/to-chuc/nhap?dryRun=1 — nhập cơ cấu tổ chức (VI.14.05).
func (h *Handler) Nhap(w http.ResponseWriter, r *http.Request) {
	if !h.kiemXacThuc(w, r) {
		return
	}
	if !h.pdp.Can(r.Context(), "PERM.VI.14.IMPORT_EXCEL") {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền nhập cơ cấu tổ chức"))
		return
	}
	kqDoc, err := excel.DocXlsx(r.Body, cotDonViNhap)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Tệp Excel không hợp lệ: "+err.Error()))
		return
	}
	rows := make([]application.DongDonViNhap, 0, len(kqDoc.Dong))
	for _, d := range kqDoc.Dong {
		rows = append(rows, application.DongDonViNhap{
			SoDong: d.SoDong, Ma: d.O["ma"], Ten: d.O["ten"], MaLoaiCap: d.O["maLoaiCap"],
			MaCha: d.O["maCha"], LaPhapNhan: d.O["laPhapNhan"],
		})
	}
	pvf, err := h.pdp.BuildDataScopeFilter(r.Context(), "ORG")
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	pv := application.PhamViORG{SQL: pvf.SQL, Args: pvf.Args, AllowAll: pvf.AllowAll}
	kq, err := h.svc.NhapDonVi(r.Context(), h.dvRepo, rows, pv, dryRun(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	httpx.GhiJSON(w, http.StatusOK, kq)
}

func dryRun(r *http.Request) bool {
	v := r.URL.Query().Get("dryRun")
	return v == "1" || v == "true"
}
