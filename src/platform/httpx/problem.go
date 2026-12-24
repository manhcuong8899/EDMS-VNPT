// Package httpx cung cấp máy chủ HTTP, middleware và bộ ghi lỗi RFC 9457.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"edms/src/shared/errs"
)

// Problem là thân lỗi application/problem+json (RFC 9457) + mở rộng EDMS.
type Problem struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail,omitempty"`
	Instance string            `json:"instance,omitempty"`
	MaLoi    string            `json:"maLoi,omitempty"`
	ViPham   []viPhamTruongDTO `json:"viPham,omitempty"`
}

type viPhamTruongDTO struct {
	Truong string `json:"truong"`
	Ly     string `json:"ly"`
}

var tieuDeTheoMa = map[int]string{
	400: "Yêu cầu không hợp lệ",
	401: "Chưa xác thực",
	403: "Không đủ quyền",
	404: "Không tìm thấy",
	409: "Xung đột dữ liệu",
	413: "Thân yêu cầu quá lớn",
	422: "Dữ liệu không hợp lệ",
	429: "Quá nhiều yêu cầu",
	500: "Lỗi máy chủ",
	503: "Hết thời gian xử lý",
}

// GhiLoi ghi lỗi ra response theo RFC 9457. Không lộ chi tiết nội bộ cho client.
func GhiLoi(w http.ResponseWriter, r *http.Request, err error) {
	p := Problem{Status: 500, MaLoi: errs.MaLoiMayChu, Detail: "Lỗi không xác định"}
	var lm *errs.LoiMien
	if errors.As(err, &lm) {
		p.Status = lm.HTTP
		p.MaLoi = lm.MaLoi
		p.Detail = lm.ThongD
		for _, v := range lm.ViPham {
			p.ViPham = append(p.ViPham, viPhamTruongDTO{Truong: v.Truong, Ly: v.Ly})
		}
	} else {
		// Không phải LoiMien → lỗi 500 nội bộ: GHI nhật ký kỹ thuật (request_id + err),
		// KHÔNG lộ chi tiết cho client (m1).
		slog.Error("loi_may_chu",
			"request_id", MaYeuCau(r.Context()),
			"path", r.URL.Path,
			"err", err,
		)
	}
	p.Title = tieuDeTheoMa[p.Status]
	if p.Title == "" {
		p.Title = "Lỗi"
	}
	p.Type = "about:blank"
	p.Instance = r.URL.Path

	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// GhiJSON ghi dữ liệu thành công dạng JSON.
func GhiJSON(w http.ResponseWriter, ma int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(ma)
	_ = json.NewEncoder(w).Encode(v)
}

// GhiXlsx ghi một tệp .xlsx (đã dựng sẵn) ra response dạng tải xuống với tên tệp an toàn.
func GhiXlsx(w http.ResponseWriter, tenTep string, data []byte) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=\""+tenTepAnToan(tenTep)+"\"")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// tenTepAnToan loại ký tự nguy hiểm (CR/LF/quote/path) khỏi tên tệp header (chống header injection/path).
func tenTepAnToan(s string) string {
	if s == "" {
		return "export.xlsx"
	}
	repl := func(r rune) rune {
		switch r {
		case '"', '\\', '/', '\r', '\n', 0:
			return '_'
		}
		return r
	}
	out := ""
	for _, r := range s {
		out += string(repl(r))
	}
	return out
}
