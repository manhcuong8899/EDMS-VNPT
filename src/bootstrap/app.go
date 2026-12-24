// Package main lắp ráp Platform bằng DI LẮP TAY (constructor injection — DEV-01 §3).
// KHÔNG dùng wire/fx; đồ thị phụ thuộc đọc được trong một tệp.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/binhluan/binhluan"
	"edms/src/modules/hethong/hethong"
	"edms/src/modules/hoso/hoso"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/phathanh/phathanh"
	"edms/src/modules/quytrinh/quytrinh"
	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/modules/tep/tep"
	"edms/src/modules/thongbao/thongbao"
	"edms/src/modules/tochuc/tochuc"
	"edms/src/platform/baomat"
	"edms/src/platform/config"
	"edms/src/platform/httpx"
	"edms/src/platform/secmw"
	"edms/src/platform/sse"
)

// App gom các thành phần đã lắp để phục vụ HTTP.
type App struct {
	cfg       config.CauHinh
	pool      *pgxpool.Pool
	log       *slog.Logger
	handler   http.Handler
	dongChuoi func() // dọn tài nguyên chuỗi bảo mật (rate limiter) khi tắt máy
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

	// --- File Storage Gateway + hồ sơ/tài liệu ---
	tepMod, err := tep.Moi(pool, tep.CauHinh{
		ThuMucCucBo: cfg.TepThuMucCucBo, FilerURL: cfg.TepFilerURL,
		Timeout: time.Duration(cfg.TepTimeoutS) * time.Second, SoRetry: cfg.TepSoRetry,
	}, nil) // quet=nil → ClamAV chưa tích hợp (đánh dấu CHUA_QUET, không chặn cứng)
	if err != nil {
		return nil, err
	}
	hosoMod := hoso.Moi(pool, tepMod.DichVu(), khoa)
	// Bật phạm vi FOLDER/DOC cho PDP bằng bộ phân giải đường dẫn thư mục của module hồ sơ.
	pqMod.DatPhanGiaiThuMuc(hosoMod)

	// --- Quy trình động + Phát hành + Bình luận + Thông báo (đợt 1 slice nghiệp vụ) ---
	hub := sse.HubMoi()                    // hub SSE một chiều dùng chung toàn hệ (trong tiến trình)
	thongbaoMod := thongbao.Moi(pool, hub) // hộp thông báo + fan-out SSE per-user
	// Máy quy trình tự xây: OrgResolver=tochuc (phân giải người động), Notifier=thongbao.
	quytrinhMod := quytrinh.Moi(pool, tochucMod, thongbaoMod)
	phathanhMod := phathanh.Moi(pool, thongbaoMod)
	binhluanMod := binhluan.Moi(pool, hub, thongbaoMod)

	// --- Đăng ký + đồng bộ quyền của các module (REQ-09) ---
	reg := pqMod.Registry()
	reg.DangKy(tochucMod)
	reg.DangKy(taikhoanMod)
	reg.DangKy(hethongMod)
	reg.DangKy(hosoMod)
	reg.DangKy(quytrinhMod)
	reg.DangKy(phathanhMod)
	reg.DangKy(binhluanMod)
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
	tepMod.DangKyHTTP(mux, pdp)
	hosoMod.DangKyHTTP(mux, pdp)
	quytrinhMod.DangKyHTTP(mux, pdp)
	phathanhMod.DangKyHTTP(mux, pdp)
	binhluanMod.DangKyHTTP(mux, pdp)
	thongbaoMod.DangKyHTTP(mux) // hộp thông báo + SSE per-user (xác thực qua chuỗi phiên)

	// --- Security Middleware Platform: chuỗi 10 lớp dùng chung (secmw) ---
	// Lớp 1 RequestID/Recovery, 2 Security Headers, 3 Size/Timeout, 4 Rate Limit,
	// 9 Audit/Response Control được secmw lắp theo thứ tự; Lớp 5 Authentication/CSRF
	// do module tài khoản cung cấp (phiên __Host- thật + double-submit CSRF).
	handler, dongChuoi := secmw.LapChuoi(mux, log, secmw.CauHinh{
		CSP: cfg.CSP, HSTS: cfg.HSTS, MaxBodyBytes: cfg.MaxBodyBytes,
		RequestTimeout: cfg.RequestTimeout, RateRPS: cfg.RateRPS, RateBurst: cfg.RateBurst,
		RateAuthRPS: cfg.RateAuthRPS, RateAuthBurst: cfg.RateAuthBurst, SoProxyTinCay: cfg.SoProxyTinCay,
	},
		taikhoanMod.MiddlewarePhien(), // Lớp 5: cookie __Host- → phien_lam_viec → danh tính
		taikhoanMod.MiddlewareCSRF(),  // Lớp 5b: double-submit CSRF cho thao tác ghi khi có phiên
	)

	return &App{cfg: cfg, pool: pool, log: log, handler: handler, dongChuoi: dongChuoi}, nil
}

func healthz(w http.ResponseWriter, r *http.Request) {
	httpx.GhiJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type loiKhoi string

func (e loiKhoi) Error() string { return string(e) }

const errKhoaThieu = loiKhoi("thiếu khoá bảo mật ở môi trường thật (EDMS_HMAC_KEY/EDMS_KEK)")
