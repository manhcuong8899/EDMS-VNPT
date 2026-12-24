package application

import (
	"context"
	"testing"

	"edms/src/modules/tochuc/internal/domain"
)

// repoGia là fake OrgRepository cho unit test (không cần CSDL).
type repoGia struct {
	duongDan     map[int64]domain.Ltree
	nguoiNut     map[int64][]int64
	maTon        bool
	loaiCapThieu bool
	ngoaiPV      map[int64]bool // id → true nếu NGOÀI phạm vi
	rangBuoc     bool
	taoGhi       *DonViGhiMoi
	capNhat      bool
	diChuyen     bool
	active       *bool
}

func (r *repoGia) TimNut(ctx context.Context, id int64) (*domain.DonViToChuc, error) {
	if dd, ok := r.duongDan[id]; ok {
		return &domain.DonViToChuc{ID: id, DuongDan: dd}, nil
	}
	return nil, nil
}
func (r *repoGia) TimCon(ctx context.Context, chaID int64) ([]domain.DonViToChuc, error) {
	return nil, nil
}
func (r *repoGia) DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]domain.Ltree, error) {
	out := map[int64]domain.Ltree{}
	for _, id := range ids {
		if dd, ok := r.duongDan[id]; ok {
			out[id] = dd
		}
	}
	return out, nil
}
func (r *repoGia) TraCuuNhanh(ctx context.Context, where, order string, args []any) ([]domain.DonViToChuc, error) {
	return nil, nil
}
func (r *repoGia) MembershipChinh(ctx context.Context, nguoiID int64) (*domain.ThanhVienDonVi, error) {
	return nil, nil
}
func (r *repoGia) NguoiTheoLoaiViTriTrenNhanh(ctx context.Context, dd domain.Ltree, loai string) ([]int64, error) {
	return nil, nil
}
func (r *repoGia) NguoiTaiNut(ctx context.Context, donViID int64, chucDanhID *int64) ([]int64, error) {
	return r.nguoiNut[donViID], nil
}

// ---- CRUD stubs (cây tổ chức) ----
func (r *repoGia) MaTonTai(ctx context.Context, ma string) (bool, error) { return r.maTon, nil }
func (r *repoGia) MaTonTaiTruID(ctx context.Context, ma string, truID int64) (bool, error) {
	return r.maTon, nil
}
func (r *repoGia) LoaiCapTonTai(ctx context.Context, loaiCapID int64) (bool, error) {
	if r.loaiCapThieu {
		return false, nil
	}
	return true, nil
}
func (r *repoGia) NutTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	if r.ngoaiPV == nil {
		return true, nil
	}
	return !r.ngoaiPV[id], nil
}
func (r *repoGia) TaoNut(ctx context.Context, g DonViGhiMoi, nk NhatKy) (int64, error) {
	r.taoGhi = &g
	return 42, nil
}
func (r *repoGia) CapNhatNut(ctx context.Context, id int64, ten, ma string, loaiCapID int64, nk NhatKy) error {
	r.capNhat = true
	return nil
}
func (r *repoGia) DiChuyenNhanh(ctx context.Context, id, chaMoiID int64, dnNut, dnCha domain.Ltree, nk NhatKy) error {
	r.diChuyen = true
	return nil
}
func (r *repoGia) DoiActive(ctx context.Context, id int64, active bool, nk NhatKy) error {
	r.active = &active
	return nil
}
func (r *repoGia) CoRangBuoc(ctx context.Context, dd domain.Ltree) (bool, error) {
	return r.rangBuoc, nil
}

func TestNhanhHieuLucUnionVaKhongTrung(t *testing.T) {
	repo := &repoGia{duongDan: map[int64]domain.Ltree{
		10: "1.10",
		20: "1.10.20",
		30: "1.30",
	}}
	s := New(repo)
	// Union nhiều nút gốc → gộp các tiền tố, loại trùng.
	got, err := s.NhanhHieuLuc(context.Background(), []int64{10, 30, 10}, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("mong 2 tiền tố (loại trùng), nhận %d: %v", len(got), got)
	}
	set := map[domain.Ltree]bool{}
	for _, g := range got {
		set[g] = true
	}
	if !set["1.10"] || !set["1.30"] {
		t.Fatalf("thiếu nhánh mong đợi: %v", got)
	}
}

func TestNhanhHieuLucKeThuaTheoTienTo(t *testing.T) {
	// Kiểm bản chất kế thừa: nút con "1.10.20" là hậu duệ của nhánh gốc "1.10".
	repo := &repoGia{duongDan: map[int64]domain.Ltree{10: "1.10", 20: "1.10.20"}}
	s := New(repo)
	got, _ := s.NhanhHieuLuc(context.Background(), []int64{10}, true)
	if len(got) != 1 || got[0] != "1.10" {
		t.Fatalf("tiền tố nhánh sai: %v", got)
	}
	if !got[0].LaTienToCua("1.10.20") {
		t.Fatalf("tiền tố %q phải phủ hậu duệ 1.10.20", got[0])
	}
}

func TestNhanhHieuLucRong(t *testing.T) {
	s := New(&repoGia{})
	got, err := s.NhanhHieuLuc(context.Background(), nil, true)
	if err != nil || got != nil {
		t.Fatalf("tập nút gốc rỗng → kết quả rỗng, nhận %v / %v", got, err)
	}
}

func TestNguoiTheoViTriORGPosition(t *testing.T) {
	repo := &repoGia{nguoiNut: map[int64][]int64{5: {101, 102}}}
	s := New(repo)
	nut := int64(5)
	got, err := s.NguoiTheoViTri(context.Background(), PhanGiaiYC{Kieu: PhanGiaiORGPosition, DonViID: &nut})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("mong 2 người tại nút, nhận %v", got)
	}
}
