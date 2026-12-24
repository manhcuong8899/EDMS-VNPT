package presentation

import (
	"net"
	"net/http"
	"strconv"

	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
	"edms/src/shared/paging"
)

// ipCua lấy IP máy khách (ưu tiên RemoteAddr; proxy tin cậy đặt header ở lớp ngoài).
func ipCua(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// idDuong đọc tham số đường dẫn {id} dạng int64.
func idDuong(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

// can kiểm Lớp 1 (quyền chức năng) từ phiên; ghi lỗi + trả false nếu chưa xác thực/thiếu quyền.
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

// dungLuoi phân tích YeuCauLuoi + whitelist → WHERE/ORDER/args + limit/offset.
// Lưới quản trị tài khoản KHÔNG ràng buộc phạm vi Lớp 2 (ObjectType="").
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
