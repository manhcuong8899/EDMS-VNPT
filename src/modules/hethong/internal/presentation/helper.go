// Package presentation là HTTP handler của quản trị hệ thống (DTO tách khỏi domain,
// lỗi RFC 9457). Enforcement qua PDP (phanquyen); phạm vi/đặc quyền suy từ phiên.
package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
	"edms/src/shared/paging"
)

func idDuong(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func docJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v) == nil
}

func nguoiDungHienTai(r *http.Request) *int64 {
	if dt, ok := danhtinh.Tu(r.Context()); ok {
		id := dt.NguoiDungID
		return &id
	}
	return nil
}

// scopeRefTu dựng ScopeRef ĐÍCH (đối tượng cần kiểm) từ dữ liệu gán vai trò.
func scopeRefTu(scopeType string, scopeID *int64) phanquyen.ScopeRef {
	var id int64
	if scopeID != nil {
		id = *scopeID
	}
	return phanquyen.ScopeRef{ObjectType: scopeType, ObjectID: id}
}

// coScopeSystem báo người gọi có đặc quyền perm ở phạm vi SYSTEM không (M-2).
func (h *Handler) coScopeSystem(r *http.Request, perm string) bool {
	return h.pdp.Authorize(r.Context(), perm, phanquyen.ScopeRef{ObjectType: "SYSTEM"}) == nil
}

func can(pdp phanquyen.PDP, w http.ResponseWriter, r *http.Request, perm string) bool {
	if _, ok := danhtinh.Tu(r.Context()); !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return false
	}
	if !pdp.Can(r.Context(), perm) {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền "+perm))
		return false
	}
	return true
}

func dungLuoi(w http.ResponseWriter, r *http.Request, def grid.LuoiDef) (grid.KetQuaDung, int, int, error) {
	var yc grid.YeuCauLuoi
	_ = docJSON(w, r, &yc)
	kq, err := grid.Dung(yc, def, nil)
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
