package excel

import (
	"strings"
	"testing"
)

// FuzzEscapeCongThuc kiểm BẤT BIẾN an toàn: sau khi escape, ô KHÔNG bao giờ bắt đầu bằng
// ký tự khởi đầu công thức (= + - @) hoặc ký tự điều khiển TAB/CR — chống Excel/CSV injection.
func FuzzEscapeCongThuc(f *testing.F) {
	for _, s := range []string{"", "=cmd", "+1", "-2", "@x", "\t", "\r", "bình thường", "'=đã escape", "a=b"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := EscapeCongThuc(s)
		if got == "" {
			return
		}
		switch got[0] {
		case '=', '+', '-', '@', '\t', '\r':
			t.Fatalf("escape thất bại: %q vẫn bắt đầu bằng ký tự nguy hiểm %q", s, got[:1])
		}
		// Nếu đầu vào nguy hiểm, kết quả phải có thêm tiền tố nháy đơn và giữ nguyên phần còn lại.
		if s != "" {
			switch s[0] {
			case '=', '+', '-', '@', '\t', '\r':
				if !strings.HasPrefix(got, "'") || got[1:] != s {
					t.Fatalf("escape sai dạng: in=%q out=%q", s, got)
				}
			default:
				if got != s {
					t.Fatalf("chuỗi an toàn không được đổi: in=%q out=%q", s, got)
				}
			}
		}
	})
}
