package domain

import "testing"

func TestKetLuanHopLe(t *testing.T) {
	for _, kl := range []string{KLPass, KLPassNote, KLReturn} {
		if !KetLuanHopLe(kl) {
			t.Fatalf("%s phải hợp lệ", kl)
		}
	}
	for _, kl := range []string{"", "APPROVE", "OK", "reject"} {
		if KetLuanHopLe(kl) {
			t.Fatalf("%q không được hợp lệ", kl)
		}
	}
}

func TestKetQuaBuoc(t *testing.T) {
	cases := []struct {
		ten    string
		cheDo  string
		kl     []string
		tong   int
		ketqua string
		xong   bool
	}{
		{"ANY 1 pass", CheDoAny, []string{KLPass}, 1, BuocPass, true},
		{"ANY pass_note", CheDoAny, []string{KLPassNote}, 2, BuocPass, true},
		{"ANY return thắng", CheDoAny, []string{KLReturn}, 2, BuocReturn, true},
		{"ANY chưa ai xử lý", CheDoAny, nil, 2, BuocPending, false},
		{"ALL đủ pass", CheDoAll, []string{KLPass, KLPassNote}, 2, BuocPass, true},
		{"ALL thiếu người", CheDoAll, []string{KLPass}, 2, BuocPending, false},
		{"ALL một return trả ngay", CheDoAll, []string{KLPass, KLReturn}, 3, BuocReturn, true},
	}
	for _, c := range cases {
		t.Run(c.ten, func(t *testing.T) {
			kq, xong := KetQuaBuoc(c.cheDo, c.kl, c.tong)
			if kq != c.ketqua || xong != c.xong {
				t.Fatalf("got (%s,%v) want (%s,%v)", kq, xong, c.ketqua, c.xong)
			}
		})
	}
}

func TestBuocKeTiep(t *testing.T) {
	b1, b2 := int64(1), int64(2)
	cts := []ChuyenTiep{
		{TuBuocID: nil, DenBuocID: &b1, KetQua: BuocPass},   // start → b1
		{TuBuocID: &b1, DenBuocID: &b2, KetQua: BuocPass},   // b1 PASS → b2
		{TuBuocID: &b2, DenBuocID: nil, KetQua: BuocPass},   // b2 PASS → kết thúc
		{TuBuocID: &b1, DenBuocID: nil, KetQua: BuocReturn}, // b1 RETURN → về lập
	}
	// start → b1
	if den, ket, ok := BuocKeTiep(cts, nil, BuocPass); !ok || ket || den == nil || *den != b1 {
		t.Fatalf("start PASS phải tới b1: den=%v ket=%v ok=%v", den, ket, ok)
	}
	// b2 PASS → kết thúc
	if den, ket, ok := BuocKeTiep(cts, &b2, BuocPass); !ok || !ket || den != nil {
		t.Fatalf("b2 PASS phải kết thúc: den=%v ket=%v ok=%v", den, ket, ok)
	}
	// chuyển không hợp lệ: b2 RETURN không có tuyến
	if _, _, ok := BuocKeTiep(cts, &b2, BuocReturn); ok {
		t.Fatalf("b2 RETURN không có tuyến → phải không tìm thấy")
	}
}

func TestLocTachBach(t *testing.T) {
	// Người trình = 10 bị loại; trùng lặp bị gộp.
	got := LocTachBach([]int64{10, 20, 20, 30}, 10)
	if len(got) != 2 || got[0] != 20 || got[1] != 30 {
		t.Fatalf("tách bạch sai: %v", got)
	}
	// Khi chỉ còn người trình → rỗng (phải dùng người dự phòng ở application).
	if g := LocTachBach([]int64{10}, 10); len(g) != 0 {
		t.Fatalf("phải rỗng khi chỉ có người trình, nhận %v", g)
	}
	if !CanTachBach(BuocCheck) || !CanTachBach(BuocApprove) {
		t.Fatal("CHECK/APPROVE phải tách bạch")
	}
}
