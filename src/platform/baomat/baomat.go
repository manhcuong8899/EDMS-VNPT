// Package baomat gom nguyên thuỷ bảo mật dùng chung ở máy chủ: HMAC (băm OTP/CSRF),
// AEAD (mã hoá bí mật TOTP bằng KEK ngoài CSDL), so sánh HẰNG THỜI GIAN và sinh ngẫu
// nhiên bằng CSPRNG. Khoá nạp từ BIẾN MÔI TRƯỜNG (DEV-01 §4) — KHÔNG gán cứng bí mật.
//
// - EDMS_HMAC_KEY : khoá HMAC-SHA256 (hex, ≥32 byte) cho băm OTP/mã khôi phục + CSRF.
// - EDMS_KEK      : khoá mã hoá khoá (hex, đúng 32 byte) cho AES-256-GCM bọc bí mật TOTP.
//
// Khi thiếu (chỉ phát triển/kiểm thử) → sinh khoá EPHEMERAL + báo laTam=true để lớp trên
// CẢNH BÁO; môi trường thật BẮT BUỘC cấu hình (khởi động sẽ từ chối nếu không dev).
package baomat

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

// Khoa giữ khoá HMAC + bộ AEAD (AES-256-GCM) đã khởi tạo sẵn.
type Khoa struct {
	hmacKey []byte
	aead    cipher.AEAD
}

// MoiKhoa dựng bộ khoá từ khoá HMAC (≥32 byte) và KEK (đúng 32 byte).
func MoiKhoa(hmacKey, kek []byte) (*Khoa, error) {
	if len(hmacKey) < 32 {
		return nil, fmt.Errorf("khoá HMAC phải ≥32 byte, nhận %d", len(hmacKey))
	}
	if len(kek) != 32 {
		return nil, fmt.Errorf("KEK phải đúng 32 byte (AES-256), nhận %d", len(kek))
	}
	blk, err := aes.NewCipher(kek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		return nil, err
	}
	return &Khoa{hmacKey: append([]byte(nil), hmacKey...), aead: gcm}, nil
}

// NapTuMoiTruong nạp khoá từ EDMS_HMAC_KEY/EDMS_KEK; nếu thiếu → sinh ephemeral và
// trả laTam=true (chỉ hợp lệ cho dev/test; prod phải cấu hình đủ).
func NapTuMoiTruong() (k *Khoa, laTam bool, err error) {
	hm, hmOK := docHex("EDMS_HMAC_KEY")
	kek, kekOK := docHex("EDMS_KEK")
	if hmOK && kekOK {
		k, err = MoiKhoa(hm, kek)
		return k, false, err
	}
	// Thiếu khoá → sinh ephemeral cho phát triển/kiểm thử.
	if !hmOK {
		hm = NgauNhien(32)
	}
	if !kekOK || len(kek) != 32 {
		kek = NgauNhien(32)
	}
	k, err = MoiKhoa(hm, kek)
	return k, true, err
}

func docHex(ten string) ([]byte, bool) {
	v, ok := os.LookupEnv(ten)
	if !ok || v == "" {
		return nil, false
	}
	b, err := hex.DecodeString(v)
	if err != nil {
		return nil, false
	}
	return b, true
}

// HMAC trả HMAC-SHA256(khoá, data) — dùng băm OTP/mã khôi phục + token CSRF.
func (k *Khoa) HMAC(data []byte) []byte {
	m := hmac.New(sha256.New, k.hmacKey)
	m.Write(data)
	return m.Sum(nil)
}

// HMACHex trả HMAC dạng hex (char(64) để lưu *_hash).
func (k *Khoa) HMACHex(data []byte) string {
	return hex.EncodeToString(k.HMAC(data))
}

// Seal mã hoá plain bằng AES-256-GCM, trả nonce||ciphertext (không lưu rõ bí mật).
func (k *Khoa) Seal(plain []byte) []byte {
	nonce := NgauNhien(k.aead.NonceSize())
	ct := k.aead.Seal(nil, nonce, plain, nil)
	out := make([]byte, 0, len(nonce)+len(ct))
	out = append(out, nonce...)
	out = append(out, ct...)
	return out
}

// Open giải mã blob (nonce||ciphertext) do Seal tạo.
func (k *Khoa) Open(blob []byte) ([]byte, error) {
	ns := k.aead.NonceSize()
	if len(blob) < ns {
		return nil, errors.New("blob mã hoá quá ngắn")
	}
	return k.aead.Open(nil, blob[:ns], blob[ns:], nil)
}

// BangNhauHex so sánh HẰNG THỜI GIAN hai chuỗi hex (chống đo thời gian).
func BangNhauHex(a, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}

// BangNhau so sánh hằng thời gian hai lát byte.
func BangNhau(a, b []byte) bool { return hmac.Equal(a, b) }

// NgauNhien sinh n byte ngẫu nhiên bằng CSPRNG (panic nếu nguồn entropy lỗi).
func NgauNhien(n int) []byte {
	b := make([]byte, n)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic("baomat: nguồn ngẫu nhiên lỗi: " + err.Error())
	}
	return b
}
