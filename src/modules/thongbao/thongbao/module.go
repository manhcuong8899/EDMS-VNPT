// Package thongbao là GÓI API CÔNG KHAI của module thông báo trong ứng dụng (X.1.07).
// Phơi Notifier (Gui) cho các module nghiệp vụ + luồng SSE per-user + hộp thông báo.
package thongbao

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/thongbao/internal/application"
	"edms/src/modules/thongbao/internal/infrastructure"
	"edms/src/modules/thongbao/internal/presentation"
	"edms/src/platform/sse"
)

// Module lắp ráp nội bộ module thông báo.
type Module struct {
	svc *application.Service
}

// Moi lắp ráp module thông báo (constructor injection — DEV-01 §3). hub dùng chung toàn hệ.
func Moi(pool *pgxpool.Pool, hub *sse.Hub) *Module {
	repo := infrastructure.New(pool)
	return &Module{svc: application.New(repo, hub)}
}

// Gui gửi một thông báo (thoả cổng Notifier của quytrinh/phathanh/binhluan).
func (m *Module) Gui(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) error {
	return m.svc.Gui(ctx, nguoiDungID, tieuDe, noiDung, lienKet)
}

// DangKyHTTP nối route hộp thông báo + SSE (bọc secmw + phiên ở bootstrap).
func (m *Module) DangKyHTTP(mux *http.ServeMux) {
	h := presentation.New(m.svc)
	mux.HandleFunc("GET /thong-bao", h.DanhSach)
	mux.HandleFunc("POST /thong-bao/{id}/doc", h.DanhDauDoc)
	mux.HandleFunc("POST /thong-bao/doc-het", h.DanhDauDocHet)
	mux.HandleFunc("GET /thong-bao/stream", h.Stream)
}
