// Package excel là GÓI DÙNG CHUNG cho nhập/xuất Excel (.xlsx) toàn hệ EDMS.
//
// Trách nhiệm:
//   - Xuất: dựng tệp .xlsx từ danh sách cột (Cot) + các dòng dữ liệu, CÓ chống
//     Excel/CSV injection (escape giá trị bắt đầu bằng = + - @ hoặc ký tự điều khiển).
//   - Nhập: đọc .xlsx, ÁNH XẠ CỘT theo tiêu đề (map cột) về khoá logic, trả từng
//     dòng kèm SỐ DÒNG để báo lỗi theo dòng/cột.
//   - Tiện ích kiểm hợp lệ ô (bắt buộc, kiểu số/bool) và bộ tích luỹ lỗi theo dòng.
//
// Gói KHÔNG import pgx/http/phanquyen — mỗi module tự nối handler + kiểm khoá ngoại
// (FK) + kiểm phạm vi ở tầng application/infrastructure của mình.
package excel

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Loai ô theo nghiệp vụ nhập/xuất.
const (
	LoaiText = "text"
	LoaiSo   = "number"
	LoaiBool = "bool"
	LoaiNgay = "date"
)

// Cot khai báo MỘT cột xuất/nhập: khoá logic (map tới field dữ liệu) + tiêu đề hiển thị.
type Cot struct {
	Khoa    string // khoá logic (map[khoa] khi đọc/ghi)
	TieuDe  string // tiêu đề cột trên hàng đầu của sheet
	Loai    string // text|number|bool|date (rỗng = text) — chỉ gợi ý định dạng/khi parse
	BatBuoc bool   // nhập: ô trống → lỗi "bắt buộc"
}

// SheetMacDinh là tên sheet mặc định khi không chỉ định.
const SheetMacDinh = "Sheet1"

// TranDongXuat là trần số dòng xuất một lần (chống DoS theo bộ nhớ khi xuất).
const TranDongXuat = 50000

// EscapeCongThuc chống Excel/CSV formula injection: nếu chuỗi bắt đầu bằng một trong các
// ký tự khởi đầu công thức (= + - @) hoặc ký tự điều khiển (TAB/CR), thêm dấu nháy đơn
// phía trước để ứng dụng bảng tính coi đó là VĂN BẢN, không thực thi công thức.
// Ví dụ: "=cmd|' /c calc'!A1" → "'=cmd|' /c calc'!A1".
func EscapeCongThuc(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

// oChuoi chuyển một giá trị ô bất kỳ thành chuỗi hiển thị (đã escape công thức cho text).
func oChuoi(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return EscapeCongThuc(x)
	case bool:
		if x {
			return "TRUE"
		}
		return "FALSE"
	case int:
		return strconv.Itoa(x)
	case int64:
		return strconv.FormatInt(x, 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case *int64:
		if x == nil {
			return ""
		}
		return strconv.FormatInt(*x, 10)
	case *string:
		if x == nil {
			return ""
		}
		return EscapeCongThuc(*x)
	case fmt.Stringer:
		return EscapeCongThuc(x.String())
	default:
		return EscapeCongThuc(fmt.Sprintf("%v", v))
	}
}

// XuatXlsx dựng tệp .xlsx (trả []byte) từ cột + các dòng dữ liệu (map[khoa]giá trị).
// Hàng 1 là tiêu đề cột; từ hàng 2 là dữ liệu theo đúng thứ tự cols.
// Mọi giá trị chuỗi đều đi qua EscapeCongThuc (chống injection). Vượt TranDongXuat → lỗi.
func XuatXlsx(sheet string, cols []Cot, rows []map[string]any) ([]byte, error) {
	if len(rows) > TranDongXuat {
		return nil, fmt.Errorf("vượt trần số dòng xuất (%d > %d)", len(rows), TranDongXuat)
	}
	if sheet == "" {
		sheet = SheetMacDinh
	}
	f := excelize.NewFile()
	defer f.Close()
	// excelize tạo sẵn "Sheet1"; đổi tên nếu cần.
	if sheet != "Sheet1" {
		if err := f.SetSheetName("Sheet1", sheet); err != nil {
			return nil, err
		}
	}
	// Hàng tiêu đề.
	for c, col := range cols {
		cell, err := excelize.CoordinatesToCellName(c+1, 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellStr(sheet, cell, EscapeCongThuc(col.TieuDe)); err != nil {
			return nil, err
		}
	}
	// Dữ liệu.
	for r, row := range rows {
		for c, col := range cols {
			cell, err := excelize.CoordinatesToCellName(c+1, r+2)
			if err != nil {
				return nil, err
			}
			// Luôn ghi dạng chuỗi đã escape để không ô nào bị diễn giải thành công thức.
			if err := f.SetCellStr(sheet, cell, oChuoi(row[col.Khoa])); err != nil {
				return nil, err
			}
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// MauXlsx dựng TỆP MẪU (template) chỉ gồm hàng tiêu đề — cho người dùng tải về điền dữ liệu.
func MauXlsx(sheet string, cols []Cot) ([]byte, error) {
	return XuatXlsx(sheet, cols, nil)
}

// DongDoc là một dòng dữ liệu đã đọc: số dòng (1-based theo sheet, gồm hàng tiêu đề) + ô theo khoá.
type DongDoc struct {
	SoDong int               // số dòng thật trên sheet (hàng tiêu đề = 1, dữ liệu từ 2)
	O      map[string]string // khoá logic → giá trị chuỗi (đã TrimSpace)
}

// KetQuaDoc là kết quả đọc một sheet đã ánh xạ cột.
type KetQuaDoc struct {
	TieuDe []string  // tiêu đề thực trên hàng 1
	Dong   []DongDoc // các dòng dữ liệu
}

// DocXlsx đọc .xlsx từ reader, ÁNH XẠ CỘT theo tiêu đề (so khớp TieuDe sau TrimSpace,
// không phân biệt hoa thường) về khoá logic. Các cột BatBuoc PHẢI có mặt trong tiêu đề,
// nếu thiếu → trả lỗi (mẫu sai). Dòng trống hoàn toàn bị bỏ qua.
func DocXlsx(r io.Reader, cols []Cot) (*KetQuaDoc, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("tệp Excel không hợp lệ: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("tệp Excel không có sheet nào")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("sheet rỗng (thiếu hàng tiêu đề)")
	}
	header := rows[0]

	// Ánh xạ: với mỗi cột khai báo, tìm CHỈ SỐ cột trong header khớp tiêu đề.
	viTri := make(map[string]int, len(cols)) // khoa → index cột
	for _, col := range cols {
		idx := -1
		for i, h := range header {
			if chuanTieuDe(h) == chuanTieuDe(col.TieuDe) {
				idx = i
				break
			}
		}
		if idx < 0 {
			if col.BatBuoc {
				return nil, fmt.Errorf("thiếu cột bắt buộc %q trong tệp", col.TieuDe)
			}
			continue // cột không bắt buộc, bỏ qua
		}
		viTri[col.Khoa] = idx
	}

	out := &KetQuaDoc{TieuDe: header}
	for ri := 1; ri < len(rows); ri++ {
		raw := rows[ri]
		o := make(map[string]string, len(viTri))
		coDuLieu := false
		for khoa, idx := range viTri {
			val := ""
			if idx < len(raw) {
				val = strings.TrimSpace(raw[idx])
			}
			if val != "" {
				coDuLieu = true
			}
			o[khoa] = val
		}
		if !coDuLieu {
			continue // dòng trống → bỏ qua
		}
		out.Dong = append(out.Dong, DongDoc{SoDong: ri + 1, O: o})
	}
	return out, nil
}

func chuanTieuDe(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// ---- Tiện ích kiểm hợp lệ ô (dùng ở tầng application của module) ----

// LoiDong mô tả MỘT lỗi hợp lệ theo dòng/cột để báo cáo nhập.
type LoiDong struct {
	Dong int    `json:"dong"`
	Cot  string `json:"cot"`
	Ly   string `json:"ly"`
}

// BoLoi tích luỹ lỗi theo dòng (helper dựng báo cáo dry-run / nhập thật).
type BoLoi struct {
	ds []LoiDong
}

// Them thêm một lỗi.
func (b *BoLoi) Them(dong int, cot, ly string) {
	b.ds = append(b.ds, LoiDong{Dong: dong, Cot: cot, Ly: ly})
}

// Co trả true nếu đang có lỗi.
func (b *BoLoi) Co() bool { return len(b.ds) > 0 }

// DanhSach trả danh sách lỗi (không nil để serialise JSON gọn).
func (b *BoLoi) DanhSach() []LoiDong {
	if b.ds == nil {
		return []LoiDong{}
	}
	return b.ds
}

// ParseSo phân tích ô thành int64; rỗng trả (0,false,nil-như-không-có); sai kiểu → lỗi.
func ParseSo(s string) (int64, bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false, fmt.Errorf("không phải số nguyên hợp lệ")
	}
	return n, true, nil
}

// ParseBool phân tích ô thành bool (chấp nhận true/false/1/0/co/khong/x), rỗng → (false,false).
func ParseBool(s string) (giaTri, coMat bool, err error) {
	t := strings.ToLower(strings.TrimSpace(s))
	if t == "" {
		return false, false, nil
	}
	switch t {
	case "true", "1", "x", "co", "có", "yes", "y":
		return true, true, nil
	case "false", "0", "khong", "không", "no", "n":
		return false, true, nil
	}
	return false, false, fmt.Errorf("không phải giá trị đúng/sai hợp lệ")
}
