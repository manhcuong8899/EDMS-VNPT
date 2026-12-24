package application

import (
	"context"
	"testing"

	"edms/src/modules/quytrinh/internal/domain"
)

// ---- Fakes ----

type fakeOrg struct {
	ket map[string][]int64 // theo kieu
}

func (f *fakeOrg) NguoiTheoViTri(_ context.Context, kieu string, _, _, _, _ *int64, _ string) ([]int64, error) {
	return f.ket[kieu], nil
}

type fakeRepo struct {
	Repo
	active     *domain.DinhNghia
	buoc       []domain.Buoc
	cts        []domain.ChuyenTiep
	bo         *ThongTinBo
	roleNguoi  []int64
	loaiViTri  string
	khoiTaoGhi *KhoiTaoParams
}

func (r *fakeRepo) QuyTrinhApDung(_ context.Context, _ int64) (*domain.DinhNghia, error) {
	return r.active, nil
}
func (r *fakeRepo) ThongTinBo(_ context.Context, _ int64) (*ThongTinBo, error) { return r.bo, nil }
func (r *fakeRepo) BuocCua(_ context.Context, _ int64) ([]domain.Buoc, error)  { return r.buoc, nil }
func (r *fakeRepo) ChuyenTiepCua(_ context.Context, _ int64) ([]domain.ChuyenTiep, error) {
	return r.cts, nil
}
func (r *fakeRepo) NguoiTheoVaiTroDuAn(_ context.Context, _, _ int64) ([]int64, error) {
	return r.roleNguoi, nil
}
func (r *fakeRepo) LoaiViTriChucDanh(_ context.Context, _ int64) (string, error) {
	return r.loaiViTri, nil
}
func (r *fakeRepo) KhoiTao(_ context.Context, p KhoiTaoParams) (int64, error) {
	r.khoiTaoGhi = &p
	return 777, nil
}

func i64(v int64) *int64 { return &v }

// ---- Tests ----

func TestPhanGiaiNguoi5Kieu(t *testing.T) {
	org := &fakeOrg{ket: map[string][]int64{
		domain.KieuORGPosition:    {11},
		domain.KieuProjectOrg:     {22},
		domain.KieuRelToSubmitter: {33},
	}}
	repo := &fakeRepo{roleNguoi: []int64{44}, loaiViTri: "TRUONG_DON_VI"}
	s := New(repo, org, nil)
	nc := NguCanh{DuAnID: 1, DuAnDonViID: i64(9), NguoiTrinhID: 5}

	cases := []struct {
		ten  string
		b    domain.Buoc
		want int64
	}{
		{"USER", domain.Buoc{KieuPhanGiai: domain.KieuUSER, NguoiDungID: i64(99)}, 99},
		{"ROLE", domain.Buoc{KieuPhanGiai: domain.KieuROLE, VaiTroDuAnID: i64(1)}, 44},
		{"ORG_POSITION", domain.Buoc{KieuPhanGiai: domain.KieuORGPosition, DonViID: i64(3)}, 11},
		{"PROJECT_ORG", domain.Buoc{KieuPhanGiai: domain.KieuProjectOrg}, 22},
		{"REL_TO_SUBMITTER", domain.Buoc{KieuPhanGiai: domain.KieuRelToSubmitter, ChucDanhID: i64(7)}, 33},
	}
	for _, c := range cases {
		t.Run(c.ten, func(t *testing.T) {
			got, err := s.PhanGiaiNguoi(context.Background(), c.b, nc)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0] != c.want {
				t.Fatalf("%s: got %v want [%d]", c.ten, got, c.want)
			}
		})
	}
}

func TestNguoiThucHienTachBach(t *testing.T) {
	// Người trình = 5. ROLE phân giải ra {5,6} → loại 5, còn 6 (tách bạch CHECK).
	repo := &fakeRepo{roleNguoi: []int64{5, 6}}
	s := New(repo, &fakeOrg{}, nil)
	b := domain.Buoc{LoaiBuoc: domain.BuocCheck, CheDo: domain.CheDoAny, KieuPhanGiai: domain.KieuROLE, VaiTroDuAnID: i64(1)}
	got, err := s.nguoiThucHien(context.Background(), b, NguCanh{DuAnID: 1, NguoiTrinhID: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != 6 {
		t.Fatalf("tách bạch sai: %v", got)
	}

	// Phân giải chỉ ra người trình → rỗng → dùng người dự phòng.
	repo2 := &fakeRepo{roleNguoi: []int64{5}}
	s2 := New(repo2, &fakeOrg{}, nil)
	b2 := b
	b2.NguoiDuPhongID = i64(88)
	got2, err := s2.nguoiThucHien(context.Background(), b2, NguCanh{NguoiTrinhID: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(got2) != 1 || got2[0] != 88 {
		t.Fatalf("dự phòng sai: %v", got2)
	}

	// Không dự phòng → lỗi.
	repo3 := &fakeRepo{roleNguoi: []int64{5}}
	s3 := New(repo3, &fakeOrg{}, nil)
	if _, err := s3.nguoiThucHien(context.Background(), b, NguCanh{NguoiTrinhID: 5}); err == nil {
		t.Fatal("phải lỗi khi không phân giải được và không có dự phòng")
	}
}

func TestTrinhGhimPhienBan(t *testing.T) {
	b1 := int64(10)
	repo := &fakeRepo{
		active: &domain.DinhNghia{ID: 100, Ma: "QT-A", PhienBan: 1, TrangThai: domain.QTActive},
		bo:     &ThongTinBo{BoHoSoID: 1, DuAnID: 2, NguoiLapID: 5, TrangThai: domain.QTTrangThaiDraft, SoVongHienCo: 0},
		buoc:   []domain.Buoc{{ID: b1, ThuTu: 1, Ten: "Kiểm tra", LoaiBuoc: domain.BuocCheck, CheDo: domain.CheDoAny, KieuPhanGiai: domain.KieuUSER, NguoiDungID: i64(6)}},
		cts:    []domain.ChuyenTiep{{TuBuocID: nil, DenBuocID: &b1, KetQua: domain.BuocPass}},
	}
	s := New(repo, &fakeOrg{}, nil)
	id, err := s.Trinh(context.Background(), 1, "KIEM_TRA", []int64{1}, 5, "", "it")
	if err != nil {
		t.Fatal(err)
	}
	if id != 777 {
		t.Fatalf("theHienID = %d", id)
	}
	if repo.khoiTaoGhi == nil || repo.khoiTaoGhi.QuyTrinhID != 100 {
		t.Fatalf("phải GHIM phiên bản ACTIVE id=100, nhận %+v", repo.khoiTaoGhi)
	}
	if repo.khoiTaoGhi.Vong != 1 || len(repo.khoiTaoGhi.Assignees) != 1 || repo.khoiTaoGhi.Assignees[0] != 6 {
		t.Fatalf("khởi tạo sai: %+v", repo.khoiTaoGhi)
	}

	// "Sửa định nghĩa" → active mới id=200; bộ mới ghim 200 (thể hiện cũ không đổi vì
	// đã ghim lúc khởi tạo — ở đây kiểm giá trị ghim theo active hiện hành).
	repo.active = &domain.DinhNghia{ID: 200, Ma: "QT-A", PhienBan: 2, TrangThai: domain.QTActive}
	repo.bo = &ThongTinBo{BoHoSoID: 9, DuAnID: 2, NguoiLapID: 5, TrangThai: domain.QTTrangThaiDraft}
	if _, err := s.Trinh(context.Background(), 9, "", []int64{2}, 5, "", "it"); err != nil {
		t.Fatal(err)
	}
	if repo.khoiTaoGhi.QuyTrinhID != 200 {
		t.Fatalf("bộ mới phải ghim phiên bản mới 200, nhận %d", repo.khoiTaoGhi.QuyTrinhID)
	}
}

func TestTrinhThieuTuyenBatDau(t *testing.T) {
	repo := &fakeRepo{
		active: &domain.DinhNghia{ID: 100, TrangThai: domain.QTActive},
		bo:     &ThongTinBo{BoHoSoID: 1, DuAnID: 2, TrangThai: domain.QTTrangThaiDraft},
		buoc:   []domain.Buoc{{ID: 10, ThuTu: 1, LoaiBuoc: domain.BuocCheck, CheDo: domain.CheDoAny}},
		cts:    nil, // không có tuyến bắt đầu
	}
	s := New(repo, &fakeOrg{}, nil)
	if _, err := s.Trinh(context.Background(), 1, "", nil, 5, "", "it"); err == nil {
		t.Fatal("thiếu tuyến bắt đầu phải lỗi")
	}
}

func TestTrinhTrangThaiSai(t *testing.T) {
	repo := &fakeRepo{bo: &ThongTinBo{BoHoSoID: 1, TrangThai: "ISSUED"}}
	s := New(repo, &fakeOrg{}, nil)
	if _, err := s.Trinh(context.Background(), 1, "", nil, 5, "", "it"); err == nil {
		t.Fatal("trình bộ đã ISSUED phải bị từ chối")
	}
}
