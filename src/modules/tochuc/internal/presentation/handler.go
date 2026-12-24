// Package presentation là HTTP handler của module tổ chức (DTO tách khỏi domain).
package presentation

import (
	"net/http"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/tochuc/internal/application"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
	"edms/src/shared/grid"
)

// LuoiDonVi là whitelist cột/toán tử cho lưới to-chuc/don-vi (SD-04 §2.4 (6)).
var LuoiDonVi = grid.LuoiDef{
	Bang: "don_vi_to_chuc",
	Cols: map[string]grid.CotDef{
		"ma":           {Col: "don_vi_to_chuc.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
		"ten":          {Col: "don_vi_to_chuc.ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
		"loai_cap_id":  {Col: "don_vi_to_chuc.loai_cap_id", Loai: "number", Ops: []string{"eq", "in"}},
		"la_phap_nhan": {Col: "don_vi_to_chuc.la_phap_nhan", Loai: "set", Ops: []string{"in"}},
		"active":       {Col: "don_vi_to_chuc.active", Loai: "set", Ops: []string{"in"}},
	},
	TuKhoaCols: []string{"don_vi_to_chuc.ten_kd"},
	ObjectType: "ORG",
	MacDinhSap: []grid.SapCot{{Cot: "ma", Chieu: "asc"}},
}

// Handler phục vụ /api/to-chuc/cay.
type Handler struct {
	svc    *application.Service
	pdp    phanquyen.PDP
	dvRepo application.DonViExcelRepo
}

// New tạo handler.
func New(svc *application.Service, pdp phanquyen.PDP, dvRepo application.DonViExcelRepo) *Handler {
	return &Handler{svc: svc, pdp: pdp, dvRepo: dvRepo}
}

type nutDTO struct {
	ID         int64  `json:"id"`
	Ma         string `json:"ma"`
	Ten        string `json:"ten"`
	LoaiCapID  int64  `json:"loaiCapId"`
	ChaID      *int64 `json:"chaId"`
	DuongDan   string `json:"duongDan"`
	LaPhapNhan bool   `json:"laPhapNhan"`
	Active     bool   `json:"active"`
}

// Cay xử lý GET /api/to-chuc/cay — trả cây đơn vị trong PHẠM VI phiên (Lớp 2).
func (h *Handler) Cay(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if _, ok := danhtinh.Tu(ctx); !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	// Lớp 1: cần quyền xem cơ cấu tổ chức.
	if !h.pdp.Can(ctx, "PERM.VI.14.VIEW") {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền xem cơ cấu tổ chức"))
		return
	}
	// Lớp 2: dựng mảnh phạm vi ORG từ phiên (không nhận từ client).
	pv, err := h.pdp.BuildDataScopeFilter(ctx, "ORG")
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
	nuts, err := h.svc.TraCuuCay(ctx, kq.WhereSQL, kq.OrderSQL, kq.Args)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]nutDTO, 0, len(nuts))
	for _, n := range nuts {
		out = append(out, nutDTO{
			ID: n.ID, Ma: n.Ma, Ten: n.Ten, LoaiCapID: n.LoaiCapID,
			ChaID: n.ChaID, DuongDan: string(n.DuongDan),
			LaPhapNhan: n.LaPhapNhan, Active: n.Active,
		})
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": len(out)})
}
