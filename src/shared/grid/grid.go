// Package grid hiện thực hợp đồng DataGrid phía máy chủ (SD-04 §2, DEV-01 §6).
//
// Nhiệm vụ: phân tích YeuCauLuoi (filterModel/sortModel/paging), áp DANH SÁCH TRẮNG
// cột/toán tử theo từng loại lưới, dựng mệnh đề WHERE/ORDER BY THAM SỐ HOÁ ($1,$2…),
// rồi AND thêm mảnh phạm vi (DataScopeFilter) của PDP ở SAU CÙNG (BR-07).
//
// Gói này KHÔNG import pgx/http và KHÔNG import phanquyen (tránh phụ thuộc vòng);
// mảnh phạm vi được truyền vào dưới kiểu trung lập MenhDePhamVi.
package grid

import (
	"fmt"
	"strings"

	"edms/src/shared/errs"
)

// ---- Hợp đồng yêu cầu lưới (SD-04 §2.1) ----

// YeuCauLuoi là thân yêu cầu cho mọi endpoint danh sách.
type YeuCauLuoi struct {
	StartRow  *int              `json:"startRow,omitempty"`
	EndRow    *int              `json:"endRow,omitempty"`
	Trang     int               `json:"trang,omitempty"`
	KichThuoc int               `json:"kichThuoc,omitempty"`
	LocModel  map[string]LocCot `json:"locModel,omitempty"`
	SapModel  []SapCot          `json:"sapModel,omitempty"`
	TuKhoa    string            `json:"tuKhoa,omitempty"`
}

// LocCot là điều kiện lọc của một cột. Cho phép lồng 2 điều kiện (noi AND/OR).
type LocCot struct {
	Loai      string  `json:"loai,omitempty"`
	ToanTu    string  `json:"toanTu,omitempty"`
	GiaTri    any     `json:"gia_tri,omitempty"`
	GiaTriDen any     `json:"gia_tri_den,omitempty"`
	Noi       string  `json:"noi,omitempty"` // AND | OR
	DieuKien1 *LocCot `json:"dieuKien1,omitempty"`
	DieuKien2 *LocCot `json:"dieuKien2,omitempty"`
}

// SapCot là một tiêu chí sắp xếp.
type SapCot struct {
	Cot   string `json:"cot"`
	Chieu string `json:"chieu"` // asc | desc
}

// ---- Định nghĩa lưới (whitelist) ----

// CotDef ánh xạ một cột lưới → cột CSDL + loại + toán tử cho phép.
type CotDef struct {
	Col      string   // cột/biểu thức CSDL (đã an toàn, do lập trình viên khai, KHÔNG từ client)
	Loai     string   // text|number|date|set
	Ops      []string // toán tử cho phép cho cột này (tập con của whitelist theo loai)
	KhongDau bool     // true: Col là cột *_kd (so khớp bỏ dấu)
}

// LuoiDef là khai báo một loại lưới (SD-02 §5.3 GridRegistry.DangKyLuoi).
type LuoiDef struct {
	Bang       string            // bảng/nguồn FROM
	Cols       map[string]CotDef // cột lưới → định nghĩa
	TuKhoaCols []string          // các cột CSDL (*_kd) cho tra cứu nhanh bỏ dấu
	ObjectType string            // loại đối tượng cho PDP.BuildDataScopeFilter ("" = chỉ Lớp 1)
	MacDinhSap []SapCot          // sắp xếp mặc định khi client không gửi sapModel
}

// MenhDePhamVi là mảnh WHERE phạm vi (Lớp 2) do PDP dựng, truyền vào builder.
// Shape trùng phanquyen.DataScopeFilter nhưng độc lập để tránh phụ thuộc vòng.
type MenhDePhamVi struct {
	SQL      string
	Args     []any
	AllowAll bool
}

// KetQuaDung là kết quả dựng câu truy vấn (chưa gồm LIMIT/OFFSET).
type KetQuaDung struct {
	WhereSQL string // không gồm từ khoá WHERE; "true" nếu không điều kiện
	OrderSQL string // không gồm từ khoá ORDER BY; rỗng nếu không sắp
	Args     []any
}

// ---- Whitelist toán tử theo loại lọc (SD-04 §2.2) ----

var toanTuTheoLoai = map[string]map[string]bool{
	"text":   boolSet("contains", "notContains", "equals", "notEqual", "startsWith", "endsWith"),
	"number": boolSet("eq", "ne", "lt", "le", "gt", "ge", "inRange"),
	"date":   boolSet("eq", "ne", "lt", "le", "gt", "ge", "inRange"),
	"set":    boolSet("in"),
}

func boolSet(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// thamSo tích luỹ tham số truy vấn và sinh placeholder $N theo vị trí.
type thamSo struct{ args []any }

func (p *thamSo) them(v any) string {
	p.args = append(p.args, v)
	return fmt.Sprintf("$%d", len(p.args))
}

// Dung dựng WHERE + ORDER BY tham số hoá từ YeuCauLuoi theo LuoiDef, rồi AND mảnh
// phạm vi (nếu có, không AllowAll) ở SAU CÙNG.
func Dung(yc YeuCauLuoi, def LuoiDef, pv *MenhDePhamVi) (KetQuaDung, error) {
	p := &thamSo{}
	var dieu []string // các mệnh đề của bộ lọc người dùng (kết hợp AND)

	// 1. tuKhoa (tra cứu nhanh bỏ dấu trên cột *_kd)
	if tk := strings.TrimSpace(yc.TuKhoa); tk != "" && len(def.TuKhoaCols) > 0 {
		ph := p.them(tk)
		var ors []string
		for _, col := range def.TuKhoaCols {
			ors = append(ors, fmt.Sprintf("%s LIKE ('%%'||f_khong_dau(%s)||'%%')", col, ph))
		}
		dieu = append(dieu, "("+strings.Join(ors, " OR ")+")")
	}

	// 2. locModel theo cột (kết hợp AND giữa các cột)
	for tenCot, lc := range yc.LocModel {
		cd, ok := def.Cols[tenCot]
		if !ok {
			return KetQuaDung{}, errs.CotNgoaiWL(fmt.Sprintf("Cột lọc không hợp lệ: %s", tenCot))
		}
		sql, err := dungLocCot(cd, lc, p)
		if err != nil {
			return KetQuaDung{}, err
		}
		dieu = append(dieu, sql)
	}

	where := "true"
	if len(dieu) > 0 {
		where = strings.Join(dieu, " AND ")
	}

	// 3. AND mảnh phạm vi (Lớp 2) SAU CÙNG — client không gỡ được (BR-07)
	if pv != nil && !pv.AllowAll && strings.TrimSpace(pv.SQL) != "" {
		pvSQL := doiSoPlaceholder(pv.SQL, len(p.args))
		p.args = append(p.args, pv.Args...)
		where = "(" + where + ") AND (" + pvSQL + ")"
	}

	// 4. ORDER BY (chỉ cột trong whitelist)
	order, err := dungSapXep(yc.SapModel, def)
	if err != nil {
		return KetQuaDung{}, err
	}

	return KetQuaDung{WhereSQL: where, OrderSQL: order, Args: p.args}, nil
}

// dungLocCot dựng mệnh đề cho một cột; hỗ trợ lồng 2 điều kiện (noi AND/OR).
func dungLocCot(cd CotDef, lc LocCot, p *thamSo) (string, error) {
	if lc.Noi != "" && lc.DieuKien1 != nil && lc.DieuKien2 != nil {
		noi := strings.ToUpper(lc.Noi)
		if noi != "AND" && noi != "OR" {
			return "", errs.DuLieuSai("Toán tử nối điều kiện phải là AND/OR")
		}
		s1, err := dungMotToanTu(cd, *lc.DieuKien1, p)
		if err != nil {
			return "", err
		}
		s2, err := dungMotToanTu(cd, *lc.DieuKien2, p)
		if err != nil {
			return "", err
		}
		return "(" + s1 + " " + noi + " " + s2 + ")", nil
	}
	return dungMotToanTu(cd, lc, p)
}

// dungMotToanTu kiểm toán tử theo whitelist (loại + cột) rồi dựng một điều kiện.
func dungMotToanTu(cd CotDef, lc LocCot, p *thamSo) (string, error) {
	loaiOps, ok := toanTuTheoLoai[cd.Loai]
	if !ok {
		return "", errs.DuLieuSai("Loại lọc không hỗ trợ: " + cd.Loai)
	}
	if !loaiOps[lc.ToanTu] {
		return "", errs.ToanTuSai(fmt.Sprintf("Toán tử %q không hợp lệ cho loại %s", lc.ToanTu, cd.Loai))
	}
	// cột chỉ cho phép đúng tập toán tử đã khai (thu hẹp theo màn hình)
	if !chuaToanTu(cd.Ops, lc.ToanTu) {
		return "", errs.ToanTuSai(fmt.Sprintf("Toán tử %q không được phép cho cột này", lc.ToanTu))
	}

	switch cd.Loai {
	case "text":
		return dungText(cd, lc, p)
	case "number", "date":
		return dungSoNgay(cd, lc, p)
	case "set":
		return dungSet(cd, lc, p)
	}
	return "", errs.DuLieuSai("Loại lọc không hỗ trợ")
}

func dungText(cd CotDef, lc LocCot, p *thamSo) (string, error) {
	s, ok := lc.GiaTri.(string)
	if !ok {
		return "", errs.DuLieuSai("Giá trị lọc văn bản phải là chuỗi")
	}
	ph := p.them(s)
	val := ph
	like := "ILIKE"
	if cd.KhongDau {
		val = "f_khong_dau(" + ph + ")"
		like = "LIKE" // cột *_kd đã bỏ dấu + chữ thường
	}
	switch lc.ToanTu {
	case "contains":
		return fmt.Sprintf("%s %s ('%%'||%s||'%%')", cd.Col, like, val), nil
	case "notContains":
		return fmt.Sprintf("%s NOT %s ('%%'||%s||'%%')", cd.Col, like, val), nil
	case "startsWith":
		return fmt.Sprintf("%s %s (%s||'%%')", cd.Col, like, val), nil
	case "endsWith":
		return fmt.Sprintf("%s %s ('%%'||%s)", cd.Col, like, val), nil
	case "equals":
		return fmt.Sprintf("%s = %s", cd.Col, val), nil
	case "notEqual":
		return fmt.Sprintf("%s <> %s", cd.Col, val), nil
	}
	return "", errs.ToanTuSai("Toán tử văn bản không hợp lệ")
}

var ssTheoToanTu = map[string]string{"eq": "=", "ne": "<>", "lt": "<", "le": "<=", "gt": ">", "ge": ">="}

func dungSoNgay(cd CotDef, lc LocCot, p *thamSo) (string, error) {
	if lc.ToanTu == "inRange" {
		if lc.GiaTri == nil || lc.GiaTriDen == nil {
			return "", errs.DuLieuSai("inRange cần gia_tri và gia_tri_den")
		}
		a := p.them(lc.GiaTri)
		b := p.them(lc.GiaTriDen)
		return fmt.Sprintf("%s BETWEEN %s AND %s", cd.Col, a, b), nil
	}
	op, ok := ssTheoToanTu[lc.ToanTu]
	if !ok {
		return "", errs.ToanTuSai("Toán tử số/ngày không hợp lệ")
	}
	if lc.GiaTri == nil {
		return "", errs.DuLieuSai("Thiếu giá trị lọc")
	}
	ph := p.them(lc.GiaTri)
	return fmt.Sprintf("%s %s %s", cd.Col, op, ph), nil
}

func dungSet(cd CotDef, lc LocCot, p *thamSo) (string, error) {
	arr, ok := lc.GiaTri.([]any)
	if !ok {
		return "", errs.DuLieuSai("Toán tử in cần giá trị là mảng")
	}
	if len(arr) == 0 {
		return "false", nil // tập rỗng không khớp gì
	}
	phs := make([]string, 0, len(arr))
	for _, v := range arr {
		phs = append(phs, p.them(v))
	}
	return fmt.Sprintf("%s IN (%s)", cd.Col, strings.Join(phs, ",")), nil
}

func dungSapXep(sap []SapCot, def LuoiDef) (string, error) {
	if len(sap) == 0 {
		sap = def.MacDinhSap
	}
	if len(sap) == 0 {
		return "", nil
	}
	var parts []string
	for _, s := range sap {
		cd, ok := def.Cols[s.Cot]
		if !ok {
			return "", errs.CotNgoaiWL("Cột sắp xếp không hợp lệ: " + s.Cot)
		}
		dir := strings.ToLower(s.Chieu)
		if dir != "asc" && dir != "desc" {
			dir = "asc"
		}
		parts = append(parts, cd.Col+" "+dir)
	}
	return strings.Join(parts, ", "), nil
}

func chuaToanTu(ops []string, op string) bool {
	if len(ops) == 0 {
		return true // không thu hẹp → cho mọi toán tử hợp lệ theo loại
	}
	for _, o := range ops {
		if o == op {
			return true
		}
	}
	return false
}

// doiSoPlaceholder tăng mọi $N trong sql thêm offset (ghép mảnh phạm vi vào sau).
// Chỉ xử lý chuỗi do hệ thống sinh (ký tự sau $ là chữ số) → an toàn.
func doiSoPlaceholder(sql string, offset int) string {
	if offset == 0 {
		return sql
	}
	var b strings.Builder
	for i := 0; i < len(sql); i++ {
		c := sql[i]
		if c != '$' {
			b.WriteByte(c)
			continue
		}
		j := i + 1
		for j < len(sql) && sql[j] >= '0' && sql[j] <= '9' {
			j++
		}
		if j == i+1 { // '$' không theo sau bởi số
			b.WriteByte(c)
			continue
		}
		var n int
		fmt.Sscanf(sql[i+1:j], "%d", &n)
		b.WriteString(fmt.Sprintf("$%d", n+offset))
		i = j - 1
	}
	return b.String()
}
