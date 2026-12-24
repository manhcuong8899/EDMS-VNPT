package baomat

import (
	"bytes"
	"testing"
)

func khoa(t *testing.T) *Khoa {
	t.Helper()
	k, err := MoiKhoa(bytes.Repeat([]byte{3}, 32), bytes.Repeat([]byte{4}, 32))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestAEADSealOpen(t *testing.T) {
	k := khoa(t)
	plain := []byte("bí mật TOTP 20 byte..")
	blob := k.Seal(plain)
	if bytes.Contains(blob, plain) {
		t.Fatal("blob mã hoá KHÔNG được chứa bản rõ")
	}
	got, err := k.Open(blob)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("giải mã sai: %q", got)
	}
	// Nonce ngẫu nhiên → hai lần seal khác nhau.
	if bytes.Equal(blob, k.Seal(plain)) {
		t.Fatal("hai lần Seal phải khác nhau (nonce ngẫu nhiên)")
	}
	// Sửa ciphertext → Open thất bại (AEAD toàn vẹn).
	blob[len(blob)-1] ^= 0xFF
	if _, err := k.Open(blob); err == nil {
		t.Fatal("blob bị sửa phải không giải mã được")
	}
}

func TestHMACVaSoSanh(t *testing.T) {
	k := khoa(t)
	a := k.HMACHex([]byte("123456"))
	b := k.HMACHex([]byte("123456"))
	if a != b {
		t.Fatal("HMAC phải tất định")
	}
	if a == k.HMACHex([]byte("654321")) {
		t.Fatal("HMAC đầu vào khác phải khác")
	}
	if !BangNhauHex(a, b) || BangNhauHex(a, "x") {
		t.Fatal("so sánh hằng thời gian sai")
	}
}

func TestMoiKhoaKichThuoc(t *testing.T) {
	if _, err := MoiKhoa(make([]byte, 16), make([]byte, 32)); err == nil {
		t.Fatal("khoá HMAC <32 byte phải bị từ chối")
	}
	if _, err := MoiKhoa(make([]byte, 32), make([]byte, 16)); err == nil {
		t.Fatal("KEK khác 32 byte phải bị từ chối")
	}
}
