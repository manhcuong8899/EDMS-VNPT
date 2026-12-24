package domain

import "testing"

func TestHopLeGiaTriThamSo(t *testing.T) {
	cases := []struct {
		kieu, giaTri string
		ok           bool
	}{
		{KieuInt, "15", true},
		{KieuInt, "abc", false},
		{KieuBool, "true", true},
		{KieuBool, "false", true},
		{KieuBool, "yes", false},
		{KieuJSON, `[1,5,15]`, true},
		{KieuJSON, `{khong hop le}`, false},
		{KieuText, "bất kỳ", true},
		{"XXX", "x", false},
	}
	for _, c := range cases {
		err := HopLeGiaTriThamSo(c.kieu, c.giaTri)
		if (err == nil) != c.ok {
			t.Fatalf("HopLeGiaTriThamSo(%s,%q): ok=%v err=%v", c.kieu, c.giaTri, c.ok, err)
		}
	}
}

func TestDanhMucGhiHopLe(t *testing.T) {
	if err := (DanhMucGhi{Loai: "STAGE", Ma: "X", Ten: "Tên"}).HopLe(); err != nil {
		t.Fatalf("danh mục hợp lệ bị từ chối: %v", err)
	}
	if err := (DanhMucGhi{Loai: "", Ma: "", Ten: ""}).HopLe(); err == nil {
		t.Fatal("thiếu loai/ma/ten phải bị từ chối")
	}
	if err := (DanhMucGhi{Loai: "L", Ma: "M", Ten: "T", ThuocTinh: []byte("{bad")}).HopLe(); err == nil {
		t.Fatal("thuocTinh JSON hỏng phải bị từ chối")
	}
}

func TestHopLeGanVaiTro(t *testing.T) {
	id := int64(5)
	// USER + ORG + scopeId hợp lệ.
	if err := HopLeGanVaiTro("USER", &id, nil, "ORG", &id); err != nil {
		t.Fatalf("gán USER/ORG hợp lệ bị từ chối: %v", err)
	}
	// SYSTEM không có scopeId.
	if err := HopLeGanVaiTro("USER", &id, nil, "SYSTEM", nil); err != nil {
		t.Fatalf("gán SYSTEM hợp lệ bị từ chối: %v", err)
	}
	// SYSTEM kèm scopeId → sai.
	if err := HopLeGanVaiTro("USER", &id, nil, "SYSTEM", &id); err == nil {
		t.Fatal("SYSTEM không được có scopeId")
	}
	// ORG thiếu scopeId → sai.
	if err := HopLeGanVaiTro("USER", &id, nil, "ORG", nil); err == nil {
		t.Fatal("ORG phải có scopeId")
	}
	// USER nhưng có nhomId → sai.
	if err := HopLeGanVaiTro("USER", &id, &id, "ORG", &id); err == nil {
		t.Fatal("USER không được kèm nhomId")
	}
	// GROUP cần nhomId.
	if err := HopLeGanVaiTro("GROUP", nil, &id, "ORG", &id); err != nil {
		t.Fatalf("GROUP hợp lệ bị từ chối: %v", err)
	}
	// scopeType sai.
	if err := HopLeGanVaiTro("USER", &id, nil, "XXX", &id); err == nil {
		t.Fatal("scopeType không hợp lệ phải bị từ chối")
	}
}
