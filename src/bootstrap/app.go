// Package main lắp ráp Platform bằng DI LẮP TAY (constructor injection — DEV-01 §3).
// KHÔNG dùng wire/fx; đồ thị phụ thuộc đọc được trong một tệp.
package main

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hethong/hethong"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/modules/tochuc/tochuc"
	"edms/src/platform/baomat"
	"edms/src/platform/config"
	"edms/src/platform/httpx"
)

// App gom các thành phần đã lắp để phục vụ HTTP.
type App struct {
	cfg     config.CauHinh
	pool    *pgxpool.Pool
	log     *slog.Logger
	handler http.Handler
}

// LapApp lắp ráp toàn bộ phụ thuộc theo thứ tự hạ tầng → repository → use case → handler.
func LapApp(ctx context.Context, cfg config.CauHinh, pool *pgxpool.Pool, log *slog.Logger) (*App, error) {
	// --- Khoá bảo mật (HMAC + KEK) từ môi trường; dev cho phép ephemeral + cảnh báo ---
	khoa, laTam, err := baomat.NapTuMoiTruong()
	if err != nil {
		return nil, err
	}
	if laTam {
		if !cfg.LaDev() {
			log.Error("khoa_bao_mat_thieu", "chi_tiet", "prod yêu cầu EDMS_HMAC_KEY + EDMS_KEK")
			return nil, errKhoaThieu
		}
		log.Warn("khoa_bao_mat_ephemeral", "canh_bao", "chỉ dev — TOTP/CSRF mất hiệu lực khi khởi động lại")
	}

	// --- Module lõi (lắp tay) ---
	tochucMod := tochuc.Moi(pool)           // tổ chức: OrgResolver/adapter phạm vi
	pqMod := phanquyen.Moi(pool, tochucMod) // phân quyền: Registry + PDP
	taikhoanMod := taikhoan.Moi(pool, khoa, taikhoan.CauHinh{
		LaDev: cfg.LaDev(), CookieSecure: cfg.CookieSecure,
		HeaderInternet: cfg.HeaderInternet, PhatHanh: cfg.PhatHanh2FA,
	})
	hethongMod := hethong.Moi(pool, cfg.LaDev())

	// --- Đăng ký + đồng bộ quyền của các module (REQ-09) ---
	reg := pqMod.Registry()
	reg.DangKy(tochucMod)
	reg.DangKy(taikhoanMod)
	reg.DangKy(hethongMod)
	if them, goBo, err := reg.DongBo(ctx); err != nil {
		return nil, err
	} else {
		log.Info("dong_bo_quyen", "them", them, "go_bo", goBo)
	}

	// --- Định tuyến ---
	pdp := pqMod.PDPCong()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	tochucMod.DangKyHTTP(mux, pdp)
	pqMod.DangKyHTTP(mux, cfg.LaDev())
	taikhoanMod.DangKyHTTP(mux, pdp)
	hethongMod.DangKyHTTP(mux, pdp)

	// --- Middleware (ngoài → trong): PHIÊN THẬT thay middleware header tạm của slice 1 ---
	handler := httpx.XauChuoi(mux,
		httpx.RequestID,
		httpx.GhiNhatKy(log),
		httpx.HoiLoi(log),
		taikhoanMod.MiddlewarePhien(), // cookie __Host- → phien_lam_viec → danh tính
		taikhoanMod.MiddlewareCSRF(),  // double-submit CSRF cho thao tác ghi khi có phiên
	)

	return &App{cfg: cfg, pool: pool, log: log, handler: handler}, nil
}

func healthz(w http.ResponseWriter, r *http.Request) {
	httpx.GhiJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type loiKhoi string

func (e loiKhoi) Error() string { return string(e) }

const errKhoaThieu = loiKhoi("thiếu khoá bảo mật ở môi trường thật (EDMS_HMAC_KEY/EDMS_KEK)")
