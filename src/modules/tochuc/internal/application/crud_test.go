package application

import (
	"context"
	"testing"

	"edms/src/modules/tochuc/internal/domain"
)

func pvAll() PhamViORG { return PhamViORG{AllowAll: true} }
func pvHep() PhamViORG { return PhamViORG{SQL: "true", Args: nil, AllowAll: false} }

func TestTaoDonViCoCha(t *testing.T) {
	repo := &repoGia{duongDan: map[int64]domain.Ltree{1: "1"}}
	s := New(repo)
	cha := int64(1)
	id, err := s.TaoDonVi(context.Background(), DonViGhiMoi{Ma: "A", Ten: "A", LoaiCapID: 1, ChaID: &cha}, pvHep(), NhatKy{})
	if err != nil {
		t.Fatal(err)
	}
	if id != 42 || repo.taoGhi == nil {
		t.Fatalf("mong tạo nút, nhận id=%d ghi=%v", id, repo.taoGhi)
	}
}

func TestTaoDonViGocThieuQuyen(t *testing.T) {
	// Không cha + không AllowAll → chặn tạo nút gốc.
	s := New(&repoGia{})
	_, err := s.TaoDonVi(context.Background(), DonViGhiMoi{Ma: "A", Ten: "A", LoaiCapID: 1}, pvHep(), NhatKy{})
	if err == nil {
		t.Fatal("tạo nút gốc không AllowAll phải bị từ chối")
	}
}

func TestTaoDonViGocAllowAll(t *testing.T) {
	repo := &repoGia{}
	s := New(repo)
	if _, err := s.TaoDonVi(context.Background(), DonViGhiMoi{Ma: "ROOT", Ten: "ROOT", LoaiCapID: 1}, pvAll(), NhatKy{}); err != nil {
		t.Fatalf("AllowAll được tạo gốc: %v", err)
	}
}

func TestTaoDonViMaTrung(t *testing.T) {
	s := New(&repoGia{maTon: true})
	cha := int64(1)
	if _, err := s.TaoDonVi(context.Background(), DonViGhiMoi{Ma: "A", Ten: "A", LoaiCapID: 1, ChaID: &cha}, pvAll(), NhatKy{}); err == nil {
		t.Fatal("mã trùng phải lỗi")
	}
}

func TestTaoDonViLoaiCapSai(t *testing.T) {
	s := New(&repoGia{loaiCapThieu: true})
	if _, err := s.TaoDonVi(context.Background(), DonViGhiMoi{Ma: "A", Ten: "A", LoaiCapID: 9}, pvAll(), NhatKy{}); err == nil {
		t.Fatal("loại cấp sai phải lỗi")
	}
}

func TestSuaDonViNgoaiPhamVi(t *testing.T) {
	repo := &repoGia{ngoaiPV: map[int64]bool{7: true}}
	s := New(repo)
	err := s.SuaDonVi(context.Background(), 7, "Ten", "MA", 1, pvHep(), NhatKy{})
	if err == nil {
		t.Fatal("sửa nút ngoài phạm vi phải bị từ chối (403)")
	}
	if repo.capNhat {
		t.Fatal("không được gọi CapNhatNut khi ngoài phạm vi")
	}
}

func TestDiChuyenChongVong(t *testing.T) {
	// node 5 path "1.5"; cha mới 9 path "1.5.9" là HẬU DUỆ của 5 → tạo vòng.
	repo := &repoGia{duongDan: map[int64]domain.Ltree{5: "1.5", 9: "1.5.9"}}
	s := New(repo)
	err := s.DiChuyenDonVi(context.Background(), 5, 9, pvHep(), NhatKy{})
	if err == nil {
		t.Fatal("chuyển vào hậu duệ phải bị từ chối (chống vòng)")
	}
	if repo.diChuyen {
		t.Fatal("không được gọi DiChuyenNhanh khi tạo vòng")
	}
}

func TestDiChuyenHopLe(t *testing.T) {
	// node 5 path "1.5"; cha mới 3 path "1.3" KHÔNG phải hậu duệ → hợp lệ.
	repo := &repoGia{duongDan: map[int64]domain.Ltree{5: "1.5", 3: "1.3"}}
	s := New(repo)
	if err := s.DiChuyenDonVi(context.Background(), 5, 3, pvHep(), NhatKy{}); err != nil {
		t.Fatalf("di chuyển hợp lệ: %v", err)
	}
	if !repo.diChuyen {
		t.Fatal("phải gọi DiChuyenNhanh")
	}
}

func TestNgungConRangBuoc(t *testing.T) {
	repo := &repoGia{duongDan: map[int64]domain.Ltree{5: "1.5"}, rangBuoc: true}
	s := New(repo)
	if err := s.DoiHieuLuc(context.Background(), 5, false, pvHep(), NhatKy{}); err == nil {
		t.Fatal("ngừng khi còn ràng buộc phải bị chặn")
	}
	if repo.active != nil {
		t.Fatal("không được đổi active khi còn ràng buộc")
	}
}

func TestNgungVaKhoiPhuc(t *testing.T) {
	repo := &repoGia{duongDan: map[int64]domain.Ltree{5: "1.5"}}
	s := New(repo)
	if err := s.DoiHieuLuc(context.Background(), 5, false, pvHep(), NhatKy{}); err != nil {
		t.Fatal(err)
	}
	if repo.active == nil || *repo.active != false {
		t.Fatalf("phải ngừng (active=false), nhận %v", repo.active)
	}
	// Khôi phục không kiểm ràng buộc dù rangBuoc=true.
	repo.rangBuoc = true
	if err := s.DoiHieuLuc(context.Background(), 5, true, pvHep(), NhatKy{}); err != nil {
		t.Fatalf("khôi phục: %v", err)
	}
	if *repo.active != true {
		t.Fatal("phải khôi phục active=true")
	}
}
