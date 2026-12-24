package sse

import "testing"

func TestHubDangKyVaPhat(t *testing.T) {
	h := HubMoi()
	ch, huy := h.DangKy("thong-bao")
	defer huy()
	h.Phat("thong-bao", SuKien{Ten: "thong-bao", ID: "1", Data: []byte(`{"x":1}`)})
	select {
	case sk := <-ch:
		if sk.ID != "1" {
			t.Fatalf("nhận sai sự kiện: %+v", sk)
		}
	default:
		t.Fatal("thuê bao phải nhận được sự kiện đã phát")
	}
	// Kênh khác không nhận.
	h.Phat("kenh-khac", SuKien{ID: "2"})
	select {
	case sk := <-ch:
		t.Fatalf("không được nhận sự kiện kênh khác: %+v", sk)
	default:
	}
}

func TestHubHuyDangKy(t *testing.T) {
	h := HubMoi()
	ch, huy := h.DangKy("k")
	huy()
	// Sau huỷ, phát không panic và kênh đã đóng.
	h.Phat("k", SuKien{ID: "x"})
	if _, ok := <-ch; ok {
		t.Fatal("kênh phải đóng sau khi huỷ đăng ký")
	}
}
