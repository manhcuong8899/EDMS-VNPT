package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/platform/config"
	"edms/src/platform/db"
	"edms/src/platform/httpx"
	"edms/src/platform/migrate"
	"edms/src/platform/seeddemo"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	cfg, err := config.Nap()
	if err != nil {
		log.Error("nap_cau_hinh", "err", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.MoPool(ctx, cfg.DSN)
	if err != nil {
		log.Error("mo_pool", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	switch cmd {
	case "migrate":
		dir := envMacDinh("EDMS_MIGRATION_DIR", "docs/03-Thiet-ke/csdl")
		kq, err := migrate.ChayTuThuMuc(ctx, pool, dir)
		if err != nil {
			log.Error("migrate", "err", err)
			os.Exit(1)
		}
		log.Info("migrate_xong", "da_ap", kq.DaAp, "bo_qua", kq.BoQua)
	case "seed-demo":
		// OPT-IN: nạp dữ liệu DEMO (KHÔNG chạy khi `migrate`). Idempotent; --reset để nạp lại.
		// Cần CSDL đã migrate (schema + V2) trước. KHÔNG dùng cho production.
		dir := envMacDinh("EDMS_MIGRATION_DIR", "docs/03-Thiet-ke/csdl")
		reset := false
		for _, a := range os.Args[2:] {
			if a == "--reset" {
				reset = true
			}
		}
		kq, err := seeddemo.Chay(ctx, pool, dir, reset)
		if err != nil {
			log.Error("seed_demo", "err", err)
			os.Exit(1)
		}
		log.Warn("seed_demo_xong",
			"canh_bao", "DỮ LIỆU DEMO — đổi/xoá trước khi lên production",
			"mat_khau_demo", seeddemo.MatKhauDemo,
			"da_reset", kq.DaReset, "so_tai_khoan", kq.SoTaiKhoan, "so_don_vi", kq.SoDonVi,
			"so_thanh_vien_du_an", kq.SoThanhVien, "so_tai_lieu", kq.SoTaiLieu, "so_buoc_quy_trinh", kq.SoBuocQT)
	case "set-admin-password":
		// Đặt mật khẩu cho tài khoản quản trị hạt giống + MỞ KHOÁ (ADR-012: mật khẩu sinh
		// tại nơi cài, không nhúng). Mật khẩu đọc từ EDMS_ADMIN_PASSWORD hoặc đối số thứ 2.
		ten := envMacDinh("EDMS_ADMIN_USER", "quantri")
		mk := os.Getenv("EDMS_ADMIN_PASSWORD")
		if len(os.Args) > 2 {
			mk = os.Args[2]
		}
		if len(mk) < 10 {
			log.Error("set_admin", "err", "mật khẩu phải ≥10 ký tự (đặt qua EDMS_ADMIN_PASSWORD hoặc đối số)")
			os.Exit(2)
		}
		bam, err := taikhoan.BamMatKhau(mk)
		if err != nil {
			log.Error("set_admin", "err", err)
			os.Exit(1)
		}
		tag, err := pool.Exec(ctx, `update nguoi_dung set mat_khau_hash=$2, bi_khoa=false,
			active=true, phai_doi_mk=true, so_lan_sai=0, updated_at=now() where ten_dang_nhap=$1`, ten, bam)
		if err != nil {
			log.Error("set_admin", "err", err)
			os.Exit(1)
		}
		if tag.RowsAffected() == 0 {
			log.Error("set_admin", "err", "không tìm thấy tài khoản "+ten)
			os.Exit(1)
		}
		log.Info("set_admin_xong", "ten", ten, "ghi_chu", "buộc đổi mật khẩu + ghi danh 2FA lần đăng nhập đầu")
	case "serve":
		if err := chayServe(ctx, cfg, pool, log); err != nil {
			log.Error("serve", "err", err)
			os.Exit(1)
		}
	default:
		log.Error("lenh_khong_biet", "cmd", cmd)
		os.Exit(2)
	}
}

func chayServe(ctx context.Context, cfg config.CauHinh, pool *pgxpool.Pool, log *slog.Logger) error {
	app, err := LapApp(ctx, cfg, pool, log)
	if err != nil {
		return err
	}
	if app.dongChuoi != nil {
		defer app.dongChuoi() // dừng goroutine dọn rác rate limiter khi tắt máy
	}
	srv := httpx.MayChuMoi(cfg.DiaChiHTTP, app.handler, log)

	go func() {
		log.Info("http_dang_chay", "addr", cfg.DiaChiHTTP)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("listen", "err", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func envMacDinh(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}
