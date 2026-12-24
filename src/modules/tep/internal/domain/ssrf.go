package domain

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// LoiSSRF là lỗi chặn đích kết nối ra ngoài nguy hiểm (SSRF — ATTT-01).
type LoiSSRF string

func (e LoiSSRF) Error() string { return string(e) }

// KiemIPNoiBo trả true nếu ip thuộc dải KHÔNG được phép làm đích outbound do người dùng điều
// khiển: loopback, link-local (gồm 169.254.169.254 metadata), riêng tư (RFC1918/ULA),
// unspecified, multicast. Dùng để chặn SSRF khi (và chỉ khi) có chức năng tải theo URL do
// người dùng cung cấp.
func KiemIPNoiBo(ip net.IP) bool {
	if ip == nil {
		return true // không phân giải được → coi là không an toàn
	}
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() || ip.IsUnspecified() || ip.IsPrivate() {
		return true
	}
	// Dải metadata điện toán đám mây (phòng khi IsLinkLocalUnicast đổi) + CGNAT 100.64/10.
	if v4 := ip.To4(); v4 != nil {
		if v4[0] == 169 && v4[1] == 254 {
			return true
		}
		if v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
			return true
		}
	}
	return false
}

// KiemURLRaNgoai kiểm một URL do NGƯỜI DÙNG cung cấp trước khi kết nối ra ngoài: chỉ cho
// http/https, có host, và mọi IP phân giải được KHÔNG thuộc dải nội bộ/metadata (SSRF).
// Hiện đợt 1 chưa có chức năng tải theo URL người dùng; hàm này để SẴN cho điểm tích hợp đó.
func KiemURLRaNgoai(raw string, phanGiai func(host string) ([]net.IP, error)) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return LoiSSRF("URL không hợp lệ")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return LoiSSRF("chỉ cho phép http/https")
	}
	host := u.Hostname()
	if host == "" {
		return LoiSSRF("URL thiếu host")
	}
	if strings.EqualFold(host, "localhost") {
		return LoiSSRF("đích localhost bị chặn")
	}
	// Nếu host là IP literal → kiểm trực tiếp.
	if ip := net.ParseIP(host); ip != nil {
		if KiemIPNoiBo(ip) {
			return LoiSSRF(fmt.Sprintf("đích %s thuộc dải nội bộ (SSRF)", host))
		}
		return nil
	}
	if phanGiai == nil {
		return LoiSSRF("thiếu bộ phân giải DNS để kiểm đích")
	}
	ips, err := phanGiai(host)
	if err != nil || len(ips) == 0 {
		return LoiSSRF("không phân giải được host")
	}
	for _, ip := range ips {
		if KiemIPNoiBo(ip) {
			return LoiSSRF(fmt.Sprintf("đích %s phân giải tới IP nội bộ (SSRF)", host))
		}
	}
	return nil
}
