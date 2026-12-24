// Package infrastructure hiện thực OrgRepository bằng pgx.
// ĐỌC CỘT THEO VỊ TRÍ (rows.Scan theo đúng thứ tự SELECT), KHÔNG thẻ db: (ADR-002).
package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/tochuc/internal/domain"
)

// OrgRepo là hiện thực pgx của application.OrgRepository.
type OrgRepo struct {
	pool *pgxpool.Pool
}

// NewOrgRepo tạo repository.
func NewOrgRepo(pool *pgxpool.Pool) *OrgRepo { return &OrgRepo{pool: pool} }

const cotDonVi = `id, ma, ten, loai_cap_id, cha_id, duong_dan::text, la_phap_nhan, thu_tu, active`

func quetDonVi(row pgx.Row) (domain.DonViToChuc, error) {
	var d domain.DonViToChuc
	var chaID *int64
	var duongDan string
	// Thứ tự khớp cotDonVi.
	if err := row.Scan(&d.ID, &d.Ma, &d.Ten, &d.LoaiCapID, &chaID, &duongDan, &d.LaPhapNhan, &d.ThuTu, &d.Active); err != nil {
		return domain.DonViToChuc{}, err
	}
	d.ChaID = chaID
	d.DuongDan = domain.Ltree(duongDan)
	return d, nil
}

func (r *OrgRepo) TimNut(ctx context.Context, id int64) (*domain.DonViToChuc, error) {
	row := r.pool.QueryRow(ctx, "select "+cotDonVi+" from don_vi_to_chuc where id=$1", id)
	d, err := quetDonVi(row)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *OrgRepo) TimCon(ctx context.Context, chaID int64) ([]domain.DonViToChuc, error) {
	rows, err := r.pool.Query(ctx, "select "+cotDonVi+" from don_vi_to_chuc where cha_id=$1 order by thu_tu, id", chaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return gomDonVi(rows)
}

func (r *OrgRepo) DuongDanCacNut(ctx context.Context, ids []int64) (map[int64]domain.Ltree, error) {
	out := make(map[int64]domain.Ltree)
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, "select id, duong_dan::text from don_vi_to_chuc where id = any($1)", ids)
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
		out[id] = domain.Ltree(dd)
	}
	return out, rows.Err()
}

// TraCuuNhanh dựng câu truy vấn từ mệnh đề WHERE/ORDER đã THAM SỐ HOÁ (grid).
// where/order do gói grid dựng từ whitelist — an toàn để nội suy cấu trúc câu lệnh.
func (r *OrgRepo) TraCuuNhanh(ctx context.Context, where, order string, args []any) ([]domain.DonViToChuc, error) {
	if where == "" {
		where = "true"
	}
	sql := "select " + cotDonVi + " from don_vi_to_chuc where " + where
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by duong_dan"
	}
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return gomDonVi(rows)
}

func (r *OrgRepo) MembershipChinh(ctx context.Context, nguoiID int64) (*domain.ThanhVienDonVi, error) {
	row := r.pool.QueryRow(ctx,
		"select id, nguoi_dung_id, don_vi_id, chuc_danh_id from nguoi_dung_don_vi where nguoi_dung_id=$1 and la_chinh limit 1", nguoiID)
	var t domain.ThanhVienDonVi
	var cd *int64
	if err := row.Scan(&t.ID, &t.NguoiDungID, &t.DonViID, &cd); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	t.ChucDanhID = cd
	t.LaChinh = true
	return &t, nil
}

func (r *OrgRepo) NguoiTaiNut(ctx context.Context, donViID int64, chucDanhID *int64) ([]int64, error) {
	rows, err := r.pool.Query(ctx,
		"select nguoi_dung_id from nguoi_dung_don_vi where don_vi_id=$1 and ($2::bigint is null or chuc_danh_id=$2)",
		donViID, chucDanhID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return gomID(rows)
}

func (r *OrgRepo) NguoiTheoLoaiViTriTrenNhanh(ctx context.Context, duongDan domain.Ltree, loaiViTri string) ([]int64, error) {
	rows, err := r.pool.Query(ctx, `
		select ndv.nguoi_dung_id
		from nguoi_dung_don_vi ndv
		join don_vi_to_chuc dv on dv.id = ndv.don_vi_id
		join chuc_danh cd on cd.id = ndv.chuc_danh_id
		where dv.duong_dan @> $1::ltree and cd.loai_vi_tri = $2
		order by nlevel(dv.duong_dan) desc`, string(duongDan), loaiViTri)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return gomID(rows)
}

func gomDonVi(rows pgx.Rows) ([]domain.DonViToChuc, error) {
	var out []domain.DonViToChuc
	for rows.Next() {
		d, err := quetDonVi(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func gomID(rows pgx.Rows) ([]int64, error) {
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
