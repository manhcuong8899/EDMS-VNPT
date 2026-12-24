package phanquyen

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/internal/application"
	"edms/src/modules/phanquyen/internal/infrastructure"
	"edms/src/modules/phanquyen/internal/presentation"
)

// Module lắp ráp nội bộ phân quyền và phơi cổng công khai (Registry, PDP).
type Module struct {
	registry *application.Registry
	pdp      *application.PDP
}

// Moi lắp ráp module phân quyền bằng constructor injection (DEV-01 §3).
// phanGiai là phần phụ thuộc tổ chức (thường là tochuc.Module).
func Moi(pool *pgxpool.Pool, phanGiai PhanGiaiToChuc) *Module {
	quyenRepo := infrastructure.NewQuyenRepo(pool)
	ganRepo := infrastructure.NewGanRepo(pool)
	return &Module{
		registry: application.NewRegistry(quyenRepo),
		pdp:      application.NewPDP(ganRepo, phanGiai),
	}
}

// Registry trả cổng PermissionRegistry.
func (m *Module) Registry() PermissionRegistry { return m.registry }

// PDPCong trả cổng PDP.
func (m *Module) PDPCong() PDP { return m.pdp }

// DatPhanGiaiThuMuc gắn bộ phân giải đường dẫn thư mục cho phạm vi FOLDER/DOC (module hồ sơ
// cung cấp ở bootstrap, sau khi đã lắp). Không gắn → FOLDER/DOC chỉ dựa trên grant PROJECT.
func (m *Module) DatPhanGiaiThuMuc(tm PhanGiaiThuMuc) { m.pdp.DatPhanGiaiThuMuc(tm) }

// DangKyHTTP đăng ký endpoint của module vào mux (lắp tay ở bootstrap).
func (m *Module) DangKyHTTP(mux *http.ServeMux, laDev bool) {
	h := presentation.New(m.registry, m.pdp, laDev)
	mux.HandleFunc("GET /api/quyen", h.DanhMucQuyen)
	mux.HandleFunc("POST /api/phan-giai-quyen", h.KiemPhanGiai)
}
