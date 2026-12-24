package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"

	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
	"edms/src/shared/paging"
)

// idDuong đọc tham số đường dẫn {id} dạng int64.
func idDuong(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// uid trả id người dùng phiên.
func uid(r *http.Request) int64 {
	if dt, ok := danhtinh.Tu(r.Context()); ok {
		return dt.NguoiDungID
	}
	return 0
}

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

// docJSON giải mã JSON thân yêu cầu (dùng cho DTO đơn giản không qua secmw).
func docJSON(_ http.ResponseWriter, r *http.Request, v any) bool {
	if r.Body == nil {
		return false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v) == nil
}

// dungLuoiPV phân tích YeuCauLuoi + whitelist, AND mảnh phạm vi (Lớp 2) của PDP theo
// def.ObjectType (PROJECT/FOLDER/DOC) — client KHÔNG gỡ được (BR-07).
func (h *Handler) dungLuoiPV(w http.ResponseWriter, r *http.Request, def grid.LuoiDef) (grid.KetQuaDung, int, int, error) {
	var yc grid.YeuCauLuoi
	_ = docJSON(w, r, &yc)

	var pv *grid.MenhDePhamVi
	if def.ObjectType != "" {
		f, err := h.pdp.BuildDataScopeFilter(r.Context(), def.ObjectType)
		if err != nil {
			return grid.KetQuaDung{}, 0, 0, err
		}
		pv = &grid.MenhDePhamVi{SQL: f.SQL, Args: f.Args, AllowAll: f.AllowAll}
	}
	kq, err := grid.Dung(yc, def, pv)
	if err != nil {
		return grid.KetQuaDung{}, 0, 0, err
	}
	limit, offset := paging.GioiHan(yc.Trang, yc.KichThuoc)
	if yc.StartRow != nil && yc.EndRow != nil && *yc.EndRow > *yc.StartRow {
		offset = *yc.StartRow
		limit = *yc.EndRow - *yc.StartRow
		if limit > paging.KichThuocToiDa {
			limit = paging.KichThuocToiDa
		}
	}
	return kq, limit, offset, nil
}

// dungLuoiXuat dựng where/order (đã AND phạm vi Lớp 2) cho XUẤT Excel — KHÔNG phân trang,
// nhưng vẫn ÁP ĐÚNG bộ lọc lưới hiện tại + DataScopeFilter (không bypass phân quyền).
func (h *Handler) dungLuoiXuat(w http.ResponseWriter, r *http.Request, def grid.LuoiDef) (grid.KetQuaDung, error) {
	kq, _, _, err := h.dungLuoiPV(w, r, def)
	return kq, err
}

// kiemPhamVi kiểm một đối tượng cụ thể có nằm trong phạm vi (Lớp 2) của người dùng không —
// dùng cho thao tác theo đối tượng (xem/sửa/xoá/tải xuống) để chống IDOR/BOLA.
// objectType ∈ PROJECT/FOLDER/DOC; trả nil nếu được phép, PDPDeny nếu ngoài phạm vi.
func (h *Handler) kiemPhamVi(r *http.Request, objectType string, id int64,
	kiem func(sql string, args []any) (bool, error)) error {
	f, err := h.pdp.BuildDataScopeFilter(r.Context(), objectType)
	if err != nil {
		return err
	}
	if f.AllowAll {
		return nil
	}
	ok, err := kiem(f.SQL, f.Args)
	if err != nil {
		return err
	}
	if !ok {
		return errs.PDPDeny("Ngoài phạm vi được cấp")
	}
	return nil
}
