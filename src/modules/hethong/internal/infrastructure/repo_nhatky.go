package infrastructure

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

// NhatKyRepo tra cứu nhật ký (thao tác/truy cập) + hàng đợi tác vụ nền.
type NhatKyRepo struct{ pool *pgxpool.Pool }

func NewNhatKyRepo(pool *pgxpool.Pool) *NhatKyRepo { return &NhatKyRepo{pool: pool} }

func (r *NhatKyRepo) TraCuuThaoTac(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	cols := "id, thoi_diem, nguoi_dung_id, ten_dang_nhap, hanh_dong, loai_doi_tuong, id_doi_tuong, du_an_id, ip, bam"
	return r.luoi(ctx, "nhat_ky_thao_tac", cols, "thoi_diem desc", where, order, args, limit, offset)
}

func (r *NhatKyRepo) TraCuuTruyCap(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	cols := "id, thoi_diem, nguoi_dung_id, ten_dang_nhap, hanh_dong, ip, user_agent, bam"
	return r.luoi(ctx, "nhat_ky_truy_cap", cols, "thoi_diem desc", where, order, args, limit, offset)
}

func (r *NhatKyRepo) TraCuuTacVu(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	cols := "id, loai, trang_thai, so_lan_thu, so_lan_toi_da, uu_tien, chay_luc, loi_gan_nhat, created_at, updated_at"
	return r.luoi(ctx, "hang_doi_tac_vu", cols, "updated_at desc", where, order, args, limit, offset)
}

func (r *NhatKyRepo) ChayLaiTacVu(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx, `
		update hang_doi_tac_vu set trang_thai='PENDING', so_lan_thu=0, chay_luc=now(),
			worker_id=null, giu_den=null, updated_at=now()
		where id=$1 and trang_thai in ('FAILED','CANCELLED')`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errs.Moi("TAC_VU_KHONG_CHAY_LAI", 409, "Tác vụ không ở trạng thái cho phép chạy lại")
	}
	return nil
}

func (r *NhatKyRepo) luoi(ctx context.Context, bang, cols, macDinhSap, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	tong, err := dem(ctx, r.pool, bang, where, args)
	if err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, "select "+cols+" from "+bang+" where "+wh(where)+ordLimit(order, macDinhSap, limit, offset), args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, err := quetMaps(rows)
	if err != nil {
		return nil, 0, err
	}
	if out == nil {
		out = []map[string]any{}
	}
	return out, tong, nil
}

// ChuoiBamAdapter hiện thực application.ChuoiBam qua gói platform/audit.
type ChuoiBamAdapter struct{ pool *pgxpool.Pool }

func NewChuoiBam(pool *pgxpool.Pool) *ChuoiBamAdapter { return &ChuoiBamAdapter{pool: pool} }

func (a *ChuoiBamAdapter) KiemThaoTac(ctx context.Context, tu, den *time.Time) (audit.KetQuaKiemToan, error) {
	return audit.KiemToanThaoTac(ctx, a.pool, tu, den)
}
func (a *ChuoiBamAdapter) KiemTruyCap(ctx context.Context, tu, den *time.Time) (audit.KetQuaKiemToan, error) {
	return audit.KiemToanTruyCap(ctx, a.pool, tu, den)
}
func (a *ChuoiBamAdapter) Neo(ctx context.Context, bang, nguon string, nguoiTaoID *int64) (bool, error) {
	return audit.Neo(ctx, a.pool, bang, nguon, nguoiTaoID)
}
