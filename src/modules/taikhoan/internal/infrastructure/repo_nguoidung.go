// Package infrastructure hiện thực các repository của module tài khoản bằng pgx.
// ĐỌC CỘT THEO VỊ TRÍ (không thẻ db:), THAM SỐ HOÁ tuyệt đối (ADR-002, DEV-01 §5).
package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/taikhoan/internal/application"
	"edms/src/modules/taikhoan/internal/domain"
)

// NguoiDungRepo hiện thực application.NguoiDungRepo.
type NguoiDungRepo struct{ pool *pgxpool.Pool }

// NewNguoiDungRepo tạo repo.
func NewNguoiDungRepo(pool *pgxpool.Pool) *NguoiDungRepo { return &NguoiDungRepo{pool: pool} }

const cotND = `id, ten_dang_nhap, ho_ten, email, loai_tk, active, so_lan_sai, bi_khoa, phai_doi_mk, ngon_ngu`

func quetND(row pgx.Row) (domain.NguoiDung, error) {
	var n domain.NguoiDung
	var email *string
	if err := row.Scan(&n.ID, &n.TenDangNhap, &n.HoTen, &email, &n.LoaiTk,
		&n.Active, &n.SoLanSai, &n.BiKhoa, &n.PhaiDoiMK, &n.NgonNgu); err != nil {
		return domain.NguoiDung{}, err
	}
	n.Email = email
	return n, nil
}

func (r *NguoiDungRepo) TimTheoTen(ctx context.Context, tenDangNhap string) (*application.AuthNguoiDung, error) {
	row := r.pool.QueryRow(ctx,
		"select "+cotND+", mat_khau_hash from nguoi_dung where lower(ten_dang_nhap)=lower($1)", tenDangNhap)
	return quetAuth(row)
}

func (r *NguoiDungRepo) TimAuthTheoID(ctx context.Context, id int64) (*application.AuthNguoiDung, error) {
	row := r.pool.QueryRow(ctx, "select "+cotND+", mat_khau_hash from nguoi_dung where id=$1", id)
	return quetAuth(row)
}

func quetAuth(row pgx.Row) (*application.AuthNguoiDung, error) {
	var n domain.NguoiDung
	var email *string
	var bam string
	if err := row.Scan(&n.ID, &n.TenDangNhap, &n.HoTen, &email, &n.LoaiTk,
		&n.Active, &n.SoLanSai, &n.BiKhoa, &n.PhaiDoiMK, &n.NgonNgu, &bam); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	n.Email = email
	return &application.AuthNguoiDung{ND: n, MatKhauBam: bam}, nil
}

func (r *NguoiDungRepo) TimTheoID(ctx context.Context, id int64) (*domain.NguoiDung, error) {
	row := r.pool.QueryRow(ctx, "select "+cotND+" from nguoi_dung where id=$1", id)
	n, err := quetND(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *NguoiDungRepo) Tao(ctx context.Context, g application.NguoiDungGhi, matKhauBam string, phaiDoiMK bool) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into nguoi_dung(ten_dang_nhap, ho_ten, email, loai_tk, mat_khau_hash, active, phai_doi_mk, ngon_ngu)
		values($1,$2,$3,$4,$5,$6,$7,$8) returning id`,
		g.TenDangNhap, g.HoTen, g.Email, g.LoaiTk, matKhauBam, g.Active, phaiDoiMK, g.NgonNgu).Scan(&id)
	return id, loiTrung(err)
}

func (r *NguoiDungRepo) CapNhat(ctx context.Context, id int64, g application.NguoiDungGhi) error {
	_, err := r.pool.Exec(ctx, `
		update nguoi_dung set ho_ten=$2, email=$3, loai_tk=$4, active=$5, ngon_ngu=$6, updated_at=now()
		where id=$1`, id, g.HoTen, g.Email, g.LoaiTk, g.Active, g.NgonNgu)
	return loiTrung(err)
}

func (r *NguoiDungRepo) DatActive(ctx context.Context, id int64, active bool) error {
	_, err := r.pool.Exec(ctx, "update nguoi_dung set active=$2, updated_at=now() where id=$1", id, active)
	return err
}

func (r *NguoiDungRepo) DatMatKhau(ctx context.Context, id int64, matKhauBam string, phaiDoiMK, moKhoa bool) error {
	_, err := r.pool.Exec(ctx, `
		update nguoi_dung set mat_khau_hash=$2, phai_doi_mk=$3,
			bi_khoa = case when $4 then false else bi_khoa end,
			so_lan_sai = case when $4 then 0 else so_lan_sai end,
			updated_at=now()
		where id=$1`, id, matKhauBam, phaiDoiMK, moKhoa)
	return err
}

func (r *NguoiDungRepo) TangSoLanSaiVaKhoaNeuCan(ctx context.Context, id int64, nguong int) error {
	_, err := r.pool.Exec(ctx, `
		update nguoi_dung set so_lan_sai = so_lan_sai + 1,
			bi_khoa = (so_lan_sai + 1 >= $2), updated_at=now()
		where id=$1`, id, nguong)
	return err
}

func (r *NguoiDungRepo) DatLaiSoLanSai(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, "update nguoi_dung set so_lan_sai=0 where id=$1 and so_lan_sai<>0", id)
	return err
}

func (r *NguoiDungRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.NguoiDung, int, error) {
	if where == "" {
		where = "true"
	}
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*) from nguoi_dung where "+where, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select " + cotND + " from nguoi_dung where " + where
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by ten_dang_nhap"
	}
	sql += " limit " + itoa(limit) + " offset " + itoa(offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.NguoiDung
	for rows.Next() {
		n, err := quetND(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, n)
	}
	return out, tong, rows.Err()
}

func (r *NguoiDungRepo) BuocBatBuoc2YT(ctx context.Context, id int64) (bool, error) {
	var co bool
	err := r.pool.QueryRow(ctx, `
		select exists(
			select 1 from gan_vai_tro g
			join vai_tro v on v.id = g.vai_tro_id and v.active and v.bat_buoc_2yt
			where (
				(g.loai_chu_the='USER'  and g.nguoi_dung_id=$1)
				or (g.loai_chu_the='GROUP' and g.nhom_id in
					(select nhom_id from nhom_thanh_vien where nguoi_dung_id=$1)))
			and (g.hieu_luc_tu  is null or g.hieu_luc_tu  <= current_date)
			and (g.hieu_luc_den is null or g.hieu_luc_den >= current_date))`, id).Scan(&co)
	return co, err
}
