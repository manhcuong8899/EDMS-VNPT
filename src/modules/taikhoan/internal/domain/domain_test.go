package domain

import (
	"strings"
	"testing"
	"time"
)

func TestArgon2idBamVaKhop(t *testing.T) {
	bam, err := BamMatKhau("MatKhau#Manh123")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(bam, "$argon2id$") {
		t.Fatalf("định dạng PHC sai: %s", bam)
	}
	if !LaBamHopLe(bam) {
		t.Fatal("băm vừa tạo phải hợp lệ")
	}
	if err := KiemMatKhau("MatKhau#Manh123", bam); err != nil {
		t.Fatalf("mật khẩu đúng phải khớp: %v", err)
	}
	if err := KiemMatKhau("sai", bam); err == nil {
		t.Fatal("mật khẩu sai phải bị từ chối")
	}
	// Hai lần băm cùng mật khẩu → salt khác → chuỗi khác (không rò).
	bam2, _ := BamMatKhau("MatKhau#Manh123")
	if bam == bam2 {
		t.Fatal("salt ngẫu nhiên → hai băm phải khác nhau")
	}
	// Sentinel KHOÁ (không phải PHC) → không xác thực được.
	if LaBamHopLe("!SET_AT_INSTALL_DISABLED") {
		t.Fatal("sentinel khoá không được coi là băm hợp lệ")
	}
	if err := KiemMatKhau("bat_ky", "!SET_AT_INSTALL_DISABLED"); err == nil {
		t.Fatal("tài khoản sentinel không thể đăng nhập")
	}
}

func TestTOTPSinhVaXacMinh(t *testing.T) {
	cfg := MacDinhTOTP()
	biMat, b32 := SinhBiMatTOTP(func(n int) []byte { return make([]byte, n) }) // bí mật toàn 0 cho tất định
	if b32 == "" {
		t.Fatal("base32 secret rỗng")
	}
	now := time.Unix(1700000000, 0)
	ma := MaTOTP(biMat, cfg, now)
	if len(ma) != 6 {
		t.Fatalf("mã TOTP phải 6 chữ số, nhận %q", ma)
	}
	if !KiemTOTP(biMat, cfg, ma, now, 1) {
		t.Fatal("mã sinh cùng thời điểm phải hợp lệ")
	}
	// Mã của chu kỳ trước vẫn trong cửa sổ ±1.
	maTruoc := MaTOTP(biMat, cfg, now.Add(-30*time.Second))
	if !KiemTOTP(biMat, cfg, maTruoc, now, 1) {
		t.Fatal("cửa sổ ±1 phải chấp nhận chu kỳ liền trước")
	}
	// Ngoài cửa sổ → từ chối.
	maXa := MaTOTP(biMat, cfg, now.Add(-120*time.Second))
	if KiemTOTP(biMat, cfg, maXa, now, 1) {
		t.Fatal("mã ngoài cửa sổ phải bị từ chối")
	}
	if KiemTOTP(biMat, cfg, "000000", now, 1) && ma != "000000" {
		t.Fatal("mã sai phải bị từ chối")
	}
}

func TestURIOtpauth(t *testing.T) {
	uri := URIOtpauth("EDMS", "quantri", "ABCDEF", MacDinhTOTP())
	for _, phai := range []string{"otpauth://totp/", "secret=ABCDEF", "issuer=EDMS", "digits=6", "period=30"} {
		if !strings.Contains(uri, phai) {
			t.Fatalf("URI thiếu %q: %s", phai, uri)
		}
	}
}

func TestSinhMaOTPVaKhoiPhuc(t *testing.T) {
	code := SinhMaOTP(6)
	if len(code) != 6 {
		t.Fatalf("OTP phải 6 chữ số, nhận %q", code)
	}
	for _, c := range code {
		if c < '0' || c > '9' {
			t.Fatalf("OTP phải toàn chữ số: %q", code)
		}
	}
	ma := SinhMaKhoiPhuc(10)
	if len(ma) != 10 {
		t.Fatalf("phải sinh 10 mã khôi phục, nhận %d", len(ma))
	}
	seen := map[string]bool{}
	for _, m := range ma {
		if seen[m] {
			t.Fatalf("mã khôi phục trùng: %s", m)
		}
		seen[m] = true
	}
	if ChuanHoaMaKhoiPhuc("12345-67890") != "1234567890" {
		t.Fatal("chuẩn hoá mã khôi phục sai")
	}
}
