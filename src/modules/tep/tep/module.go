// Package tep là GÓI API CÔNG KHAI của module File Storage Gateway (SD-04 §3.2).
// Phơi Module lắp sẵn + cổng Gateway cho module hồ sơ (tải xuống kiểm quyền theo tài liệu).
package tep

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/tep/internal/application"
	"edms/src/modules/tep/internal/infrastructure"
	"edms/src/modules/tep/internal/presentation"
)

// CauHinh gom cấu hình kho lưu trữ (nạp từ môi trường ở bootstrap).
type CauHinh struct {
	// ThuMucCucBo: thư mục gốc kho tệp cục bộ (mặc định/test). Dùng khi FilerURL rỗng.
	ThuMucCucBo string
	// FilerURL: địa chỉ SeaweedFS filer (CẤU HÌNH MÁY CHỦ — chống SSRF). Rỗng → dùng kho cục bộ.
	FilerURL string
	// Timeout, SoRetry: cho adapter SeaweedFS.
	Timeout time.Duration
	SoRetry int
}

// Module lắp ráp nội bộ gateway và phơi cổng công khai.
type Module struct {
	gw *application.Gateway
}

// Gateway phơi use case cho module khác (tải xuống kiểm quyền theo tài liệu).
type Gateway = application.Gateway

// Moi lắp ráp module tệp (constructor injection — DEV-01 §3). quet có thể nil (CHUA_QUET).
func Moi(pool *pgxpool.Pool, cfg CauHinh, quet application.BoQuet) (*Module, error) {
	// Kho PHẦN tạm luôn cục bộ (hợp nhất rồi đẩy lên kho đối tượng).
	cucBo, err := infrastructure.NewKhoCucBo(cfg.ThuMucCucBo)
	if err != nil {
		return nil, err
	}
	var kho application.KhoDoiTuong = cucBo
	if cfg.FilerURL != "" {
		kho = infrastructure.NewKhoSeaweed(cfg.FilerURL, cfg.Timeout, cfg.SoRetry)
	}
	tepRepo := infrastructure.NewTepRepo(pool)
	phienRepo := infrastructure.NewPhienRepo(pool)
	danhMuc := infrastructure.NewDanhMucRepo(pool)
	thamSo := infrastructure.NewThamSoRepo(pool)
	gw := application.NewGateway(kho, cucBo, tepRepo, phienRepo, danhMuc, quet, thamSo)
	return &Module{gw: gw}, nil
}

// CongGateway trả cổng Gateway (cho module hồ sơ).
func (m *Module) CongGateway() *Gateway { return m.gw }

// DichVuTep là bộ chuyển đổi chữ ký trung lập (không rò domain nội bộ) để module hồ sơ dùng
// cho tải xuống: trả tên/kiểu nội dung + luồng đọc (stream), hoặc kiểm tồn tại.
type DichVuTep struct{ gw *application.Gateway }

// DichVu trả bộ chuyển đổi tải xuống cho module hồ sơ.
func (m *Module) DichVu() *DichVuTep { return &DichVuTep{gw: m.gw} }

// MoLuong mở luồng đọc tệp theo id (stream). KHÔNG kiểm quyền — caller phải Authorize trước.
func (d *DichVuTep) MoLuong(ctx context.Context, tepID int64) (tenTep, contentType string, rc io.ReadCloser, err error) {
	t, r, err := d.gw.MoLuong(ctx, tepID)
	if err != nil {
		return "", "", nil, err
	}
	return t.TenTep, t.ContentType, r, nil
}

// TonTai kiểm tệp có tồn tại không.
func (d *DichVuTep) TonTai(ctx context.Context, tepID int64) (bool, error) {
	_, err := d.gw.LayMeta(ctx, tepID)
	if err != nil {
		return false, err
	}
	return true, nil
}

// DangKyHTTP đăng ký endpoint tải lên theo phần.
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.gw, pdp)
	mux.HandleFunc("POST /tai-len", h.BatDau)
	mux.HandleFunc("PUT /tai-len/{phienId}/phan/{so}", h.GuiPhan)
	mux.HandleFunc("POST /tai-len/{phienId}/hoan-tat", h.HoanTat)
}
