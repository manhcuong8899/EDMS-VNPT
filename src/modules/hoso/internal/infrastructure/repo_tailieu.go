package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hoso/internal/application"
	"edms/src/modules/hoso/internal/domain"
	"edms/src/shared/errs"
)

// TaiLieuRepo truy xuất tai_lieu + phien_ban_tai_lieu.
type TaiLieuRepo struct{ pool *pgxpool.Pool }

func NewTaiLieuRepo(pool *pgxpool.Pool) *TaiLieuRepo { return &TaiLieuRepo{pool: pool} }

const cotTaiLieu = `tai_lieu.id, tai_lieu.bo_ho_so_id, tai_lieu.ma, tai_lieu.ten, tai_lieu.loai_tai_lieu, tai_lieu.phien_ban_hien_tai_id, tai_lieu.khoa_boi, tai_lieu.khoa_luc`

func quetTaiLieu(row pgx.Row) (domain.TaiLieu, error) {
	var t domain.TaiLieu
	err := row.Scan(&t.ID, &t.BoHoSoID, &t.Ma, &t.Ten, &t.LoaiTaiLieu, &t.PhienBanHienTaiID, &t.KhoaBoi, &t.KhoaLuc)
	return t, err
}

// Tao tạo tài liệu; nếu có tệp phiên bản đầu → tạo phien_ban_tai_lieu #1 + đặt phiên bản hiện tại.
func (r *TaiLieuRepo) Tao(ctx context.Context, g application.TaiLieuGhi, createdBy int64) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	if err := tx.QueryRow(ctx,
		"insert into tai_lieu(bo_ho_so_id, ma, ten, loai_tai_lieu) values($1,$2,$3,$4) returning id",
		g.BoHoSoID, g.Ma, g.Ten, g.LoaiTaiLieu).Scan(&id); err != nil {
		return 0, err
	}
	if g.TepID != nil {
		pbID, err := themPhienBanTx(ctx, tx, id, *g.TepID, createdBy, nil)
		if err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx, "update tai_lieu set phien_ban_hien_tai_id=$2 where id=$1", id, pbID); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *TaiLieuRepo) Lay(ctx context.Context, id int64) (*domain.TaiLieu, error) {
	t, err := quetTaiLieu(r.pool.QueryRow(ctx, "select "+cotTaiLieu+" from tai_lieu where tai_lieu.id=$1 and tai_lieu.deleted_at is null", id))
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *TaiLieuRepo) CapNhat(ctx context.Context, id int64, ten, loai string) error {
	ct, err := r.pool.Exec(ctx, "update tai_lieu set ten=$2, loai_tai_lieu=$3 where id=$1 and deleted_at is null", id, ten, loai)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *TaiLieuRepo) XoaMem(ctx context.Context, id int64, boi int64) error {
	ct, err := r.pool.Exec(ctx, "update tai_lieu set deleted_at=now(), deleted_by=$2 where id=$1 and deleted_at is null", id, boi)
	return khongDongThiKhongTim(ct.RowsAffected(), err)
}

func (r *TaiLieuRepo) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.TaiLieu, int, error) {
	if where == "" {
		where = "true"
	}
	base := " from " + fromTaiLieuJoin + " where tai_lieu.deleted_at is null and (" + where + ")"
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*)"+base, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select " + cotTaiLieu + base
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by tai_lieu.ma"
	}
	sql += limitOffset(len(args), limit, offset)
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var out []domain.TaiLieu
	for rows.Next() {
		t, err := quetTaiLieu(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, t)
	}
	return out, tong, rows.Err()
}

// themPhienBanTx chèn một phiên bản mới (so_phien_ban/revision tăng dần) trong giao dịch.
func themPhienBanTx(ctx context.Context, tx pgx.Tx, taiLieuID, tepID, createdBy int64, ghiChu *string) (int64, error) {
	var so int
	if err := tx.QueryRow(ctx, "select coalesce(max(so_phien_ban),0) from phien_ban_tai_lieu where tai_lieu_id=$1", taiLieuID).Scan(&so); err != nil {
		return 0, err
	}
	so++
	var pbID int64
	err := tx.QueryRow(ctx,
		"insert into phien_ban_tai_lieu(tai_lieu_id, so_phien_ban, revision, tep_id, ghi_chu, created_by) values($1,$2,$3,$4,$5,$6) returning id",
		taiLieuID, so, so-1, tepID, ghiChu, createdBy).Scan(&pbID)
	return pbID, err
}

func (r *TaiLieuRepo) ThemPhienBan(ctx context.Context, taiLieuID, tepID, createdBy int64, ghiChu *string) (*domain.PhienBan, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	// Tài liệu phải tồn tại và chưa xoá.
	var ok bool
	if err := tx.QueryRow(ctx, "select exists(select 1 from tai_lieu where id=$1 and deleted_at is null)", taiLieuID).Scan(&ok); err != nil {
		return nil, err
	}
	if !ok {
		return nil, errs.KhongTimThay("Không tìm thấy tài liệu")
	}
	pbID, err := themPhienBanTx(ctx, tx, taiLieuID, tepID, createdBy, ghiChu)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "update tai_lieu set phien_ban_hien_tai_id=$2 where id=$1", taiLieuID, pbID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return r.layPhienBan(ctx, pbID)
}

func (r *TaiLieuRepo) layPhienBan(ctx context.Context, id int64) (*domain.PhienBan, error) {
	var p domain.PhienBan
	err := r.pool.QueryRow(ctx,
		"select id, tai_lieu_id, so_phien_ban, revision, tep_id, ghi_chu, created_by, created_at from phien_ban_tai_lieu where id=$1", id).
		Scan(&p.ID, &p.TaiLieuID, &p.SoPhienBan, &p.Revision, &p.TepID, &p.GhiChu, &p.CreatedBy, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *TaiLieuRepo) DanhSachPhienBan(ctx context.Context, taiLieuID int64) ([]domain.PhienBan, error) {
	rows, err := r.pool.Query(ctx,
		"select id, tai_lieu_id, so_phien_ban, revision, tep_id, ghi_chu, created_by, created_at from phien_ban_tai_lieu where tai_lieu_id=$1 order by so_phien_ban desc", taiLieuID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.PhienBan
	for rows.Next() {
		var p domain.PhienBan
		if err := rows.Scan(&p.ID, &p.TaiLieuID, &p.SoPhienBan, &p.Revision, &p.TepID, &p.GhiChu, &p.CreatedBy, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *TaiLieuRepo) Khoa(ctx context.Context, id, boi int64) error {
	ct, err := r.pool.Exec(ctx,
		"update tai_lieu set khoa_boi=$2, khoa_luc=now() where id=$1 and deleted_at is null and khoa_boi is null",
		id, boi)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.Moi("TAI_LIEU_DA_KHOA", 409, "Tài liệu đã bị khoá hoặc không tồn tại")
	}
	return nil
}

// MoKhoa mở khoá check-out. buoc=false chỉ cho phép người đang giữ khoá; buoc=true (FORCE_UNLOCK)
// mở bất kể ai giữ.
func (r *TaiLieuRepo) MoKhoa(ctx context.Context, id int64, buoc bool, boi int64) error {
	var ct pgconn.CommandTag
	var err error
	if buoc {
		ct, err = r.pool.Exec(ctx, "update tai_lieu set khoa_boi=null, khoa_luc=null where id=$1 and deleted_at is null", id)
	} else {
		ct, err = r.pool.Exec(ctx, "update tai_lieu set khoa_boi=null, khoa_luc=null where id=$1 and deleted_at is null and khoa_boi=$2", id, boi)
	}
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.Moi("KHONG_GIU_KHOA", 409, "Không giữ khoá hoặc tài liệu không tồn tại")
	}
	return nil
}

func (r *TaiLieuRepo) TonTaiTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return tonTaiTrongPhamVi(ctx, r.pool, fromTaiLieuJoin, "tai_lieu.id", id, pvSQL, pvArgs)
}

func (r *TaiLieuRepo) TepCuaTaiLieu(ctx context.Context, id int64) (int64, error) {
	var tepID *int64
	err := r.pool.QueryRow(ctx,
		`select pb.tep_id from tai_lieu t join phien_ban_tai_lieu pb on pb.id = t.phien_ban_hien_tai_id
		 where t.id=$1 and t.deleted_at is null`, id).Scan(&tepID)
	if err == pgx.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if tepID == nil {
		return 0, nil
	}
	return *tepID, nil
}
