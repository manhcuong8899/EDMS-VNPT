package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hoso/internal/application"
)

// ThanhVienRepo truy xuất thanh_vien_du_an + tra cứu khoá ngoại (nguoi_dung, vai_tro_du_an).
type ThanhVienRepo struct{ pool *pgxpool.Pool }

// NewThanhVienRepo tạo repo thành viên dự án.
func NewThanhVienRepo(pool *pgxpool.Pool) *ThanhVienRepo { return &ThanhVienRepo{pool: pool} }

func (r *ThanhVienRepo) NguoiDungIDTheoTen(ctx context.Context, ten string) (int64, bool, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		"select id from nguoi_dung where ten_dang_nhap=$1", ten).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (r *ThanhVienRepo) VaiTroDuAnIDTheoMa(ctx context.Context, ma string) (int64, bool, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		"select id from vai_tro_du_an where ma=$1 and active", ma).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// ThemNhieu chèn tất cả dòng trong MỘT giao dịch (all-or-nothing); trùng khoá chính bỏ qua.
func (r *ThanhVienRepo) ThemNhieu(ctx context.Context, duAnID int64, rows []application.ThanhVienGhi) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n := 0
	for _, g := range rows {
		ct, err := tx.Exec(ctx,
			`insert into thanh_vien_du_an(du_an_id, nguoi_dung_id, vai_tro_du_an_id)
			 values($1,$2,$3) on conflict do nothing`,
			duAnID, g.NguoiDungID, g.VaiTroDuAnID)
		if err != nil {
			return 0, err
		}
		n += int(ct.RowsAffected())
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// LietKe trả thành viên của dự án kèm họ tên + mã/tên vai trò (xuất Excel).
func (r *ThanhVienRepo) LietKe(ctx context.Context, duAnID int64) ([]application.ThanhVienRow, error) {
	rows, err := r.pool.Query(ctx, `
		select tv.du_an_id, tv.nguoi_dung_id, nd.ten_dang_nhap, nd.ho_ten, vt.ma, vt.ten
		from thanh_vien_du_an tv
		join nguoi_dung nd on nd.id = tv.nguoi_dung_id
		join vai_tro_du_an vt on vt.id = tv.vai_tro_du_an_id
		where tv.du_an_id = $1
		order by nd.ten_dang_nhap`, duAnID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []application.ThanhVienRow
	for rows.Next() {
		var t application.ThanhVienRow
		if err := rows.Scan(&t.DuAnID, &t.NguoiDungID, &t.TenDangNhap, &t.HoTen, &t.VaiTroMa, &t.VaiTroTen); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
