package presentation

import (
	"encoding/json"
	"net/http"
)

// docJSON giải mã JSON thân yêu cầu cho DTO lưới (bỏ qua lỗi → dùng rỗng).
func docJSON(r *http.Request, v any) bool {
	if r.Body == nil {
		return false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v) == nil
}
