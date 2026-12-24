package application

import (
	"context"
	"testing"

	"edms/src/modules/phanquyen/internal/domain"
)

// thuMucGia là bộ phân giải đường dẫn thư mục giả cho test.
type thuMucGia struct{ dd map[int64]string }

func (t thuMucGia) DuongDanThuMuc(_ context.Context, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	for _, id := range ids {
		if v, ok := t.dd[id]; ok {
			out[id] = v
		}
	}
	return out, nil
}

func chuaChuoi(xs []string, v string) bool {
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}

func TestDataScopeFilter_PROJECT(t *testing.T) {
	repo := &ganRepoGia{
		gans: []domain.Gan{
			{VaiTroID: 1, ScopeType: domain.ScopeProject, ScopeID: int64p(7)},
			{VaiTroID: 1, ScopeType: domain.ScopeProject, ScopeID: int64p(9)},
		},
		perms: map[int64]map[string]bool{1: {"PERM.I.1.VIEW": true}},
	}
	pdp := NewPDP(repo, orgGia{})
	f, err := pdp.BuildDataScopeFilter(ctxNguoi(1), domain.ScopeProject)
	if err != nil {
		t.Fatal(err)
	}
	if f.AllowAll {
		t.Fatal("không SYSTEM thì không AllowAll")
	}
	ids, ok := f.Args[0].([]int64)
	if !ok || len(ids) != 2 {
		t.Fatalf("PROJECT filter phải chứa 2 id dự án, nhận %#v", f.Args[0])
	}
}

func TestDataScopeFilter_FOLDER_DOC_LocDungNhanh(t *testing.T) {
	// Grant: PROJECT 7 + FOLDER 5 (kế thừa, path 1.5) + FOLDER 8 (đúng nút, path 2.8).
	repo := &ganRepoGia{
		gans: []domain.Gan{
			{VaiTroID: 1, ScopeType: domain.ScopeProject, ScopeID: int64p(7)},
			{VaiTroID: 1, ScopeType: domain.ScopeFolder, ScopeID: int64p(5), KeThua: true},
			{VaiTroID: 1, ScopeType: domain.ScopeFolder, ScopeID: int64p(8), KeThua: false},
		},
		perms: map[int64]map[string]bool{1: {"PERM.I.6.VIEW": true}},
	}
	tm := thuMucGia{dd: map[int64]string{5: "1.5", 8: "2.8"}}
	pdp := NewPDP(repo, orgGia{})
	pdp.DatPhanGiaiThuMuc(tm)

	// FOLDER filter: $1 dự án, $2 nhánh kế thừa, $3 đúng nút.
	f, err := pdp.BuildDataScopeFilter(ctxNguoi(1), domain.ScopeFolder)
	if err != nil {
		t.Fatal(err)
	}
	duAn := f.Args[0].([]int64)
	keThua := f.Args[1].([]string)
	dungNut := f.Args[2].([]string)
	if len(duAn) != 1 || duAn[0] != 7 {
		t.Fatalf("FOLDER filter dự án phải [7], nhận %#v", duAn)
	}
	if !chuaChuoi(keThua, "1.5") {
		t.Fatalf("nhánh kế thừa phải chứa 1.5, nhận %#v", keThua)
	}
	if !chuaChuoi(dungNut, "2.8") {
		t.Fatalf("đúng nút phải chứa 2.8, nhận %#v", dungNut)
	}

	// DOC filter dùng cùng bộ nhánh (tham chiếu bo_ho_so.du_an_id + thu_muc.duong_dan).
	fd, err := pdp.BuildDataScopeFilter(ctxNguoi(1), domain.ScopeDoc)
	if err != nil {
		t.Fatal(err)
	}
	if fd.Args[0].([]int64)[0] != 7 || !chuaChuoi(fd.Args[1].([]string), "1.5") {
		t.Fatalf("DOC filter phải gồm dự án 7 + nhánh 1.5, nhận %#v", fd.Args)
	}
}

func TestDataScopeFilter_FOLDER_KhongCoResolver_ChiDuaProject(t *testing.T) {
	// Chưa gắn PhanGiaiThuMuc → nhánh FOLDER rỗng (an toàn), chỉ dựa PROJECT.
	repo := &ganRepoGia{
		gans: []domain.Gan{
			{VaiTroID: 1, ScopeType: domain.ScopeFolder, ScopeID: int64p(5), KeThua: true},
		},
		perms: map[int64]map[string]bool{1: {"PERM.I.6.VIEW": true}},
	}
	pdp := NewPDP(repo, orgGia{})
	f, err := pdp.BuildDataScopeFilter(ctxNguoi(1), domain.ScopeFolder)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Args[1].([]string)) != 0 || len(f.Args[2].([]string)) != 0 {
		t.Fatalf("thiếu resolver thì nhánh FOLDER phải rỗng, nhận %#v", f.Args)
	}
}
