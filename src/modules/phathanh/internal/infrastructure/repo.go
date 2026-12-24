// Package infrastructure hiện thực application.Repo của phát hành bằng pgx. Giao dịch +
// nhật ký băm móc xích; ux_ph_effective đảm bảo chỉ MỘT bản EFFECTIVE/bộ.
package infrastructure

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phathanh/internal/application"
	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

// Repo hiện thực application.Repo.
type Repo struct{ pool *pgxpool.Pool }

// New tạo repo.
func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

func (r *Repo) ThongTinBo(ctx context.Context, boHoSoID int64) (*application.ThongTinBo, error) {
	var t application.ThongTinBo
	t.BoHoSoID = boHoSoID
	var theHienID *int64
	err := r.pool.QueryRow(ctx, `
		select b.du_an_id, b.ma, b.trang_thai, b.revision,
			(select id from the_hien_quy_trinh where bo_ho_so_id=b.id and trang_thai='APPROVED' order by vong desc limit 1),
			(select count(*) from y_kien_kiem_tra where bo_ho_so_id=b.id and muc_do='MUST_FIX' and trang_thai<>'CLOSED')
		from bo_ho_so b where b.id=$1 and b.deleted_at is null`, boHoSoID).
		Scan(&t.DuAnID, &t.Ma, &t.TrangThai, &t.Revision, &theHienID, &t.SoYKienMustFix)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if theHienID != nil {
		t.TheHienID = *theHienID
	}
	return &t, nil
}

// PhatHanhNgay tạo phiếu EFFECTIVE, chuyển bản cũ SUPERSEDED, bo→ISSUED + Revision, KHOÁ
// sửa tài liệu — tất cả trong MỘT giao dịch.
func (r *Repo) PhatHanhNgay(ctx context.Context, in application.YeuCauPhatHanh, soPhieu string, revision int, theHienID, duAnID int64) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Chuyển bản EFFECTIVE cũ của bộ sang SUPERSEDED (BR-02).
	if _, err := tx.Exec(ctx, "update phat_hanh set trang_thai='SUPERSEDED' where bo_ho_so_id=$1 and trang_thai='EFFECTIVE'", in.BoHoSoID); err != nil {
		return 0, err
	}
	var id int64
	if err := tx.QueryRow(ctx, `
		insert into phat_hanh(so_phieu, bo_ho_so_id, du_an_id, the_hien_id, revision, muc_dich, ghi_chu,
			trang_thai, created_by, phat_hanh_luc)
		values($1,$2,$3,$4,$5,$6,$7,'EFFECTIVE',$8, now()) returning id`,
		soPhieu, in.BoHoSoID, duAnID, theHienID, revision, in.MucDich, nullNeuRong(in.GhiChu), in.CreatedBy).Scan(&id); err != nil {
		return 0, err
	}
	for _, pbID := range in.PhienBanIDs {
		if _, err := tx.Exec(ctx, "insert into phat_hanh_tai_lieu(phat_hanh_id, phien_ban_tai_lieu_id) values($1,$2) on conflict do nothing", id, pbID); err != nil {
			return 0, err
		}
	}
	for _, n := range in.NguoiNhan {
		if _, err := tx.Exec(ctx, "insert into phat_hanh_nguoi_nhan(phat_hanh_id, nguoi_dung_id) values($1,$2) on conflict do nothing", id, n); err != nil {
			return 0, err
		}
	}
	// Bộ → ISSUED + Revision + đánh dấu đã từng phát hành.
	if _, err := tx.Exec(ctx, "update bo_ho_so set trang_thai='ISSUED', revision=$2, da_tung_phat_hanh=true, updated_at=now() where id=$1", in.BoHoSoID, revision); err != nil {
		return 0, err
	}
	// KHOÁ sửa: khoá mọi tài liệu chưa bị khoá của bộ (release-lock, do người phát hành giữ).
	if _, err := tx.Exec(ctx, "update tai_lieu set khoa_boi=$2, khoa_luc=now() where bo_ho_so_id=$1 and deleted_at is null and khoa_boi is null", in.BoHoSoID, in.CreatedBy); err != nil {
		return 0, err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &in.CreatedBy, TenDangNhap: in.TenDangNhap, HanhDong: "PHAT_HANH",
		LoaiDoiTuong: "PHAT_HANH", IDDoiTuong: strconv.FormatInt(id, 10), DuAnID: &duAnID, IP: in.IP,
		GiaTriSau: map[string]any{"soPhieu": soPhieu, "boHoSoId": in.BoHoSoID, "revision": revision},
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

func (r *Repo) HuyHieuLuc(ctx context.Context, phatHanhID int64, lyDo string, boi int64, ip, ten string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var boID int64
	err = tx.QueryRow(ctx, "select bo_ho_so_id from phat_hanh where id=$1 and trang_thai='EFFECTIVE' for update", phatHanhID).Scan(&boID)
	if err == pgx.ErrNoRows {
		return errs.Moi("KHONG_HIEU_LUC", 409, "Phiếu không ở trạng thái hiệu lực")
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "update phat_hanh set trang_thai='REVOKED', ly_do_huy=$2 where id=$1", phatHanhID, lyDo); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "update bo_ho_so set trang_thai='REVOKED', updated_at=now() where id=$1", boID); err != nil {
		return err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &boi, TenDangNhap: ten, HanhDong: "HUY_HIEU_LUC", LoaiDoiTuong: "PHAT_HANH",
		IDDoiTuong: strconv.FormatInt(phatHanhID, 10), IP: ip, GiaTriSau: map[string]any{"lyDo": lyDo},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repo) XacNhanDaNhan(ctx context.Context, phatHanhID, nguoiDungID int64) error {
	ct, err := r.pool.Exec(ctx, "update phat_hanh_nguoi_nhan set xac_nhan_luc=now() where phat_hanh_id=$1 and nguoi_dung_id=$2 and xac_nhan_luc is null", phatHanhID, nguoiDungID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không có phiếu nhận để xác nhận")
	}
	return nil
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

// fromPhatHanh join thêm thu_muc để mảnh phạm vi FOLDER (thu_muc.du_an_id/duong_dan) áp được.
const fromPhatHanh = "phat_hanh join bo_ho_so b on b.id=phat_hanh.bo_ho_so_id join thu_muc on thu_muc.id=b.thu_muc_id"

func (r *Repo) TraSoPhatHanh(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	if where == "" {
		where = "true"
	}
	base := " from " + fromPhatHanh + " where (" + where + ")"
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*)"+base, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select phat_hanh.id, phat_hanh.so_phieu, phat_hanh.revision, phat_hanh.muc_dich, phat_hanh.trang_thai, phat_hanh.phat_hanh_luc, b.ma, b.ten" + base
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by phat_hanh.created_at desc"
	}
	if limit > 0 {
		sql += " limit " + strconv.Itoa(limit) + " offset " + strconv.Itoa(offset)
	}
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var id, rev int64
		var soPhieu *string
		var mucDich, tt, boMa, boTen string
		var phLuc any
		if err := rows.Scan(&id, &soPhieu, &rev, &mucDich, &tt, &phLuc, &boMa, &boTen); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{
			"id": id, "soPhieu": soPhieu, "revision": rev, "mucDich": mucDich, "trangThai": tt,
			"phatHanhLuc": phLuc, "boHoSo": map[string]any{"ma": boMa, "ten": boTen},
		})
	}
	return out, tong, rows.Err()
}

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}
