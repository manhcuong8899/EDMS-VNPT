package infrastructure

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"edms/src/modules/tochuc/internal/application"
)

// MaTonTai kiểm mã đơn vị đã tồn tại chưa (BR-16 unique).
func (r *OrgRepo) MaTonTai(ctx context.Context, ma string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, "select exists(select 1 from don_vi_to_chuc where ma=$1)", ma).Scan(&ok)
	return ok, err
}

// IDTheoMa phân giải mã đơn vị → id.
func (r *OrgRepo) IDTheoMa(ctx context.Context, ma string) (int64, bool, error) {
	var id int64
	err := r.pool.QueryRow(ctx, "select id from don_vi_to_chuc where ma=$1", ma).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// LoaiCapIDTheoMa phân giải mã loại cấp tổ chức → id.
func (r *OrgRepo) LoaiCapIDTheoMa(ctx context.Context, ma string) (int64, bool, error) {
	var id int64
	err := r.pool.QueryRow(ctx, "select id from loai_cap_to_chuc where ma=$1 and active", ma).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// NutTrongPhamVi kiểm một nút có nằm trong MẢNH PHẠM VI ORG (Lớp 2) không.
func (r *OrgRepo) NutTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	cond := "true"
	if strings.TrimSpace(pvSQL) != "" {
		cond = pvSQL
	}
	args := append([]any{}, pvArgs...)
	args = append(args, id)
	idPh := fmt.Sprintf("$%d", len(args))
	sql := "select exists(select 1 from don_vi_to_chuc where (" + cond + ") and id=" + idPh + ")"
	var ok bool
	if err := r.pool.QueryRow(ctx, sql, args...).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

// ChenNhieu chèn tất cả nút trong MỘT giao dịch (all-or-nothing). duong_dan tính từ cha:
// gốc → '<id>'; con → '<duong_dan cha>.<id>'. Trả số nút đã chèn.
func (r *OrgRepo) ChenNhieu(ctx context.Context, rows []application.DonViGhi) (int, error) {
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
		var id int64
		// Chèn với duong_dan tạm '0' rồi cập nhật theo id (giống hàm hỗ trợ ở test tích hợp).
		if err := tx.QueryRow(ctx,
			`insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan, la_phap_nhan)
			 values($1,$2,$3,$4,'0',$5) returning id`,
			g.Ma, g.Ten, g.LoaiCapID, g.ChaID, g.LaPhapNhan).Scan(&id); err != nil {
			return 0, err
		}
		var dd string
		if g.ChaID == nil {
			dd = fmt.Sprint(id)
		} else {
			var ddCha string
			if err := tx.QueryRow(ctx, "select duong_dan::text from don_vi_to_chuc where id=$1", *g.ChaID).Scan(&ddCha); err != nil {
				return 0, err
			}
			dd = ddCha + "." + fmt.Sprint(id)
		}
		if _, err := tx.Exec(ctx, "update don_vi_to_chuc set duong_dan=$2::ltree where id=$1", id, dd); err != nil {
			return 0, err
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}
