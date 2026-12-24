package secmw

import (
	"net"
	"net/http"
	"strings"
)

// IPKhach lấy IP máy khách AN TOÀN cho mục đích rate-limit/ghi log.
//
// Nguyên tắc: chỉ tin header X-Forwarded-For khi hệ thống chạy SAU reverse proxy tin cậy.
// soProxyTinCay = số RP tin cậy phía trước:
//   - 0: KHÔNG tin header (client có thể giả mạo) → luôn dùng RemoteAddr.
//   - n>0: XFF có dạng "client, proxy1, ..., proxyN"; proxy thêm IP vào CUỐI, nên IP thật
//     là phần tử thứ n tính TỪ PHẢI. Lấy đúng vị trí đó để kẻ tấn công không chèn IP giả
//     ở đầu nhằm né rate-limit (mỗi IP giả = một bucket mới).
//
// Nếu XFF thiếu/không đủ phần tử, lùi về RemoteAddr (an toàn mặc định).
func IPKhach(r *http.Request, soProxyTinCay int) string {
	if soProxyTinCay > 0 {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			phan := strings.Split(xff, ",")
			for i := range phan {
				phan[i] = strings.TrimSpace(phan[i])
			}
			idx := len(phan) - soProxyTinCay
			if idx >= 0 && idx < len(phan) && phan[idx] != "" {
				if ip := net.ParseIP(phan[idx]); ip != nil {
					return phan[idx]
				}
			}
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
