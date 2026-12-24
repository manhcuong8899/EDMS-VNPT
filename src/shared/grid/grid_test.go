package grid

import (
	"errors"
	"strings"
	"testing"

	"edms/src/shared/errs"
)

func luoiMau() LuoiDef {
	return LuoiDef{
		Bang: "don_vi_to_chuc",
		Cols: map[string]CotDef{
			"ma":          {Col: "don_vi_to_chuc.ma", Loai: "text", Ops: []string{"contains", "equals", "startsWith"}},
			"ten":         {Col: "don_vi_to_chuc.ten_kd", Loai: "text", Ops: []string{"contains", "equals"}, KhongDau: true},
			"loai_cap_id": {Col: "don_vi_to_chuc.loai_cap_id", Loai: "number", Ops: []string{"eq", "in"}},
			"active":      {Col: "don_vi_to_chuc.active", Loai: "set", Ops: []string{"in"}},
			"created_at":  {Col: "don_vi_to_chuc.created_at", Loai: "date", Ops: []string{"inRange", "ge", "le"}},
		},
		TuKhoaCols: []string{"don_vi_to_chuc.ten_kd"},
		ObjectType: "ORG",
		MacDinhSap: []SapCot{{Cot: "ma", Chieu: "asc"}},
	}
}

func laLoiMa(t *testing.T, err error, ma string) {
	t.Helper()
	if err == nil {
		t.Fatalf("mong đợi lỗi %s nhưng err=nil", ma)
	}
	var lm *errs.LoiMien
	if !errors.As(err, &lm) {
		t.Fatalf("lỗi không phải LoiMien: %v", err)
	}
	if lm.MaLoi != ma {
		t.Fatalf("mong mã %s, nhận %s", ma, lm.MaLoi)
	}
}

func TestTuChoiCotNgoaiWhitelist(t *testing.T) {
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"cot_la": {Loai: "text", ToanTu: "contains", GiaTri: "x"},
	}}
	_, err := Dung(yc, luoiMau(), nil)
	laLoiMa(t, err, errs.MaCotNgoaiWL)
}

func TestTuChoiToanTuNgoaiWhitelist(t *testing.T) {
	// 'ma' là text; 'startsWith' hợp lệ nhưng 'endsWith' không nằm trong Ops của cột.
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"ma": {Loai: "text", ToanTu: "endsWith", GiaTri: "x"},
	}}
	_, err := Dung(yc, luoiMau(), nil)
	laLoiMa(t, err, errs.MaToanTuSai)
}

func TestTuChoiToanTuSaiLoai(t *testing.T) {
	// 'gt' không thuộc whitelist toán tử của loại text.
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"ma": {Loai: "text", ToanTu: "gt", GiaTri: "x"},
	}}
	_, err := Dung(yc, luoiMau(), nil)
	laLoiMa(t, err, errs.MaToanTuSai)
}

func TestTuChoiCotSapXepNgoaiWhitelist(t *testing.T) {
	yc := YeuCauLuoi{SapModel: []SapCot{{Cot: "khong_co", Chieu: "asc"}}}
	_, err := Dung(yc, luoiMau(), nil)
	laLoiMa(t, err, errs.MaCotNgoaiWL)
}

func TestDungWhereThamSoHoa(t *testing.T) {
	yc := YeuCauLuoi{
		LocModel: map[string]LocCot{
			"ma": {Loai: "text", ToanTu: "startsWith", GiaTri: "TD"},
		},
	}
	kq, err := Dung(yc, luoiMau(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kq.WhereSQL, "$1") {
		t.Fatalf("WHERE phải tham số hoá $1: %s", kq.WhereSQL)
	}
	if strings.Contains(kq.WhereSQL, "TD") {
		t.Fatalf("giá trị KHÔNG được ghép vào SQL: %s", kq.WhereSQL)
	}
	if len(kq.Args) != 1 || kq.Args[0] != "TD" {
		t.Fatalf("args sai: %#v", kq.Args)
	}
	if kq.OrderSQL != "don_vi_to_chuc.ma asc" {
		t.Fatalf("order mặc định sai: %q", kq.OrderSQL)
	}
}

func TestChongSQLInjectionQuaGiaTri(t *testing.T) {
	doc := "'; DROP TABLE don_vi_to_chuc; --"
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"ma": {Loai: "text", ToanTu: "contains", GiaTri: doc},
	}}
	kq, err := Dung(yc, luoiMau(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(kq.WhereSQL, "DROP") {
		t.Fatalf("payload injection không được xuất hiện trong SQL: %s", kq.WhereSQL)
	}
	if kq.Args[0] != doc {
		t.Fatalf("payload phải nằm trong tham số, không trong SQL")
	}
}

func TestKhongDauDungFKhongDau(t *testing.T) {
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"ten": {Loai: "text", ToanTu: "contains", GiaTri: "Tập Đoàn"},
	}}
	kq, err := Dung(yc, luoiMau(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kq.WhereSQL, "f_khong_dau($1)") {
		t.Fatalf("cột bỏ dấu phải bọc f_khong_dau: %s", kq.WhereSQL)
	}
}

func TestSetIn(t *testing.T) {
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"active": {Loai: "set", ToanTu: "in", GiaTri: []any{true, false}},
	}}
	kq, err := Dung(yc, luoiMau(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kq.WhereSQL, "IN ($1,$2)") {
		t.Fatalf("set IN phải tham số hoá: %s", kq.WhereSQL)
	}
	if len(kq.Args) != 2 {
		t.Fatalf("args phải có 2 phần tử")
	}
}

func TestInRangeNgay(t *testing.T) {
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"created_at": {Loai: "date", ToanTu: "inRange", GiaTri: "2026-01-01", GiaTriDen: "2026-12-31"},
	}}
	kq, err := Dung(yc, luoiMau(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(kq.WhereSQL, "BETWEEN $1 AND $2") {
		t.Fatalf("inRange phải dựng BETWEEN tham số hoá: %s", kq.WhereSQL)
	}
}

func TestANDManhPhamViSauCung(t *testing.T) {
	yc := YeuCauLuoi{LocModel: map[string]LocCot{
		"ma": {Loai: "text", ToanTu: "equals", GiaTri: "TD01"},
	}}
	pv := &MenhDePhamVi{
		SQL:  "don_vi_to_chuc.duong_dan <@ ANY($1::ltree[])",
		Args: []any{[]string{"1.2"}},
	}
	kq, err := Dung(yc, luoiMau(), pv)
	if err != nil {
		t.Fatal(err)
	}
	// mảnh phạm vi phải được đổi số placeholder thành $2 (sau $1 của bộ lọc người dùng)
	if !strings.Contains(kq.WhereSQL, "duong_dan <@ ANY($2::ltree[])") {
		t.Fatalf("placeholder phạm vi phải dời thành $2: %s", kq.WhereSQL)
	}
	if !strings.Contains(kq.WhereSQL, ") AND (") {
		t.Fatalf("phạm vi phải AND sau bộ lọc người dùng: %s", kq.WhereSQL)
	}
	if len(kq.Args) != 2 {
		t.Fatalf("args phải gồm cả giá trị người dùng và phạm vi: %#v", kq.Args)
	}
}

func TestAllowAllBoRangBuoc(t *testing.T) {
	yc := YeuCauLuoi{}
	pv := &MenhDePhamVi{AllowAll: true, SQL: "KHONG_DUOC_DUNG"}
	kq, err := Dung(yc, luoiMau(), pv)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(kq.WhereSQL, "KHONG_DUOC_DUNG") {
		t.Fatalf("AllowAll phải bỏ qua mảnh phạm vi: %s", kq.WhereSQL)
	}
	if kq.WhereSQL != "true" {
		t.Fatalf("không điều kiện phải là 'true', nhận %q", kq.WhereSQL)
	}
}

func TestDoiSoPlaceholder(t *testing.T) {
	got := doiSoPlaceholder("a=$1 OR b=$2::ltree[]", 3)
	if got != "a=$4 OR b=$5::ltree[]" {
		t.Fatalf("đổi số placeholder sai: %s", got)
	}
}
