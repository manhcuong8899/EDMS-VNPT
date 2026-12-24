// Package tochuc là GÓI API CÔNG KHAI của module tổ chức (SD-02 §1).
// Phơi Module lắp sẵn + adapter phụ thuộc cho phân quyền/quy trình.
package tochuc

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/tochuc/internal/application"
	"edms/src/modules/tochuc/internal/infrastructure"
	"edms/src/modules/tochuc/internal/presentation"
)

// Module lắp ráp nội bộ module tổ chức và phơi cổng công khai.
type Module struct {
	svc  *application.Service
	repo *infrastructure.OrgRepo
}

// Moi lắp ráp module tổ chức (constructor injection — DEV-01 §3).
func Moi(pool *pgxpool.Pool) *Module {
	repo := infrastructure.NewOrgRepo(pool)
	return &Module{svc: application.New(repo), repo: repo}
}

// DichVu trả service nội bộ (phục vụ kiểm thử tích hợp cùng gói kiểm thử).
func (m *Module) DichVu() *application.Service { return m.svc }

// DuongDanCacNut trả đường dẫn ltree (chuỗi) theo id nút — thoả phanquyen.PhanGiaiToChuc.
// Kiểu trung lập (string) để không rò domain tochuc sang phân quyền.
func (m *Module) DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]string, error) {
	mp, err := m.svc.DuongDanCacNut(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[int64]string, len(mp))
	for k, v := range mp {
		out[k] = string(v)
	}
	return out, nil
}

// NguoiTheoViTri phân giải danh sách người thực hiện theo tổ chức (UC-ORG-01) cho máy quy
// trình. Chữ ký dùng kiểu cơ bản (string/*int64) để module quy trình thoả cấu trúc interface
// mà KHÔNG phụ thuộc kiểu nội bộ của tổ chức (mirror DuongDanCacNut). Chỉ 3 kiểu tổ chức;
// ROLE/USER do máy quy trình tự phân giải (buoc_quy_trinh gắn vai_tro_du_an/nguoi_dung).
func (m *Module) NguoiTheoViTri(ctx context.Context, kieu string, chucDanhID, donViID, nguoiTrinhID, duAnDonViID *int64, loaiViTri string) ([]int64, error) {
	return m.svc.NguoiTheoViTri(ctx, application.PhanGiaiYC{
		Kieu:         application.KieuPhanGiai(kieu),
		ChucDanhID:   chucDanhID,
		DonViID:      donViID,
		NguoiTrinhID: nguoiTrinhID,
		LoaiViTri:    loaiViTri,
		DuAnDonViID:  duAnDonViID,
	})
}

// QuyenCuaModule khai báo quyền của module (REQ-09) — thoả phanquyen.KhaiBaoQuyen.
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(tt, mo, loai string) phanquyen.MoTaQuyen {
		return phanquyen.MoTaQuyen{
			Ma: "PERM.VI.14." + tt, PhanHe: "VI", Nhom: "VI.14",
			ThaoTac: tt, MoTa: mo, Module: "tochuc", LoaiDoiTuong: loai,
		}
	}
	return []phanquyen.MoTaQuyen{
		q("VIEW", "Cơ cấu tổ chức — Xem / Tra cứu", "ORG"),
		q("CREATE", "Cơ cấu tổ chức — Thêm / Tạo mới", "ORG"),
		q("UPDATE", "Cơ cấu tổ chức — Sửa / Cập nhật / Cấu hình", "ORG"),
		q("TOGGLE_ACTIVE", "Cơ cấu tổ chức — Kích hoạt / Ngừng sử dụng", "ORG"),
		q("DELETE", "Cơ cấu tổ chức — Xoá / Gỡ", "ORG"),
		q("IMPORT_EXCEL", "Cơ cấu tổ chức — Nhập Excel", "ORG"),
		q("EXPORT_EXCEL", "Cơ cấu tổ chức — Xuất Excel", "ORG"),
	}
}

// DangKyHTTP đăng ký endpoint của module vào mux (pdp lấy từ module phân quyền).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.svc, pdp, m.repo)
	mux.HandleFunc("GET /api/to-chuc/cay", h.Cay)
	mux.HandleFunc("GET /api/to-chuc/xuat", h.Xuat)
	mux.HandleFunc("GET /api/to-chuc/mau", h.Mau)
	mux.HandleFunc("POST /api/to-chuc/nhap", h.Nhap)
	// CRUD trực tiếp cây tổ chức (VI.14.02/03/04).
	mux.HandleFunc("POST /api/to-chuc", h.Tao)
	mux.HandleFunc("PUT /api/to-chuc/{id}", h.Sua)
	mux.HandleFunc("POST /api/to-chuc/{id}/di-chuyen", h.DiChuyen)
	mux.HandleFunc("POST /api/to-chuc/{id}/ngung", h.Ngung)
}
