package excel

import (
	"bytes"
	"testing"
)

func TestEscapeCongThuc(t *testing.T) {
	cases := []struct{ in, want string }{
		{"=cmd", "'=cmd"},
		{"+1+1", "'+1+1"},
		{"-2+3", "'-2+3"},
		{"@SUM(A1)", "'@SUM(A1)"},
		{"\tTab", "'\tTab"},
		{"\rCR", "'\rCR"},
		{"=cmd|' /c calc'!A1", "'=cmd|' /c calc'!A1"},
		{"Bình thường", "Bình thường"},
		{"", ""},
		{"a=b", "a=b"}, // '=' không ở đầu → không escape
		{"0123", "0123"},
	}
	for _, c := range cases {
		if got := EscapeCongThuc(c.in); got != c.want {
			t.Errorf("EscapeCongThuc(%q)=%q, muốn %q", c.in, got, c.want)
		}
	}
}

func TestXuatXlsxEscapeTrongTep(t *testing.T) {
	cols := []Cot{
		{Khoa: "ma", TieuDe: "Mã"},
		{Khoa: "ten", TieuDe: "Tên"},
	}
	rows := []map[string]any{
		{"ma": "=cmd", "ten": "An toàn"},
		{"ma": "DA-01", "ten": "+evil"},
	}
	b, err := XuatXlsx("DS", cols, rows)
	if err != nil {
		t.Fatal(err)
	}
	// Đọc lại và kiểm giá trị đã escape được giữ nguyên dấu nháy.
	kq, err := DocXlsx(bytes.NewReader(b), cols)
	if err != nil {
		t.Fatal(err)
	}
	if len(kq.Dong) != 2 {
		t.Fatalf("muốn 2 dòng, nhận %d", len(kq.Dong))
	}
	if kq.Dong[0].O["ma"] != "'=cmd" {
		t.Errorf("ô injection phải được escape thành '=cmd, nhận %q", kq.Dong[0].O["ma"])
	}
	if kq.Dong[1].O["ten"] != "'+evil" {
		t.Errorf("ô injection phải được escape thành '+evil, nhận %q", kq.Dong[1].O["ten"])
	}
}

func TestDocXlsxMapCot(t *testing.T) {
	// Mẫu khai báo cột với tiêu đề; tệp đầu vào có thứ tự cột KHÁC + 1 cột thừa.
	colsGhi := []Cot{
		{Khoa: "ten", TieuDe: "Họ tên"},
		{Khoa: "thua", TieuDe: "Cột thừa"},
		{Khoa: "ma", TieuDe: "Mã"},
	}
	rows := []map[string]any{
		{"ten": "Nguyễn A", "thua": "x", "ma": "U01"},
	}
	b, err := XuatXlsx("S", colsGhi, rows)
	if err != nil {
		t.Fatal(err)
	}

	// Khi đọc chỉ quan tâm 2 cột (ma, ten) — map theo TIÊU ĐỀ, không theo vị trí.
	colsDoc := []Cot{
		{Khoa: "ma", TieuDe: "Mã", BatBuoc: true},
		{Khoa: "ten", TieuDe: "Họ tên", BatBuoc: true},
	}
	kq, err := DocXlsx(bytes.NewReader(b), colsDoc)
	if err != nil {
		t.Fatal(err)
	}
	if len(kq.Dong) != 1 {
		t.Fatalf("muốn 1 dòng, nhận %d", len(kq.Dong))
	}
	d := kq.Dong[0]
	if d.O["ma"] != "U01" || d.O["ten"] != "Nguyễn A" {
		t.Errorf("map cột sai: %+v", d.O)
	}
	if d.SoDong != 2 {
		t.Errorf("số dòng phải là 2 (sau tiêu đề), nhận %d", d.SoDong)
	}
}

func TestDocXlsxThieuCotBatBuoc(t *testing.T) {
	// Tệp chỉ có cột "Mã", nhưng đọc yêu cầu cột bắt buộc "Họ tên".
	b, err := XuatXlsx("S", []Cot{{Khoa: "ma", TieuDe: "Mã"}}, []map[string]any{{"ma": "U1"}})
	if err != nil {
		t.Fatal(err)
	}
	colsDoc := []Cot{
		{Khoa: "ma", TieuDe: "Mã", BatBuoc: true},
		{Khoa: "ten", TieuDe: "Họ tên", BatBuoc: true},
	}
	if _, err := DocXlsx(bytes.NewReader(b), colsDoc); err == nil {
		t.Fatal("thiếu cột bắt buộc phải trả lỗi")
	}
}

func TestDocXlsxBoQuaDongTrong(t *testing.T) {
	cols := []Cot{{Khoa: "ma", TieuDe: "Mã"}}
	b, _ := XuatXlsx("S", cols, []map[string]any{
		{"ma": "A"},
		{"ma": ""}, // dòng trống
		{"ma": "B"},
	})
	kq, err := DocXlsx(bytes.NewReader(b), cols)
	if err != nil {
		t.Fatal(err)
	}
	if len(kq.Dong) != 2 {
		t.Fatalf("dòng trống phải bị bỏ qua, muốn 2 nhận %d", len(kq.Dong))
	}
}

func TestParseSo(t *testing.T) {
	if _, co, err := ParseSo(""); co || err != nil {
		t.Errorf("rỗng phải (0,false,nil)")
	}
	if n, co, err := ParseSo(" 42 "); n != 42 || !co || err != nil {
		t.Errorf("ParseSo(42) sai: %d %v %v", n, co, err)
	}
	if _, _, err := ParseSo("abc"); err == nil {
		t.Errorf("abc phải lỗi")
	}
}

func TestParseBool(t *testing.T) {
	if v, co, _ := ParseBool("true"); !v || !co {
		t.Errorf("true sai")
	}
	if v, co, _ := ParseBool("0"); v || !co {
		t.Errorf("0 phải false,có")
	}
	if _, _, err := ParseBool("maybe"); err == nil {
		t.Errorf("maybe phải lỗi")
	}
}

func TestBoLoi(t *testing.T) {
	var b BoLoi
	if b.Co() {
		t.Fatal("ban đầu không có lỗi")
	}
	b.Them(2, "ma", "bắt buộc")
	if !b.Co() || len(b.DanhSach()) != 1 {
		t.Fatal("phải có 1 lỗi")
	}
	var b2 BoLoi
	if b2.DanhSach() == nil {
		t.Fatal("DanhSach phải trả [] không nil")
	}
}
