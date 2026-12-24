package application

import (
	"context"
	"testing"
	"time"

	"edms/src/modules/binhluan/internal/domain"
	"edms/src/platform/sse"
)

type fakeRepo struct {
	Repo
	themRa domain.BinhLuan
	nhom   []int64
}

func (r *fakeRepo) Them(_ context.Context, in ThemBinhLuanInput) (domain.BinhLuan, error) {
	bl := r.themRa
	bl.TaiLieuID = in.TaiLieuID
	bl.PhamVi = in.PhamVi
	bl.NguoiTaoID = in.NguoiTaoID
	if bl.ID == 0 {
		bl.ID = 1
	}
	return bl, nil
}
func (r *fakeRepo) NhomNhin(_ context.Context, _ int64) ([]int64, error) { return r.nhom, nil }

func nhan(t *testing.T, ch <-chan sse.SuKien) bool {
	t.Helper()
	select {
	case <-ch:
		return true
	case <-time.After(300 * time.Millisecond):
		return false
	}
}

// TestPhatBinhLuanLocPhamViINTERNAL: bình luận INTERNAL chỉ tới phiên nội bộ, không tới đối tác.
func TestPhatBinhLuanLocPhamViINTERNAL(t *testing.T) {
	hub := sse.HubMoi()
	s := New(&fakeRepo{}, hub, nil)
	const doc = int64(42)

	// Phiên nội bộ (uid=10) đăng ký all+internal+u:10; phiên đối tác (uid=20) chỉ all+u:20.
	chNoiBo, huy1 := hub.DangKyNhieu(s.KenhCuaPhien(doc, 10, true)...)
	defer huy1()
	chDoiTac, huy2 := hub.DangKyNhieu(s.KenhCuaPhien(doc, 20, false)...)
	defer huy2()

	_, err := s.ThemBinhLuan(context.Background(), ThemBinhLuanInput{
		TaiLieuID: doc, PhienBanID: 1, Loai: domain.LoaiText, NoiDung: "mật",
		PhamVi: domain.PhamViInternal, NguoiTaoID: 99,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !nhan(t, chNoiBo) {
		t.Fatal("phiên nội bộ PHẢI nhận bình luận INTERNAL")
	}
	if nhan(t, chDoiTac) {
		t.Fatal("phiên đối tác KHÔNG được nhận bình luận INTERNAL")
	}
}

// TestPhatBinhLuanLocPhamViGROUP: chỉ người trong nhóm nhìn (+ người tạo) nhận.
func TestPhatBinhLuanLocPhamViGROUP(t *testing.T) {
	hub := sse.HubMoi()
	s := New(&fakeRepo{}, hub, nil)
	const doc = int64(7)

	chTrong, h1 := hub.DangKyNhieu(s.KenhCuaPhien(doc, 10, true)...) // trong nhóm
	defer h1()
	chNgoai, h2 := hub.DangKyNhieu(s.KenhCuaPhien(doc, 30, true)...) // ngoài nhóm (dù nội bộ)
	defer h2()

	_, err := s.ThemBinhLuan(context.Background(), ThemBinhLuanInput{
		TaiLieuID: doc, PhienBanID: 1, Loai: domain.LoaiText, NoiDung: "nhóm",
		PhamVi: domain.PhamViGroup, NhomNhin: []int64{10}, NguoiTaoID: 99,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !nhan(t, chTrong) {
		t.Fatal("người trong nhóm PHẢI nhận bình luận GROUP")
	}
	if nhan(t, chNgoai) {
		t.Fatal("người ngoài nhóm KHÔNG được nhận bình luận GROUP")
	}
}

// TestPhatBinhLuanALL: mọi phiên đang xem đều nhận.
func TestPhatBinhLuanALL(t *testing.T) {
	hub := sse.HubMoi()
	s := New(&fakeRepo{}, hub, nil)
	const doc = int64(5)
	ch, huy := hub.DangKyNhieu(s.KenhCuaPhien(doc, 20, false)...)
	defer huy()
	if _, err := s.ThemBinhLuan(context.Background(), ThemBinhLuanInput{
		TaiLieuID: doc, PhienBanID: 1, Loai: domain.LoaiText, NoiDung: "công khai",
		PhamVi: domain.PhamViAll, NguoiTaoID: 99,
	}); err != nil {
		t.Fatal(err)
	}
	if !nhan(t, ch) {
		t.Fatal("phiên có quyền xem PHẢI nhận bình luận ALL")
	}
}
