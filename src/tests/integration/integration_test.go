// Package integration chứa kiểm thử tích hợp chạy trên PostgreSQL thật.
// Chỉ chạy khi có EDMS_TEST_DSN (nếu không → SKIP). Áp migration schema.sql + V2
// (idempotent) rồi kiểm OrgResolver, PDP, DataScopeFilter, nhật ký băm móc xích,
// và bất biến append-only.
package integration

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/tochuc/tochuc"
	"edms/src/platform/audit"
	"edms/src/platform/danhtinh"
	"edms/src/platform/migrate"
)

func moPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("EDMS_TEST_DSN")
	if dsn == "" {
		t.Skip("bỏ qua: chưa đặt EDMS_TEST_DSN")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("mở pool: %v", err)
	}
	t.Cleanup(pool.Close)
	// Áp migration (idempotent).
	dir := envMacDinh("EDMS_MIGRATION_DIR", "../../../docs/03-Thiet-ke/csdl")
	if _, err := migrate.ChayTuThuMuc(ctx, pool, dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return pool
}

func envMacDinh(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func rnd() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func TestMigrationIdempotent(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	// Lần đầu đã áp ở moPool → lần này phải BỎ QUA cả 2 tệp (idempotent).
	kq, err := migrate.ChayTuThuMuc(ctx, pool, envMacDinh("EDMS_MIGRATION_DIR", "../../../docs/03-Thiet-ke/csdl"))
	if err != nil {
		t.Fatal(err)
	}
	if len(kq.DaAp) != 0 {
		t.Fatalf("chạy lại không được áp lại tệp nào, nhận %v", kq.DaAp)
	}
	var soQuyen, soBang int
	pool.QueryRow(ctx, "select count(*) from quyen").Scan(&soQuyen)
	pool.QueryRow(ctx, "select count(*) from information_schema.tables where table_schema='public' and table_type='BASE TABLE'").Scan(&soBang)
	if soQuyen < 273 {
		t.Fatalf("seed quyen phải ≥273, nhận %d", soQuyen)
	}
	if soBang < 52 {
		t.Fatalf("schema phải ≥52 bảng, nhận %d", soBang)
	}
}

// themNut chèn một nút tổ chức và gán duong_dan ltree theo id.
func themNut(t *testing.T, ctx context.Context, pool *pgxpool.Pool, loaiCap int64, cha *int64) int64 {
	t.Helper()
	ma := "IT_" + rnd()
	var id int64
	err := pool.QueryRow(ctx,
		"insert into don_vi_to_chuc(ma, ten, loai_cap_id, cha_id, duong_dan) values($1,$1,$2,$3,'0') returning id",
		ma, loaiCap, cha).Scan(&id)
	if err != nil {
		t.Fatalf("chèn nút: %v", err)
	}
	var dd string
	if cha == nil {
		dd = fmt.Sprint(id)
	} else {
		var ddCha string
		pool.QueryRow(ctx, "select duong_dan::text from don_vi_to_chuc where id=$1", *cha).Scan(&ddCha)
		dd = ddCha + "." + fmt.Sprint(id)
	}
	if _, err := pool.Exec(ctx, "update don_vi_to_chuc set duong_dan=$2::ltree where id=$1", id, dd); err != nil {
		t.Fatalf("cập nhật duong_dan: %v", err)
	}
	return id
}

func loaiCapMau(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(ctx, "select id from loai_cap_to_chuc order by thu_tu_cap limit 1").Scan(&id); err != nil {
		t.Fatalf("loai_cap: %v", err)
	}
	return id
}

func themNguoi(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int64 {
	t.Helper()
	var id int64
	err := pool.QueryRow(ctx,
		"insert into nguoi_dung(ten_dang_nhap, ho_ten, loai_tk, mat_khau_hash, active, bi_khoa) values($1,$1,'NOI_BO','x',true,false) returning id",
		"it_"+rnd()).Scan(&id)
	if err != nil {
		t.Fatalf("chèn người: %v", err)
	}
	return id
}

func TestOrgResolverThucVaDataScope(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	lc := loaiCapMau(t, ctx, pool)

	// Cây: goc → nhanh (được cấp, kế thừa) → la (hậu duệ); ngoai (ngoài nhánh).
	goc := themNut(t, ctx, pool, lc, nil)
	nhanh := themNut(t, ctx, pool, lc, &goc)
	la := themNut(t, ctx, pool, lc, &nhanh)
	ngoai := themNut(t, ctx, pool, lc, &goc)

	tochucMod := tochuc.Moi(pool)

	// DuongDanCacNut trả đúng tiền tố.
	paths, err := tochucMod.DuongDanCacNut(ctx, []int64{nhanh, la})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(paths[la], paths[nhanh]+".") {
		t.Fatalf("la (%s) phải là hậu duệ của nhanh (%s)", paths[la], paths[nhanh])
	}

	// --- PDP: cấp vai trò có PERM.VI.14.VIEW, phạm vi ORG=nhanh (kế thừa) cho 1 người ---
	nguoi := themNguoi(t, ctx, pool)
	var vaiTro int64
	pool.QueryRow(ctx, "insert into vai_tro(ma, ten) values($1,$1) returning id", "IT_R_"+rnd()).Scan(&vaiTro)
	if _, err := pool.Exec(ctx, "insert into vai_tro_quyen(vai_tro_id, quyen_ma) values($1,'PERM.VI.14.VIEW')", vaiTro); err != nil {
		t.Fatalf("gán quyền vai trò: %v", err)
	}
	if _, err := pool.Exec(ctx,
		"insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type, scope_id, ke_thua) values('USER',$1,$2,'ORG',$3,true)",
		nguoi, vaiTro, nhanh); err != nil {
		t.Fatalf("gán vai trò theo phạm vi: %v", err)
	}

	pqMod := phanquyen.Moi(pool, tochucMod)
	pdp := pqMod.PDPCong()
	ctxU := danhtinh.Gan(ctx, &danhtinh.DanhTinh{NguoiDungID: nguoi, TenDangNhap: "it"})

	// Authorize: nút trong nhánh (la) cho phép; ngoài nhánh (ngoai) từ chối.
	if err := pdp.Authorize(ctxU, "PERM.VI.14.VIEW", phanquyen.ScopeRef{ObjectType: "ORG", ObjectID: la}); err != nil {
		t.Fatalf("nút hậu duệ phải được phép: %v", err)
	}
	if err := pdp.Authorize(ctxU, "PERM.VI.14.VIEW", phanquyen.ScopeRef{ObjectType: "ORG", ObjectID: ngoai}); err == nil {
		t.Fatalf("nút ngoài nhánh phải bị từ chối")
	}

	// BuildDataScopeFilter: lọc đúng nhánh khi chạy trên CSDL thật.
	f, err := pdp.BuildDataScopeFilter(ctxU, "ORG")
	if err != nil {
		t.Fatal(err)
	}
	if f.AllowAll {
		t.Fatal("người này không có SYSTEM, không được AllowAll")
	}
	var trongPV, coNgoai int
	sql := "select count(*) from don_vi_to_chuc where id = any($" + fmt.Sprint(len(f.Args)+1) + ") and (" + f.SQL + ")"
	args := append([]any{}, f.Args...)
	args = append(args, []int64{nhanh, la})
	if err := pool.QueryRow(ctx, sql, args...).Scan(&trongPV); err != nil {
		t.Fatalf("đếm trong phạm vi: %v", err)
	}
	if trongPV != 2 {
		t.Fatalf("nhanh + la phải lọt phạm vi (2), nhận %d", trongPV)
	}
	sql2 := "select count(*) from don_vi_to_chuc where id = any($" + fmt.Sprint(len(f.Args)+1) + ") and (" + f.SQL + ")"
	args2 := append([]any{}, f.Args...)
	args2 = append(args2, []int64{ngoai})
	if err := pool.QueryRow(ctx, sql2, args2...).Scan(&coNgoai); err != nil {
		t.Fatalf("đếm ngoài phạm vi: %v", err)
	}
	if coNgoai != 0 {
		t.Fatalf("nút ngoài nhánh KHÔNG được lọt phạm vi, nhận %d", coNgoai)
	}
}

func TestNhatKyBamMocXich(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	b1, err := audit.GhiThaoTac(ctx, pool, audit.BanGhiThaoTac{HanhDong: "TEST_A", LoaiDoiTuong: "IT", IDDoiTuong: rnd()})
	if err != nil {
		t.Fatal(err)
	}
	b2, err := audit.GhiThaoTac(ctx, pool, audit.BanGhiThaoTac{HanhDong: "TEST_B", LoaiDoiTuong: "IT", IDDoiTuong: rnd()})
	if err != nil {
		t.Fatal(err)
	}
	if b1 == "" || b2 == "" || b1 == b2 {
		t.Fatalf("hai băm phải khác rỗng và khác nhau")
	}
	// bam_truoc của bản ghi mới nhất phải trỏ về băm của bản ghi liền trước.
	var bamTruoc string
	err = pool.QueryRow(ctx, "select coalesce(bam_truoc,'') from nhat_ky_thao_tac where bam=$1", b2).Scan(&bamTruoc)
	if err != nil {
		t.Fatal(err)
	}
	if bamTruoc != b1 {
		t.Fatalf("móc xích gãy: bam_truoc=%s nhưng kỳ vọng %s", bamTruoc, b1)
	}
}

// TestGhiDongThoiChuoiLienMach kiểm M-1: nhiều goroutine ghi nhật ký ĐỒNG THỜI vẫn cho
// chuỗi băm móc xích LIỀN MẠCH (không rẽ nhánh) và AuditVerifier ĐẠT.
func TestGhiDongThoiChuoiLienMach(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()

	const songSong = 12
	const moiLuong = 6
	var wg sync.WaitGroup
	errCh := make(chan error, songSong)
	for g := 0; g < songSong; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < moiLuong; i++ {
				if _, err := audit.GhiThaoTac(ctx, pool, audit.BanGhiThaoTac{
					HanhDong: "IT_RACE", LoaiDoiTuong: "IT", IDDoiTuong: rnd(),
					GiaTriSau: map[string]any{"g": g, "i": i},
				}); err != nil {
					errCh <- err
					return
				}
			}
		}(g)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("ghi đồng thời lỗi: %v", err)
	}

	// Không có hai bản ghi cùng trỏ một bam_truoc (chuỗi KHÔNG rẽ nhánh).
	var reNhanh int
	if err := pool.QueryRow(ctx, `
		select count(*) from (
			select bam_truoc from nhat_ky_thao_tac
			where bam_truoc is not null group by bam_truoc having count(*) > 1
		) x`).Scan(&reNhanh); err != nil {
		t.Fatal(err)
	}
	if reNhanh != 0 {
		t.Fatalf("chuỗi bị rẽ nhánh tại %d điểm (đua tranh)", reNhanh)
	}

	// AuditVerifier phải ĐẠT trên toàn chuỗi.
	kq, err := audit.KiemToanThaoTac(ctx, pool, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !kq.ToanVen {
		t.Fatalf("chuỗi phải toàn vẹn, lệch tại id=%v (%s)", kq.ViTriLech, kq.LyDo)
	}
}

func TestAppendOnlyChanSuaXoa(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	// Seed mỗi bảng để trigger ROW-level (update/delete) có bản ghi để kích hoạt.
	if _, err := audit.GhiThaoTac(ctx, pool, audit.BanGhiThaoTac{HanhDong: "SEED", LoaiDoiTuong: "IT", IDDoiTuong: rnd()}); err != nil {
		t.Fatal(err)
	}
	if _, err := audit.GhiTruyCap(ctx, pool, audit.BanGhiTruyCap{HanhDong: "SEED", TenDangNhap: "it_" + rnd()}); err != nil {
		t.Fatal(err)
	}
	// Neo bảng thao tác để có ít nhất một bản ghi neo_nhat_ky.
	if _, err := audit.Neo(ctx, pool, "nhat_ky_thao_tac", "IT_SEED", nil); err != nil {
		t.Fatal(err)
	}
	// Đủ 6 trigger: 3 bảng × (chặn sửa/xoá ROW + chặn TRUNCATE).
	cases := []struct {
		ten string
		sql string
	}{
		{"thao_tac/update", "update nhat_ky_thao_tac set hanh_dong='HACK'"},
		{"thao_tac/delete", "delete from nhat_ky_thao_tac"},
		{"thao_tac/truncate", "truncate nhat_ky_thao_tac"},
		{"truy_cap/update", "update nhat_ky_truy_cap set hanh_dong='HACK'"},
		{"truy_cap/delete", "delete from nhat_ky_truy_cap"},
		{"truy_cap/truncate", "truncate nhat_ky_truy_cap"},
		{"neo/update", "update neo_nhat_ky set nguon_neo='HACK'"},
		{"neo/delete", "delete from neo_nhat_ky"},
		{"neo/truncate", "truncate neo_nhat_ky"},
	}
	for _, c := range cases {
		_, err := pool.Exec(ctx, c.sql)
		if err == nil {
			t.Fatalf("%s trên bảng nhật ký phải bị chặn", c.ten)
		}
		if !strings.Contains(err.Error(), "chi duoc ghi them") {
			t.Fatalf("%s: thông điệp chặn sai: %v", c.ten, err)
		}
	}
}

func TestRegistryDongBoThucVaGoBo(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	tochucMod := tochuc.Moi(pool)
	pqMod := phanquyen.Moi(pool, tochucMod)
	reg := pqMod.Registry()
	reg.DangKy(tochucMod)
	if _, _, err := reg.DongBo(ctx); err != nil {
		t.Fatalf("đồng bộ quyền: %v", err)
	}
	// Quyền của tochuc phải có mặt và con_khai_bao=true.
	var con bool
	if err := pool.QueryRow(ctx, "select con_khai_bao from quyen where ma='PERM.VI.14.VIEW'").Scan(&con); err != nil {
		t.Fatalf("tra quyền: %v", err)
	}
	if !con {
		t.Fatal("PERM.VI.14.VIEW phải đang khai báo")
	}

	// Mô phỏng GỠ một quyền khỏi module: đánh con_khai_bao=false, KHÔNG xoá (giữ FK).
	tag, err := pool.Exec(ctx, `update quyen set con_khai_bao=false
		where module='tochuc' and ma='PERM.VI.14.EXPORT_EXCEL' and con_khai_bao=true`)
	if err != nil {
		t.Fatal(err)
	}
	_ = tag
	var van int
	pool.QueryRow(ctx, "select count(*) from quyen where ma='PERM.VI.14.EXPORT_EXCEL'").Scan(&van)
	if van != 1 {
		t.Fatal("quyền bị gỡ KHÔNG được xoá (giữ FK vai_tro_quyen)")
	}
	// Đồng bộ lại → module khai báo lại → con_khai_bao=true trở lại.
	if _, _, err := reg.DongBo(ctx); err != nil {
		t.Fatal(err)
	}
	pool.QueryRow(ctx, "select con_khai_bao from quyen where ma='PERM.VI.14.EXPORT_EXCEL'").Scan(&con)
	if !con {
		t.Fatal("đồng bộ lại phải khôi phục con_khai_bao=true")
	}
}
