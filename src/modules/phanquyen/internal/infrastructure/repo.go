// Package infrastructure hiện thực QuyenRepository + GanRepository bằng pgx.
// Đọc cột theo vị trí, tham số hoá tuyệt đối (ADR-002, DEV-01 §5).
package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/internal/domain"
)

// QuyenRepo hiện thực application.QuyenRepository.
type QuyenRepo struct{ pool *pgxpool.Pool }

// NewQuyenRepo tạo repo.
func NewQuyenRepo(pool *pgxpool.Pool) *QuyenRepo { return &QuyenRepo{pool: pool} }

func (r *QuyenRepo) Upsert(ctx context.Context, ds []domain.MoTaQuyen) (int, error) {
	them := 0
	for _, q := range ds {
		var daThem bool
		err := r.pool.QueryRow(ctx, `
			insert into quyen(ma, phan_he, nhom, thao_tac, mo_ta, module, con_khai_bao, updated_at)
			values($1,$2,$3,$4,$5,$6,true,now())
			on conflict (ma) do update set
				phan_he=excluded.phan_he, nhom=excluded.nhom, thao_tac=excluded.thao_tac,
				mo_ta=excluded.mo_ta, module=excluded.module, con_khai_bao=true, updated_at=now()
			returning (xmax = 0)`,
			q.Ma, q.PhanHe, nullNeuRong(q.Nhom), q.ThaoTac, q.MoTa, q.Module).Scan(&daThem)
		if err != nil {
			return them, err
		}
		if daThem {
			them++
		}
	}
	return them, nil
}

func (r *QuyenRepo) DanhDauGoBo(ctx context.Context, modules []string, giuMa []string) (int, error) {
	if len(modules) == 0 {
		return 0, nil
	}
	tag, err := r.pool.Exec(ctx, `
		update quyen set con_khai_bao=false, updated_at=now()
		where module = any($1) and ma <> all($2) and con_khai_bao=true`, modules, giuMa)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (r *QuyenRepo) DanhMuc(ctx context.Context) ([]domain.MoTaQuyen, error) {
	rows, err := r.pool.Query(ctx,
		"select ma, phan_he, coalesce(nhom,''), thao_tac, mo_ta, module from quyen where con_khai_bao order by ma")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.MoTaQuyen
	for rows.Next() {
		var q domain.MoTaQuyen
		if err := rows.Scan(&q.Ma, &q.PhanHe, &q.Nhom, &q.ThaoTac, &q.MoTa, &q.Module); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

// GanRepo hiện thực application.GanRepository.
type GanRepo struct{ pool *pgxpool.Pool }

// NewGanRepo tạo repo.
func NewGanRepo(pool *pgxpool.Pool) *GanRepo { return &GanRepo{pool: pool} }

func (r *GanRepo) GanHieuLucCuaNguoi(ctx context.Context, nguoiID int64) ([]domain.Gan, error) {
	rows, err := r.pool.Query(ctx, `
		select g.vai_tro_id, g.scope_type, g.scope_id, g.ke_thua
		from gan_vai_tro g
		join vai_tro v on v.id = g.vai_tro_id and v.active
		where (
			(g.loai_chu_the='USER'  and g.nguoi_dung_id=$1)
			or (g.loai_chu_the='GROUP' and g.nhom_id in
				(select nhom_id from nhom_thanh_vien where nguoi_dung_id=$1)))
		and (g.hieu_luc_tu  is null or g.hieu_luc_tu  <= current_date)
		and (g.hieu_luc_den is null or g.hieu_luc_den >= current_date)`, nguoiID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Gan
	for rows.Next() {
		var g domain.Gan
		var scopeID *int64
		if err := rows.Scan(&g.VaiTroID, &g.ScopeType, &scopeID, &g.KeThua); err != nil {
			return nil, err
		}
		g.ScopeID = scopeID
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GanRepo) QuyenCuaVaiTro(ctx context.Context, vaiTroIDs []int64) (map[int64]map[string]bool, error) {
	out := make(map[int64]map[string]bool)
	if len(vaiTroIDs) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `
		select vq.vai_tro_id, vq.quyen_ma
		from vai_tro_quyen vq
		join quyen q on q.ma = vq.quyen_ma and q.con_khai_bao
		where vq.vai_tro_id = any($1)`, vaiTroIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var vt int64
		var ma string
		if err := rows.Scan(&vt, &ma); err != nil {
			return nil, err
		}
		if out[vt] == nil {
			out[vt] = make(map[string]bool)
		}
		out[vt][ma] = true
	}
	return out, rows.Err()
}

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}
