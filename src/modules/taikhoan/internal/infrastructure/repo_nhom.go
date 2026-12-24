package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/taikhoan/internal/application"
)

// NhomRepo hiện thực application.NhomRepo (nhóm người dùng VII.2).
type NhomRepo struct{ pool *pgxpool.Pool }

// NewNhomRepo tạo repo.
func NewNhomRepo(pool *pgxpool.Pool) *NhomRepo { return &NhomRepo{pool: pool} }

func (r *NhomRepo) TaoNhom(ctx context.Context, ma, ten string, active bool) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		"insert into nhom_nguoi_dung(ma, ten, active) values($1,$2,$3) returning id", ma, ten, active).Scan(&id)
	return id, loiTrung(err)
}

func (r *NhomRepo) SuaNhom(ctx context.Context, id int64, ma, ten string, active bool) error {
	_, err := r.pool.Exec(ctx, "update nhom_nguoi_dung set ma=$2, ten=$3, active=$4 where id=$1", id, ma, ten, active)
	return loiTrung(err)
}

func (r *NhomRepo) XoaNhom(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, "delete from nhom_nguoi_dung where id=$1", id)
	return err
}

func (r *NhomRepo) TraCuuNhom(ctx context.Context, where, order string, args []any, limit, offset int) ([]application.NhomRow, int, error) {
	if where == "" {
		where = "true"
	}
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*) from nhom_nguoi_dung where "+where, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select id, ma, ten, active from nhom_nguoi_dung where " + where
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by ma"
	}
	sql += " limit " + itoa(limit) + " offset " + itoa(offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []application.NhomRow
	for rows.Next() {
		var n application.NhomRow
		if err := rows.Scan(&n.ID, &n.Ma, &n.Ten, &n.Active); err != nil {
			return nil, 0, err
		}
		out = append(out, n)
	}
	return out, tong, rows.Err()
}

func (r *NhomRepo) ThemThanhVien(ctx context.Context, nhomID int64, nguoiDungIDs []int64) error {
	for _, uid := range nguoiDungIDs {
		if _, err := r.pool.Exec(ctx,
			"insert into nhom_thanh_vien(nhom_id, nguoi_dung_id) values($1,$2) on conflict do nothing", nhomID, uid); err != nil {
			return err
		}
	}
	return nil
}

func (r *NhomRepo) GoThanhVien(ctx context.Context, nhomID, nguoiDungID int64) error {
	_, err := r.pool.Exec(ctx, "delete from nhom_thanh_vien where nhom_id=$1 and nguoi_dung_id=$2", nhomID, nguoiDungID)
	return err
}
