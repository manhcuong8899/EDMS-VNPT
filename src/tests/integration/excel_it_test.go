package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/shared/excel"
)

// doXlsx gửi POST với thân JSON (bộ lọc lưới) và trả nguyên văn tệp .xlsx đã nhận.
func (c *client) doXlsx(method, path string, body any) *httptest.ResponseRecorder {
	var r *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, r)
	req.RemoteAddr = "127.0.0.1:5555"
	for k, v := range c.cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	return w
}

// jsonFromRaw giải mã JSON từ một recorder (cho endpoint nhập trả KetQuaNhap).
func jsonFromRaw(w *httptest.ResponseRecorder) map[string]any {
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

// TestXuatTaiLieuApDataScope: người dùng scoped CHỈ xuất được tài liệu dự án được phép xem.
func TestXuatTaiLieuApDataScope(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	const mk = "Excel#Pass2026"
	adminID, _ := themNguoiMatKhau(t, pool, "NOI_BO", mk)

	// Dự án A (tài liệu TLA, trong phạm vi) + Dự án B (tài liệu TLB, ngoài phạm vi).
	maTLA := "TLA_" + rnd()
	maTLB := "TLB_" + rnd()
	duAnA, _ := taoDuAnCoTaiLieu(t, pool, adminID, maTLA)
	taoDuAnCoTaiLieu(t, pool, adminID, maTLB)
	_ = ctx

	// Người dùng scoped: chỉ PROJECT dự án A + quyền xuất Excel tài liệu.
	_, scTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	var scID int64
	pool.QueryRow(ctx, "select id from nguoi_dung where ten_dang_nhap=$1", scTen).Scan(&scID)
	capVaiTroPham(t, pool, scID, "PROJECT", &duAnA, "PERM.I.6.VIEW", "PERM.I.6.EXPORT_EXCEL")
	cs := dangNhap(t, h, scTen, mk)

	w := cs.doXlsx("POST", "/tai-lieu/xuat", map[string]any{})
	if w.Code != 200 {
		t.Fatalf("xuất tài liệu phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct == "" || ct[:4] != "appl" {
		t.Fatalf("Content-Type phải là xlsx, nhận %q", ct)
	}
	kq, err := excel.DocXlsx(bytes.NewReader(w.Body.Bytes()), []excel.Cot{
		{Khoa: "ma", TieuDe: "Mã tài liệu", BatBuoc: true},
	})
	if err != nil {
		t.Fatalf("đọc lại xlsx: %v", err)
	}
	thayA, thayB := false, false
	for _, d := range kq.Dong {
		switch d.O["ma"] {
		case maTLA:
			thayA = true
		case maTLB:
			thayB = true
		}
	}
	if !thayA {
		t.Fatalf("export phải chứa tài liệu dự án A (%s)", maTLA)
	}
	if thayB {
		t.Fatalf("export KHÔNG được chứa tài liệu dự án B (ngoài phạm vi)")
	}
}

// TestXuatTaiLieuThieuQuyen403: thiếu EXPORT_EXCEL → 403.
func TestXuatTaiLieuThieuQuyen403(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	const mk = "Excel#Pass2026"
	_, scTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	var scID int64
	pool.QueryRow(ctx, "select id from nguoi_dung where ten_dang_nhap=$1", scTen).Scan(&scID)
	capVaiTroSystem(t, pool, scID, "PERM.I.6.VIEW") // chỉ VIEW, không EXPORT
	cs := dangNhap(t, h, scTen, mk)

	w := cs.doXlsx("POST", "/tai-lieu/xuat", map[string]any{})
	if w.Code != 403 {
		t.Fatalf("thiếu quyền EXPORT_EXCEL phải 403, nhận %d", w.Code)
	}
}

// TestNhapThanhVienDryRunVaGhiThat: dry-run báo lỗi (không ghi); ghi thật đúng + verify DB.
func TestNhapThanhVienDryRunVaGhiThat(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	const mk = "Excel#Pass2026"
	// Admin SYSTEM có quyền import thành viên.
	adminID, adminTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	capVaiTroPham(t, pool, adminID, "SYSTEM", nil, "PERM.I.2.IMPORT_EXCEL", "PERM.I.2.EXPORT_EXCEL")
	ca := dangNhap(t, h, adminTen, mk)

	// Dự án + vai trò dự án + 2 người để làm thành viên.
	var duAnID int64
	pool.QueryRow(ctx, "insert into du_an(ma, ten, created_by) values($1,$1,$2) returning id", "DAE_"+rnd(), adminID).Scan(&duAnID)
	maVaiTro := "QLDA_" + rnd()
	var vtID int64
	pool.QueryRow(ctx, "insert into vai_tro_du_an(ma, ten) values($1,'Quản lý DA') returning id", maVaiTro).Scan(&vtID)
	_, tvA := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	_, tvB := themNguoiMatKhau(t, pool, "NOI_BO", mk)

	// Tệp xlsx: 1 dòng hợp lệ (tvA/vai trò) + 1 dòng lỗi (tài khoản không tồn tại).
	cols := []excel.Cot{
		{Khoa: "tenDangNhap", TieuDe: "Tên đăng nhập", BatBuoc: true},
		{Khoa: "vaiTroDuAn", TieuDe: "Mã vai trò", BatBuoc: true},
	}
	rowsSai := []map[string]any{
		{"tenDangNhap": tvA, "vaiTroDuAn": maVaiTro},
		{"tenDangNhap": "khong_ton_tai_" + rnd(), "vaiTroDuAn": maVaiTro},
	}
	xlsxSai, err := excel.XuatXlsx("tv", cols, rowsSai)
	if err != nil {
		t.Fatal(err)
	}

	// 1) DRY-RUN: báo 1 lỗi, KHÔNG ghi.
	w := ca.doRaw("POST", fmt.Sprintf("/du-an/%d/thanh-vien/nhap?dryRun=1", duAnID), xlsxSai)
	if w.Code != 200 {
		t.Fatalf("dry-run phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	body := jsonFromRaw(w)
	if body["dryRun"] != true {
		t.Fatalf("phải là dry-run: %v", body)
	}
	if n := demThanhVien(t, pool, duAnID); n != 0 {
		t.Fatalf("dry-run KHÔNG được ghi, nhưng có %d thành viên", n)
	}
	loi, _ := body["loi"].([]any)
	if len(loi) != 1 {
		t.Fatalf("dry-run phải báo đúng 1 lỗi, nhận %v", body["loi"])
	}

	// 2) GHI THẬT với tệp toàn dòng hợp lệ (tvA + tvB).
	rowsOK := []map[string]any{
		{"tenDangNhap": tvA, "vaiTroDuAn": maVaiTro},
		{"tenDangNhap": tvB, "vaiTroDuAn": maVaiTro},
	}
	xlsxOK, _ := excel.XuatXlsx("tv", cols, rowsOK)
	w = ca.doRaw("POST", fmt.Sprintf("/du-an/%d/thanh-vien/nhap", duAnID), xlsxOK)
	if w.Code != 200 {
		t.Fatalf("ghi thật phải 200, nhận %d: %s", w.Code, w.Body.String())
	}
	body = jsonFromRaw(w)
	if daGhi, _ := body["daGhi"].(float64); daGhi != 2 {
		t.Fatalf("phải ghi 2 thành viên, nhận %v", body["daGhi"])
	}
	if n := demThanhVien(t, pool, duAnID); n != 2 {
		t.Fatalf("CSDL phải có 2 thành viên, nhận %d", n)
	}

	// 3) Xuất lại thành viên → tệp có 2 dòng.
	wx := ca.doXlsx("GET", fmt.Sprintf("/du-an/%d/thanh-vien/xuat", duAnID), nil)
	if wx.Code != 200 {
		t.Fatalf("xuất thành viên phải 200, nhận %d", wx.Code)
	}
	kq, err := excel.DocXlsx(bytes.NewReader(wx.Body.Bytes()), []excel.Cot{{Khoa: "tenDangNhap", TieuDe: "Tên đăng nhập", BatBuoc: true}})
	if err != nil {
		t.Fatal(err)
	}
	if len(kq.Dong) != 2 {
		t.Fatalf("export thành viên phải có 2 dòng, nhận %d", len(kq.Dong))
	}
}

// TestNhapThanhVienThieuQuyen403: thiếu IMPORT_EXCEL → 403.
func TestNhapThanhVienThieuQuyen403(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	const mk = "Excel#Pass2026"
	_, scTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	var scID int64
	pool.QueryRow(ctx, "select id from nguoi_dung where ten_dang_nhap=$1", scTen).Scan(&scID)
	capVaiTroSystem(t, pool, scID, "PERM.I.1.VIEW") // không có IMPORT_EXCEL
	cs := dangNhap(t, h, scTen, mk)

	var duAnID int64
	pool.QueryRow(ctx, "insert into du_an(ma, ten, created_by) values($1,$1,$2) returning id", "DAF_"+rnd(), scID).Scan(&duAnID)

	xlsx, _ := excel.XuatXlsx("tv", []excel.Cot{
		{Khoa: "tenDangNhap", TieuDe: "Tên đăng nhập"},
		{Khoa: "vaiTroDuAn", TieuDe: "Mã vai trò"},
	}, []map[string]any{{"tenDangNhap": "x", "vaiTroDuAn": "y"}})
	w := cs.doRaw("POST", fmt.Sprintf("/du-an/%d/thanh-vien/nhap", duAnID), xlsx)
	if w.Code != 403 {
		t.Fatalf("thiếu quyền IMPORT_EXCEL phải 403, nhận %d", w.Code)
	}
}

// taoDuAnCoTaiLieu tạo dự án → thư mục → bộ hồ sơ → 1 tài liệu (metadata, không cần tệp).
func taoDuAnCoTaiLieu(t *testing.T, pool *pgxpool.Pool, createdBy int64, maTaiLieu string) (duAn, taiLieu int64) {
	t.Helper()
	ctx := context.Background()
	if err := pool.QueryRow(ctx, "insert into du_an(ma, ten, created_by) values($1,$1,$2) returning id", "DAX_"+rnd(), createdBy).Scan(&duAn); err != nil {
		t.Fatal(err)
	}
	var thuMuc int64
	if err := pool.QueryRow(ctx, "insert into thu_muc(du_an_id, duong_dan, ten) values($1,'0'::ltree,'TM') returning id", duAn).Scan(&thuMuc); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, "update thu_muc set duong_dan=id::text::ltree where id=$1", thuMuc)
	var boHoSo int64
	if err := pool.QueryRow(ctx,
		"insert into bo_ho_so(du_an_id, thu_muc_id, ma, ten, loai_ho_so, giai_doan, bo_mon, nguoi_lap_id) values($1,$2,$3,'BHS','DRAWING','DD','KC',$4) returning id",
		duAn, thuMuc, "BHSX_"+rnd(), createdBy).Scan(&boHoSo); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx,
		"insert into tai_lieu(bo_ho_so_id, ma, ten, loai_tai_lieu) values($1,$2,'Tài liệu','DRAWING') returning id",
		boHoSo, maTaiLieu).Scan(&taiLieu); err != nil {
		t.Fatal(err)
	}
	return
}

func demThanhVien(t *testing.T, pool *pgxpool.Pool, duAnID int64) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), "select count(*) from thanh_vien_du_an where du_an_id=$1", duAnID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}
