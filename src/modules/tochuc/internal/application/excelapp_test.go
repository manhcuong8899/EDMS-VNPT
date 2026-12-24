package application

import (
	"context"
	"testing"
)

type fakeDV struct {
	maTon   map[string]bool
	ma2id   map[string]int64
	loai    map[string]int64
	inScope map[int64]bool
	daGhi   []DonViGhi
}

func (f *fakeDV) MaTonTai(_ context.Context, ma string) (bool, error) { return f.maTon[ma], nil }
func (f *fakeDV) IDTheoMa(_ context.Context, ma string) (int64, bool, error) {
	id, ok := f.ma2id[ma]
	return id, ok, nil
}
func (f *fakeDV) LoaiCapIDTheoMa(_ context.Context, ma string) (int64, bool, error) {
	id, ok := f.loai[ma]
	return id, ok, nil
}
func (f *fakeDV) NutTrongPhamVi(_ context.Context, id int64, _ string, _ []any) (bool, error) {
	return f.inScope[id], nil
}
func (f *fakeDV) ChenNhieu(_ context.Context, rows []DonViGhi) (int, error) {
	f.daGhi = append(f.daGhi, rows...)
	return len(rows), nil
}

func mauDV() *fakeDV {
	return &fakeDV{
		maTon:   map[string]bool{"DV_CU": true},
		ma2id:   map[string]int64{"CHA_OK": 100, "CHA_NGOAI": 200},
		loai:    map[string]int64{"CAP1": 1},
		inScope: map[int64]bool{100: true, 200: false},
	}
}

func TestNhapDonViValidate(t *testing.T) {
	s := &Service{}
	repo := mauDV()
	rows := []DongDonViNhap{
		{SoDong: 2, Ma: "A", Ten: "Đơn vị A", MaLoaiCap: "CAP1", MaCha: "CHA_OK"}, // hợp lệ
		{SoDong: 3, Ma: "", Ten: "x", MaLoaiCap: "CAP1", MaCha: "CHA_OK"},         // thiếu mã
		{SoDong: 4, Ma: "DV_CU", Ten: "x", MaLoaiCap: "CAP1", MaCha: "CHA_OK"},    // mã đã tồn tại
		{SoDong: 5, Ma: "B", Ten: "x", MaLoaiCap: "SAI", MaCha: "CHA_OK"},         // loại cấp sai
		{SoDong: 6, Ma: "C", Ten: "x", MaLoaiCap: "CAP1", MaCha: "KHONG_CO"},      // cha không tồn tại
		{SoDong: 7, Ma: "D", Ten: "x", MaLoaiCap: "CAP1", MaCha: "CHA_NGOAI"},     // cha ngoài phạm vi
		{SoDong: 8, Ma: "E", Ten: "x", MaLoaiCap: "CAP1", MaCha: ""},              // gốc nhưng không AllowAll
	}
	pv := PhamViORG{AllowAll: false}
	kq, err := s.NhapDonVi(context.Background(), repo, rows, pv, true)
	if err != nil {
		t.Fatal(err)
	}
	if kq.HopLe != 1 {
		t.Fatalf("muốn 1 hợp lệ, nhận %d", kq.HopLe)
	}
	if len(kq.Loi) != 6 {
		t.Fatalf("muốn 6 lỗi, nhận %d (%+v)", len(kq.Loi), kq.Loi)
	}
	if len(repo.daGhi) != 0 {
		t.Fatal("dry-run không được ghi")
	}
}

func TestNhapDonViGhiThat(t *testing.T) {
	s := &Service{}
	repo := mauDV()
	rows := []DongDonViNhap{
		{SoDong: 2, Ma: "A", Ten: "A", MaLoaiCap: "CAP1", MaCha: "CHA_OK"},
		{SoDong: 3, Ma: "B", Ten: "B", MaLoaiCap: "CAP1", MaCha: "CHA_OK"},
	}
	kq, err := s.NhapDonVi(context.Background(), repo, rows, PhamViORG{AllowAll: false}, false)
	if err != nil {
		t.Fatal(err)
	}
	if kq.DaGhi != 2 || len(repo.daGhi) != 2 {
		t.Fatalf("muốn ghi 2, nhận %d", kq.DaGhi)
	}
	if repo.daGhi[0].ChaID == nil || *repo.daGhi[0].ChaID != 100 {
		t.Fatalf("phân giải cha sai: %+v", repo.daGhi[0])
	}
}

func TestNhapDonViGocAllowAll(t *testing.T) {
	s := &Service{}
	repo := mauDV()
	rows := []DongDonViNhap{{SoDong: 2, Ma: "ROOT", Ten: "Gốc", MaLoaiCap: "CAP1", MaCha: ""}}
	kq, err := s.NhapDonVi(context.Background(), repo, rows, PhamViORG{AllowAll: true}, false)
	if err != nil {
		t.Fatal(err)
	}
	if kq.DaGhi != 1 {
		t.Fatalf("AllowAll được tạo gốc, muốn ghi 1 nhận %d (%+v)", kq.DaGhi, kq.Loi)
	}
}
