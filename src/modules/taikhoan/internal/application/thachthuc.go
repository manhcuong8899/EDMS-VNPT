package application

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"edms/src/platform/baomat"
)

// Thách thức (challenge) PHI TRẠNG THÁI, ký HMAC: gắn bước 2 (2FA/ghi danh) với đúng lần
// đăng nhập của đúng người dùng, ngắn hạn — KHÔNG phải mã phiên. Không cần bảng lưu.
const (
	MucThachThuc2YT     = "2YT"      // đã ghi danh → xác minh yếu tố thứ hai
	MucThachThucGhiDanh = "GHI_DANH" // buộc 2FA nhưng chưa ghi danh → ép ghi danh trước
	hanThachThucPhut    = 5
)

type thanThachThuc struct {
	UID int64  `json:"uid"`
	Muc string `json:"muc"`
	JTI string `json:"jti"` // mã duy nhất mỗi thách thức → theo dõi dùng-một-lần/khoá thử sai
	Exp int64  `json:"exp"` // unix giây
}

// TaoThachThuc ký một thách thức cho người dùng + mục đích, hạn 5 phút. Mỗi thách thức
// mang một JTI ngẫu nhiên để lớp trên theo dõi số lần thử và huỷ sau khi dùng (H-1).
func TaoThachThuc(khoa *baomat.Khoa, uid int64, muc string) string {
	body := thanThachThuc{
		UID: uid, Muc: muc, JTI: hex.EncodeToString(baomat.NgauNhien(16)),
		Exp: time.Now().Add(hanThachThucPhut * time.Minute).Unix(),
	}
	raw, _ := json.Marshal(body)
	payload := base64.RawURLEncoding.EncodeToString(raw)
	sig := base64.RawURLEncoding.EncodeToString(khoa.HMAC([]byte(payload)))
	return payload + "." + sig
}

// MoThachThuc xác thực chữ ký + hạn; trả uid/muc/jti nếu hợp lệ.
func MoThachThuc(khoa *baomat.Khoa, token string) (uid int64, muc, jti string, ok bool) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 {
		return 0, "", "", false
	}
	mongDoi := base64.RawURLEncoding.EncodeToString(khoa.HMAC([]byte(parts[0])))
	if !baomat.BangNhauHex(mongDoi, parts[1]) {
		return 0, "", "", false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0, "", "", false
	}
	var body thanThachThuc
	if err := json.Unmarshal(raw, &body); err != nil {
		return 0, "", "", false
	}
	if time.Now().Unix() > body.Exp {
		return 0, "", "", false
	}
	return body.UID, body.Muc, body.JTI, true
}

// HetHanThachThuc trả mốc hết hạn chuẩn của một thách thức (để lưu cùng JTI khi theo dõi).
func HetHanThachThuc(now time.Time) time.Time {
	return now.Add(hanThachThucPhut * time.Minute)
}
