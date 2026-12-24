// Package phathanh là GÓI API CÔNG KHAI của module phát hành (SD-02 §3, phân hệ III).
// Phơi Module lắp sẵn, khai báo quyền (nhóm III.*), và nối route (bọc secmw ở bootstrap).
package phathanh

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/phathanh/internal/application"
	"edms/src/modules/phathanh/internal/infrastructure"
	"edms/src/modules/phathanh/internal/presentation"
)

// Module lắp ráp nội bộ module phát hành và phơi cổng công khai.
type Module struct {
	svc *application.Service
}

// Moi lắp ráp module phát hành. tb thoả Notifier (thongbao.Module) — có thể nil.
func Moi(pool *pgxpool.Pool, tb application.Notifier) *Module {
	repo := infrastructure.New(pool)
	return &Module{svc: application.New(repo, tb)}
}

// QuyenCuaModule khai báo quyền của module (REQ-09) — nhóm III.1/III.2/III.3/III.4.
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(ma, nhom, tt, mo, loai string) phanquyen.MoTaQuyen {
		return phanquyen.MoTaQuyen{Ma: ma, PhanHe: "III", Nhom: nhom, ThaoTac: tt, MoTa: mo, Module: "phathanh", LoaiDoiTuong: loai}
	}
	return []phanquyen.MoTaQuyen{
		q("PERM.III.1.VIEW", "III.1", "VIEW", "Tiếp nhận hồ sơ chờ phát hành — Xem / Tra cứu", "DOCSET"),
		q("PERM.III.1.PRECHECK_RELEASE", "III.1", "PRECHECK_RELEASE", "Tiếp nhận hồ sơ chờ phát hành — Kiểm tra điều kiện phát hành", "DOCSET"),
		q("PERM.III.1.RELEASE_CONFIRM", "III.1", "RELEASE_CONFIRM", "Tiếp nhận hồ sơ chờ phát hành — Xác nhận đủ điều kiện", "DOCSET"),
		q("PERM.III.1.RETURN", "III.1", "RETURN", "Tiếp nhận hồ sơ chờ phát hành — Trả lại tại bước phát hành", "DOCSET"),
		q("PERM.III.2.RELEASE", "III.2", "RELEASE", "Phát hành — Phát hành ngay / bổ sung người nhận", "DOCSET"),
		q("PERM.III.2.SCHEDULE_RELEASE", "III.2", "SCHEDULE_RELEASE", "Phát hành — Hẹn giờ phát hành", "DOCSET"),
		q("PERM.III.2.CANCEL_SCHEDULE", "III.2", "CANCEL_SCHEDULE", "Phát hành — Huỷ hẹn giờ phát hành", "DOCSET"),
		q("PERM.III.2.REVOKE_RELEASE", "III.2", "REVOKE_RELEASE", "Phát hành — Huỷ hiệu lực hồ sơ đã phát hành", "DOCSET"),
		q("PERM.III.3.VIEW", "III.3", "VIEW", "Hồ sơ được phát hành cho tôi — Xem / Tra cứu", "DOCSET"),
		q("PERM.III.3.ACK_RECEIPT", "III.3", "ACK_RECEIPT", "Hồ sơ được phát hành cho tôi — Xác nhận đã nhận", "DOCSET"),
		q("PERM.III.4.VIEW", "III.4", "VIEW", "Sổ phát hành — Xem / Tra cứu", "DOCSET"),
		q("PERM.III.4.EXPORT_EXCEL", "III.4", "EXPORT_EXCEL", "Sổ phát hành — Xuất Excel / Export", "DOCSET"),
		q("PERM.III.4.PRINT", "III.4", "PRINT", "Sổ phát hành — In phiếu phát hành", "DOCSET"),
		q("PERM.III.4.REMIND", "III.4", "REMIND", "Sổ phát hành — Nhắc người nhận chưa xác nhận", "DOCSET"),
	}
}

// DangKyHTTP nối route của module (pdp lấy từ module phân quyền).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.svc, pdp)
	mux.HandleFunc("POST /bo-ho-so/{id}/kiem-dieu-kien-phat-hanh", h.KiemDieuKien)
	mux.HandleFunc("POST /bo-ho-so/{id}/phat-hanh", h.PhatHanh)
	mux.HandleFunc("POST /bo-ho-so/{id}/hen-phat-hanh", h.HenPhatHanh)
	mux.HandleFunc("POST /phat-hanh/{id}/huy-hen", h.HuyHen)
	mux.HandleFunc("POST /phat-hanh/{id}/huy-hieu-luc", h.HuyHieuLuc)
	mux.HandleFunc("POST /phat-hanh/{id}/xac-nhan", h.XacNhanDaNhan)
	mux.HandleFunc("POST /phat-hanh/{id}/xac-nhan-nhan", h.XacNhanDaNhan)
	mux.HandleFunc("POST /phat-hanh/cho-toi/tra-cuu", h.PhatHanhChoToi)
	mux.HandleFunc("POST /phat-hanh/tra-cuu", h.TraSoPhatHanh)
	mux.HandleFunc("POST /phat-hanh/xuat", h.XuatSoPhatHanh)
}

// DichVu trả service nội bộ (phục vụ kiểm thử tích hợp cùng gói kiểm thử).
func (m *Module) DichVu() *application.Service { return m.svc }
