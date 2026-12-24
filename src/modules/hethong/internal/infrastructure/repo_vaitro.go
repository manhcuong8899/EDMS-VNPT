package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hethong/internal/application"
)

// VaiTroRepo hiện thực application.VaiTroRepo (vai_tro, vai_tro_quyen, gan_vai_tro).
type VaiTroRepo struct{ pool *pgxpool.Pool }

func NewVaiTroRepo(pool *pgxpool.Pool) *VaiTroRepo { return &VaiTroRepo{pool: pool} }

const cotVT = `id, ma, ten, he_thong, bat_buoc_2yt, mo_ta, active`

func quetVT(row pgx.Row) (application.VaiTroRow, error) {
	var v application.VaiTroRow
	var moTa *string
	if err := row.Scan(&v.ID, &v.Ma, &v.Ten, &v.HeThong, &v.Buoc2YT, &moTa, &v.Active); err != nil {
		return application.VaiTroRow{}, err
	}
	v.MoTa = moTa
	return v, nil
}

func (r *VaiTroRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]application.VaiTroRow, int, error) {
	tong, err := dem(ctx, r.pool, "vai_tro", where, args)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "select "+cotVT+" from vai_tro where "+wh(where)+ordLimit(order, "ma", limit, offset), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []application.VaiTroRow
	for rows.Next() {
		v, err := quetVT(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, v)
	}
	return out, tong, rows.Err()
}

func (r *VaiTroRepo) Lay(ctx context.Context, id int64) (*application.VaiTroRow, error) {
	v, err := quetVT(r.pool.QueryRow(ctx, "select "+cotVT+" from vai_tro where id=$1", id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *VaiTroRepo) QuyenCuaVaiTro(ctx context.Context, id int64) ([]string, error) {
	rows, err := r.pool.Query(ctx, "select quyen_ma from vai_tro_quyen where vai_tro_id=$1 order by quyen_ma", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return gomChuoi(rows)
}

func (r *VaiTroRepo) Tao(ctx context.Context, ma, ten string, moTa *string, active bool) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		"insert into vai_tro(ma, ten, mo_ta, active, he_thong) values($1,$2,$3,$4,false) returning id",
		ma, ten, moTa, active).Scan(&id)
	return id, loiTrung(err)
}

func (r *VaiTroRepo) Sua(ctx context.Context, id int64, ma, ten string, moTa *string, active bool) error {
	_, err := r.pool.Exec(ctx, "update vai_tro set ma=$2, ten=$3, mo_ta=$4, active=$5 where id=$1",
		id, ma, ten, moTa, active)
	return loiTrung(err)
}

func (r *VaiTroRepo) Xoa(ctx context.Context, id int64) (bool, error) {
	var heThong bool
	err := r.pool.QueryRow(ctx, "select he_thong from vai_tro where id=$1", id).Scan(&heThong)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if heThong {
		return true, nil
	}
	_, err = r.pool.Exec(ctx, "delete from vai_tro where id=$1", id)
	return false, loiTrung(err)
}

// DatQuyen thay toàn bộ ma trận quyền của vai trò bằng tập PERM.* đang khai báo. Bỏ qua
// mã không tồn tại/không còn khai báo; trả số bị bỏ qua.
func (r *VaiTroRepo) DatQuyen(ctx context.Context, id int64, permMa []string) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "delete from vai_tro_quyen where vai_tro_id=$1", id); err != nil {
		return 0, err
	}
	var daThem int
	if len(permMa) > 0 {
		tag, err := tx.Exec(ctx, `
			insert into vai_tro_quyen(vai_tro_id, quyen_ma)
			select $1, q.ma from quyen q where q.ma = any($2) and q.con_khai_bao
			on conflict do nothing`, id, permMa)
		if err != nil {
			return 0, err
		}
		daThem = int(tag.RowsAffected())
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(permMa) - daThem, nil
}

func (r *VaiTroRepo) GanVaiTro(ctx context.Context, g application.GanVaiTroGhi, createdBy *int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, nhom_id, vai_tro_id, scope_type, scope_id, ke_thua, hieu_luc_tu, hieu_luc_den, created_by)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) returning id`,
		g.LoaiChuThe, g.NguoiDungID, g.NhomID, g.VaiTroID, g.ScopeType, g.ScopeID, g.KeThua, g.HieuLucTu, g.HieuLucDen, createdBy).Scan(&id)
	return id, loiTrung(err)
}

func (r *VaiTroRepo) ThuVaiTro(ctx context.Context, ganID int64) error {
	_, err := r.pool.Exec(ctx, "delete from gan_vai_tro where id=$1", ganID)
	return err
}

func (r *VaiTroRepo) QuyenHieuLuc(ctx context.Context, nguoiDungID int64) ([]string, []application.PhamViRow, error) {
	quyenRows, err := r.pool.Query(ctx, `
		select distinct vq.quyen_ma
		from gan_vai_tro g
		join vai_tro v on v.id=g.vai_tro_id and v.active
		join vai_tro_quyen vq on vq.vai_tro_id=g.vai_tro_id
		join quyen q on q.ma=vq.quyen_ma and q.con_khai_bao
		where `+dieuKienChuThe+` order by vq.quyen_ma`, nguoiDungID)
	if err != nil {
		return nil, nil, err
	}
	quyen, err := gomChuoi(quyenRows)
	quyenRows.Close()
	if err != nil {
		return nil, nil, err
	}
	pvRows, err := r.pool.Query(ctx, `
		select v.ma, g.scope_type, g.scope_id, g.ke_thua
		from gan_vai_tro g join vai_tro v on v.id=g.vai_tro_id and v.active
		where `+dieuKienChuThe, nguoiDungID)
	if err != nil {
		return nil, nil, err
	}
	defer pvRows.Close()
	var pv []application.PhamViRow
	for pvRows.Next() {
		var p application.PhamViRow
		if err := pvRows.Scan(&p.VaiTro, &p.ScopeType, &p.ScopeID, &p.KeThua); err != nil {
			return nil, nil, err
		}
		pv = append(pv, p)
	}
	return quyen, pv, pvRows.Err()
}

const dieuKienChuThe = `(
		(g.loai_chu_the='USER'  and g.nguoi_dung_id=$1)
		or (g.loai_chu_the='GROUP' and g.nhom_id in (select nhom_id from nhom_thanh_vien where nguoi_dung_id=$1)))
	and (g.hieu_luc_tu  is null or g.hieu_luc_tu  <= current_date)
	and (g.hieu_luc_den is null or g.hieu_luc_den >= current_date)`

func (r *VaiTroRepo) DanhMucQuyen(ctx context.Context, phanHe string, conKhaiBao bool) ([]application.QuyenRow, error) {
	rows, err := r.pool.Query(ctx, `
		select ma, phan_he, coalesce(nhom,''), thao_tac, mo_ta, module from quyen
		where ($1='' or phan_he=$1) and (not $2 or con_khai_bao)
		order by ma`, phanHe, conKhaiBao)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []application.QuyenRow
	for rows.Next() {
		var q application.QuyenRow
		if err := rows.Scan(&q.Ma, &q.PhanHe, &q.Nhom, &q.ThaoTac, &q.MoTa, &q.Module); err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	return out, rows.Err()
}

func gomChuoi(rows pgx.Rows) ([]string, error) {
	var out []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
