// Package presentation là HTTP handler của phân quyền (DTO JSON tách khỏi domain).
package presentation

import (
	"encoding/json"
	"net/http"

	"edms/src/modules/phanquyen/internal/application"
	"edms/src/modules/phanquyen/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
)

// permXemRegistry là quyền cần có để xem danh mục quyền (registry) — hợp nhất với VII.8.
const permXemRegistry = "PERM.VII.8.VIEW"

// Handler phục vụ /api/quyen và /api/phan-giai-quyen (dev).
type Handler struct {
	registry *application.Registry
	pdp      *application.PDP
	laDev    bool
}

// New tạo handler.
func New(registry *application.Registry, pdp *application.PDP, laDev bool) *Handler {
	return &Handler{registry: registry, pdp: pdp, laDev: laDev}
}

// quyenDTO là biểu diễn JSON của một quyền (tách khỏi domain).
type quyenDTO struct {
	Ma      string `json:"ma"`
	PhanHe  string `json:"phanHe"`
	Nhom    string `json:"nhom"`
	ThaoTac string `json:"thaoTac"`
	MoTa    string `json:"moTa"`
	Module  string `json:"module"`
}

// DanhMucQuyen xử lý GET /api/quyen — YÊU CẦU xác thực + quyền xem registry (L-1).
func (h *Handler) DanhMucQuyen(w http.ResponseWriter, r *http.Request) {
	if _, ok := danhtinh.Tu(r.Context()); !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	if !h.pdp.Can(r.Context(), permXemRegistry) {
		httpx.GhiLoi(w, r, errs.PDPDeny("Thiếu quyền "+permXemRegistry))
		return
	}
	ds, err := h.registry.DanhMuc(r.Context())
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]quyenDTO, 0, len(ds))
	for _, q := range ds {
		out = append(out, quyenDTO{q.Ma, q.PhanHe, q.Nhom, q.ThaoTac, q.MoTa, q.Module})
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"rows": out, "tongSo": len(out)})
}

type ycPhanGiai struct {
	Perm       string `json:"perm"`
	ObjectType string `json:"objectType"`
	ObjectID   int64  `json:"objectId"`
}

type kqPhanGiai struct {
	Can     bool   `json:"can"`
	ChoPhep bool   `json:"choPhep"`
	MaLoi   string `json:"maLoi,omitempty"`
	LyDo    string `json:"lyDo,omitempty"`
}

// KiemPhanGiai xử lý POST /api/phan-giai-quyen (CHỈ dev): minh hoạ PDP hai lớp.
// Phạm vi suy từ phiên; objectId chỉ để trỏ ĐỐI TƯỢNG cần kiểm, không phải cấp quyền.
func (h *Handler) KiemPhanGiai(w http.ResponseWriter, r *http.Request) {
	if !h.laDev {
		httpx.GhiLoi(w, r, nil)
		return
	}
	var yc ycPhanGiai
	if err := json.NewDecoder(r.Body).Decode(&yc); err != nil {
		httpx.GhiLoi(w, r, nil)
		return
	}
	res := kqPhanGiai{Can: h.pdp.Can(r.Context(), yc.Perm)}
	err := h.pdp.Authorize(r.Context(), yc.Perm, domain.ScopeRef{ObjectType: yc.ObjectType, ObjectID: yc.ObjectID})
	if err == nil {
		res.ChoPhep = true
	} else {
		res.ChoPhep = false
		res.LyDo = err.Error()
	}
	httpx.GhiJSON(w, http.StatusOK, res)
}
