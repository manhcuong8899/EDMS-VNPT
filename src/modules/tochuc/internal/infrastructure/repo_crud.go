package infrastructure

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"edms/src/modules/tochuc/internal/application"
	"edms/src/modules/tochuc/internal/domain"
	"edms/src/platform/audit"
)

// MaTonTaiTruID kiểm mã tồn tại ở nút KHÁC id (phục vụ sửa — BR-16 unique).
func (r *OrgRepo) MaTonTaiTruID(ctx context.Context, ma string, truID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, "select exists(select 1 from don_vi_to_chuc where ma=$1 and id<>$2)", ma, truID).Scan(&ok)
	return ok, err
}

// LoaiCapTonTai kiểm loại cấp tổ chức có tồn tại + active.
func (r *OrgRepo) LoaiCapTonTai(ctx context.Context, loaiCapID int64) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, "select exists(select 1 from loai_cap_to_chuc where id=$1 and active)", loaiCapID).Scan(&ok)
	return ok, err
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }

func nguoiPtr(nk application.NhatKy) *int64 {
	id := nk.NguoiDungID
	return &id
}

// TaoNut chèn một nút + tính duong_dan ltree từ cha trong một giao dịch (all-or-nothing).
func (r *OrgRepo) TaoNut(ctx context.Context, g application.DonViGhiMoi, nk application.NhatKy) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var id int64
	if err := tx.QueryRow(ctx,
		`insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan, la_phap_nhan)
		 values($1,$2,$3,$4,'0',$5) returning id`,
		g.Ma, g.Ten, g.LoaiCapID, g.ChaID, g.LaPhapNhan).Scan(&id); err != nil {
		return 0, err
	}
	var dd string
	if g.ChaID == nil {
		dd = fmt.Sprint(id)
	} else {
		var ddCha string
		if err := tx.QueryRow(ctx, "select duong_dan::text from don_vi_to_chuc where id=$1", *g.ChaID).Scan(&ddCha); err != nil {
			return 0, err
		}
		dd = ddCha + "." + fmt.Sprint(id)
	}
	if _, err := tx.Exec(ctx, "update don_vi_to_chuc set duong_dan=$2::ltree where id=$1", id, dd); err != nil {
		return 0, err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: "ORG_TAO",
		LoaiDoiTuong: "DON_VI_TO_CHUC", IDDoiTuong: itoa(id), IP: nk.IP,
		GiaTriSau: map[string]any{"ma": g.Ma, "ten": g.Ten, "chaId": g.ChaID, "duongDan": dd},
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

// CapNhatNut sửa tên/mã/loại cấp của một nút (không đổi cha/ltree ở đây — xem DiChuyenNhanh).
func (r *OrgRepo) CapNhatNut(ctx context.Context, id int64, ten, ma string, loaiCapID int64, nk application.NhatKy) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx,
		"update don_vi_to_chuc set ten=$2, ma=$3, loai_cap_id=$4, updated_at=now() where id=$1",
		id, ten, ma, loaiCapID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: "ORG_SUA",
		LoaiDoiTuong: "DON_VI_TO_CHUC", IDDoiTuong: itoa(id), IP: nk.IP,
		GiaTriSau: map[string]any{"ma": ma, "ten": ten, "loaiCapId": loaiCapID},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DiChuyenNhanh đổi cha của nút + cập nhật ltree của NÚT và TOÀN BỘ HẬU DUỆ an toàn.
// Công thức: new = chaMoiPath || subpath(duong_dan, nlevel(oldNutPath)-1) cho mọi hậu duệ.
func (r *OrgRepo) DiChuyenNhanh(ctx context.Context, id, chaMoiID int64, duongDanNut, duongDanChaMoi domain.Ltree, nk application.NhatKy) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Khoá nút để tránh đua tranh khi tính lại nhánh.
	if _, err := tx.Exec(ctx, "select 1 from don_vi_to_chuc where id=$1 for update", id); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		update don_vi_to_chuc
		set duong_dan = $1::ltree || subpath(duong_dan, nlevel($2::ltree)-1),
		    updated_at = now()
		where duong_dan <@ $2::ltree`,
		string(duongDanChaMoi), string(duongDanNut)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "update don_vi_to_chuc set cha_id=$2, updated_at=now() where id=$1", id, chaMoiID); err != nil {
		return err
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: "ORG_DI_CHUYEN",
		LoaiDoiTuong: "DON_VI_TO_CHUC", IDDoiTuong: itoa(id), IP: nk.IP,
		GiaTriSau: map[string]any{"chaMoiId": chaMoiID, "duongDanCu": string(duongDanNut)},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// DoiActive bật/tắt hiệu lực một nút.
func (r *OrgRepo) DoiActive(ctx context.Context, id int64, active bool, nk application.NhatKy) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, "update don_vi_to_chuc set active=$2, updated_at=now() where id=$1", id, active)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	hanhDong := "ORG_NGUNG"
	if active {
		hanhDong = "ORG_KHOI_PHUC"
	}
	if _, err := audit.GhiThaoTac(ctx, tx, audit.BanGhiThaoTac{
		NguoiDungID: nguoiPtr(nk), TenDangNhap: nk.TenDangNhap, HanhDong: hanhDong,
		LoaiDoiTuong: "DON_VI_TO_CHUC", IDDoiTuong: itoa(id), IP: nk.IP,
		GiaTriSau: map[string]any{"active": active},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// CoRangBuoc trả true nếu nút (theo nhánh ltree) còn người gắn (nguoi_dung_don_vi) hoặc dự án
// (du_an.don_vi_id). Kiểm cả hậu duệ để không ngừng nhánh còn dữ liệu sống.
func (r *OrgRepo) CoRangBuoc(ctx context.Context, duongDan domain.Ltree) (bool, error) {
	dd := string(duongDan)
	var ok bool
	err := r.pool.QueryRow(ctx, `
		select exists(
			select 1 from nguoi_dung_don_vi ndv
			join don_vi_to_chuc dv on dv.id = ndv.don_vi_id
			where dv.duong_dan <@ $1::ltree
		) or exists(
			select 1 from du_an d
			join don_vi_to_chuc dv on dv.id = d.don_vi_id
			where dv.duong_dan <@ $1::ltree
		)`, dd).Scan(&ok)
	if err != nil && strings.Contains(err.Error(), "does not exist") {
		return false, err
	}
	return ok, err
}
