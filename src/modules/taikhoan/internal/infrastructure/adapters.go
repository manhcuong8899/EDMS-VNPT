package infrastructure

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/platform/audit"
	"edms/src/shared/errs"
)

// ParamStore hiện thực application.ThamSoDoc (và dùng chung cho module hethong) bằng
// cách đọc bảng tham_so. Không cache (đợt 1) — đơn giản, chính xác.
type ParamStore struct{ pool *pgxpool.Pool }

// NewParamStore tạo bộ đọc tham số.
func NewParamStore(pool *pgxpool.Pool) *ParamStore { return &ParamStore{pool: pool} }

func (p *ParamStore) layChuoi(ctx context.Context, khoa string) (string, bool) {
	var v string
	err := p.pool.QueryRow(ctx, "select gia_tri from tham_so where khoa=$1", khoa).Scan(&v)
	if err != nil {
		return "", false
	}
	return v, true
}

// LayInt đọc tham số kiểu INT; macDinh khi thiếu/không hợp lệ.
func (p *ParamStore) LayInt(ctx context.Context, khoa string, macDinh int) int {
	v, ok := p.layChuoi(ctx, khoa)
	if !ok {
		return macDinh
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return macDinh
	}
	return n
}

// LayBool đọc tham số kiểu BOOL; macDinh khi thiếu.
func (p *ParamStore) LayBool(ctx context.Context, khoa string, macDinh bool) bool {
	v, ok := p.layChuoi(ctx, khoa)
	if !ok {
		return macDinh
	}
	return v == "true" || v == "1"
}

// KiemToanAdapter hiện thực application.KiemToan: ghi nhat_ky_truy_cap băm móc xích.
type KiemToanAdapter struct{ pool *pgxpool.Pool }

// NewKiemToan tạo adapter nhật ký truy cập.
func NewKiemToan(pool *pgxpool.Pool) *KiemToanAdapter { return &KiemToanAdapter{pool: pool} }

// GhiTruyCap ghi một bản ghi truy cập (không chứa bí mật/OTP/token rõ).
func (k *KiemToanAdapter) GhiTruyCap(ctx context.Context, b audit.BanGhiTruyCap) error {
	_, err := audit.GhiTruyCap(ctx, k.pool, b)
	return err
}

// --- helpers dùng chung trong gói ---

func itoa(n int) string { return strconv.Itoa(n) }

func nullNeuRong(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// loiTrung ánh xạ vi phạm UNIQUE (SQLSTATE 23505) → lỗi miền 409 TRUNG_MA.
func loiTrung(err error) error {
	if err == nil {
		return nil
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return errs.Moi(errs.MaTrungMa, 409, "Giá trị đã tồn tại (trùng khoá duy nhất)")
	}
	return err
}
