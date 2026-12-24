// Package config nạp cấu hình từ BIẾN MÔI TRƯỜNG (DEV-01 §4).
// KHÔNG gán cứng bí mật/URL môi trường trong mã nguồn.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// CauHinh là cấu hình ứng dụng đọc từ môi trường.
type CauHinh struct {
	DSN        string // chuỗi kết nối PostgreSQL (EDMS_DB_URL hoặc dựng từ EDMS_DB_*)
	DiaChiHTTP string // EDMS_HTTP_ADDR, ví dụ ":8080"
	MoiTruong  string // EDMS_ENV: dev|staging|prod
	// HeaderNguoiDungTam: tên header middleware phiên TẠM đọc tên đăng nhập (giữ cho tương thích; slice 2 dùng phiên thật).
	HeaderNguoiDungTam string
	// CookieSecure: đặt thuộc tính Secure cho cookie __Host- (mặc định true; chỉ hạ khi thử cục bộ qua HTTP).
	CookieSecure bool
	// HeaderInternet: tên header do RP-01 đặt để suy quaInternet (buộc 2FA); rỗng = không suy từ header.
	HeaderInternet string
	// PhatHanh2FA: issuer hiển thị trên app xác thực TOTP.
	PhatHanh2FA string
}

// Nap đọc cấu hình từ môi trường, áp mặc định an toàn cho phát triển.
func Nap() (CauHinh, error) {
	c := CauHinh{
		DSN:                env("EDMS_DB_URL", ""),
		DiaChiHTTP:         env("EDMS_HTTP_ADDR", ":8080"),
		MoiTruong:          env("EDMS_ENV", "dev"),
		HeaderNguoiDungTam: env("EDMS_HEADER_NGUOI_DUNG_TAM", "X-Nguoi-Dung"),
		CookieSecure:       envBool("EDMS_COOKIE_SECURE", true),
		HeaderInternet:     env("EDMS_HEADER_INTERNET", ""),
		PhatHanh2FA:        env("EDMS_2FA_ISSUER", "EDMS"),
	}
	if c.DSN == "" {
		host := env("EDMS_DB_HOST", "127.0.0.1")
		port := envInt("EDMS_DB_PORT", 5432)
		user := env("EDMS_DB_USER", "postgres")
		pass := env("EDMS_DB_PASSWORD", "")
		name := env("EDMS_DB_NAME", "edms")
		ssl := env("EDMS_DB_SSLMODE", "disable")
		var b strings.Builder
		fmt.Fprintf(&b, "host=%s port=%d user=%s dbname=%s sslmode=%s", host, port, user, name, ssl)
		if pass != "" {
			fmt.Fprintf(&b, " password=%s", pass)
		}
		c.DSN = b.String()
	}
	return c, nil
}

// LaDev cho biết môi trường có phải phát triển (bật endpoint dev-only).
func (c CauHinh) LaDev() bool { return c.MoiTruong == "dev" }

func env(k, def string) string {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v
	}
	return def
}

func envBool(k string, def bool) bool {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		return v == "true" || v == "1"
	}
	return def
}

func envInt(k string, def int) int {
	if v, ok := os.LookupEnv(k); ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
