package application

import (
	"context"
	"testing"

	"edms/src/modules/phanquyen/internal/domain"
	"edms/src/platform/danhtinh"
	"edms/src/shared/errs"
)

type ganRepoGia struct {
	gans  []domain.Gan
	perms map[int64]map[string]bool
}

func (r *ganRepoGia) GanHieuLucCuaNguoi(ctx context.Context, nguoiID int64) ([]domain.Gan, error) {
	return r.gans, nil
}
func (r *ganRepoGia) QuyenCuaVaiTro(ctx context.Context, ids []int64) (map[int64]map[string]bool, error) {
	return r.perms, nil
}

type orgGia struct{ dd map[int64]string }

func (o orgGia) DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := map[int64]string{}
	for _, id := range ids {
		if v, ok := o.dd[id]; ok {
			out[id] = v
		}
	}
	return out, nil
}

func ctxNguoi(id int64) context.Context {
	return danhtinh.Gan(context.Background(), &danhtinh.DanhTinh{NguoiDungID: id, TenDangNhap: "u"})
}

func int64p(v int64) *int64 { return &v }

func TestPDPChuaXacThuc(t *testing.T) {
	pdp := NewPDP(&ganRepoGia{}, orgGia{})
	if err := pdp.Authorize(context.Background(), "PERM.X", domain.ScopeRef{}); err == nil {
		t.Fatal("không có danh tính phải lỗi 401")
	}
}

func TestPDPThieuQuyenLop1(t *testing.T) {
	repo := &ganRepoGia{
		gans:  []domain.Gan{{VaiTroID: 1, ScopeType: domain.ScopeSystem}},
		perms: map[int64]map[string]bool{1: {"PERM.KHAC": true}},
	}
	pdp := NewPDP(repo, orgGia{})
	err := pdp.Authorize(ctxNguoi(1), "PERM.CAN", domain.ScopeRef{})
	var lm *errs.LoiMien
	if err == nil || !asLoi(err, &lm) || lm.MaLoi != errs.MaPDPDeny {
		t.Fatalf("thiếu quyền Lớp 1 phải PDP_DENY, nhận %v", err)
	}
}

func TestPDPSystemChoPhepMoiDoiTuong(t *testing.T) {
	repo := &ganRepoGia{
		gans:  []domain.Gan{{VaiTroID: 1, ScopeType: domain.ScopeSystem}},
		perms: map[int64]map[string]bool{1: {"PERM.VI.14.VIEW": true}},
	}
	pdp := NewPDP(repo, orgGia{})
	if err := pdp.Authorize(ctxNguoi(1), "PERM.VI.14.VIEW", domain.ScopeRef{ObjectType: "ORG", ObjectID: 99}); err != nil {
		t.Fatalf("SYSTEM phải cho phép, nhận %v", err)
	}
	f, err := pdp.BuildDataScopeFilter(ctxNguoi(1), "ORG")
	if err != nil || !f.AllowAll {
		t.Fatalf("SYSTEM → AllowAll, nhận %+v / %v", f, err)
	}
}

func TestPDPORGKeThuaChoVaTuChoi(t *testing.T) {
	// Người được cấp ORG nút id=5 (duong_dan "1.5"), kế thừa.
	repo := &ganRepoGia{
		gans:  []domain.Gan{{VaiTroID: 2, ScopeType: domain.ScopeOrg, ScopeID: int64p(5), KeThua: true}},
		perms: map[int64]map[string]bool{2: {"PERM.VI.14.VIEW": true}},
	}
	org := orgGia{dd: map[int64]string{
		5:  "1.5",   // nút được cấp
		9:  "1.5.9", // hậu duệ (trong phạm vi)
		20: "1.20",  // ngoài phạm vi
	}}
	pdp := NewPDP(repo, org)

	if err := pdp.Authorize(ctxNguoi(1), "PERM.VI.14.VIEW", domain.ScopeRef{ObjectType: "ORG", ObjectID: 9}); err != nil {
		t.Fatalf("nút hậu duệ phải được phép, nhận %v", err)
	}
	if err := pdp.Authorize(ctxNguoi(1), "PERM.VI.14.VIEW", domain.ScopeRef{ObjectType: "ORG", ObjectID: 20}); err == nil {
		t.Fatalf("nút ngoài nhánh phải bị từ chối")
	}

	f, err := pdp.BuildDataScopeFilter(ctxNguoi(1), "ORG")
	if err != nil {
		t.Fatal(err)
	}
	if f.AllowAll {
		t.Fatalf("không có SYSTEM thì không AllowAll")
	}
	// Mảnh phạm vi tham số hoá, nhánh kế thừa chứa "1.5".
	args0, ok := f.Args[0].([]string)
	if !ok || len(args0) != 1 || args0[0] != "1.5" {
		t.Fatalf("nhánh kế thừa phải chứa 1.5, nhận %#v", f.Args[0])
	}
}

func TestPDPORGKhongKeThuaChiDungNut(t *testing.T) {
	repo := &ganRepoGia{
		gans:  []domain.Gan{{VaiTroID: 2, ScopeType: domain.ScopeOrg, ScopeID: int64p(5), KeThua: false}},
		perms: map[int64]map[string]bool{2: {"PERM.VI.14.VIEW": true}},
	}
	org := orgGia{dd: map[int64]string{5: "1.5", 9: "1.5.9"}}
	pdp := NewPDP(repo, org)
	// Không kế thừa: đúng nút 5 cho phép, hậu duệ 9 từ chối.
	if err := pdp.Authorize(ctxNguoi(1), "PERM.VI.14.VIEW", domain.ScopeRef{ObjectType: "ORG", ObjectID: 5}); err != nil {
		t.Fatalf("đúng nút phải cho phép, nhận %v", err)
	}
	if err := pdp.Authorize(ctxNguoi(1), "PERM.VI.14.VIEW", domain.ScopeRef{ObjectType: "ORG", ObjectID: 9}); err == nil {
		t.Fatalf("không kế thừa thì hậu duệ phải bị từ chối")
	}
}

func TestPDPCan(t *testing.T) {
	repo := &ganRepoGia{
		gans:  []domain.Gan{{VaiTroID: 1, ScopeType: domain.ScopeOrg, ScopeID: int64p(5)}},
		perms: map[int64]map[string]bool{1: {"PERM.A": true}},
	}
	pdp := NewPDP(repo, orgGia{})
	if !pdp.Can(ctxNguoi(1), "PERM.A") {
		t.Fatal("Can phải true cho quyền đã cấp")
	}
	if pdp.Can(ctxNguoi(1), "PERM.B") {
		t.Fatal("Can phải false cho quyền chưa cấp")
	}
}

func asLoi(err error, target **errs.LoiMien) bool {
	lm, ok := err.(*errs.LoiMien)
	if ok {
		*target = lm
	}
	return ok
}
