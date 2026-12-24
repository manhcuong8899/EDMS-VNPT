package domain

import (
	"net"
	"strings"
	"testing"
	"time"
)

func catalogMau() []DinhDang {
	return []DinhDang{
		{Ma: "PDF", Duoi: []string{"pdf"}, Magic: [][]byte{{0x25, 0x50, 0x44, 0x46}}, Mime: "application/pdf"},
		{Ma: "PNG", Duoi: []string{"png"}, Magic: [][]byte{{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}}, Mime: "image/png"},
		{Ma: "OOXML", Duoi: []string{"docx", "xlsx", "pptx"}, Magic: [][]byte{{0x50, 0x4B, 0x03, 0x04}}, Mime: "application/zip"},
		{Ma: "ZIP", Duoi: []string{"zip"}, Magic: [][]byte{{0x50, 0x4B, 0x03, 0x04}}, Mime: "application/zip"},
		{Ma: "CSV", Duoi: []string{"csv", "txt"}, Magic: nil, Mime: "text/csv"},
	}
}

func TestNhanDangLoai_NhanDung(t *testing.T) {
	cat := catalogMau()
	pdf := []byte("%PDF-1.7\n...rest")
	if kq, ok := NhanDangLoai(pdf, "pdf", cat); !ok || kq.Ma != "PDF" {
		t.Fatalf("PDF phải nhận là PDF, nhận %+v ok=%v", kq, ok)
	}
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00}
	if kq, ok := NhanDangLoai(png, "png", cat); !ok || kq.Ma != "PNG" {
		t.Fatalf("PNG phải nhận là PNG, nhận %+v", kq)
	}
}

func TestNhanDangLoai_KhongTinContentTypeDuoi(t *testing.T) {
	cat := catalogMau()
	// Nội dung là PNG nhưng client khai đuôi "pdf" → phải nhận theo MAGIC là PNG, KHÔNG phải PDF.
	png := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00}
	kq, ok := NhanDangLoai(png, "pdf", cat)
	if !ok || kq.Ma != "PNG" {
		t.Fatalf("phải tin magic (PNG), không tin đuôi client (pdf); nhận %+v", kq)
	}
}

func TestNhanDangLoai_TuChoiNgoaiWhitelist(t *testing.T) {
	cat := catalogMau()
	// Nhị phân tuỳ ý không khớp magic nào, đuôi lạ → từ chối (caller trả 415).
	rac := []byte{0x00, 0x01, 0x02, 0x03, 0x04}
	if kq, ok := NhanDangLoai(rac, "exe", cat); ok {
		t.Fatalf("loại ngoài whitelist phải bị từ chối, nhận %+v", kq)
	}
}

func TestNhanDangLoai_OOXMLvsZIP(t *testing.T) {
	cat := catalogMau()
	zip := []byte{0x50, 0x4B, 0x03, 0x04, 0x14, 0x00}
	if kq, _ := NhanDangLoai(zip, "docx", cat); kq.Ma != "OOXML" {
		t.Fatalf("đuôi docx phải phân giải nhóm cùng magic về OOXML, nhận %s", kq.Ma)
	}
	if kq, _ := NhanDangLoai(zip, "zip", cat); kq.Ma != "ZIP" {
		t.Fatalf("đuôi zip phải phân giải về ZIP, nhận %s", kq.Ma)
	}
}

func TestNhanDangLoai_VanBanTheoDuoi(t *testing.T) {
	cat := catalogMau()
	csv := []byte("ma,ten\n1,abc\n")
	kq, ok := NhanDangLoai(csv, "csv", cat)
	if !ok || kq.Ma != "CSV" || !kq.TheoDuoi {
		t.Fatalf("CSV văn bản phải khớp theo đuôi, nhận %+v ok=%v", kq, ok)
	}
	// Nhị phân có NUL mang đuôi csv → không được coi là văn bản.
	if _, ok := NhanDangLoai([]byte{'a', 0x00, 'b'}, "csv", cat); ok {
		t.Fatalf("nội dung nhị phân không được khớp định dạng văn bản")
	}
}

func TestSinhKhoa_ChongTraversal(t *testing.T) {
	luc := time.Date(2026, 3, 9, 0, 0, 0, 0, time.UTC)
	key, err := SinhKhoaDoiTuong("abc-123", "pdf", luc)
	if err != nil {
		t.Fatal(err)
	}
	if key != "tep/2026/03/abc-123.pdf" {
		t.Fatalf("khoá sai: %s", key)
	}
	// uuid chứa traversal/ký tự lạ → từ chối (không được ghép vào đường dẫn).
	for _, bad := range []string{"../etc", "a/b", "..", "", "a\\b", "a.b"} {
		if _, err := SinhKhoaDoiTuong(bad, "pdf", luc); err == nil {
			t.Fatalf("uuid nguy hiểm %q phải bị từ chối", bad)
		}
	}
}

func TestKiemKhoaAnToan(t *testing.T) {
	for _, bad := range []string{"", "/abs/x", "a/../b", "a/..", "../x", "x\\y", "a/./b", "tep/\x00/x"} {
		if err := KiemKhoaAnToan(bad); err == nil {
			t.Fatalf("khoá %q phải bị chặn", bad)
		}
	}
	if err := KiemKhoaAnToan("tep/2026/03/uuid.pdf"); err != nil {
		t.Fatalf("khoá hợp lệ bị chặn: %v", err)
	}
}

func TestLamSachTenTep(t *testing.T) {
	cases := map[string]string{
		"../../etc/passwd": "passwd",
		"a\\b\\c.txt":      "c.txt",
		"  file.pdf ":      "file.pdf",
		"....hidden":       "hidden",
		"":                 "tep",
		"normal.docx":      "normal.docx",
	}
	for in, want := range cases {
		if got := LamSachTenTep(in); got != want {
			t.Fatalf("LamSachTenTep(%q)=%q, muốn %q", in, got, want)
		}
	}
	if strings.ContainsAny(LamSachTenTep("a/b/c"), "/\\") {
		t.Fatalf("tên đã làm sạch không được chứa dấu phân cách đường dẫn")
	}
}

func TestKiemIPNoiBo(t *testing.T) {
	noiBo := []string{"127.0.0.1", "169.254.169.254", "10.0.0.5", "192.168.1.1", "172.16.0.1", "::1", "100.64.0.1", "0.0.0.0"}
	for _, s := range noiBo {
		if !KiemIPNoiBo(net.ParseIP(s)) {
			t.Fatalf("%s phải bị coi là nội bộ", s)
		}
	}
	for _, s := range []string{"8.8.8.8", "1.1.1.1"} {
		if KiemIPNoiBo(net.ParseIP(s)) {
			t.Fatalf("%s là công khai, không được chặn", s)
		}
	}
}

func TestKiemURLRaNgoai(t *testing.T) {
	phanGiai := func(host string) ([]net.IP, error) {
		if host == "evil.internal" {
			return []net.IP{net.ParseIP("10.1.2.3")}, nil
		}
		return []net.IP{net.ParseIP("8.8.8.8")}, nil
	}
	if err := KiemURLRaNgoai("http://169.254.169.254/latest/meta-data", phanGiai); err == nil {
		t.Fatal("metadata IP phải bị chặn")
	}
	if err := KiemURLRaNgoai("http://evil.internal/x", phanGiai); err == nil {
		t.Fatal("host phân giải nội bộ phải bị chặn")
	}
	if err := KiemURLRaNgoai(" file:///etc/passwd", phanGiai); err == nil {
		t.Fatal("scheme file phải bị chặn")
	}
	if err := KiemURLRaNgoai("https://example.com/x", phanGiai); err != nil {
		t.Fatalf("đích công khai hợp lệ không được chặn: %v", err)
	}
}
