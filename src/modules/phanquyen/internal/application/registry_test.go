package application

import (
	"context"
	"sort"
	"testing"

	"edms/src/modules/phanquyen/internal/domain"
)

// quyenRepoGia ghi lại lời gọi để khẳng định hành vi đồng bộ (không cần CSDL).
type quyenRepoGia struct {
	upsertDS   []domain.MoTaQuyen
	goBoModule []string
	goBoGiu    []string
}

func (r *quyenRepoGia) Upsert(ctx context.Context, ds []domain.MoTaQuyen) (int, error) {
	r.upsertDS = ds
	return len(ds), nil
}
func (r *quyenRepoGia) DanhDauGoBo(ctx context.Context, modules []string, giuMa []string) (int, error) {
	r.goBoModule = append([]string(nil), modules...)
	r.goBoGiu = append([]string(nil), giuMa...)
	sort.Strings(r.goBoModule)
	sort.Strings(r.goBoGiu)
	return 0, nil
}
func (r *quyenRepoGia) DanhMuc(ctx context.Context) ([]domain.MoTaQuyen, error) {
	return r.upsertDS, nil
}

type nguonGia struct{ ds []domain.MoTaQuyen }

func (n nguonGia) QuyenCuaModule() []domain.MoTaQuyen { return n.ds }

func TestDongBoGomQuyenVaModule(t *testing.T) {
	repo := &quyenRepoGia{}
	reg := NewRegistry(repo)
	reg.DangKy(nguonGia{ds: []domain.MoTaQuyen{
		{Ma: "PERM.A.1.VIEW", Module: "mod_a"},
		{Ma: "PERM.A.1.EDIT", Module: "mod_a"},
	}})
	reg.DangKy(nguonGia{ds: []domain.MoTaQuyen{
		{Ma: "PERM.B.1.VIEW", Module: "mod_b"},
	}})
	them, _, err := reg.DongBo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if them != 3 {
		t.Fatalf("mong thêm 3, nhận %d", them)
	}
	if len(repo.upsertDS) != 3 {
		t.Fatalf("Upsert phải nhận đủ 3 quyền")
	}
	// Module gỡ đánh dấu phải gồm đúng các module khai báo.
	if len(repo.goBoModule) != 2 || repo.goBoModule[0] != "mod_a" || repo.goBoModule[1] != "mod_b" {
		t.Fatalf("danh sách module sai: %v", repo.goBoModule)
	}
	// Danh sách GIỮ phải gồm mọi mã đang khai báo (để không gỡ nhầm).
	if len(repo.goBoGiu) != 3 {
		t.Fatalf("danh sách giữ phải gồm 3 mã, nhận %v", repo.goBoGiu)
	}
}
