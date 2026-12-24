package secmw

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"

	"edms/src/shared/errs"
)

// bo là validator dùng chung (an toàn goroutine; khởi tạo một lần).
var (
	boMot sync.Once
	bo    *validator.Validate
)

func boXacThuc() *validator.Validate {
	boMot.Do(func() {
		bo = validator.New(validator.WithRequiredStructEnabled())
	})
	return bo
}

// DocVaXacThuc (LỚP 7 — Input Validation) giải mã JSON thân yêu cầu vào T rồi validate theo
// struct tag `validate:"..."`. Phòng thủ nhiều tầng trong MỘT helper dùng chung:
//
//   - DisallowUnknownFields: từ chối field LẠ → chống Mass Assignment (client không set được
//     trường ngoài DTO, ví dụ "isAdmin", "id").
//   - MaxBytesReader: nếu thân vượt ngưỡng (đã bọc ở LỚP 3), trả 413 THAN_QUA_LON.
//   - validator: tag thiếu/sai → 422 với danh sách viPham theo từng trường (RFC 9457).
//
// Trả (giá trị, nil) khi hợp lệ; (zero, *errs.LoiMien) khi lỗi — handler chỉ cần httpx.GhiLoi.
func DocVaXacThuc[T any](r *http.Request) (T, error) {
	var v T
	if r.Body == nil {
		return v, errs.DuLieuSai("Thiếu thân yêu cầu")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return v, LoiThanQuaLon()
		}
		// Thông điệp an toàn: không lộ chi tiết parser cho client.
		msg := "Thân yêu cầu JSON không hợp lệ"
		if s := err.Error(); strings.Contains(s, "unknown field") {
			msg = "Thân yêu cầu chứa trường không được phép"
		}
		return v, errs.Moi(errs.MaDuLieuSai, http.StatusUnprocessableEntity, msg)
	}
	if err := boXacThuc().Struct(v); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			vp := make([]errs.ViPhamTruong, 0, len(ve))
			for _, fe := range ve {
				vp = append(vp, errs.ViPhamTruong{
					Truong: fe.Field(),
					Ly:     lyDo(fe),
				})
			}
			return v, &errs.LoiMien{
				MaLoi: "XAC_THUC_SAI", HTTP: http.StatusUnprocessableEntity,
				ThongD: "Dữ liệu không hợp lệ", ViPham: vp,
			}
		}
		return v, errs.Moi("XAC_THUC_SAI", http.StatusUnprocessableEntity, "Dữ liệu không hợp lệ")
	}
	return v, nil
}

// lyDo diễn giải lỗi validator thành thông điệp ngắn, an toàn, dễ hiểu.
func lyDo(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "bắt buộc"
	case "email":
		return "email không hợp lệ"
	case "min":
		return "ngắn hơn mức tối thiểu (" + fe.Param() + ")"
	case "max":
		return "dài hơn mức tối đa (" + fe.Param() + ")"
	case "oneof":
		return "phải thuộc tập: " + fe.Param()
	case "len":
		return "độ dài phải là " + fe.Param()
	case "gt", "gte", "lt", "lte":
		return "ngoài khoảng cho phép (" + fe.Tag() + " " + fe.Param() + ")"
	default:
		return "không hợp lệ (" + fe.Tag() + ")"
	}
}
