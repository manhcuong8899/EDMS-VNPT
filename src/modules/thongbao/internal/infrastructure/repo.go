// Package infrastructure hiện thực thongbao Repo bằng pgx. Tham số hoá tuyệt đối.
package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo hiện thực application.Repo.
type Repo struct{ pool *pgxpool.Pool }

// New tạo repo.
func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

func (r *Repo) Them(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`insert into thong_bao(nguoi_dung_id, tieu_de, noi_dung, lien_ket) values($1,$2,$3,$4) returning id`,
		nguoiDungID, tieuDe, nullNeuRong(noiDung), nullNeuRong(lienKet)).Scan(&id)
	return id, err
}

func (r *Repo) LietKe(ctx context.Context, nguoiDungID int64, chuaDoc bool, limit, offset int) ([]map[string]any, int, error) {
	where := "nguoi_dung_id=$1"
	if chuaDoc {
		where += " and doc_luc is null"
	}
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*) from thong_bao where "+where, nguoiDungID).Scan(&tong); err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx,
		"select id, tieu_de, noi_dung, lien_ket, created_at, doc_luc from thong_bao where "+where+" order by created_at desc limit $2 offset $3",
		nguoiDungID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var id int64
		var tieuDe string
		var noiDung, lienKet *string
		var createdAt any
		var docLuc any
		if err := rows.Scan(&id, &tieuDe, &noiDung, &lienKet, &createdAt, &docLuc); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{
			"id": id, "tieuDe": tieuDe, "noiDung": noiDung, "lienKet": lienKet,
			"createdAt": createdAt, "daDoc": docLuc != nil,
		})
	}
	return out, tong, rows.Err()
}

func (r *Repo) DanhDauDoc(ctx context.Context, id, nguoiDungID int64) error {
	_, err := r.pool.Exec(ctx, "update thong_bao set doc_luc=now() where id=$1 and nguoi_dung_id=$2 and doc_luc is null", id, nguoiDungID)
	return err
}

func (r *Repo) DanhDauDocHet(ctx context.Context, nguoiDungID int64) (int, error) {
	tag, err := r.pool.Exec(ctx, "update thong_bao set doc_luc=now() where nguoi_dung_id=$1 and doc_luc is null", nguoiDungID)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}
