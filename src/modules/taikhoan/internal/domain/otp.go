package domain

import (
	"crypto/rand"
	"math/big"
	"strings"
)

// SinhMaOTP sinh mã OTP số gồm soChuSo chữ số bằng CSPRNG (đối tác — email OTP).
func SinhMaOTP(soChuSo int) string {
	if soChuSo <= 0 {
		soChuSo = 6
	}
	var b strings.Builder
	for i := 0; i < soChuSo; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			panic("domain: nguồn ngẫu nhiên lỗi: " + err.Error())
		}
		b.WriteByte(byte('0' + n.Int64()))
	}
	return b.String()
}

// SinhMaKhoiPhuc sinh một tập mã khôi phục 2FA dùng-một-lần (chữ-số, dễ nhập).
// Chỉ hiển thị một lần; CSDL chỉ lưu BĂM (HMAC) các mã này.
func SinhMaKhoiPhuc(soMa int) []string {
	if soMa <= 0 {
		soMa = 10
	}
	out := make([]string, 0, soMa)
	for i := 0; i < soMa; i++ {
		// 10 chữ số, chia nhóm 5-5 cho dễ đọc.
		raw := SinhMaOTP(10)
		out = append(out, raw[:5]+"-"+raw[5:])
	}
	return out
}

// ChuanHoaMaKhoiPhuc bỏ dấu gạch/khoảng trắng để so khớp mã khôi phục nhất quán.
func ChuanHoaMaKhoiPhuc(ma string) string {
	ma = strings.TrimSpace(ma)
	ma = strings.ReplaceAll(ma, "-", "")
	ma = strings.ReplaceAll(ma, " ", "")
	return ma
}
