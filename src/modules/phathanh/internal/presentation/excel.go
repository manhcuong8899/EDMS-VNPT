package presentation

import (
	"net/http"

	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/excel"
	"edms/src/shared/grid"
)

var cotSoPhatHanhXuat = []excel.Cot{
	{Khoa: "soPhieu", TieuDe: "Số phiếu"},
	{Khoa: "revision", TieuDe: "Revision", Loai: excel.LoaiSo},
	{Khoa: "mucDich", TieuDe: "Mục đích"},
	{Khoa: "trangThai", TieuDe: "Trạng thái"},
	{Khoa: "phatHanhLuc", TieuDe: "Thời điểm phát hành"},
	{Khoa: "boHoSoMa", TieuDe: "Mã bộ hồ sơ"},
	{Khoa: "boHoSoTen", TieuDe: "Tên bộ hồ sơ"},
}

// XuatSoPhatHanh POST /phat-hanh/xuat — xuất sổ phát hành theo bộ lọc + phạm vi FOLDER (III.4.03).
func (h *Handler) XuatSoPhatHanh(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.III.4.EXPORT_EXCEL") {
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
	rows, _, err := h.svc.TraSoPhatHanh(r.Context(), kq.WhereSQL, kq.OrderSQL, kq.Args, excel.TranDongXuat, 0)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	data := make([]map[string]any, 0, len(rows))
	for _, m := range rows {
		boMa, boTen := "", ""
		if bo, ok := m["boHoSo"].(map[string]any); ok {
			boMa, _ = bo["ma"].(string)
			boTen, _ = bo["ten"].(string)
		}
		data = append(data, map[string]any{
			"soPhieu": chuoiHoacRong(m["soPhieu"]), "revision": m["revision"], "mucDich": m["mucDich"],
			"trangThai": m["trangThai"], "phatHanhLuc": chuoiThoiDiem(m["phatHanhLuc"]),
			"boHoSoMa": boMa, "boHoSoTen": boTen,
		})
	}
	b, err := excel.XuatXlsx("so-phat-hanh", cotSoPhatHanhXuat, data)
	if err != nil {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Không dựng được tệp Excel"))
		return
	}
	httpx.GhiXlsx(w, "so-phat-hanh.xlsx", b)
}

func chuoiHoacRong(v any) string {
	switch x := v.(type) {
	case *string:
		if x == nil {
			return ""
		}
		return *x
	case string:
		return x
	}
	return ""
}

func chuoiThoiDiem(v any) any {
	// Giữ nguyên để gói excel tự chuyển (time.Time/Stringer → chuỗi); nil → rỗng.
	return v
}
