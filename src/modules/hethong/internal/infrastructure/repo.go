// Package infrastructure hiện thực repository của hethong bằng pgx (đọc cột theo vị trí,
// tham số hoá tuyệt đối). Các câu lưới dùng WHERE/ORDER đã dựng từ whitelist (gói grid).
package infrastructure

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hethong/internal/application"
	"edms/src/modules/hethong/internal/domain"
	"edms/src/shared/errs"
)

// --- Tham số (tham_so) ---

type ThamSoRepo struct{ pool *pgxpool.Pool }

func NewThamSoRepo(pool *pgxpool.Pool) *ThamSoRepo { return &ThamSoRepo{pool: pool} }

func (r *ThamSoRepo) LayKieu(ctx context.Context, khoa string) (string, bool, error) {
	var kieu string
	err := r.pool.QueryRow(ctx, "select kieu from tham_so where khoa=$1", khoa).Scan(&kieu)
	if err == pgx.ErrNoRows {
		return "", false, nil
	}
	return kieu, err == nil, err
}

func (r *ThamSoRepo) CapNhat(ctx context.Context, khoa, giaTri string, updatedBy *int64) error {
	_, err := r.pool.Exec(ctx,
		"update tham_so set gia_tri=$2, updated_at=now(), updated_by=$3 where khoa=$1", khoa, giaTri, updatedBy)
	return err
}

func (r *ThamSoRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]application.ThamSoRow, int, error) {
	tong, err := dem(ctx, r.pool, "tham_so", where, args)
	if err != nil {
		return nil, 0, err
	}
	sql := "select khoa, gia_tri, mo_ta, nhom, kieu from tham_so where " + wh(where) + ordLimit(order, "khoa", limit, offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []application.ThamSoRow
	for rows.Next() {
		var t application.ThamSoRow
		if err := rows.Scan(&t.Khoa, &t.GiaTri, &t.MoTa, &t.Nhom, &t.Kieu); err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, tong, rows.Err()
}

// --- Danh mục (danh_muc) ---

type DanhMucRepo struct{ pool *pgxpool.Pool }

func NewDanhMucRepo(pool *pgxpool.Pool) *DanhMucRepo { return &DanhMucRepo{pool: pool} }

func (r *DanhMucRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]application.DanhMucRow, int, error) {
	tong, err := dem(ctx, r.pool, "danh_muc", where, args)
	if err != nil {
		return nil, 0, err
	}
	sql := "select id, loai, ma, ten, cha_id, active, thu_tu, thuoc_tinh from danh_muc where " +
		wh(where) + ordLimit(order, "loai, thu_tu, ma", limit, offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []application.DanhMucRow
	for rows.Next() {
		var d application.DanhMucRow
		if err := rows.Scan(&d.ID, &d.Loai, &d.Ma, &d.Ten, &d.ChaID, &d.Active, &d.ThuTu, &d.ThuocTinh); err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, tong, rows.Err()
}

func (r *DanhMucRepo) Tao(ctx context.Context, g domain.DanhMucGhi) (int64, error) {
	tt := g.ThuocTinh
	if len(tt) == 0 {
		tt = []byte("{}")
	}
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into danh_muc(loai, ma, ten, cha_id, active, thu_tu, thuoc_tinh)
		values($1,$2,$3,$4,$5,$6,$7) returning id`,
		g.Loai, g.Ma, g.Ten, g.ChaID, g.Active, g.ThuTu, tt).Scan(&id)
	return id, loiTrung(err)
}

func (r *DanhMucRepo) Sua(ctx context.Context, id int64, g domain.DanhMucGhi) error {
	tt := g.ThuocTinh
	if len(tt) == 0 {
		tt = []byte("{}")
	}
	_, err := r.pool.Exec(ctx, `
		update danh_muc set loai=$2, ma=$3, ten=$4, cha_id=$5, active=$6, thu_tu=$7, thuoc_tinh=$8
		where id=$1`, id, g.Loai, g.Ma, g.Ten, g.ChaID, g.Active, g.ThuTu, tt)
	return loiTrung(err)
}

func (r *DanhMucRepo) Xoa(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, "delete from danh_muc where id=$1", id)
	return loiTrung(err)
}

// --- helpers chung ---

func wh(where string) string {
	if where == "" {
		return "true"
	}
	return where
}

func ordLimit(order, macDinh string, limit, offset int) string {
	o := macDinh
	if order != "" {
		o = order
	}
	return " order by " + o + " limit " + strconv.Itoa(limit) + " offset " + strconv.Itoa(offset)
}

func dem(ctx context.Context, pool *pgxpool.Pool, bang, where string, args []any) (int, error) {
	var n int
	err := pool.QueryRow(ctx, "select count(*) from "+bang+" where "+wh(where), args...).Scan(&n)
	return n, err
}

func loiTrung(err error) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case "23505":
			return errs.Moi(errs.MaTrungMa, 409, "Giá trị đã tồn tại (trùng khoá duy nhất)")
		case "23503":
			return errs.Moi(errs.MaConThamChieu, 409, "Còn tham chiếu — không thể thực hiện")
		}
	}
	return err
}

func quetMaps(rows pgx.Rows) ([]map[string]any, error) {
	fds := rows.FieldDescriptions()
	var out []map[string]any
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return nil, err
		}
		m := make(map[string]any, len(fds))
		for i, fd := range fds {
			m[fd.Name] = vals[i]
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
