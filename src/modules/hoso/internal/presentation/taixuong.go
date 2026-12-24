package presentation

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"strings"

	"edms/src/platform/baomat"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
)

// lamSachTenTep loại thành phần đường dẫn, ký tự điều khiển và dấu nháy khỏi tên tệp trước khi
// đặt vào header Content-Disposition (chống header injection / path traversal hiển thị).
func lamSachTenTep(ten string) string {
	ten = strings.ReplaceAll(ten, "\\", "/")
	if i := strings.LastIndex(ten, "/"); i >= 0 {
		ten = ten[i+1:]
	}
	var b strings.Builder
	for _, r := range ten {
		if r < 0x20 || r == 0x7f || r == '"' {
			continue
		}
		b.WriteRune(r)
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "tep"
	}
	return out
}

// hanURLTai là thời hạn URL ký tải xuống (15' — BR-12).
const hanURLTai = 15 * time.Minute

// chuKyTai dựng chữ ký HMAC cho URL tải xuống tài liệu: HMAC(khoa, "taixuong|<id>|<exp>").
func (h *Handler) chuKyTai(taiLieuID, exp int64) string {
	msg := fmt.Sprintf("taixuong|%d|%d", taiLieuID, exp)
	return h.khoa.HMACHex([]byte(msg))
}

// URLTai GET /tai-lieu/{id}/url-tai — kiểm quyền máy chủ (Lớp 1 + Lớp 2 theo tài liệu) TRƯỚC
// rồi mới ký URL hết hạn 15' (BR-12, REQ-27). Không lộ khoá kho.
func (h *Handler) URLTai(w http.ResponseWriter, r *http.Request) {
	if !h.can(w, r, "PERM.I.6.DOWNLOAD") {
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.kiemPhamViTaiLieu(r, id); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	exp := time.Now().Add(hanURLTai).Unix()
	sig := h.chuKyTai(id, exp)
	url := fmt.Sprintf("/tai-lieu/%d/tai-xuong?exp=%d&sig=%s", id, exp, sig)
	httpx.GhiJSON(w, http.StatusOK, map[string]any{
		"url":       url,
		"hetHanLuc": time.Unix(exp, 0).UTC().Format(time.RFC3339),
	})
}

// TaiXuong GET /tai-lieu/{id}/tai-xuong — STREAM tệp của phiên bản hiện tại.
// Hai đường kiểm quyền (đều máy chủ): (1) URL ĐÃ KÝ hợp lệ còn hạn; hoặc (2) kiểm trực tiếp
// Lớp 1 + Lớp 2 từ phiên. KHÔNG nạp toàn bộ tệp vào RAM (io.Copy theo luồng).
func (h *Handler) TaiXuong(w http.ResponseWriter, r *http.Request) {
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	sig := r.URL.Query().Get("sig")
	if sig != "" {
		// Đường URL ký: xác minh chữ ký + hạn (đã Authorize khi phát URL).
		if !h.xacMinhChuKy(id, r.URL.Query().Get("exp"), sig) {
			httpx.GhiLoi(w, r, errs.PDPDeny("URL tải không hợp lệ hoặc đã hết hạn"))
			return
		}
	} else {
		// Đường trực tiếp: kiểm quyền từ phiên.
		if !h.can(w, r, "PERM.I.6.DOWNLOAD") {
			return
		}
		if err := h.kiemPhamViTaiLieu(r, id); err != nil {
			httpx.GhiLoi(w, r, err)
			return
		}
	}

	ten, contentType, rc, err := h.svc.MoTepTaiLieu(r.Context(), id)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	defer rc.Close()

	if contentType == "" {
		contentType = "application/octet-stream"
	}
	// Tên tệp đã làm sạch (chống header injection / path trong Content-Disposition).
	tenAnToan := lamSachTenTep(ten)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "attachment; filename=\""+tenAnToan+"\"")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, rc)
}

func (h *Handler) xacMinhChuKy(id int64, expStr, sig string) bool {
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil {
		return false
	}
	if time.Now().Unix() > exp {
		return false
	}
	return baomat.BangNhauHex(h.chuKyTai(id, exp), sig)
}
