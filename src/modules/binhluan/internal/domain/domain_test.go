package domain

import "testing"

func TestPhamViHopLe(t *testing.T) {
	for _, pv := range []string{PhamViInternal, PhamViGroup, PhamViAll} {
		if !PhamViHopLe(pv) {
			t.Fatalf("%s phải hợp lệ", pv)
		}
	}
	for _, pv := range []string{"", "PUBLIC", "all"} {
		if PhamViHopLe(pv) {
			t.Fatalf("%q không được hợp lệ", pv)
		}
	}
}

func TestNhinThayDuoc(t *testing.T) {
	cases := []struct {
		ten      string
		phamVi   string
		laNoiBo  bool
		laNhom   bool
		laNguoi  bool
		muonThay bool
	}{
		{"ALL ai cũng thấy", PhamViAll, false, false, false, true},
		{"INTERNAL nội bộ thấy", PhamViInternal, true, false, false, true},
		{"INTERNAL đối tác KHÔNG thấy", PhamViInternal, false, false, false, false},
		{"GROUP thành viên thấy", PhamViGroup, false, true, false, true},
		{"GROUP ngoài nhóm KHÔNG thấy", PhamViGroup, true, false, false, false},
		{"người tạo luôn thấy (INTERNAL, đối tác)", PhamViInternal, false, false, true, true},
		{"phạm vi lạ → không thấy", "LA", true, true, false, false},
	}
	for _, c := range cases {
		t.Run(c.ten, func(t *testing.T) {
			if got := NhinThayDuoc(c.phamVi, c.laNoiBo, c.laNhom, c.laNguoi); got != c.muonThay {
				t.Fatalf("NhinThayDuoc=%v muốn %v", got, c.muonThay)
			}
		})
	}
}
