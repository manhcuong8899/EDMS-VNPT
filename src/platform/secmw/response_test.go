package secmw

import (
	"strings"
	"testing"
)

func TestCheKhongLoBiMat(t *testing.T) {
	cases := []struct {
		in                  string
		giuDau, giuCuoi     int
		khongDuocChuaNguyen string
	}{
		{"0987654321", 2, 2, "87654"}, // số điện thoại
		{"supersecrettoken", 1, 1, "ersecrettoke"},
	}
	for _, c := range cases {
		out := Che(c.in, c.giuDau, c.giuCuoi)
		if out == c.in {
			t.Errorf("Che(%q) không được trả nguyên văn", c.in)
		}
		if strings.Contains(out, c.khongDuocChuaNguyen) {
			t.Errorf("Che(%q)=%q vẫn lộ phần nhạy cảm %q", c.in, out, c.khongDuocChuaNguyen)
		}
		if !strings.Contains(out, "*") {
			t.Errorf("Che(%q)=%q phải có ký tự che", c.in, out)
		}
	}
}

func TestCheChuoiNgan(t *testing.T) {
	// Chuỗi ngắn hơn giữ đầu+cuối → che toàn bộ (không lộ phần lớn).
	out := Che("abc", 2, 2)
	if strings.ContainsAny(out, "abc") {
		t.Errorf("chuỗi ngắn phải che toàn bộ, nhận %q", out)
	}
}

func TestCheEmail(t *testing.T) {
	out := CheEmail("nguyenvanan@congty.vn")
	if !strings.HasSuffix(out, "@congty.vn") {
		t.Errorf("CheEmail phải giữ tên miền, nhận %q", out)
	}
	if strings.Contains(out, "nguyenvanan") {
		t.Errorf("CheEmail phải che phần cục bộ, nhận %q", out)
	}
	if !strings.HasPrefix(out, "n") {
		t.Errorf("CheEmail giữ ký tự đầu, nhận %q", out)
	}
}

func TestIPKhachKhongTinHeaderKhiKhongCoProxy(t *testing.T) {
	// Chuẩn hoá qua middleware thường gọi; ở đây kiểm trực tiếp.
	r := postJSON(`{}`)
	r.RemoteAddr = "203.0.113.7:9999"
	r.Header.Set("X-Forwarded-For", "1.2.3.4")
	if ip := IPKhach(r, 0); ip != "203.0.113.7" {
		t.Errorf("soProxyTinCay=0 phải bỏ qua XFF, nhận %q", ip)
	}
	// Có 1 proxy tin cậy: proxy tin cậy GHI THÊM IP thật vào CUỐI. Kẻ tấn công chèn
	// "1.1.1.1" ở đầu để né rate-limit → phải BỊ BỎ QUA; lấy đúng "9.9.9.9" do RP ghi.
	r2 := postJSON(`{}`)
	r2.RemoteAddr = "203.0.113.7:9999"
	r2.Header.Set("X-Forwarded-For", "1.1.1.1, 9.9.9.9")
	if ip := IPKhach(r2, 1); ip != "9.9.9.9" {
		t.Errorf("với 1 proxy tin cậy phải lấy IP do RP ghi (9.9.9.9), nhận %q", ip)
	}
}
