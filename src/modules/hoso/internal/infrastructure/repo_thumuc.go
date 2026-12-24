package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
	"edms/src/shared/errs"
)

// ThuMucRepo truy xuất thu_muc (materialized path ltree).
type ThuMucRepo struct{ pool *pgxpool.Pool }

func NewThuMucRepo(pool *pgxpool.Pool) *ThuMucRepo { return &ThuMucRepo{pool: pool} }

const cotThuMuc = `thu_muc.id, thu_muc.du_an_id, thu_muc.cha_id, thu_muc.duong_dan::text, thu_muc.ten, thu_muc.thu_tu, thu_muc.ke_thua_quyen`

func quetThuMuc(row pgx.Row) (domain.ThuMuc, error) {
	var t domain.ThuMuc
	err := row.Scan(&t.ID, &t.DuAnID, &t.ChaID, &t.DuongDan, &t.Ten, &t.ThuTu, &t.KeThuaQuyen)
	return t, err
}

// Tao chèn thư mục rồi tính duong_dan ltree = <path cha>.<id> (gốc = <id>) trong một giao dịch.
func (r *ThuMucRepo) Tao(ctx context.Context, g application.ThuMucGhi) (*domain.ThuMuc, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var ddCha string
	if g.ChaID != nil {
		if err := tx.QueryRow(ctx, "select duong_dan::text, du_an_id from thu_muc where id=$1", *g.ChaID).Scan(&ddCha, new(int64)); err != nil {
			if err == pgx.ErrNoRows {
				return nil, errs.DuLieuSai("Thư mục cha không tồn tại")
			}
			return nil, err
		}
	}
	var id int64
	if err := tx.QueryRow(ctx,
		"insert into thu_muc(du_an_id, cha_id, duong_dan, ten, thu_tu) values($1,$2,'0'::ltree,$3,$4) returning id",
		g.DuAnID, g.ChaID, g.Ten, g.ThuTu).Scan(&id); err != nil {
		return nil, err
	}
	dd := fmt.Sprint(id)
	if ddCha != "" {
		dd = ddCha + "." + fmt.Sprint(id)
	}
	if _, err := tx.Exec(ctx, "update thu_muc set duong_dan=$2::ltree where id=$1", id, dd); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.Lay(ctx, id)
}

func (r *ThuMucRepo) Lay(ctx context.Context, id int64) (*domain.ThuMuc, error) {
	t, err := quetThuMuc(r.pool.QueryRow(ctx, "select "+cotThuMuc+" from thu_muc where id=$1 and deleted_at is null", id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *ThuMucRepo) DoiTen(ctx context.Context, id int64, ten string, thuTu int) error {
	ct, err := r.pool.Exec(ctx, "update thu_muc set ten=$2, thu_tu=$3 where id=$1 and deleted_at is null", id, ten, thuTu)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *ThuMucRepo) XoaMem(ctx context.Context, id int64, boi int64) error {
	ct, err := r.pool.Exec(ctx, "update thu_muc set deleted_at=now(), deleted_by=$2 where id=$1 and deleted_at is null", id, boi)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *ThuMucRepo) DatKeThua(ctx context.Context, id int64, keThua bool) error {
	ct, err := r.pool.Exec(ctx, "update thu_muc set ke_thua_quyen=$2 where id=$1 and deleted_at is null", id, keThua)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

// Cay trả cây thư mục của dự án, AND mảnh phạm vi FOLDER (pvSQL/pvArgs) nếu có.
func (r *ThuMucRepo) Cay(ctx context.Context, duAnID int64, pvSQL string, pvArgs []any) ([]domain.ThuMuc, error) {
	args := []any{duAnID}
	where := "thu_muc.du_an_id=$1 and thu_muc.deleted_at is null"
	if strings.TrimSpace(pvSQL) != "" {
		// pvArgs là $2..$(1+n) sau $1=duAnID → dịch placeholder của pvSQL thêm 1.
		where += " and (" + dichPlaceholder(pvSQL, 1) + ")"
		args = append(args, pvArgs...)
	}
	sql := "select " + cotThuMuc + " from thu_muc where " + where + " order by thu_muc.duong_dan"
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.ThuMuc
	for rows.Next() {
		t, err := quetThuMuc(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *ThuMucRepo) DuongDanThuMuc(ctx context.Context, ids []int64) (map[int64]string, error) {
	out := make(map[int64]string)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, "select id, duong_dan::text from thu_muc where id = any($1)", ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var dd string
		if err := rows.Scan(&id, &dd); err != nil {
			return nil, err
		}
		out[id] = dd
	}
	return out, rows.Err()
}

func (r *ThuMucRepo) TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return tonTaiTrongPhamVi(ctx, r.pool, "thu_muc", "thu_muc.id", id, pvSQL, pvArgs)
}
