package application

import (
	"context"

	"edms/src/modules/phanquyen/internal/domain"
)

// Registry gom khai báo quyền từ các module rồi đồng bộ vào CSDL (REQ-09).
type Registry struct {
	repo  QuyenRepository
	nguon []KhaiBaoQuyen
}

// NewRegistry tạo registry.
func NewRegistry(repo QuyenRepository) *Registry { return &Registry{repo: repo} }

// DangKy thêm một nguồn khai báo quyền (gọi lúc bootstrap).
func (r *Registry) DangKy(nguon KhaiBaoQuyen) { r.nguon = append(r.nguon, nguon) }

// DongBo đồng bộ danh mục quyền: thêm/cập nhật quyền đang khai báo, đánh dấu
// con_khai_bao=false cho quyền đã gỡ (không xoá). Trả (them, goBo).
func (r *Registry) DongBo(ctx context.Context) (int, int, error) {
	var tatCa []domain.MoTaQuyen
	moduleSet := map[string]struct{}{}
	giuSet := map[string]struct{}{}
	for _, n := range r.nguon {
		for _, q := range n.QuyenCuaModule() {
			tatCa = append(tatCa, q)
			if q.Module != "" {
				moduleSet[q.Module] = struct{}{}
			}
			giuSet[q.Ma] = struct{}{}
		}
	}
	them, err := r.repo.Upsert(ctx, tatCa)
	if err != nil {
		return 0, 0, err
	}
	goBo, err := r.repo.DanhDauGoBo(ctx, khoaDanhSach(moduleSet), khoaDanhSach(giuSet))
	if err != nil {
		return them, 0, err
	}
	return them, goBo, nil
}

// DanhMuc trả danh mục quyền (phục vụ màn hình cấp/thu quyền VII.3).
func (r *Registry) DanhMuc(ctx context.Context) ([]domain.MoTaQuyen, error) {
	return r.repo.DanhMuc(ctx)
}

func khoaDanhSach(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
