package application

import (
	"context"
	"testing"
)

// fakeTV giả lập ThanhVienRepo cho unit test (không chạm CSDL).
type fakeTV struct {
	nguoi  map[string]int64 // tên đăng nhập → id
	vaiTro map[string]int64 // mã vai trò → id
	daGhi  []ThanhVienGhi
}

func (f *fakeTV) NguoiDungIDTheoTen(_ context.Context, ten string) (int64, bool, error) {
	id, ok := f.nguoi[ten]
	return id, ok, nil
}
func (f *fakeTV) VaiTroDuAnIDTheoMa(_ context.Context, ma string) (int64, bool, error) {
	id, ok := f.vaiTro[ma]
	return id, ok, nil
}
func (f *fakeTV) ThemNhieu(_ context.Context, _ int64, rows []ThanhVienGhi) (int, error) {
	f.daGhi = append(f.daGhi, rows...)
	return len(rows), nil
}
func (f *fakeTV) LietKe(_ context.Context, _ int64) ([]ThanhVienRow, error) { return nil, nil }

func mauRepo() *fakeTV {
	return &fakeTV{
		nguoi:  map[string]int64{"an": 1, "binh": 2},
		vaiTro: map[string]int64{"QLDA": 10, "TV": 11},
	}
}

func TestNhapThanhVienDryRunBaoLoi(t *testing.T) {
	s := &Service{}
	tv := mauRepo()
	rows := []DongThanhVienNhap{
		{SoDong: 2, TenDangNhap: "an", VaiTroMa: "QLDA"},     // hợp lệ
		{SoDong: 3, TenDangNhap: "", VaiTroMa: "TV"},         // thiếu tên
		{SoDong: 4, TenDangNhap: "khong_co", VaiTroMa: "TV"}, // FK tài khoản sai
		{SoDong: 5, TenDangNhap: "binh", VaiTroMa: "XXX"},    // FK vai trò sai
	}
	kq, err := s.NhapThanhVien(context.Background(), tv, 99, rows, true)
	if err != nil {
		t.Fatal(err)
	}
	if !kq.DryRun || kq.DaGhi != 0 {
		t.Fatalf("dry-run không được ghi: %+v", kq)
	}
	if kq.TongDong != 4 || kq.HopLe != 1 {
		t.Fatalf("muốn tổng 4 / hợp lệ 1, nhận %d/%d", kq.TongDong, kq.HopLe)
	}
	if len(kq.Loi) != 3 {
		t.Fatalf("muốn 3 lỗi, nhận %d (%+v)", len(kq.Loi), kq.Loi)
	}
	if len(tv.daGhi) != 0 {
		t.Fatal("dry-run tuyệt đối không được ghi vào repo")
	}
	// kiểm nội dung lỗi theo dòng/cột
	wantCot := map[int]string{3: "tenDangNhap", 4: "tenDangNhap", 5: "vaiTroDuAn"}
	for _, l := range kq.Loi {
		if wantCot[l.Dong] != l.Cot {
			t.Errorf("dòng %d: cột lỗi %q không khớp mong đợi %q", l.Dong, l.Cot, wantCot[l.Dong])
		}
	}
}

func TestNhapThanhVienGhiThat(t *testing.T) {
	s := &Service{}
	tv := mauRepo()
	rows := []DongThanhVienNhap{
		{SoDong: 2, TenDangNhap: "an", VaiTroMa: "QLDA"},
		{SoDong: 3, TenDangNhap: "binh", VaiTroMa: "TV"},
	}
	kq, err := s.NhapThanhVien(context.Background(), tv, 99, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if kq.DaGhi != 2 || len(tv.daGhi) != 2 {
		t.Fatalf("muốn ghi 2, nhận %d", kq.DaGhi)
	}
	if tv.daGhi[0].NguoiDungID != 1 || tv.daGhi[0].VaiTroDuAnID != 10 {
		t.Fatalf("phân giải khoá ngoại sai: %+v", tv.daGhi[0])
	}
}

func TestNhapThanhVienCoLoiKhongGhi(t *testing.T) {
	s := &Service{}
	tv := mauRepo()
	rows := []DongThanhVienNhap{
		{SoDong: 2, TenDangNhap: "an", VaiTroMa: "QLDA"},  // hợp lệ
		{SoDong: 3, TenDangNhap: "binh", VaiTroMa: "XXX"}, // sai FK
	}
	// ghi thật nhưng có lỗi → all-or-nothing: KHÔNG ghi gì.
	kq, err := s.NhapThanhVien(context.Background(), tv, 99, rows, false)
	if err != nil {
		t.Fatal(err)
	}
	if kq.DaGhi != 0 || len(tv.daGhi) != 0 {
		t.Fatalf("có lỗi thì không được ghi (all-or-nothing), nhận DaGhi=%d", kq.DaGhi)
	}
	if len(kq.Loi) != 1 {
		t.Fatalf("muốn 1 lỗi, nhận %d", len(kq.Loi))
	}
}
