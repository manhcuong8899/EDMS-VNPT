package infrastructure

import (
	"context"
	"encoding/hex"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/tep/internal/domain"
)

// TepRepo lưu/đọc siêu dữ liệu tệp (tep_luu_tru).
type TepRepo struct{ pool *pgxpool.Pool }

func NewTepRepo(pool *pgxpool.Pool) *TepRepo { return &TepRepo{pool: pool} }

const cotTep = `id, storage_key, ten_tep, duoi, content_type, dung_luong, sha256, trang_thai_quet, created_by, created_at`

func (r *TepRepo) Luu(ctx context.Context, t domain.Tep) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`insert into tep_luu_tru(storage_key, ten_tep, duoi, content_type, dung_luong, sha256, trang_thai_quet, created_by)
		 values($1,$2,$3,$4,$5,$6,$7,$8) returning id`,
		t.StorageKey, t.TenTep, t.Duoi, t.ContentType, t.DungLuong, t.SHA256, t.TrangThaiQuet, t.CreatedBy).Scan(&id)
	return id, err
}

func (r *TepRepo) Lay(ctx context.Context, id int64) (*domain.Tep, error) {
	row := r.pool.QueryRow(ctx, "select "+cotTep+" from tep_luu_tru where id=$1", id)
	var t domain.Tep
	if err := row.Scan(&t.ID, &t.StorageKey, &t.TenTep, &t.Duoi, &t.ContentType,
		&t.DungLuong, &t.SHA256, &t.TrangThaiQuet, &t.CreatedBy, &t.CreatedAt); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &t, nil
}

func (r *TepRepo) CapNhatTrangThaiQuet(ctx context.Context, id int64, trangThai string) error {
	_, err := r.pool.Exec(ctx, "update tep_luu_tru set trang_thai_quet=$2 where id=$1", id, trangThai)
	return err
}

// PhienRepo lưu/đọc phiên tải lên (phien_tai_len).
type PhienRepo struct{ pool *pgxpool.Pool }

func NewPhienRepo(pool *pgxpool.Pool) *PhienRepo { return &PhienRepo{pool: pool} }

func (r *PhienRepo) MoPhien(ctx context.Context, p domain.Phien) error {
	_, err := r.pool.Exec(ctx,
		`insert into phien_tai_len(id, nguoi_dung_id, ten_tep, dung_luong, kich_thuoc_phan)
		 values($1,$2,$3,$4,$5)`,
		p.ID, p.NguoiDungID, p.TenTep, p.DungLuong, p.KichThuocPhan)
	return err
}

func (r *PhienRepo) LayPhien(ctx context.Context, id string) (*domain.Phien, error) {
	row := r.pool.QueryRow(ctx,
		"select id::text, nguoi_dung_id, ten_tep, dung_luong, kich_thuoc_phan, created_at, tep_hoan_tat_id from phien_tai_len where id=$1", id)
	var p domain.Phien
	if err := row.Scan(&p.ID, &p.NguoiDungID, &p.TenTep, &p.DungLuong, &p.KichThuocPhan, &p.CreatedAt, &p.TepHoanTatID); err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

func (r *PhienRepo) GanTepHoanTat(ctx context.Context, id string, tepID int64) error {
	_, err := r.pool.Exec(ctx, "update phien_tai_len set tep_hoan_tat_id=$2 where id=$1", id, tepID)
	return err
}

func (r *PhienRepo) Xoa(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, "delete from phien_tai_len where id=$1", id)
	return err
}

// DanhMucRepo nạp danh sách trắng định dạng tệp (VI.15 — danh_muc loai=FILE_FORMAT).
type DanhMucRepo struct{ pool *pgxpool.Pool }

func NewDanhMucRepo(pool *pgxpool.Pool) *DanhMucRepo { return &DanhMucRepo{pool: pool} }

type thuocTinhDinhDang struct {
	Duoi  []string `json:"duoi"`
	Magic []string `json:"magic"` // tiền tố byte dạng hex
	Mime  string   `json:"mime"`
}

func (r *DanhMucRepo) NapWhitelist(ctx context.Context) ([]domain.DinhDang, error) {
	rows, err := r.pool.Query(ctx,
		"select ma, thuoc_tinh from danh_muc where loai='FILE_FORMAT' and active order by thu_tu, ma")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.DinhDang
	for rows.Next() {
		var ma string
		var raw []byte
		if err := rows.Scan(&ma, &raw); err != nil {
			return nil, err
		}
		var tt thuocTinhDinhDang
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &tt); err != nil {
				return nil, err
			}
		}
		d := domain.DinhDang{Ma: ma, Duoi: tt.Duoi, Mime: tt.Mime}
		for _, h := range tt.Magic {
			if b, err := hex.DecodeString(h); err == nil && len(b) > 0 {
				d.Magic = append(d.Magic, b)
			}
		}
		out = append(out, d)
	}
	return out, rows.Err()
}
