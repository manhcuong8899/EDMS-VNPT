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
)

// capVaiTroPham tạo một vai trò có nhiều quyền + gán cho người dùng theo một phạm vi
// (scopeType SYSTEM/PROJECT/FOLDER…; scopeID nil khi SYSTEM).
func capVaiTroPham(t *testing.T, pool *pgxpool.Pool, nguoiID int64, scopeType string, scopeID *int64, perms ...string) {
	t.Helper()
	ctx := context.Background()
	var vt int64
	if err := pool.QueryRow(ctx, "insert into vai_tro(ma, ten) values($1,$1) returning id", "R_"+rnd()).Scan(&vt); err != nil {
		t.Fatal(err)
	}
	for _, p := range perms {
		if _, err := pool.Exec(ctx, "insert into vai_tro_quyen(vai_tro_id, quyen_ma) values($1,$2) on conflict do nothing", vt, p); err != nil {
			t.Fatalf("gán quyền %s: %v", p, err)
		}
	}
	if scopeType == "SYSTEM" {
		if _, err := pool.Exec(ctx,
			"insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type) values('USER',$1,$2,'SYSTEM')", nguoiID, vt); err != nil {
			t.Fatal(err)
		}
		return
	}
	if _, err := pool.Exec(ctx,
		"insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type, scope_id, ke_thua) values('USER',$1,$2,$3,$4,true)",
		nguoiID, vt, scopeType, scopeID); err != nil {
		t.Fatal(err)
	}
}

// dangNhap đăng nhập một người dùng NOI_BO (không buộc 2FA) và trả client đã có phiên+CSRF.
func dangNhap(t *testing.T, h http.Handler, ten, mk string) *client {
	t.Helper()
	c := newClient(h)
	w, body := c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w.Code != 200 || body["trangThai"] != "DA_DANG_NHAP" {
		t.Fatalf("đăng nhập thất bại: %d %v", w.Code, body)
	}
	return c
}

// doRaw gửi một yêu cầu với thân nhị phân (octet-stream), giữ cookie + CSRF như client.do.
func (c *client) doRaw(method, path string, raw []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.RemoteAddr = "127.0.0.1:5555"
	for k, v := range c.cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	return w
}

// taiTepLen thực hiện toàn bộ phiên tải lên (bắt đầu → 1 phần → hoàn tất) và trả tepId.
func taiTepLen(t *testing.T, c *client, tenTep string, noiDung []byte) (int64, string) {
	t.Helper()
	w, body := c.do("POST", "/tai-len", map[string]any{"tenTep": tenTep, "dungLuong": len(noiDung), "kichThuocPhan": 1 << 20})
	if w.Code != 201 {
		t.Fatalf("mở phiên tải lên phải 201, nhận %d %v", w.Code, body)
	}
	phienID, _ := body["phienId"].(string)
	if phienID == "" {
		t.Fatalf("thiếu phienId: %v", body)
	}
	if wp := c.doRaw("PUT", "/tai-len/"+phienID+"/phan/0", noiDung); wp.Code != 204 {
		t.Fatalf("gửi phần phải 204, nhận %d", wp.Code)
	}
	w, body = c.do("POST", "/tai-len/"+phienID+"/hoan-tat", map[string]any{})
	if w.Code != 200 {
		t.Fatalf("hoàn tất tải lên phải 200, nhận %d %v", w.Code, body)
	}
	tepID := int64(body["tepId"].(float64))
	loai, _ := body["loaiTep"].(string)
	return tepID, loai
}

var pdfMau = []byte("%PDF-1.7\n1 0 obj<<>>endobj\ntrailer<<>>\n%%EOF\n")

func TestHoSoLuongChinhVaDataScope(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	// --- Người dùng ADMIN (SYSTEM) để chạy luồng tạo qua HTTP ---
	const mk = "HoSo#Pass2026"
	adminID, adminTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	capVaiTroPham(t, pool, adminID, "SYSTEM", nil,
		"PERM.I.1.VIEW", "PERM.I.1.CREATE_PROJECT", "PERM.I.3.CREATE", "PERM.I.3.VIEW",
		"PERM.I.5.VIEW", "PERM.I.5.CREATE", "PERM.I.6.VIEW", "PERM.I.6.UPLOAD",
		"PERM.I.6.DOWNLOAD", "PERM.I.7.VIEW")
	ca := dangNhap(t, h, adminTen, mk)

	// 1) Tạo dự án A.
	w, body := ca.do("POST", "/du-an", map[string]any{"ma": "DA_" + rnd(), "ten": "Dự án A"})
	if w.Code != 201 {
		t.Fatalf("tạo dự án phải 201, nhận %d %v", w.Code, body)
	}
	duAnA := int64(body["id"].(float64))

	// 2) Tạo thư mục trong dự án A.
	w, body = ca.do("POST", "/thu-muc", map[string]any{"duAnId": duAnA, "ten": "Thư mục gốc"})
	if w.Code != 201 {
		t.Fatalf("tạo thư mục phải 201, nhận %d %v", w.Code, body)
	}
	thuMucA := int64(body["id"].(float64))

	// 3) Tạo bộ hồ sơ.
	w, body = ca.do("POST", "/bo-ho-so", map[string]any{
		"duAnId": duAnA, "thuMucId": thuMucA, "ma": "BHS_" + rnd(), "ten": "Bộ hồ sơ 1",
		"loaiHoSo": "DRAWING", "giaiDoan": "DD", "boMon": "KC",
	})
	if w.Code != 201 {
		t.Fatalf("tạo bộ hồ sơ phải 201, nhận %d %v", w.Code, body)
	}
	boHoSoA := int64(body["id"].(float64))

	// 4) Tải tệp lên (phiên) — magic bytes PDF phải nhận là PDF.
	tepID, loai := taiTepLen(t, ca, "ban-ve.pdf", pdfMau)
	if loai != "PDF" {
		t.Fatalf("magic bytes phải nhận PDF, nhận %q", loai)
	}

	// 5) Tạo tài liệu gắn tệp (phiên bản đầu).
	w, body = ca.do("POST", "/tai-lieu", map[string]any{
		"boHoSoId": boHoSoA, "ma": "TL_" + rnd(), "ten": "Bản vẽ KC-01", "loaiTaiLieu": "DRAWING", "tepId": tepID,
	})
	if w.Code != 201 {
		t.Fatalf("tạo tài liệu phải 201, nhận %d %v", w.Code, body)
	}
	taiLieuA := int64(body["id"].(float64))

	// 6) Phiên bản: ban đầu có 1 phiên bản.
	w, body2 := ca.doList("GET", fmt.Sprintf("/tai-lieu/%d/phien-ban", taiLieuA))
	if w.Code != 200 || len(body2) != 1 {
		t.Fatalf("phải có 1 phiên bản, nhận %d %v", w.Code, body2)
	}
	// Thêm phiên bản 2.
	tep2, _ := taiTepLen(t, ca, "ban-ve-v2.pdf", pdfMau)
	if w, _ := ca.do("POST", fmt.Sprintf("/tai-lieu/%d/phien-ban", taiLieuA), map[string]any{"tepId": tep2, "ghiChu": "v2"}); w.Code != 201 {
		t.Fatalf("thêm phiên bản phải 201, nhận %d", w.Code)
	}
	if w, body2 := ca.doList("GET", fmt.Sprintf("/tai-lieu/%d/phien-ban", taiLieuA)); w.Code != 200 || len(body2) != 2 {
		t.Fatalf("phải có 2 phiên bản, nhận %d %v", w.Code, body2)
	}

	// 7) Tải xuống kiểm quyền: lấy URL ký rồi tải.
	w, body = ca.do("GET", fmt.Sprintf("/tai-lieu/%d/url-tai", taiLieuA), nil)
	if w.Code != 200 {
		t.Fatalf("url-tai phải 200, nhận %d %v", w.Code, body)
	}
	url, _ := body["url"].(string)
	wd := ca.doRaw("GET", url, nil)
	if wd.Code != 200 {
		t.Fatalf("tải xuống qua URL ký phải 200, nhận %d", wd.Code)
	}
	if !bytes.Equal(wd.Body.Bytes(), pdfMau) {
		t.Fatalf("nội dung tải xuống phải khớp tệp đã tải lên")
	}
	if cc := wd.Header().Get("Cache-Control"); cc != "no-store" {
		t.Fatalf("tải xuống phải no-store, nhận %q", cc)
	}

	// --- Dự án B + tài liệu B (ngoài phạm vi người dùng scoped) ---
	_, _, _, taiLieuB := taoCayDuAn(t, pool, adminID, tepID)

	// --- Người dùng SCOPED: chỉ được PROJECT dự án A ---
	_, scTen := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	var scID int64
	pool.QueryRow(ctx, "select id from nguoi_dung where ten_dang_nhap=$1", scTen).Scan(&scID)
	capVaiTroPham(t, pool, scID, "PROJECT", &duAnA, "PERM.I.6.VIEW", "PERM.I.6.DOWNLOAD")
	cs := dangNhap(t, h, scTen, mk)

	// Lưới tài liệu: chỉ thấy tài liệu dự án A (data-scope), KHÔNG thấy B.
	w, body = cs.do("POST", "/tai-lieu/tra-cuu", map[string]any{})
	if w.Code != 200 {
		t.Fatalf("tra cứu tài liệu phải 200, nhận %d %v", w.Code, body)
	}
	rows, _ := body["rows"].([]any)
	thayA, thayB := false, false
	for _, r := range rows {
		m := r.(map[string]any)
		switch int64(m["id"].(float64)) {
		case taiLieuA:
			thayA = true
		case taiLieuB:
			thayB = true
		}
	}
	if !thayA {
		t.Fatalf("người dùng scoped phải thấy tài liệu dự án A trong lưới")
	}
	if thayB {
		t.Fatalf("người dùng scoped KHÔNG được thấy tài liệu dự án B (ngoài phạm vi)")
	}

	// Tải xuống: tài liệu A → 200 (trong phạm vi); tài liệu B → 403 (ngoài phạm vi).
	if w, _ := cs.do("GET", fmt.Sprintf("/tai-lieu/%d/url-tai", taiLieuA), nil); w.Code != 200 {
		t.Fatalf("scoped tải tài liệu A phải 200, nhận %d", w.Code)
	}
	if w, _ := cs.do("GET", fmt.Sprintf("/tai-lieu/%d/url-tai", taiLieuB), nil); w.Code != 403 {
		t.Fatalf("scoped tải tài liệu B phải 403, nhận %d", w.Code)
	}
}

// taoCayDuAn tạo nhanh dự án→thư mục→bộ hồ sơ→tài liệu (gắn tep) qua SQL (dữ liệu nền ngoài phạm vi).
func taoCayDuAn(t *testing.T, pool *pgxpool.Pool, createdBy, tepID int64) (duAn, thuMuc, boHoSo, taiLieu int64) {
	t.Helper()
	ctx := context.Background()
	if err := pool.QueryRow(ctx, "insert into du_an(ma, ten, created_by) values($1,$1,$2) returning id", "DAB_"+rnd(), createdBy).Scan(&duAn); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "insert into thu_muc(du_an_id, duong_dan, ten) values($1,'0'::ltree,'TM B') returning id", duAn).Scan(&thuMuc); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, "update thu_muc set duong_dan=id::text::ltree where id=$1", thuMuc)
	if err := pool.QueryRow(ctx,
		"insert into bo_ho_so(du_an_id, thu_muc_id, ma, ten, loai_ho_so, giai_doan, bo_mon, nguoi_lap_id) values($1,$2,$3,'BHS B','DRAWING','DD','KC',$4) returning id",
		duAn, thuMuc, "BHSB_"+rnd(), createdBy).Scan(&boHoSo); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx,
		"insert into tai_lieu(bo_ho_so_id, ma, ten, loai_tai_lieu) values($1,$2,'TL B','DRAWING') returning id",
		boHoSo, "TLB_"+rnd()).Scan(&taiLieu); err != nil {
		t.Fatal(err)
	}
	var pb int64
	if err := pool.QueryRow(ctx,
		"insert into phien_ban_tai_lieu(tai_lieu_id, so_phien_ban, revision, tep_id, created_by) values($1,1,0,$2,$3) returning id",
		taiLieu, tepID, createdBy).Scan(&pb); err != nil {
		t.Fatal(err)
	}
	pool.Exec(ctx, "update tai_lieu set phien_ban_hien_tai_id=$2 where id=$1", taiLieu, pb)
	return
}

// doList gửi yêu cầu và giải mã thân JSON dạng MẢNG (cho endpoint trả array).
func (c *client) doList(method, path string) (*httptest.ResponseRecorder, []any) {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = "127.0.0.1:5555"
	for k, v := range c.cookies {
		req.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, req)
	var out []any
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &out)
	}
	return w, out
}
