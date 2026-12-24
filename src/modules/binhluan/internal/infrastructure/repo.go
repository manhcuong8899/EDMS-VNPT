// Package infrastructure hiện thực application.Repo của bình luận & ý kiến bằng pgx.
// Tham số hoá tuyệt đối; lọc phạm vi nhìn thấy TẠI MÁY CHỦ trong truy vấn (BR-06); nhật ký
// băm móc xích cho thao tác ghi quan trọng (DEV-01 §4/§5).
package infrastructure

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/binhluan/internal/application"
	"edms/src/modules/binhluan/internal/domain"
	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

// Repo hiện thực application.Repo.
type Repo struct{ pool *pgxpool.Pool }

// New tạo repo.
func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }

// Them chèn binh_luan + danh sách nhìn (GROUP) + nhắc tên (@) trong MỘT giao dịch.
func (r *Repo) Them(ctx context.Context, in application.ThemBinhLuanInput) (domain.BinhLuan, error) {
	var bl domain.BinhLuan
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return bl, err
	}
	defer tx.Rollback(ctx)

	var neo any
	if len(in.Neo) > 0 {
		neo = in.Neo
	}
	err = tx.QueryRow(ctx, `
		insert into binh_luan(tai_lieu_id, phien_ban_id, cha_id, loai, noi_dung, trich_dan, neo,
			pham_vi, trang_thai, nguoi_tao_id)
		values($1,$2,$3,$4,$5,$6,$7,$8,'OPEN',$9)
		returning id, tai_lieu_id, phien_ban_id, cha_id, loai, noi_dung, pham_vi, trang_thai, nguoi_tao_id, created_at`,
		in.TaiLieuID, in.PhienBanID, in.ChaID, in.Loai, in.NoiDung, nullNeuRong(in.TrichDan), neo,
		in.PhamVi, in.NguoiTaoID).
		Scan(&bl.ID, &bl.TaiLieuID, &bl.PhienBanID, &bl.ChaID, &bl.Loai, &bl.NoiDung, &bl.PhamVi, &bl.TrangThai, &bl.NguoiTaoID, &bl.CreatedAt)
	if err != nil {
		return bl, err
	}
	if in.PhamVi == domain.PhamViGroup {
		for _, uid := range in.NhomNhin {
			if _, err := tx.Exec(ctx, "insert into binh_luan_nhom_nhin(binh_luan_id, nguoi_dung_id) values($1,$2) on conflict do nothing", bl.ID, uid); err != nil {
				return bl, err
			}
		}
	}
	for _, uid := range in.Nhac {
		if _, err := tx.Exec(ctx, "insert into binh_luan_nhac(binh_luan_id, nguoi_dung_id) values($1,$2) on conflict do nothing", bl.ID, uid); err != nil {
			return bl, err
		}
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &in.NguoiTaoID, TenDangNhap: in.TenDN, HanhDong: "BL_THEM",
		LoaiDoiTuong: "BINH_LUAN", IDDoiTuong: itoa(bl.ID), IP: in.IP,
		GiaTriSau: map[string]any{"taiLieuId": in.TaiLieuID, "phamVi": in.PhamVi},
	}); err != nil {
		return bl, err
	}
	if err := tx.Commit(ctx); err != nil {
		return bl, err
	}
	return bl, nil
}

func (r *Repo) ThongTin(ctx context.Context, binhLuanID int64) (*domain.BinhLuan, error) {
	var bl domain.BinhLuan
	err := r.pool.QueryRow(ctx, `
		select id, tai_lieu_id, phien_ban_id, cha_id, loai, noi_dung, pham_vi, trang_thai, nguoi_tao_id, created_at
		from binh_luan where id=$1 and deleted_at is null`, binhLuanID).
		Scan(&bl.ID, &bl.TaiLieuID, &bl.PhienBanID, &bl.ChaID, &bl.Loai, &bl.NoiDung, &bl.PhamVi, &bl.TrangThai, &bl.NguoiTaoID, &bl.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &bl, nil
}

func (r *Repo) Sua(ctx context.Context, id, nguoiTaoID int64, noiDung string) error {
	ct, err := r.pool.Exec(ctx, "update binh_luan set noi_dung=$3, updated_at=now() where id=$1 and nguoi_tao_id=$2 and deleted_at is null", id, nguoiTaoID, noiDung)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.PDPDeny("Chỉ sửa được bình luận của chính mình")
	}
	return nil
}

func (r *Repo) Xoa(ctx context.Context, id, nguoiTaoID int64) error {
	ct, err := r.pool.Exec(ctx, "update binh_luan set deleted_at=now() where id=$1 and nguoi_tao_id=$2 and deleted_at is null", id, nguoiTaoID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.PDPDeny("Chỉ xoá được bình luận của chính mình")
	}
	return nil
}

func (r *Repo) DongMo(ctx context.Context, id int64, trangThai string, boi int64) error {
	ct, err := r.pool.Exec(ctx, "update binh_luan set trang_thai=$2, updated_at=now() where id=$1 and deleted_at is null", id, trangThai)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy bình luận")
	}
	_, err = audit.GhiThaoTac(ctx, r.pool, audit.BanGhiThaoTac{
		NguoiDungID: &boi, HanhDong: "BL_DONG_MO", LoaiDoiTuong: "BINH_LUAN", IDDoiTuong: itoa(id),
		GiaTriSau: map[string]any{"trangThai": trangThai},
	})
	return err
}

// DanhSach lọc TẠI MÁY CHỦ theo phạm vi nhìn thấy của người xem.
func (r *Repo) DanhSach(ctx context.Context, taiLieuID, nguoiXemID int64, laNoiBo bool, limit, offset int) ([]map[string]any, int, error) {
	if limit <= 0 {
		limit = 50
	}
	// $1 tài liệu, $2 người xem, $3 là nội bộ.
	where := `binh_luan.tai_lieu_id=$1 and binh_luan.deleted_at is null and (
		binh_luan.pham_vi='ALL'
		or binh_luan.nguoi_tao_id=$2
		or (binh_luan.pham_vi='INTERNAL' and $3)
		or (binh_luan.pham_vi='GROUP' and exists(
			select 1 from binh_luan_nhom_nhin g where g.binh_luan_id=binh_luan.id and g.nguoi_dung_id=$2))
	)`
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*) from binh_luan where "+where, taiLieuID, nguoiXemID, laNoiBo).Scan(&tong); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, `
		select id, phien_ban_id, cha_id, loai, noi_dung, pham_vi, trang_thai, nguoi_tao_id, created_at
		from binh_luan where `+where+` order by created_at asc limit $4 offset $5`,
		taiLieuID, nguoiXemID, laNoiBo, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var id, phienBanID, nguoiTaoID int64
		var chaID *int64
		var loai, noiDung, phamVi, tt string
		var createdAt any
		if err := rows.Scan(&id, &phienBanID, &chaID, &loai, &noiDung, &phamVi, &tt, &nguoiTaoID, &createdAt); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{
			"id": id, "phienBanId": phienBanID, "chaId": chaID, "loai": loai, "noiDung": noiDung,
			"phamVi": phamVi, "trangThai": tt, "nguoiTaoId": nguoiTaoID, "createdAt": createdAt,
		})
	}
	return out, tong, rows.Err()
}

func (r *Repo) NhomNhin(ctx context.Context, binhLuanID int64) ([]int64, error) {
	rows, err := r.pool.Query(ctx, "select nguoi_dung_id from binh_luan_nhom_nhin where binh_luan_id=$1", binhLuanID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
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

// ------------------------- Ý KIẾN KIỂM TRA -------------------------

func (r *Repo) TheHienMoiNhat(ctx context.Context, boHoSoID int64) (int64, bool, error) {
	var id int64
	err := r.pool.QueryRow(ctx, "select id from the_hien_quy_trinh where bo_ho_so_id=$1 order by vong desc limit 1", boHoSoID).Scan(&id)
	if err == pgx.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (r *Repo) ThemYKien(ctx context.Context, in application.ThemYKienInput, theHienID int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
		insert into y_kien_kiem_tra(bo_ho_so_id, the_hien_id, phien_ban_tai_lieu_id, muc_do, noi_dung, ma_ket_qua, trang_thai, nguoi_tao_id)
		values($1,$2,$3,$4,$5,$6,'OPEN',$7) returning id`,
		in.BoHoSoID, theHienID, in.PhienBanID, in.MucDo, in.NoiDung, nullNeuRong(in.MaKetQua), in.NguoiTaoID).Scan(&id)
	if err != nil {
		return 0, err
	}
	if _, err := audit.GhiThaoTac(ctx, r.pool, audit.BanGhiThaoTac{
		NguoiDungID: &in.NguoiTaoID, TenDangNhap: in.TenDN, HanhDong: "YKIEN_THEM",
		LoaiDoiTuong: "Y_KIEN_KIEM_TRA", IDDoiTuong: itoa(id), IP: in.IP,
		GiaTriSau: map[string]any{"boHoSoId": in.BoHoSoID, "mucDo": in.MucDo},
	}); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repo) DongMoYKien(ctx context.Context, id int64, trangThai string, boi int64) error {
	ct, err := r.pool.Exec(ctx, "update y_kien_kiem_tra set trang_thai=$2 where id=$1", id, trangThai)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy ý kiến")
	}
	_, err = audit.GhiThaoTac(ctx, r.pool, audit.BanGhiThaoTac{
		NguoiDungID: &boi, HanhDong: "YKIEN_DONG_MO", LoaiDoiTuong: "Y_KIEN_KIEM_TRA", IDDoiTuong: itoa(id),
		GiaTriSau: map[string]any{"trangThai": trangThai},
	})
	return err
}

// ------------------------- PHẠM VI (chống IDOR) -------------------------

// TaiLieuTrongPhamVi kiểm tài liệu (qua bộ hồ sơ + thư mục) có nằm trong mảnh phạm vi không.
func (r *Repo) TaiLieuTrongPhamVi(ctx context.Context, taiLieuID int64, pvSQL string, pvArgs []any) (bool, error) {
	cond := "true"
	if pvSQL != "" {
		cond = pvSQL
	}
	args := append([]any{}, pvArgs...)
	args = append(args, taiLieuID)
	idPh := "$" + strconv.Itoa(len(args))
	sql := `select exists(select 1 from tai_lieu
		join bo_ho_so on bo_ho_so.id=tai_lieu.bo_ho_so_id
		join thu_muc on thu_muc.id=bo_ho_so.thu_muc_id
		where (` + cond + ") and tai_lieu.id=" + idPh + " and tai_lieu.deleted_at is null)"
	var ok bool
	if err := r.pool.QueryRow(ctx, sql, args...).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}

func (r *Repo) BoTrongPhamVi(ctx context.Context, boHoSoID int64, pvSQL string, pvArgs []any) (bool, error) {
	cond := "true"
	if pvSQL != "" {
		cond = pvSQL
	}
	args := append([]any{}, pvArgs...)
	args = append(args, boHoSoID)
	idPh := "$" + strconv.Itoa(len(args))
	sql := "select exists(select 1 from bo_ho_so join thu_muc on thu_muc.id=bo_ho_so.thu_muc_id where (" + cond + ") and bo_ho_so.id=" + idPh + ")"
	var ok bool
	if err := r.pool.QueryRow(ctx, sql, args...).Scan(&ok); err != nil {
		return false, err
	}
	return ok, nil
}
