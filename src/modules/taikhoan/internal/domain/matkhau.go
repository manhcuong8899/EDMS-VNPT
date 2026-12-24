// Package domain chứa quy tắc thuần của tài khoản/xác thực/2FA: băm mật khẩu argon2id,
// TOTP (RFC 6238), sinh OTP/mã khôi phục. KHÔNG import framework/pgx/HTTP (DEV-01 §1).
package domain

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Tham số argon2id (OWASP ASVS; cân bằng an toàn/hiệu năng máy chủ).
// Mã hoá theo định dạng PHC: $argon2id$v=19$m=65536,t=3,p=2$<salt b64>$<hash b64>.
const (
	argonThoiGian  = 3         // số vòng (t)
	argonBoNho     = 64 * 1024 // KiB (m = 64 MiB)
	argonSongSong  = 2         // luồng (p)
	argonDoDaiSalt = 16
	argonDoDaiHash = 32
)

// ErrMatKhauSai trả khi mật khẩu không khớp băm.
var ErrMatKhauSai = errors.New("mật khẩu không đúng")

// ErrBamHong trả khi chuỗi băm lưu trữ không đúng định dạng/không giải mã được.
var ErrBamHong = errors.New("chuỗi băm mật khẩu hỏng")

// BamMatKhau băm mật khẩu bằng argon2id với salt ngẫu nhiên (CSPRNG).
func BamMatKhau(matKhau string) (string, error) {
	salt := make([]byte, argonDoDaiSalt)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(matKhau), salt, argonThoiGian, argonBoNho, argonSongSong, argonDoDaiHash)
	b64 := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonBoNho, argonThoiGian, argonSongSong, b64(salt), b64(hash)), nil
}

// KiemMatKhau so khớp mật khẩu với chuỗi băm PHC bằng SO SÁNH HẰNG THỜI GIAN.
func KiemMatKhau(matKhau, bam string) error {
	p, salt, hash, err := giaiMaPHC(bam)
	if err != nil {
		return err
	}
	tinh := argon2.IDKey([]byte(matKhau), salt, p.thoiGian, p.boNho, p.songSong, uint32(len(hash)))
	if subtle.ConstantTimeCompare(tinh, hash) == 1 {
		return nil
	}
	return ErrMatKhauSai
}

// LaBamHopLe cho biết chuỗi có phải băm argon2id xác thực được (phân biệt sentinel KHOÁ).
func LaBamHopLe(bam string) bool {
	_, _, _, err := giaiMaPHC(bam)
	return err == nil
}

type thamSoArgon struct {
	boNho    uint32
	thoiGian uint32
	songSong uint8
}

func giaiMaPHC(bam string) (thamSoArgon, []byte, []byte, error) {
	parts := strings.Split(bam, "$")
	// ["", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash]
	if len(parts) != 6 || parts[1] != "argon2id" {
		return thamSoArgon{}, nil, nil, ErrBamHong
	}
	var ver int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &ver); err != nil || ver != argon2.Version {
		return thamSoArgon{}, nil, nil, ErrBamHong
	}
	var p thamSoArgon
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.boNho, &p.thoiGian, &p.songSong); err != nil {
		return thamSoArgon{}, nil, nil, ErrBamHong
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return thamSoArgon{}, nil, nil, ErrBamHong
	}
	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return thamSoArgon{}, nil, nil, ErrBamHong
	}
	return p, salt, hash, nil
}
