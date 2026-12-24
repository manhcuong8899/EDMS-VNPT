package infrastructure

import (
	"context"
	"strconv"
	"time"

	"edms/src/modules/phathanh/internal/application"
	"edms/src/platform/audit"
	"edms/src/platform/taskqueue"
	"edms/src/shared/errs"
)

// HenPhatHanh tạo phiếu SCHEDULED + người nhận + đặt tác vụ nền SCHEDULE_RELEASE chạy lúc
// henLuc — tất cả trong MỘT giao dịch (all-or-nothing). tham_chieu CHỈ chứa id phiếu (F-08).
func (r *Repo) HenPhatHanh(ctx context.Context, in application.YeuCauPhatHanh, soPhieu string, revision int, theHienID, duAnID int64, henLuc time.Time) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	if err := tx.QueryRow(ctx, `
		insert into phat_hanh(so_phieu, bo_ho_so_id, du_an_id, the_hien_id, revision, muc_dich, ghi_chu,
			trang_thai, created_by, hen_luc)
		values($1,$2,$3,$4,$5,$6,$7,'SCHEDULED',$8,$9) returning id`,
		soPhieu, in.BoHoSoID, duAnID, theHienID, revision, in.MucDich, nullNeuRong(in.GhiChu), in.CreatedBy, henLuc).Scan(&id); err != nil {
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
	// Đặt tác vụ nền (hẹn giờ). tham_chieu CHỈ chứa id phiếu; khoa chống trùng theo id phiếu.
	khoa := "SCHEDULE_RELEASE:" + strconv.FormatInt(id, 10)
	if err := taskqueue.DatViec(ctx, tx, "SCHEDULE_RELEASE", map[string]any{"phatHanhId": id}, khoa, henLuc); err != nil {
		return 0, err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &in.CreatedBy, TenDangNhap: in.TenDangNhap, HanhDong: "HEN_PHAT_HANH",
		LoaiDoiTuong: "PHAT_HANH", IDDoiTuong: strconv.FormatInt(id, 10), DuAnID: &duAnID, IP: in.IP,
		GiaTriSau: map[string]any{"soPhieu": soPhieu, "boHoSoId": in.BoHoSoID, "henLuc": henLuc.Format(time.RFC3339)},
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

// HuyHen huỷ một phiếu SCHEDULED → CANCELLED + huỷ tác vụ nền tương ứng (nếu chưa chạy).
func (r *Repo) HuyHen(ctx context.Context, phatHanhID, boi int64, ip, ten string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, "update phat_hanh set trang_thai='CANCELLED' where id=$1 and trang_thai='SCHEDULED'", phatHanhID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.Moi("KHONG_SCHEDULED", 409, "Phiếu không ở trạng thái hẹn giờ")
	}
	khoa := "SCHEDULE_RELEASE:" + strconv.FormatInt(phatHanhID, 10)
	if _, err := tx.Exec(ctx, "update hang_doi_tac_vu set trang_thai='CANCELLED', updated_at=now() where khoa_chong_trung=$1 and trang_thai='PENDING'", khoa); err != nil {
		return err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: &boi, TenDangNhap: ten, HanhDong: "HUY_HEN_PHAT_HANH", LoaiDoiTuong: "PHAT_HANH",
		IDDoiTuong: strconv.FormatInt(phatHanhID, 10), IP: ip,
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// fromChoToi join phat_hanh_nguoi_nhan để lọc phiếu có người nhận là người dùng hiện tại.
const fromChoToi = "phat_hanh join phat_hanh_nguoi_nhan pn on pn.phat_hanh_id=phat_hanh.id join bo_ho_so b on b.id=phat_hanh.bo_ho_so_id"

// PhatHanhChoToi tra danh sách phiếu phát hành có người nhận là nguoiDungID (phạm vi CÁ NHÂN
// áp ở máy chủ — không nhận từ client). where/order do grid dựng.
func (r *Repo) PhatHanhChoToi(ctx context.Context, nguoiDungID int64, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	if where == "" {
		where = "true"
	}
	// Chèn ràng buộc cá nhân (pn.nguoi_dung_id = $N) vào args.
	args = append([]any{}, args...)
	args = append(args, nguoiDungID)
	nguoiPh := "$" + strconv.Itoa(len(args))
	base := " from " + fromChoToi + " where (" + where + ") and pn.nguoi_dung_id=" + nguoiPh
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*)"+base, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select phat_hanh.id, phat_hanh.so_phieu, phat_hanh.revision, phat_hanh.muc_dich, phat_hanh.trang_thai, phat_hanh.phat_hanh_luc, pn.xac_nhan_luc, b.ma, b.ten" + base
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
		var phLuc, xacNhanLuc any
		if err := rows.Scan(&id, &soPhieu, &rev, &mucDich, &tt, &phLuc, &xacNhanLuc, &boMa, &boTen); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{
			"id": id, "soPhieu": soPhieu, "revision": rev, "mucDich": mucDich, "trangThai": tt,
			"phatHanhLuc": phLuc, "xacNhanLuc": xacNhanLuc, "daXacNhan": xacNhanLuc != nil,
			"boHoSo": map[string]any{"ma": boMa, "ten": boTen},
		})
	}
	return out, tong, rows.Err()
}
