// Package seeddemo nạp DỮ LIỆU DEMO (opt-in) vào CSDL: cơ cấu tổ chức giả lập,
// tài khoản demo + vai trò nghiệp vụ theo phạm vi, dự án/thư mục/bộ hồ sơ/tài liệu
// và một quy trình mẫu đã cấu hình.
//
// TÁCH BIỆT khỏi dữ liệu nền (V2): migrate KHÔNG tự nạp tệp DEMO (tên không nằm
// trong migrate.ThuTuApDung). CHỈ chạy khi gọi tường minh `edms seed-demo`.
//
// Mật khẩu demo dùng chung (CÔNG KHAI) do hàm này sinh hash argon2id TẠI CHỖ bằng
// đúng hàm của hệ thống — KHÔNG nhúng hash tĩnh. DEMO: đổi/xoá trước khi production.
package seeddemo

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/taikhoan/taikhoan"
)

// TenTepDemo là tên tệp SQL demo trong thư mục migration (KHÔNG nằm trong danh sách
// migrate.ThuTuApDung → `migrate` không tự nạp).
const TenTepDemo = "DEMO__du_lieu_demo.sql"

// MatKhauDemo là MẬT KHẨU DEMO CÔNG KHAI dùng chung cho mọi tài khoản demo.
// CẢNH BÁO: chỉ dùng cho trình diễn; đổi/xoá trước khi lên production.
const MatKhauDemo = "Demo@12345"

// tienToTaiKhoanDemo nhận diện tài khoản demo (ten_dang_nhap bắt đầu bằng 'demo.').
const tienToTaiKhoanDemo = "demo.%"

// KetQua tóm tắt một lần nạp demo.
type KetQua struct {
	DaReset     bool
	SoTaiKhoan  int64 // số tài khoản demo được đặt mật khẩu
	SoDonVi     int64 // số đơn vị tổ chức demo
	SoThanhVien int64 // số thành viên dự án demo
	SoTaiLieu   int64 // số tài liệu demo
	SoBuocQT    int64 // số bước quy trình demo
}

// Chay nạp dữ liệu demo từ thuMuc. Nếu reset=true, XOÁ dữ liệu demo trước khi nạp lại.
// Idempotent: chạy nhiều lần không nhân đôi (tệp SQL dùng ON CONFLICT/NOT EXISTS).
func Chay(ctx context.Context, pool *pgxpool.Pool, thuMuc string, reset bool) (KetQua, error) {
	var kq KetQua
	if reset {
		if err := XoaDemo(ctx, pool); err != nil {
			return kq, fmt.Errorf("reset demo: %w", err)
		}
		kq.DaReset = true
	}

	duongDan := filepath.Join(thuMuc, TenTepDemo)
	noiDung, err := os.ReadFile(duongDan)
	if err != nil {
		return kq, fmt.Errorf("đọc tệp demo %s: %w", TenTepDemo, err)
	}
	if err := apSQL(ctx, pool, string(noiDung)); err != nil {
		return kq, fmt.Errorf("áp tệp demo: %w", err)
	}

	// Đặt MẬT KHẨU DEMO cho mọi tài khoản demo bằng hash argon2id sinh tại chỗ
	// (ưu tiên sạch hơn nhúng hash tĩnh). Mở khoá + không buộc đổi mật khẩu.
	bam, err := taikhoan.BamMatKhau(MatKhauDemo)
	if err != nil {
		return kq, fmt.Errorf("băm mật khẩu demo: %w", err)
	}
	tag, err := pool.Exec(ctx, `update nguoi_dung
		set mat_khau_hash=$1, bi_khoa=false, active=true, phai_doi_mk=false,
		    so_lan_sai=0, updated_at=now()
		where ten_dang_nhap like $2`, bam, tienToTaiKhoanDemo)
	if err != nil {
		return kq, fmt.Errorf("đặt mật khẩu demo: %w", err)
	}
	kq.SoTaiKhoan = tag.RowsAffected()

	kq.SoDonVi, _ = demCount(ctx, pool, "select count(*) from don_vi_to_chuc where ma like 'DEMO.%'")
	kq.SoThanhVien, _ = demCount(ctx, pool,
		"select count(*) from thanh_vien_du_an tv join du_an d on d.id=tv.du_an_id where d.ma='DEMO-PRJ-01'")
	kq.SoTaiLieu, _ = demCount(ctx, pool,
		"select count(*) from tai_lieu tl join bo_ho_so b on b.id=tl.bo_ho_so_id join du_an d on d.id=b.du_an_id where d.ma='DEMO-PRJ-01'")
	kq.SoBuocQT, _ = demCount(ctx, pool,
		"select count(*) from buoc_quy_trinh b join dinh_nghia_quy_trinh q on q.id=b.quy_trinh_id where q.ma='DEMO-QT-01'")
	return kq, nil
}

// apSQL chạy cả tệp SQL nhiều câu lệnh bằng simple protocol (giống migrate).
func apSQL(ctx context.Context, pool *pgxpool.Pool, sql string) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	_, err = conn.Exec(ctx, sql, pgx.QueryExecModeSimpleProtocol)
	return err
}

func demCount(ctx context.Context, pool *pgxpool.Pool, sql string) (int64, error) {
	var n int64
	err := pool.QueryRow(ctx, sql).Scan(&n)
	return n, err
}

// XoaDemo xoá toàn bộ dữ liệu demo theo thứ tự phụ thuộc (dùng cho seed-demo --reset).
// Chỉ chạm đối tượng mang dấu DEMO (ma/ten_dang_nhap tiền tố 'demo'/'DEMO').
func XoaDemo(ctx context.Context, pool *pgxpool.Pool) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	_, err = conn.Exec(ctx, sqlXoaDemo, pgx.QueryExecModeSimpleProtocol)
	return err
}

// sqlXoaDemo xoá dữ liệu demo bằng CTE theo khoá tự nhiên (đường dẫn FK từ dưới lên).
const sqlXoaDemo = `
begin;
-- Thông báo của tài khoản demo.
delete from thong_bao where nguoi_dung_id in (select id from nguoi_dung where ten_dang_nhap like 'demo.%');
-- Chuỗi tài liệu: gỡ con trỏ phiên bản hiện tại trước, rồi xoá phiên bản/tài liệu/tệp.
update tai_lieu set phien_ban_hien_tai_id=null
  where bo_ho_so_id in (select id from bo_ho_so where ma like 'DEMO-PRJ-01-%');
delete from phien_ban_tai_lieu where tai_lieu_id in
  (select id from tai_lieu where bo_ho_so_id in (select id from bo_ho_so where ma like 'DEMO-PRJ-01-%'));
delete from tai_lieu where bo_ho_so_id in (select id from bo_ho_so where ma like 'DEMO-PRJ-01-%');
delete from tep_luu_tru where storage_key like 'demo/DEMO-PRJ-01/%';
-- Quy trình: gỡ gán trước, rồi xoá bước/chuyển tiếp/định nghĩa (cascade theo quy_trinh_id).
update du_an set quy_trinh_mac_dinh_id=null where ma='DEMO-PRJ-01';
update bo_ho_so set quy_trinh_id=null where ma like 'DEMO-PRJ-01-%';
delete from dinh_nghia_quy_trinh where ma='DEMO-QT-01';
-- Bộ hồ sơ, thư mục, thành viên, gán vai trò, dự án.
delete from bo_ho_so where ma like 'DEMO-PRJ-01-%';
delete from thu_muc where du_an_id in (select id from du_an where ma='DEMO-PRJ-01');
delete from thanh_vien_du_an where du_an_id in (select id from du_an where ma='DEMO-PRJ-01');
delete from gan_vai_tro where nguoi_dung_id in (select id from nguoi_dung where ten_dang_nhap like 'demo.%');
delete from du_an where ma='DEMO-PRJ-01';
-- Tài khoản demo + gắn đơn vị, rồi cây tổ chức demo (từ lá lên gốc theo độ sâu ltree).
delete from nguoi_dung_don_vi where nguoi_dung_id in (select id from nguoi_dung where ten_dang_nhap like 'demo.%');
delete from nguoi_dung where ten_dang_nhap like 'demo.%';
delete from don_vi_to_chuc where ma like 'DEMO.%';
commit;`
