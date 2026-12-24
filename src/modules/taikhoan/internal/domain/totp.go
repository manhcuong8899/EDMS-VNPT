package domain

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"hash"
	"net/url"
	"strings"
	"time"
)

// CauHinhTOTP là tham số một yếu tố TOTP (RFC 6238).
type CauHinhTOTP struct {
	ThuatToan string // SHA1 | SHA256 | SHA512
	SoChuSo   int    // 6 hoặc 8
	ChuKyGiay int    // thường 30
}

// MacDinhTOTP trả cấu hình TOTP mặc định (tương thích Google Authenticator).
func MacDinhTOTP() CauHinhTOTP { return CauHinhTOTP{ThuatToan: "SHA1", SoChuSo: 6, ChuKyGiay: 30} }

// SinhBiMatTOTP sinh bí mật TOTP ngẫu nhiên (20 byte) — base32 hoá để nhập tay/QR.
// Trả cả bytes (để mã hoá lưu) và dạng base32 (để dựng URI otpauth).
func SinhBiMatTOTP(randBytes func(int) []byte) (raw []byte, base32Secret string) {
	raw = randBytes(20)
	base32Secret = strings.TrimRight(base32.StdEncoding.EncodeToString(raw), "=")
	return raw, base32Secret
}

// MaTOTP sinh mã TOTP cho thời điểm t từ bí mật thô (RFC 6238 + HOTP RFC 4226).
func MaTOTP(biMat []byte, cfg CauHinhTOTP, t time.Time) string {
	if cfg.ChuKyGiay <= 0 {
		cfg.ChuKyGiay = 30
	}
	if cfg.SoChuSo <= 0 {
		cfg.SoChuSo = 6
	}
	counter := uint64(t.Unix()) / uint64(cfg.ChuKyGiay)
	return hotp(biMat, counter, cfg)
}

// KiemTOTP xác minh mã nhập với cửa sổ ±doLech chu kỳ (bù lệch đồng hồ). So HẰNG
// THỜI GIAN. Trả true nếu khớp ở một bước trong cửa sổ.
func KiemTOTP(biMat []byte, cfg CauHinhTOTP, maNhap string, t time.Time, doLech int) bool {
	maNhap = strings.TrimSpace(maNhap)
	if cfg.ChuKyGiay <= 0 {
		cfg.ChuKyGiay = 30
	}
	base := int64(t.Unix()) / int64(cfg.ChuKyGiay)
	for d := -doLech; d <= doLech; d++ {
		c := uint64(base + int64(d))
		if hmac.Equal([]byte(hotp(biMat, c, cfg)), []byte(maNhap)) {
			return true
		}
	}
	return false
}

// KiemTOTPBuoc như KiemTOTP nhưng trả BƯỚC (counter) khớp để lớp trên chống phát lại:
// chỉ chấp nhận bước > bước đã dùng gần nhất. ok=false nếu không khớp cửa sổ.
func KiemTOTPBuoc(biMat []byte, cfg CauHinhTOTP, maNhap string, t time.Time, doLech int) (buoc int64, ok bool) {
	maNhap = strings.TrimSpace(maNhap)
	if cfg.ChuKyGiay <= 0 {
		cfg.ChuKyGiay = 30
	}
	base := int64(t.Unix()) / int64(cfg.ChuKyGiay)
	for d := -doLech; d <= doLech; d++ {
		c := base + int64(d)
		if hmac.Equal([]byte(hotp(biMat, uint64(c), cfg)), []byte(maNhap)) {
			return c, true
		}
	}
	return 0, false
}

func hotp(biMat []byte, counter uint64, cfg CauHinhTOTP) string {
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)
	m := hmac.New(hamBam(cfg.ThuatToan), biMat)
	m.Write(msg[:])
	sum := m.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	bin := (uint32(sum[off]&0x7f) << 24) | (uint32(sum[off+1]) << 16) |
		(uint32(sum[off+2]) << 8) | uint32(sum[off+3])
	mod := uint32(1)
	for i := 0; i < cfg.SoChuSo; i++ {
		mod *= 10
	}
	return fmt.Sprintf("%0*d", cfg.SoChuSo, bin%mod)
}

func hamBam(thuatToan string) func() hash.Hash {
	switch strings.ToUpper(thuatToan) {
	case "SHA256":
		return sha256.New
	case "SHA512":
		return sha512.New
	default:
		return sha1.New
	}
}

// URIOtpauth dựng URI otpauth:// để hiển thị QR ghi danh (RFC — key uri format).
// Bí mật chỉ hiển thị MỘT LẦN cho người dùng; không lưu dạng rõ phía client.
func URIOtpauth(phatHanh, taiKhoan, base32Secret string, cfg CauHinhTOTP) string {
	nhan := url.PathEscape(phatHanh + ":" + taiKhoan)
	v := url.Values{}
	v.Set("secret", base32Secret)
	v.Set("issuer", phatHanh)
	v.Set("algorithm", strings.ToUpper(cfg.ThuatToan))
	v.Set("digits", fmt.Sprint(cfg.SoChuSo))
	v.Set("period", fmt.Sprint(cfg.ChuKyGiay))
	return "otpauth://totp/" + nhan + "?" + v.Encode()
}
