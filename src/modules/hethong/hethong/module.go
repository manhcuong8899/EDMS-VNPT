// Package hethong là GÓI API CÔNG KHAI của module quản trị hệ thống (SD-02 §4):
// tham số, danh mục dùng chung, quản trị vai trò/phân quyền (uỷ PDP/registry), xem nhật
// ký + kiểm toàn vẹn chuỗi băm + neo. Tự khai báo quyền qua PermissionRegistry.
package hethong

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hethong/internal/application"
	"edms/src/modules/hethong/internal/infrastructure"
	"edms/src/modules/hethong/internal/presentation"
	"edms/src/modules/phanquyen/phanquyen"
)

// Module lắp ráp nội bộ quản trị hệ thống và phơi cổng công khai.
type Module struct {
	param   *application.ParamService
	catalog *application.CatalogService
	role    *application.RoleAdmin
	audit   *application.AuditService
	laDev   bool
}

// Moi lắp ráp module hệ thống (constructor injection — DEV-01 §3).
func Moi(pool *pgxpool.Pool, laDev bool) *Module {
	return &Module{
		param:   application.NewParam(infrastructure.NewThamSoRepo(pool)),
		catalog: application.NewCatalog(infrastructure.NewDanhMucRepo(pool)),
		role:    application.NewRoleAdmin(infrastructure.NewVaiTroRepo(pool)),
		audit:   application.NewAudit(infrastructure.NewNhatKyRepo(pool), infrastructure.NewChuoiBam(pool)),
		laDev:   laDev,
	}
}

// QuyenCuaModule khai báo quyền của module (REQ-09) — sở hữu VII.3 (vai trò/phân quyền),
// VII.4 (nhật ký), VII.5 (tham số/phiên). Enforcement VI.8 (danh mục) dùng quyền đã seed.
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(ma, nhom, tt, mo string) phanquyen.MoTaQuyen {
		return phanquyen.MoTaQuyen{Ma: ma, PhanHe: "VII", Nhom: nhom, ThaoTac: tt, MoTa: mo, Module: "hethong"}
	}
	return []phanquyen.MoTaQuyen{
		q("PERM.VII.3.VIEW", "VII.3", "VIEW", "Vai trò và phân quyền — Xem / Tra cứu"),
		q("PERM.VII.3.CREATE", "VII.3", "CREATE", "Vai trò và phân quyền — Thêm / Tạo mới"),
		q("PERM.VII.3.UPDATE", "VII.3", "UPDATE", "Vai trò và phân quyền — Sửa / Cập nhật"),
		q("PERM.VII.3.TOGGLE_ACTIVE", "VII.3", "TOGGLE_ACTIVE", "Vai trò và phân quyền — Kích hoạt / Ngừng"),
		q("PERM.VII.3.DELETE", "VII.3", "DELETE", "Vai trò và phân quyền — Xoá / Gỡ"),
		q("PERM.VII.3.EDIT_MATRIX", "VII.3", "EDIT_MATRIX", "Vai trò và phân quyền — Sửa ma trận quyền"),
		q("PERM.VII.3.ASSIGN_ROLE", "VII.3", "ASSIGN_ROLE", "Vai trò và phân quyền — Gán vai trò / phạm vi"),
		q("PERM.VII.3.REVOKE_ROLE", "VII.3", "REVOKE_ROLE", "Vai trò và phân quyền — Thu hồi vai trò / phạm vi"),
		q("PERM.VII.3.EXPORT_EXCEL", "VII.3", "EXPORT_EXCEL", "Vai trò và phân quyền — Xuất Excel"),
		q("PERM.VII.4.VIEW", "VII.4", "VIEW", "Nhật ký — Xem / Tra cứu"),
		q("PERM.VII.4.EXPORT_EXCEL", "VII.4", "EXPORT_EXCEL", "Nhật ký — Xuất Excel"),
		q("PERM.VII.4.RETRY", "VII.4", "RETRY", "Nhật ký — Chạy lại tác vụ"),
		q("PERM.VII.5.VIEW", "VII.5", "VIEW", "Tham số, mẫu thông báo, phiên đăng nhập — Xem / Tra cứu"),
		q("PERM.VII.5.UPDATE", "VII.5", "UPDATE", "Tham số, mẫu thông báo, phiên đăng nhập — Sửa / Cập nhật"),
		q("PERM.VII.5.DOWNLOAD", "VII.5", "DOWNLOAD", "Tham số, mẫu thông báo, phiên đăng nhập — Tải tệp xuống"),
		q("PERM.VII.5.RESET_DEFAULT", "VII.5", "RESET_DEFAULT", "Tham số — Khôi phục mặc định"),
		q("PERM.VII.5.TEST", "VII.5", "TEST", "Tham số — Chạy thử"),
	}
}

// DangKyHTTP đăng ký endpoint quản trị hệ thống vào mux (pdp lấy từ module phân quyền).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.param, m.catalog, m.role, m.audit, pdp, m.laDev)

	// Tham số (VII.5).
	mux.HandleFunc("POST /tham-so/tra-cuu", h.TraCuuThamSo)
	mux.HandleFunc("PUT /tham-so/{khoa}", h.CapNhatThamSo)

	// Danh mục dùng chung (danh_muc).
	mux.HandleFunc("POST /danh-muc/tra-cuu", h.TraCuuDanhMuc)
	mux.HandleFunc("POST /danh-muc", h.TaoDanhMuc)
	mux.HandleFunc("PUT /danh-muc/{id}", h.SuaDanhMuc)
	mux.HandleFunc("DELETE /danh-muc/{id}", h.XoaDanhMuc)

	// Vai trò & quyền (VII.3 / VII.8).
	mux.HandleFunc("POST /vai-tro/tra-cuu", h.TraCuuVaiTro)
	mux.HandleFunc("POST /vai-tro", h.TaoVaiTro)
	mux.HandleFunc("GET /vai-tro/{id}", h.XemVaiTro)
	mux.HandleFunc("PUT /vai-tro/{id}", h.SuaVaiTro)
	mux.HandleFunc("DELETE /vai-tro/{id}", h.XoaVaiTro)
	mux.HandleFunc("PUT /vai-tro/{id}/quyen", h.DatQuyenVaiTro)
	mux.HandleFunc("GET /quyen", h.DanhMucQuyen)

	// Gán vai trò theo phạm vi (Lớp 2).
	mux.HandleFunc("POST /gan-vai-tro", h.GanVaiTro)
	mux.HandleFunc("DELETE /gan-vai-tro/{id}", h.ThuVaiTro)
	mux.HandleFunc("GET /nguoi-dung/{id}/quyen-hieu-luc", h.QuyenHieuLuc)

	// Nhật ký (VII.4).
	mux.HandleFunc("POST /nhat-ky/thao-tac/tra-cuu", h.TraCuuNhatKyThaoTac)
	mux.HandleFunc("POST /nhat-ky/truy-cap/tra-cuu", h.TraCuuNhatKyTruyCap)
	mux.HandleFunc("POST /nhat-ky/kiem-toan-ven", h.KiemToanVen)
	mux.HandleFunc("POST /nhat-ky/tac-vu-nen/tra-cuu", h.TraCuuTacVu)
	mux.HandleFunc("POST /nhat-ky/tac-vu-nen/{id}/chay-lai", h.ChayLaiTacVu)
	mux.HandleFunc("POST /nhat-ky/neo", h.NeoNhatKy)
}
