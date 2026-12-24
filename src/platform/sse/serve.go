package sse

import (
	"fmt"
	"net/http"
	"time"
)

// KiemOrigin kiểm Origin của kết nối SSE khớp Host (chống CSWSH/đọc chéo site).
// Cho phép khi không có Origin (truy cập cùng site / công cụ dòng lệnh thử nghiệm).
func KiemOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	// So khớp hậu tố Host (Origin dạng scheme://host[:port]).
	return len(o) >= len(r.Host) && o[len(o)-len(r.Host):] == r.Host
}

// PhucVu phục vụ một kết nối SSE một chiều: ghi tiêu đề, đẩy sự kiện từ ch cho tới khi
// client ngắt (r.Context().Done) hoặc kênh đóng. Gửi nhịp tim định kỳ để giữ kết nối.
// Bên gọi chịu trách nhiệm xác thực + kiểm quyền + DangKy/huỷ đăng ký TRƯỚC khi gọi.
func PhucVu(w http.ResponseWriter, r *http.Request, ch <-chan SuKien) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming không được hỗ trợ", http.StatusInternalServerError)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, ": ket noi\n\n")
	fl.Flush()

	tim := time.NewTicker(25 * time.Second)
	defer tim.Stop()
	ctx := r.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tim.C:
			fmt.Fprint(w, ": tim\n\n")
			fl.Flush()
		case sk, mo := <-ch:
			if !mo {
				return
			}
			if sk.Ten != "" {
				fmt.Fprintf(w, "event: %s\n", sk.Ten)
			}
			if sk.ID != "" {
				fmt.Fprintf(w, "id: %s\n", sk.ID)
			}
			fmt.Fprintf(w, "data: %s\n\n", sk.Data)
			fl.Flush()
		}
	}
}
