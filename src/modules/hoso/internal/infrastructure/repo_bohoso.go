package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
)

// BoHoSoRepo truy xuất bo_ho_so.
type BoHoSoRepo struct{ pool *pgxpool.Pool }

func NewBoHoSoRepo(pool *pgxpool.Pool) *BoHoSoRepo { return &BoHoSoRepo{pool: pool} }

const cotBoHoSo = `bo_ho_so.id, bo_ho_so.du_an_id, bo_ho_so.thu_muc_id, bo_ho_so.ma, bo_ho_so.ten, bo_ho_so.mo_ta, bo_ho_so.loai_ho_so, bo_ho_so.giai_doan, bo_ho_so.bo_mon, bo_ho_so.trang_thai, bo_ho_so.revision, bo_ho_so.nguoi_lap_id`

func quetBoHoSo(row pgx.Row) (domain.BoHoSo, error) {
	var b domain.BoHoSo
	err := row.Scan(&b.ID, &b.DuAnID, &b.ThuMucID, &b.Ma, &b.Ten, &b.MoTa, &b.LoaiHoSo, &b.GiaiDoan, &b.BoMon, &b.TrangThai, &b.Revision, &b.NguoiLapID)
	return b, err
}

func (r *BoHoSoRepo) Tao(ctx context.Context, g application.BoHoSoGhi, nguoiLapID int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`insert into bo_ho_so(du_an_id, thu_muc_id, ma, ten, mo_ta, loai_ho_so, giai_doan, bo_mon, nguoi_lap_id)
		 values($1,$2,$3,$4,$5,$6,$7,$8,$9) returning id`,
		g.DuAnID, g.ThuMucID, g.Ma, g.Ten, g.MoTa, g.LoaiHoSo, g.GiaiDoan, g.BoMon, nguoiLapID).Scan(&id)
	return id, err
}

func (r *BoHoSoRepo) Lay(ctx context.Context, id int64) (*domain.BoHoSo, error) {
	b, err := quetBoHoSo(r.pool.QueryRow(ctx, "select "+cotBoHoSo+" from bo_ho_so where bo_ho_so.id=$1 and bo_ho_so.deleted_at is null", id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func (r *BoHoSoRepo) CapNhat(ctx context.Context, id int64, g application.BoHoSoGhi) error {
	ct, err := r.pool.Exec(ctx,
		"update bo_ho_so set ten=$2, mo_ta=$3, loai_ho_so=$4, giai_doan=$5, bo_mon=$6, updated_at=now() where id=$1 and deleted_at is null",
		id, g.Ten, g.MoTa, g.LoaiHoSo, g.GiaiDoan, g.BoMon)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *BoHoSoRepo) XoaMem(ctx context.Context, id int64, boi int64) error {
	ct, err := r.pool.Exec(ctx, "update bo_ho_so set deleted_at=now(), deleted_by=$2 where id=$1 and deleted_at is null", id, boi)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *BoHoSoRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.BoHoSo, int, error) {
	if where == "" {
		where = "true"
	}
	base := " from " + fromBoHoSoJoin + " where bo_ho_so.deleted_at is null and (" + where + ")"
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*)"+base, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select " + cotBoHoSo + base
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by bo_ho_so.ma"
	}
	sql += limitOffset(len(args), limit, offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.BoHoSo
	for rows.Next() {
		b, err := quetBoHoSo(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, b)
	}
	return out, tong, rows.Err()
}

func (r *BoHoSoRepo) TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return tonTaiTrongPhamVi(ctx, r.pool, fromBoHoSoJoin, "bo_ho_so.id", id, pvSQL, pvArgs)
}
