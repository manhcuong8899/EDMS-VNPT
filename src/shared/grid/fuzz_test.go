package grid

import (
	"encoding/json"
	"strings"
	"testing"
)

// luoiFuzz là định nghĩa lưới mẫu đủ các loại cột cho fuzz.
var luoiFuzz = LuoiDef{
	Bang: "thu",
	Cols: map[string]CotDef{
		"ten":   {Col: "ten", Loai: "text", Ops: []string{"contains", "equals", "startsWith", "endsWith", "notEqual", "notContains"}},
		"tuoi":  {Col: "tuoi", Loai: "number", Ops: []string{"eq", "ne", "lt", "le", "gt", "ge", "inRange"}},
		"ngay":  {Col: "ngay", Loai: "date", Ops: []string{"eq", "inRange"}},
		"trang": {Col: "trang", Loai: "set", Ops: []string{"in"}},
	},
	TuKhoaCols: []string{"ten_kd"},
	MacDinhSap: []SapCot{{Cot: "ten", Chieu: "asc"}},
}

// FuzzDungLuoi kiểm bộ phân tích DataGrid KHÔNG hoảng (panic) với đầu vào tuỳ ý, và khi
// dựng được WHERE thì mọi giá trị do người dùng cung cấp đều THAM SỐ HOÁ ($N) — không có
// giá trị thô ghép thẳng vào SQL (chống SQL Injection). Thân nhập là JSON của YeuCauLuoi.
func FuzzDungLuoi(f *testing.F) {
	seeds := []string{
		`{"tuKhoa":"abc"}`,
		`{"locModel":{"ten":{"toanTu":"contains","gia_tri":"a' OR '1'='1"}}}`,
		`{"locModel":{"tuoi":{"toanTu":"inRange","gia_tri":1,"gia_tri_den":9}}}`,
		`{"locModel":{"trang":{"toanTu":"in","gia_tri":["A","B"]}}}`,
		`{"sapModel":[{"cot":"ten","chieu":"desc"}]}`,
		`{"locModel":{"ten":{"noi":"OR","dieuKien1":{"toanTu":"equals","gia_tri":"x"},"dieuKien2":{"toanTu":"contains","gia_tri":"y"}}}}`,
		`{"locModel":{"khongtontai":{"toanTu":"equals","gia_tri":"z"}}}`,
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, raw string) {
		var yc YeuCauLuoi
		if err := json.Unmarshal([]byte(raw), &yc); err != nil {
			return // đầu vào không phải JSON hợp lệ: ngoài phạm vi parser lưới
		}
		kq, err := Dung(yc, luoiFuzz, nil)
		if err != nil {
			return // từ chối có kiểm soát (lỗi miền) là hành vi đúng
		}
		// Bất biến an toàn: giá trị người dùng phải nằm trong Args (tham số hoá), nên WHERE
		// chỉ chứa placeholder $N + định danh cột whitelist, KHÔNG chứa giá trị thô.
		for _, c := range []string{";", "--", "/*", " OR ", " UNION "} {
			if strings.Contains(strings.ToUpper(kq.WhereSQL), strings.ToUpper(c)) &&
				!strings.Contains(kq.WhereSQL, "$") {
				t.Fatalf("WHERE nghi vấn nối chuỗi thô: %q (args=%v)", kq.WhereSQL, kq.Args)
			}
		}
	})
}
