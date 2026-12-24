package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ThamSoRepo đọc bảng tham_so (chỉ các cờ Gateway cần, ví dụ tep.bat_buoc_kiem_dinh_dang).
type ThamSoRepo struct{ pool *pgxpool.Pool }

func NewThamSoRepo(pool *pgxpool.Pool) *ThamSoRepo { return &ThamSoRepo{pool: pool} }

// LayBool đọc tham số kiểu BOOL; thiếu/không hợp lệ → macDinh.
func (r *ThamSoRepo) LayBool(ctx context.Context, khoa string, macDinh bool) bool {
	var v string
	err := r.pool.QueryRow(ctx, "select gia_tri from tham_so where khoa=$1", khoa).Scan(&v)
	if err != nil {
		if err == pgx.ErrNoRows {
			return macDinh
		}
		return macDinh
	}
	return v == "true" || v == "1"
}
