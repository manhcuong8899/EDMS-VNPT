// Package migrate áp các tệp SQL thiết kế (schema.sql rồi V2__du_lieu_nen.sql) một
// cách idempotent: theo dõi tệp đã áp trong bảng edms_migration (ghi tên + băm SHA-256).
//
// Vì schema.sql gồm NHIỀU câu lệnh, dùng simple protocol (QueryExecModeSimpleProtocol)
// để chạy cả tệp trong một lần Exec.
package migrate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ThuTuApDung là thứ tự áp dụng tệp migration đợt 1.
var ThuTuApDung = []string{"schema.sql", "V2__du_lieu_nen.sql", "V3__bao_mat_2fa.sql"}

// KetQua tóm tắt một lần chạy migration.
type KetQua struct {
	DaAp  []string // tệp vừa áp lần này
	BoQua []string // tệp đã áp trước đó (idempotent)
}

// ChayTuThuMuc áp các tệp trong thuMuc theo ThuTuApDung.
func ChayTuThuMuc(ctx context.Context, pool *pgxpool.Pool, thuMuc string) (KetQua, error) {
	if err := taoBangTheoDoi(ctx, pool); err != nil {
		return KetQua{}, err
	}
	var kq KetQua
	for _, ten := range ThuTuApDung {
		duongDan := filepath.Join(thuMuc, ten)
		noiDung, err := os.ReadFile(duongDan)
		if err != nil {
			return kq, fmt.Errorf("đọc tệp migration %s: %w", ten, err)
		}
		bam := sha256Hex(noiDung)
		daAp, err := daApDung(ctx, pool, ten)
		if err != nil {
			return kq, err
		}
		if daAp {
			kq.BoQua = append(kq.BoQua, ten)
			continue
		}
		if err := apMotTep(ctx, pool, string(noiDung)); err != nil {
			return kq, fmt.Errorf("áp %s: %w", ten, err)
		}
		if err := ghiDaAp(ctx, pool, ten, bam); err != nil {
			return kq, err
		}
		kq.DaAp = append(kq.DaAp, ten)
	}
	return kq, nil
}

func taoBangTheoDoi(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, `create table if not exists edms_migration(
		ten text primary key,
		bam char(64) not null,
		ap_luc timestamptz not null default now())`)
	return err
}

func daApDung(ctx context.Context, pool *pgxpool.Pool, ten string) (bool, error) {
	var n int
	err := pool.QueryRow(ctx, "select count(*) from edms_migration where ten=$1", ten).Scan(&n)
	return n > 0, err
}

func ghiDaAp(ctx context.Context, pool *pgxpool.Pool, ten, bam string) error {
	_, err := pool.Exec(ctx, "insert into edms_migration(ten, bam) values($1,$2)", ten, bam)
	return err
}

// apMotTep chạy cả tệp SQL nhiều câu lệnh bằng simple protocol.
func apMotTep(ctx context.Context, pool *pgxpool.Pool, sql string) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	_, err = conn.Exec(ctx, sql, pgx.QueryExecModeSimpleProtocol)
	return err
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}
