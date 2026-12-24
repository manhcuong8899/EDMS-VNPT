// Package taskqueue là khung hàng đợi tác vụ nền trên bảng hang_doi_tac_vu (ADR-008).
// Lấy việc bằng FOR UPDATE SKIP LOCKED. tham_chieu CHỈ chứa mã tham chiếu (F-08),
// KHÔNG chứa bí mật/OTP/URL ký/PII rõ. Đợt 1 ở mức khung (đặt/lấy/hoàn tất/thất bại).
package taskqueue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Thucthi là giao diện chung cho *pgxpool.Pool và pgx.Tx.
type Thucthi interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// Viec là một tác vụ nền lấy từ hàng đợi.
type Viec struct {
	ID        int64
	Loai      string
	ThamChieu json.RawMessage
	SoLanThu  int
}

// DatViec thêm một việc (cùng giao dịch ghi nghiệp vụ). khoaChongTrung chống tạo trùng.
func DatViec(ctx context.Context, ex Thucthi, loai string, thamChieu any, khoaChongTrung string, chayLuc time.Time) error {
	tc, err := json.Marshal(thamChieu)
	if err != nil {
		return err
	}
	_, err = ex.Exec(ctx, `insert into hang_doi_tac_vu(loai, khoa_chong_trung, tham_chieu, chay_luc)
		values($1,$2,$3,$4)
		on conflict (khoa_chong_trung) do nothing`,
		loai, nullNeuRong(khoaChongTrung), tc, chayLuc)
	return err
}

// LayViec lấy MỘT việc đến hạn theo loại, khoá hàng bằng SKIP LOCKED, đánh dấu RUNNING.
func LayViec(ctx context.Context, tx pgx.Tx, loai, workerID string) (*Viec, error) {
	row := tx.QueryRow(ctx, `
		update hang_doi_tac_vu set trang_thai='RUNNING', worker_id=$2,
			giu_den=now()+interval '5 minutes', so_lan_thu=so_lan_thu+1, updated_at=now()
		where id = (
			select id from hang_doi_tac_vu
			where loai=$1 and trang_thai='PENDING' and chay_luc<=now()
			order by uu_tien, chay_luc
			for update skip locked
			limit 1)
		returning id, loai, tham_chieu, so_lan_thu`, loai, workerID)
	var v Viec
	if err := row.Scan(&v.ID, &v.Loai, &v.ThamChieu, &v.SoLanThu); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}

// HoanTat đánh dấu việc thành công.
func HoanTat(ctx context.Context, ex Thucthi, id int64) error {
	_, err := ex.Exec(ctx, "update hang_doi_tac_vu set trang_thai='DONE', updated_at=now() where id=$1", id)
	return err
}

// ThatBai đánh dấu việc thất bại (để worker/giám sát xử lý thử lại theo tham số).
func ThatBai(ctx context.Context, ex Thucthi, id int64, loi string) error {
	_, err := ex.Exec(ctx, `update hang_doi_tac_vu
		set trang_thai=case when so_lan_thu>=so_lan_toi_da then 'FAILED' else 'PENDING' end,
		    loi_gan_nhat=$2, updated_at=now()
		where id=$1`, id, loi)
	return err
}

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}
