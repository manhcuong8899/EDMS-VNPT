package integration

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/tochuc/tochuc"
	"edms/src/platform/danhtinh"
	"edms/src/platform/seeddemo"
)

func migDir() string { return envMacDinh("EDMS_MIGRATION_DIR", "../../../docs/03-Thiet-ke/csdl") }

// demCount đếm nhanh một truy vấn vô tham số.
func demCount(t *testing.T, pool *pgxpool.Pool, sql string) int64 {
	t.Helper()
	var n int64
	if err := pool.QueryRow(context.Background(), sql).Scan(&n); err != nil {
		t.Fatalf("đếm %q: %v", sql, err)
	}
	return n
}

// TestSeedDemoIdempotentVaNoiDung kiểm seed-demo nạp đúng số bản ghi và chạy lại
// KHÔNG nhân đôi (idempotent). Dùng --reset để có mốc đếm xác định.
func TestSeedDemoIdempotentVaNoiDung(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()

	kq, err := seeddemo.Chay(ctx, pool, migDir(), true) // reset về sạch rồi nạp
	if err != nil {
		t.Fatalf("seed-demo lần 1: %v", err)
	}
	if kq.SoTaiKhoan != 6 || kq.SoDonVi != 6 || kq.SoThanhVien != 5 || kq.SoTaiLieu != 1 || kq.SoBuocQT != 2 {
		t.Fatalf("số bản ghi demo sai: %+v", kq)
	}

	// Mốc đếm sau lần 1.
	const qDonVi = "select count(*) from don_vi_to_chuc where ma like 'DEMO.%'"
	const qGan = "select count(*) from gan_vai_tro g join nguoi_dung n on n.id=g.nguoi_dung_id where n.ten_dang_nhap like 'demo.%'"
	const qThuMuc = "select count(*) from thu_muc t join du_an d on d.id=t.du_an_id where d.ma='DEMO-PRJ-01'"
	const qChuyen = "select count(*) from chuyen_tiep c join dinh_nghia_quy_trinh q on q.id=c.quy_trinh_id where q.ma='DEMO-QT-01'"
	const qThanhVien = "select count(*) from thanh_vien_du_an tv join du_an d on d.id=tv.du_an_id where d.ma='DEMO-PRJ-01'"

	donVi1 := demCount(t, pool, qDonVi)
	gan1 := demCount(t, pool, qGan)
	thuMuc1 := demCount(t, pool, qThuMuc)
	chuyen1 := demCount(t, pool, qChuyen)
	if donVi1 != 6 || gan1 != 6 || thuMuc1 != 3 || chuyen1 != 5 {
		t.Fatalf("mốc đếm sai: donVi=%d gan=%d thuMuc=%d chuyen=%d", donVi1, gan1, thuMuc1, chuyen1)
	}

	// Chạy LẠI không reset → không nhân đôi.
	if _, err := seeddemo.Chay(ctx, pool, migDir(), false); err != nil {
		t.Fatalf("seed-demo lần 2: %v", err)
	}
	if n := demCount(t, pool, qDonVi); n != donVi1 {
		t.Fatalf("đơn vị nhân đôi: %d != %d", n, donVi1)
	}
	if n := demCount(t, pool, qGan); n != gan1 {
		t.Fatalf("gán vai trò nhân đôi: %d != %d", n, gan1)
	}
	if n := demCount(t, pool, qThuMuc); n != thuMuc1 {
		t.Fatalf("thư mục nhân đôi: %d != %d", n, thuMuc1)
	}
	if n := demCount(t, pool, qChuyen); n != chuyen1 {
		t.Fatalf("chuyển tiếp nhân đôi: %d != %d", n, chuyen1)
	}
	if n := demCount(t, pool, qThanhVien); n != 5 {
		t.Fatalf("thành viên dự án phải 5, nhận %d", n)
	}

	// Quy trình gán cho dự án; bộ hồ sơ tồn tại; tài liệu có phiên bản hiện tại.
	if n := demCount(t, pool,
		"select count(*) from du_an where ma='DEMO-PRJ-01' and quy_trinh_mac_dinh_id is not null and don_vi_id is not null"); n != 1 {
		t.Fatal("dự án demo phải có quy trình mặc định + đơn vị chủ trì")
	}
	if n := demCount(t, pool,
		"select count(*) from tai_lieu where ma like 'DEMO-PRJ-01-%' and phien_ban_hien_tai_id is not null"); n != 1 {
		t.Fatal("tài liệu demo phải có phiên bản hiện tại")
	}
}

// TestSeedDemoDangNhapVaPhanQuyen kiểm (chạy thật) một tài khoản nghiệp vụ demo
// ĐĂNG NHẬP ĐƯỢC bằng mật khẩu demo (không kẹt 2FA) và CÓ QUYỀN đúng vai trò trên
// dự án demo; đồng thời bị TỪ CHỐI phạm vi ngoài dự án.
func TestSeedDemoDangNhapVaPhanQuyen(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()
	if _, err := seeddemo.Chay(ctx, pool, migDir(), false); err != nil {
		t.Fatalf("seed-demo: %v", err)
	}

	// --- Đăng nhập HTTP thật: tài khoản nghiệp vụ không buộc 2FA → DA_DANG_NHAP. ---
	h := dungStack(t, pool)
	c := newClient(h)
	w, body := c.do("POST", "/auth/dang-nhap",
		map[string]string{"tenDangNhap": "demo.ks", "matKhau": seeddemo.MatKhauDemo})
	if w.Code != 200 || body["trangThai"] != "DA_DANG_NHAP" {
		t.Fatalf("demo.ks phải đăng nhập thẳng (không 2FA), nhận %d %v", w.Code, body)
	}
	if c.cookies[cookiePhien] == "" {
		t.Fatal("đăng nhập demo.ks phải mở phiên")
	}

	// --- PDP: demo.ks (Người lập) có PERM.I.6.VIEW trên dự án demo; không có trên dự án khác. ---
	var ksID, duAnID int64
	if err := pool.QueryRow(ctx, "select id from nguoi_dung where ten_dang_nhap='demo.ks'").Scan(&ksID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "select id from du_an where ma='DEMO-PRJ-01'").Scan(&duAnID); err != nil {
		t.Fatal(err)
	}
	tochucMod := tochuc.Moi(pool)
	pdp := phanquyen.Moi(pool, tochucMod).PDPCong()
	ctxKs := danhtinh.Gan(ctx, &danhtinh.DanhTinh{NguoiDungID: ksID, TenDangNhap: "demo.ks"})

	if err := pdp.Authorize(ctxKs, "PERM.I.6.VIEW", phanquyen.ScopeRef{ObjectType: "PROJECT", ObjectID: duAnID}); err != nil {
		t.Fatalf("demo.ks phải xem được tài liệu dự án demo: %v", err)
	}
	// Dự án khác (id không được cấp) → từ chối.
	if err := pdp.Authorize(ctxKs, "PERM.I.6.VIEW", phanquyen.ScopeRef{ObjectType: "PROJECT", ObjectID: duAnID + 999999}); err == nil {
		t.Fatal("demo.ks KHÔNG được xem dự án ngoài phạm vi")
	}
	// demo.ks KHÔNG có quyền quản trị người dùng (Lớp 1).
	if pdp.Can(ctxKs, "PERM.VII.1.CREATE") {
		t.Fatal("demo.ks không được có quyền quản trị tài khoản")
	}

	// --- Người kiểm tra có PERM xử lý bước kiểm tra trên dự án demo. ---
	var ktID int64
	if err := pool.QueryRow(ctx, "select id from nguoi_dung where ten_dang_nhap='demo.kiemtra'").Scan(&ktID); err != nil {
		t.Fatal(err)
	}
	ctxKt := danhtinh.Gan(ctx, &danhtinh.DanhTinh{NguoiDungID: ktID, TenDangNhap: "demo.kiemtra"})
	if err := pdp.Authorize(ctxKt, "PERM.II.3.APPROVE_PASS", phanquyen.ScopeRef{ObjectType: "PROJECT", ObjectID: duAnID}); err != nil {
		t.Fatalf("demo.kiemtra phải có quyền xử lý bước kiểm tra trên dự án demo: %v", err)
	}
}
