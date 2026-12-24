package infrastructure

import (
	"context"

	"github.com/jackc/pgx/v5"

	"edms/src/modules/quytrinh/internal/application"
	"edms/src/modules/quytrinh/internal/domain"
	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

func nguoiPtr(nk application.NhatKy) *int64 {
	id := nk.NguoiDungID
	return &id
}

// TraCuuDinhNghia tra danh sách định nghĩa qua lưới (where/order tham số hoá bởi grid).
func (r *Repo) TraCuuDinhNghia(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	if where == "" {
		where = "true"
	}
	base := " from dinh_nghia_quy_trinh where (" + where + ")"
	var tong int
	if err := r.pool.QueryRow(ctx, "select count(*)"+base, args...).Scan(&tong); err != nil {
		return nil, 0, err
	}
	sql := "select id, ma, ten, phien_ban, trang_thai, trinh_lai_tu, created_at" + base
	if order != "" {
		sql += " order by " + order
	} else {
		sql += " order by ma, phien_ban desc"
	}
	if limit > 0 {
		sql += limitOffset(limit, offset)
	}
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	for rows.Next() {
		var d domain.DinhNghia
		if err := rows.Scan(&d.ID, &d.Ma, &d.Ten, &d.PhienBan, &d.TrangThai, &d.TrinhLaiTu, &d.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, map[string]any{
			"id": d.ID, "ma": d.Ma, "ten": d.Ten, "phienBan": d.PhienBan,
			"trangThai": d.TrangThai, "trinhLaiTu": d.TrinhLaiTu,
			"createdAt": d.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}
	return out, tong, rows.Err()
}

func (r *Repo) TrangThaiDinhNghia(ctx context.Context, id int64) (string, error) {
	var tt string
	err := r.pool.QueryRow(ctx, "select trang_thai from dinh_nghia_quy_trinh where id=$1", id).Scan(&tt)
	if err == pgx.ErrNoRows {
		return "", errs.KhongTimThay("Không tìm thấy định nghĩa quy trình")
	}
	return tt, err
}

// SuaBuoc sửa một bước; chỉ áp cho bước thuộc đúng quy_trinh_id (kiểm DRAFT ở service).
func (r *Repo) SuaBuoc(ctx context.Context, b domain.Buoc) error {
	ct, err := r.pool.Exec(ctx, `
		update buoc_quy_trinh set thu_tu=$3, ten=$4, loai_buoc=$5, che_do=$6, han_ngay=$7,
			kieu_phan_giai=$8, vai_tro_du_an_id=$9, nguoi_dung_id=$10, chuc_danh_id=$11,
			don_vi_id=$12, quyen_ma=$13, nguoi_du_phong_id=$14
		where id=$1 and quy_trinh_id=$2`,
		b.ID, b.QuyTrinhID, b.ThuTu, b.Ten, b.LoaiBuoc, b.CheDo, b.HanNgay, b.KieuPhanGiai,
		b.VaiTroDuAnID, b.NguoiDungID, b.ChucDanhID, b.DonViID, b.QuyenMa, b.NguoiDuPhongID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy bước trong định nghĩa")
	}
	return nil
}

func (r *Repo) XoaBuoc(ctx context.Context, quyTrinhID, buocID int64) error {
	ct, err := r.pool.Exec(ctx, "delete from buoc_quy_trinh where id=$1 and quy_trinh_id=$2", buocID, quyTrinhID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy bước trong định nghĩa")
	}
	return nil
}

func (r *Repo) XoaChuyenTiep(ctx context.Context, quyTrinhID, chuyenTiepID int64) error {
	ct, err := r.pool.Exec(ctx, "delete from chuyen_tiep where id=$1 and quy_trinh_id=$2", chuyenTiepID, quyTrinhID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy tuyến chuyển tiếp trong định nghĩa")
	}
	return nil
}

// NhanBanDinhNghia nhân một định nghĩa thành PHIÊN BẢN MỚI (DRAFT) cùng mã: sao chép bước +
// chuyển tiếp, ánh xạ id bước cũ → mới để giữ đúng tuyến. Một giao dịch (all-or-nothing).
func (r *Repo) NhanBanDinhNghia(ctx context.Context, id int64, nk application.NhatKy) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var ma, ten, trinhLaiTu string
	if err := tx.QueryRow(ctx, "select ma, ten, trinh_lai_tu from dinh_nghia_quy_trinh where id=$1", id).Scan(&ma, &ten, &trinhLaiTu); err != nil {
		if err == pgx.ErrNoRows {
			return 0, errs.KhongTimThay("Không tìm thấy định nghĩa quy trình")
		}
		return 0, err
	}
	var moiID int64
	if err := tx.QueryRow(ctx, `
		insert into dinh_nghia_quy_trinh(ma, ten, phien_ban, trang_thai, trinh_lai_tu)
		values($1::text,$2,(select coalesce(max(phien_ban),0)+1 from dinh_nghia_quy_trinh where ma=$1::text),'DRAFT',$3)
		returning id`, ma, ten, trinhLaiTu).Scan(&moiID); err != nil {
		return 0, err
	}

	// Sao chép bước, giữ ánh xạ id cũ → mới.
	rows, err := tx.Query(ctx, "select "+cotBuoc+" from buoc_quy_trinh where quy_trinh_id=$1 order by thu_tu", id)
	if err != nil {
		return 0, err
	}
	var cu []domain.Buoc
	for rows.Next() {
		b, err := quetBuoc(rows)
		if err != nil {
			rows.Close()
			return 0, err
		}
		cu = append(cu, b)
	}
	rows.Close()
	anhXa := map[int64]int64{}
	for _, b := range cu {
		var newBuocID int64
		if err := tx.QueryRow(ctx, `
			insert into buoc_quy_trinh(quy_trinh_id, thu_tu, ten, loai_buoc, che_do, han_ngay,
				kieu_phan_giai, vai_tro_du_an_id, nguoi_dung_id, chuc_danh_id, don_vi_id, quyen_ma, nguoi_du_phong_id)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) returning id`,
			moiID, b.ThuTu, b.Ten, b.LoaiBuoc, b.CheDo, b.HanNgay, b.KieuPhanGiai,
			b.VaiTroDuAnID, b.NguoiDungID, b.ChucDanhID, b.DonViID, b.QuyenMa, b.NguoiDuPhongID).Scan(&newBuocID); err != nil {
			return 0, err
		}
		anhXa[b.ID] = newBuocID
	}

	// Sao chép chuyển tiếp, ánh xạ tu_buoc/den_buoc.
	cts, err := tx.Query(ctx, "select id, quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua from chuyen_tiep where quy_trinh_id=$1", id)
	if err != nil {
		return 0, err
	}
	var listCT []domain.ChuyenTiep
	for cts.Next() {
		var c domain.ChuyenTiep
		if err := cts.Scan(&c.ID, &c.QuyTrinhID, &c.TuBuocID, &c.DenBuocID, &c.KetQua); err != nil {
			cts.Close()
			return 0, err
		}
		listCT = append(listCT, c)
	}
	cts.Close()
	anhXaPtr := func(p *int64) *int64 {
		if p == nil {
			return nil
		}
		v := anhXa[*p]
		return &v
	}
	for _, c := range listCT {
		if _, err := tx.Exec(ctx, `
			insert into chuyen_tiep(quy_trinh_id, tu_buoc_id, den_buoc_id, ket_qua, dieu_kien)
			values($1,$2,$3,$4,'{}')`, moiID, anhXaPtr(c.TuBuocID), anhXaPtr(c.DenBuocID), c.KetQua); err != nil {
			return 0, err
		}
	}

	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: "QT_NHAN_BAN",
		LoaiDoiTuong: "DINH_NGHIA_QUY_TRINH", IDDoiTuong: itoa(moiID), IP: nk.IP,
		GiaTriSau: map[string]any{"nguonId": id, "ma": ma},
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return moiID, nil
}

func (r *Repo) DuAnTonTai(ctx context.Context, duAnID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, "select exists(select 1 from du_an where id=$1)", duAnID).Scan(&ok)
	return ok, err
}

func (r *Repo) GanQuyTrinhDuAn(ctx context.Context, duAnID, quyTrinhID int64, nk application.NhatKy) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, "update du_an set quy_trinh_mac_dinh_id=$2 where id=$1", duAnID, quyTrinhID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy dự án")
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: "QT_GAN_DU_AN",
		LoaiDoiTuong: "DU_AN", IDDoiTuong: itoa(duAnID), IP: nk.IP,
		GiaTriSau: map[string]any{"quyTrinhId": quyTrinhID},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Repo) GanQuyTrinhBo(ctx context.Context, boHoSoID, quyTrinhID int64, nk application.NhatKy) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, "update bo_ho_so set quy_trinh_id=$2, updated_at=now() where id=$1 and deleted_at is null", boHoSoID, quyTrinhID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errs.KhongTimThay("Không tìm thấy bộ hồ sơ")
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: "QT_GAN_BO",
		LoaiDoiTuong: "BO_HO_SO", IDDoiTuong: itoa(boHoSoID), IP: nk.IP,
		GiaTriSau: map[string]any{"quyTrinhId": quyTrinhID},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// TheHienTheoBo trả tiến trình các thể hiện của một bộ + nhiệm vụ (ai đang xử lý).
func (r *Repo) TheHienTheoBo(ctx context.Context, boHoSoID int64) ([]map[string]any, error) {
	rows, err := r.pool.Query(ctx, `
		select id, quy_trinh_id, vong, muc_dich, trang_thai, buoc_hien_tai, nguoi_trinh_id, submitted_at, finished_at
		from the_hien_quy_trinh where bo_ho_so_id=$1 order by vong`, boHoSoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]map[string]any, 0)
	var ids []int64
	idx := map[int64]int{}
	for rows.Next() {
		var id, quyTrinhID, nguoiTrinhID int64
		var vong, buocHienTai int
		var mucDich *string
		var trangThai string
		var submittedAt any
		var finishedAt *any
		if err := rows.Scan(&id, &quyTrinhID, &vong, &mucDich, &trangThai, &buocHienTai, &nguoiTrinhID, &submittedAt, &finishedAt); err != nil {
			return nil, err
		}
		idx[id] = len(out)
		ids = append(ids, id)
		out = append(out, map[string]any{
			"id": id, "quyTrinhId": quyTrinhID, "vong": vong, "mucDich": mucDich,
			"trangThai": trangThai, "buocHienTai": buocHienTai, "nguoiTrinhId": nguoiTrinhID,
			"nhiemVu": []map[string]any{},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}
	// Nhiệm vụ của các thể hiện (ai đang xử lý + trạng thái bước).
	nvRows, err := r.pool.Query(ctx, `
		select the_hien_id, id, buoc_thu_tu, ten_buoc, trang_thai, nguoi_xu_ly_id, ket_luan, han_xu_ly
		from nhiem_vu where the_hien_id = any($1) order by buoc_thu_tu, id`, ids)
	if err != nil {
		return nil, err
	}
	defer nvRows.Close()
	for nvRows.Next() {
		var theHienID, nvID, nguoiXL int64
		var buocThuTu int
		var tenBuoc, tt string
		var ketLuan *string
		var han any
		if err := nvRows.Scan(&theHienID, &nvID, &buocThuTu, &tenBuoc, &tt, &nguoiXL, &ketLuan, &han); err != nil {
			return nil, err
		}
		i, ok := idx[theHienID]
		if !ok {
			continue
		}
		list := out[i]["nhiemVu"].([]map[string]any)
		out[i]["nhiemVu"] = append(list, map[string]any{
			"id": nvID, "buocThuTu": buocThuTu, "tenBuoc": tenBuoc, "trangThai": tt,
			"nguoiXuLyId": nguoiXL, "ketLuan": ketLuan,
		})
	}
	return out, nvRows.Err()
}
