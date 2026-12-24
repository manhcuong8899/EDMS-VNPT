package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"github.com/jackc/pgx/v5"
)

// BanGhiTruyCap là một bản ghi nhật ký TRUY CẬP (đăng nhập/đăng xuất/OTP/2FA) —
// nhat_ky_truy_cap, cũng băm móc xích append-only (X.1.02).
type BanGhiTruyCap struct {
	NguoiDungID *int64
	TenDangNhap string
	HanhDong    string // LOGIN / LOGOUT / LOGIN_FAIL / OTP_FAIL / LOGIN_2FA / 2FA_FAIL …
	IP          string
	UserAgent   string
}

// GhiTruyCap nối một bản ghi truy cập vào móc xích riêng của nhat_ky_truy_cap.
// Tuần tự hoá bằng pg_advisory_xact_lock để ghi đồng thời KHÔNG rẽ nhánh chuỗi (M-1).
func GhiTruyCap(ctx context.Context, ex Thucthi, b BanGhiTruyCap) (string, error) {
	var bam string
	err := trongGiaoDich(ctx, ex, func(q Thucthi) error {
		if _, err := q.Exec(ctx, "select pg_advisory_xact_lock($1)", khoaChuoiTruyCap); err != nil {
			return err
		}
		var bamTruoc *string
		row := q.QueryRow(ctx, "select bam from nhat_ky_truy_cap order by id desc limit 1")
		var bt string
		switch err := row.Scan(&bt); err {
		case nil:
			bamTruoc = &bt
		case pgx.ErrNoRows:
		default:
			return err
		}
		bam = tinhBamTruyCap(contentTruyCap(b), bamTruoc)
		_, err := q.Exec(ctx, `insert into nhat_ky_truy_cap(
			nguoi_dung_id, ten_dang_nhap, hanh_dong, ip, user_agent, bam_truoc, bam)
			values($1,$2,$3,$4,$5,$6,$7)`,
			b.NguoiDungID, nullNeuRong(b.TenDangNhap), b.HanhDong,
			nullNeuRong(b.IP), nullNeuRong(b.UserAgent), bamTruoc, bam)
		return err
	})
	if err != nil {
		return "", err
	}
	return bam, nil
}

func contentTruyCap(b BanGhiTruyCap) []byte {
	canon, _ := json.Marshal(struct {
		N  *int64 `json:"nguoiDungId"`
		T  string `json:"tenDangNhap"`
		H  string `json:"hanhDong"`
		IP string `json:"ip"`
		UA string `json:"userAgent"`
	}{b.NguoiDungID, b.TenDangNhap, b.HanhDong, b.IP, b.UserAgent})
	return canon
}

func tinhBamTruyCap(content []byte, bamTruoc *string) string {
	h := sha256.New()
	h.Write(content)
	if bamTruoc != nil {
		h.Write([]byte(*bamTruoc))
	}
	return hex.EncodeToString(h.Sum(nil))
}
