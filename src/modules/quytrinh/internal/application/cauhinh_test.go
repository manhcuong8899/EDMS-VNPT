package application

import (
	"context"
	"testing"

	"edms/src/modules/quytrinh/internal/domain"
)

// fakeCfgRepo là fake Repo cho test cấu hình (chỉ override phương thức cần).
type fakeCfgRepo struct {
	Repo
	tt      string // trạng thái định nghĩa
	suaBuoc bool
	xoaBuoc bool
	ganDuAn bool
	ganBo   bool
	nhanBan int64
}

func (r *fakeCfgRepo) TrangThaiDinhNghia(_ context.Context, _ int64) (string, error) {
	return r.tt, nil
}
func (r *fakeCfgRepo) SuaBuoc(_ context.Context, _ domain.Buoc) error { r.suaBuoc = true; return nil }
func (r *fakeCfgRepo) XoaBuoc(_ context.Context, _, _ int64) error    { r.xoaBuoc = true; return nil }
func (r *fakeCfgRepo) NhanBanDinhNghia(_ context.Context, _ int64, _ NhatKy) (int64, error) {
	return r.nhanBan, nil
}
func (r *fakeCfgRepo) GanQuyTrinhDuAn(_ context.Context, _, _ int64, _ NhatKy) error {
	r.ganDuAn = true
	return nil
}
func (r *fakeCfgRepo) GanQuyTrinhBo(_ context.Context, _, _ int64, _ NhatKy) error {
	r.ganBo = true
	return nil
}

func buocMau() domain.Buoc {
	return domain.Buoc{ID: 1, QuyTrinhID: 10, ThuTu: 1, Ten: "B", LoaiBuoc: domain.BuocCheck,
		CheDo: domain.CheDoAny, HanNgay: 3, KieuPhanGiai: domain.KieuUSER}
}

func TestSuaBuocChanKhiDaDung(t *testing.T) {
	// Định nghĩa ACTIVE (đã dùng) → sửa bước bị chặn (phải tạo phiên bản mới).
	repo := &fakeCfgRepo{tt: domain.QTActive}
	s := New(repo, &fakeOrg{}, nil)
	if err := s.SuaBuoc(context.Background(), buocMau()); err == nil {
		t.Fatal("sửa bước của bản ACTIVE phải bị chặn")
	}
	if repo.suaBuoc {
		t.Fatal("không được gọi SuaBuoc khi đã dùng")
	}
}

func TestSuaBuocChoDraft(t *testing.T) {
	repo := &fakeCfgRepo{tt: domain.QTDraft}
	s := New(repo, &fakeOrg{}, nil)
	if err := s.SuaBuoc(context.Background(), buocMau()); err != nil {
		t.Fatal(err)
	}
	if !repo.suaBuoc {
		t.Fatal("phải gọi SuaBuoc cho bản DRAFT")
	}
}

func TestXoaBuocChanKhiDaDung(t *testing.T) {
	repo := &fakeCfgRepo{tt: domain.QTInactive}
	s := New(repo, &fakeOrg{}, nil)
	if err := s.XoaBuoc(context.Background(), 10, 1); err == nil {
		t.Fatal("xoá bước của bản INACTIVE phải bị chặn")
	}
	if repo.xoaBuoc {
		t.Fatal("không được gọi XoaBuoc khi đã dùng")
	}
}

func TestGanQuyTrinhChiKhiActive(t *testing.T) {
	// DRAFT → không gán được cho dự án.
	repo := &fakeCfgRepo{tt: domain.QTDraft}
	s := New(repo, &fakeOrg{}, nil)
	if err := s.GanQuyTrinhDuAn(context.Background(), 1, 10, NhatKy{}); err == nil {
		t.Fatal("gán quy trình DRAFT cho dự án phải bị chặn")
	}
	if repo.ganDuAn {
		t.Fatal("không được gán khi chưa ACTIVE")
	}
	// ACTIVE → gán được cho dự án và bộ.
	repo.tt = domain.QTActive
	if err := s.GanQuyTrinhDuAn(context.Background(), 1, 10, NhatKy{}); err != nil {
		t.Fatal(err)
	}
	if !repo.ganDuAn {
		t.Fatal("phải gán cho dự án khi ACTIVE")
	}
	if err := s.GanQuyTrinhBo(context.Background(), 2, 10, NhatKy{}); err != nil {
		t.Fatal(err)
	}
	if !repo.ganBo {
		t.Fatal("phải gán cho bộ khi ACTIVE")
	}
}
