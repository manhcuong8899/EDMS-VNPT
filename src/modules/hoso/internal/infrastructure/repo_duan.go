// Package infrastructure hiện thực repository hồ sơ/tài liệu bằng pgx.
// ĐỌC CỘT THEO VỊ TRÍ (ADR-002), THAM SỐ HOÁ; where/order do gói grid dựng từ whitelist.
package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
)

// DuAnRepo truy xuất du_an.
type DuAnRepo struct{ pool *pgxpool.Pool }

func NewDuAnRepo(pool *pgxpool.Pool) *DuAnRepo { return &DuAnRepo{pool: pool} }

const cotDuAn = `du_an.id, du_an.ma, du_an.ten, du_an.mo_ta, du_an.trang_thai, du_an.don_vi_id, du_an.cho_binh_luan, du_an.bat_xac_nhan, du_an.created_by`

func quetDuAn(row pgx.Row) (domain.DuAn, error) {
	var d domain.DuAn
	err := row.Scan(&d.ID, &d.Ma, &d.Ten, &d.MoTa, &d.TrangThai, &d.DonViID, &d.ChoBinhLuan, &d.BatXacNhan, &d.CreatedBy)
	return d, err
}

func (r *DuAnRepo) Tao(ctx context.Context, g application.DuAnGhi, createdBy int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`insert into du_an(ma, ten, mo_ta, don_vi_id, cho_binh_luan, bat_xac_nhan, created_by)
		 values($1,$2,$3,$4,$5,$6,$7) returning id`,
		g.Ma, g.Ten, g.MoTa, g.DonViID, g.ChoBinhLuan, g.BatXacNhan, createdBy).Scan(&id)
	return id, err
}

func (r *DuAnRepo) Lay(ctx context.Context, id int64) (*domain.DuAn, error) {
	d, err := quetDuAn(r.pool.QueryRow(ctx, "select "+cotDuAn+" from du_an where id=$1", id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DuAnRepo) CapNhat(ctx context.Context, id int64, g application.DuAnGhi) error {
	ct, err := r.pool.Exec(ctx,
		"update du_an set ten=$2, mo_ta=$3, don_vi_id=$4, cho_binh_luan=$5, bat_xac_nhan=$6 where id=$1",
		id, g.Ten, g.MoTa, g.DonViID, g.ChoBinhLuan, g.BatXacNhan)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *DuAnRepo) DoiTrangThai(ctx context.Context, id int64, tt string) error {
	ct, err := r.pool.Exec(ctx, "update du_an set trang_thai=$2 where id=$1", id, tt)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *DuAnRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.DuAn, int, error) {
	if where == "" {
		where = "true"
	}
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*) from du_an where "+where, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select " + cotDuAn + " from du_an where " + where
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by du_an.ma"
	}
	sql += limitOffset(len(args), limit, offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.DuAn
	for rows.Next() {
		d, err := quetDuAn(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, tong, rows.Err()
}

func (r *DuAnRepo) TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return tonTaiTrongPhamVi(ctx, r.pool, "du_an", "du_an.id", id, pvSQL, pvArgs)
}

// fromThuMuc/fromBoHoSo/fromTaiLieu là mệnh đề FROM (gồm JOIN) cho kiểm phạm vi + lưới —
// khớp các cột mà mảnh phạm vi FOLDER/DOC của PDP tham chiếu (thu_muc.du_an_id, thu_muc.duong_dan,
// bo_ho_so.du_an_id).
const (
	fromBoHoSoJoin  = "bo_ho_so join thu_muc on thu_muc.id = bo_ho_so.thu_muc_id"
	fromTaiLieuJoin = "tai_lieu join bo_ho_so on bo_ho_so.id = tai_lieu.bo_ho_so_id join thu_muc on thu_muc.id = bo_ho_so.thu_muc_id"
)
