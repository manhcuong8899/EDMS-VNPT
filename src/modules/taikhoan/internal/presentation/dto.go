// Package presentation là HTTP handler của module tài khoản (DTO tách khỏi domain,
// lỗi RFC 9457). Phơi cookie __Host- + CSRF; mọi phạm vi/đặc quyền suy từ phiên.
package presentation

import (
	"net/http"
	"time"

	"edms/src/modules/taikhoan/internal/application"
	"edms/src/modules/taikhoan/internal/domain"
)

// Tên cookie — tiền tố __Host- buộc Secure + Path=/ + không Domain (ASVS, SD-02 §3.3).
const (
	CookiePhien = "__Host-edms_session"
	CookieCSRF  = "__Host-edms_csrf"
)

type nguoiDungDTO struct {
	ID          int64   `json:"id"`
	TenDangNhap string  `json:"tenDangNhap"`
	HoTen       string  `json:"hoTen"`
	Email       *string `json:"email"`
	LoaiTk      string  `json:"loaiTk"`
	Active      bool    `json:"active"`
	BiKhoa      bool    `json:"biKhoa"`
	PhaiDoiMk   bool    `json:"phaiDoiMk"`
	NgonNgu     string  `json:"ngonNgu"`
}

func toNguoiDungDTO(n domain.NguoiDung) nguoiDungDTO {
	return nguoiDungDTO{
		ID: n.ID, TenDangNhap: n.TenDangNhap, HoTen: n.HoTen, Email: n.Email,
		LoaiTk: n.LoaiTk, Active: n.Active, BiKhoa: n.BiKhoa, PhaiDoiMk: n.PhaiDoiMK, NgonNgu: n.NgonNgu,
	}
}

type ketQuaDangNhapDTO struct {
	TrangThai     string        `json:"trangThai"`
	CanOTP        bool          `json:"canOTP"`
	Can2yt        bool          `json:"can2yt"`
	PhuongThuc2yt []string      `json:"phuongThuc2yt,omitempty"`
	GhiDanh2yt    bool          `json:"ghiDanh2yt"`
	ThachThuc     string        `json:"thachThuc,omitempty"`
	PhaiDoiMk     bool          `json:"phaiDoiMk"`
	NguoiDung     *nguoiDungDTO `json:"nguoiDung,omitempty"`
}

func toKetQuaDTO(kq *application.KetQuaDangNhap) ketQuaDangNhapDTO {
	d := ketQuaDangNhapDTO{
		TrangThai: kq.TrangThai, CanOTP: kq.CanOTP, Can2yt: kq.Can2YT,
		PhuongThuc2yt: kq.PhuongThuc2YT, GhiDanh2yt: kq.GhiDanh2YT,
		ThachThuc: kq.ThachThuc, PhaiDoiMk: kq.PhaiDoiMK,
	}
	if kq.NguoiDung != nil {
		nd := toNguoiDungDTO(*kq.NguoiDung)
		d.NguoiDung = &nd
	}
	return d
}

// datCookiePhien đặt cookie phiên __Host- (HttpOnly; Secure; SameSite=Lax).
func datCookiePhien(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: CookiePhien, Value: token, Path: "/",
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

// datCookieCSRF đặt cookie CSRF (ĐỌC được bởi JS để gửi lại qua header — double-submit).
func datCookieCSRF(w http.ResponseWriter, csrf string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: CookieCSRF, Value: csrf, Path: "/",
		HttpOnly: false, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

func xoaCookie(w http.ResponseWriter, ten string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name: ten, Value: "", Path: "/", MaxAge: -1, Expires: time.Unix(0, 0),
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}
