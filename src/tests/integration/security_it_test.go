package integration

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/platform/secmw"
)

// TestSecMWChuoiNenTang kiểm Security Middleware Platform lắp quanh mux thật: tiêu đề bảo
// mật xuất đúng, Cache-Control no-store cho API, và rate-limit trả 429 + Retry-After.
func TestSecMWChuoiNenTang(t *testing.T) {
	pool := moPool(t)
	mux, tk := dungMux(t, pool)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	// Giới hạn chặt để kích hoạt 429 nhanh (burst 2); các lớp khác dùng mặc định.
	handler, dong := secmw.LapChuoi(mux, log, secmw.CauHinh{
		CSP: "default-src 'none'", HSTS: false, MaxBodyBytes: 1 << 20, RequestTimeout: 30,
		RateRPS: 1000, RateBurst: 2, RateAuthRPS: 1000, RateAuthBurst: 2, SoProxyTinCay: 0,
	}, tk.MiddlewarePhien(), tk.MiddlewareCSRF())
	defer dong()

	hit := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/healthz", nil)
		r.RemoteAddr = "198.51.100.5:4444"
		handler.ServeHTTP(w, r)
		return w
	}

	// Lớp 2: tiêu đề bảo mật.
	w := hit()
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("thiếu X-Content-Type-Options: nosniff")
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Error("thiếu Content-Security-Policy")
	}
	if w.Header().Get("X-Frame-Options") != "DENY" {
		t.Error("thiếu X-Frame-Options: DENY")
	}
	// Lớp 9: no-store cho API (healthz không phải /static).
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("API phải no-store")
	}
	// Lớp 1: có X-Request-Id.
	if w.Header().Get("X-Request-Id") == "" {
		t.Error("thiếu X-Request-Id")
	}

	// Lớp 4: bắn quá ngưỡng → 429 + Retry-After (healthz nằm trong burst 2 còn lại 1).
	hit()         // lần 2 (hết burst)
	w429 := hit() // lần 3 → chặn
	if w429.Code != http.StatusTooManyRequests {
		t.Fatalf("vượt ngưỡng phải 429, nhận %d", w429.Code)
	}
	if w429.Header().Get("Retry-After") == "" {
		t.Error("429 phải kèm Retry-After")
	}
	if !strings.Contains(w429.Header().Get("Content-Type"), "problem+json") {
		t.Error("429 phải là problem+json")
	}
}

func TestH1KhoaThuSai2FAVaThachThucMotLan(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	// --- Tài khoản admin buộc 2FA, ghi danh TOTP (lấy bí mật để sinh mã đúng) ---
	const mk = "AdminPass#2026"
	id, ten := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	if _, err := pool.Exec(ctx,
		`insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type)
		 select 'USER',$1,id,'SYSTEM' from vai_tro where ma='QUAN_TRI_HE_THONG'`, id); err != nil {
		t.Fatal(err)
	}
	c := newClient(h)
	_, body := c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	thachThuc, _ := body["thachThuc"].(string)
	w, body := c.do("POST", "/xac-thuc/2yt/ghi-danh", map[string]any{"phuongThuc": "TOTP", "thachThuc": thachThuc})
	if w.Code != 200 {
		t.Fatalf("ghi danh TOTP phải 200, nhận %d %v", w.Code, body)
	}
	uri, _ := body["otpauthUri"].(string)
	yeuToID := int64(body["yeuToId"].(float64))
	biMat := bimatTuURI(t, uri)
	code := taikhoan.MaTOTPChuan(biMat, time.Now())
	if w, _ := c.do("POST", "/xac-thuc/2yt/ghi-danh/xac-nhan", map[string]any{"yeuToId": yeuToID, "code": code, "thachThuc": thachThuc}); w.Code != 200 {
		t.Fatal("xác nhận ghi danh phải 200")
	}
	c.do("POST", "/auth/dang-xuat", nil)

	// --- (a) 5 lần sai TOTP → KHOÁ tài khoản ---
	cb := newClient(h)
	_, body = cb.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	tc, _ := body["thachThuc"].(string)
	for i := 0; i < 5; i++ {
		w, _ := cb.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc, "phuongThuc": "TOTP", "code": "000000"})
		if w.Code != 401 {
			t.Fatalf("TOTP sai lần %d phải 401, nhận %d", i+1, w.Code)
		}
	}
	// Tài khoản đã khoá.
	var biKhoa bool
	pool.QueryRow(ctx, "select bi_khoa from nguoi_dung where id=$1", id).Scan(&biKhoa)
	if !biKhoa {
		t.Fatal("sau 5 lần sai TOTP tài khoản phải bị khoá (chống brute-force)")
	}
	// Dù NHẬP ĐÚNG mã, tài khoản đang khoá → vẫn bị từ chối (mật khẩu lộ cũng không dò được TOTP).
	cc := newClient(h)
	w, body = cc.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w.Code != 401 {
		t.Fatalf("tài khoản khoá đăng nhập phải 401, nhận %d %v", w.Code, body)
	}

	// --- (b) Thách thức DÙNG-MỘT-LẦN: mở khoá, xác minh đúng, rồi TÁI DÙNG thách thức → từ chối ---
	if _, err := pool.Exec(ctx, "update nguoi_dung set bi_khoa=false, so_lan_sai=0 where id=$1", id); err != nil {
		t.Fatal(err)
	}
	cd := newClient(h)
	_, body = cd.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	tc2, _ := body["thachThuc"].(string)
	code2 := taikhoan.MaTOTPChuan(biMat, time.Now())
	if w, _ := cd.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc2, "phuongThuc": "TOTP", "code": code2}); w.Code != 200 {
		t.Fatalf("xác minh TOTP đúng phải 200")
	}
	// Tái dùng CÙNG thách thức (dù mã đúng) → phải bị từ chối (đã vô hiệu).
	ce := newClient(h)
	codeLai := taikhoan.MaTOTPChuan(biMat, time.Now().Add(60*time.Second))
	if w, _ := ce.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc2, "phuongThuc": "TOTP", "code": codeLai}); w.Code != 401 {
		t.Fatalf("tái dùng thách thức phải 401, nhận %d", w.Code)
	}
}

// TestM1ThuHoiYeuToNguoiKhac kiểm IDOR: B không thể thu hồi yếu tố 2FA của A.
func TestM1ThuHoiYeuToNguoiKhac(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	// A ghi danh + kích hoạt TOTP (qua phiên của chính A).
	const mkA = "UserA#Pass123"
	_, tenA := themNguoiMatKhau(t, pool, "NOI_BO", mkA)
	ca := newClient(h)
	ca.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": tenA, "matKhau": mkA})
	_, body := ca.do("POST", "/xac-thuc/2yt/ghi-danh", map[string]any{"phuongThuc": "TOTP"})
	uri, _ := body["otpauthUri"].(string)
	yeuToA := int64(body["yeuToId"].(float64))
	biMatA := bimatTuURI(t, uri)
	code := taikhoan.MaTOTPChuan(biMatA, time.Now())
	if w, _ := ca.do("POST", "/xac-thuc/2yt/ghi-danh/xac-nhan", map[string]any{"yeuToId": yeuToA, "code": code}); w.Code != 200 {
		t.Fatal("A kích hoạt TOTP phải 200")
	}

	// B đăng nhập, cố thu hồi yếu tố của A.
	const mkB = "UserB#Pass123"
	_, tenB := themNguoiMatKhau(t, pool, "NOI_BO", mkB)
	cb := newClient(h)
	cb.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": tenB, "matKhau": mkB})
	w, _ := cb.do("DELETE", "/xac-thuc/2yt/"+strconv.FormatInt(yeuToA, 10), nil)
	if w.Code != 404 && w.Code != 403 {
		t.Fatalf("B thu hồi yếu tố của A phải 404/403, nhận %d", w.Code)
	}
	// Yếu tố của A KHÔNG bị đổi (thu_hoi_luc vẫn null).
	var thuHoi *time.Time
	if err := pool.QueryRow(ctx, "select thu_hoi_luc from yeu_to_totp where id=$1", yeuToA).Scan(&thuHoi); err != nil {
		t.Fatal(err)
	}
	if thuHoi != nil {
		t.Fatal("yếu tố của A không được bị thu hồi bởi B (IDOR)")
	}
}

// TestM2ChanLeoThangGanVaiTro kiểm M-2: admin phạm vi ORG không thể tự cấp vai trò hệ
// thống / phạm vi SYSTEM / ngoài nhánh; admin SYSTEM thì được.
func TestM2ChanLeoThangGanVaiTro(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()
	lc := loaiCapMau(t, ctx, pool)

	goc := themNut(t, ctx, pool, lc, nil)
	nhanhA := themNut(t, ctx, pool, lc, &goc)
	laA := themNut(t, ctx, pool, lc, &nhanhA)
	nhanhB := themNut(t, ctx, pool, lc, &goc)

	// Admin phạm vi ORG=nhanhA có ASSIGN_ROLE (kế thừa).
	const mk = "OrgAdmin#2026"
	adminID, tenAdmin := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	var vtAdmin int64
	pool.QueryRow(ctx, "insert into vai_tro(ma,ten) values($1,$1) returning id", "R_"+rnd()).Scan(&vtAdmin)
	pool.Exec(ctx, "insert into vai_tro_quyen(vai_tro_id, quyen_ma) values($1,'PERM.VII.3.ASSIGN_ROLE')", vtAdmin)
	pool.Exec(ctx, "insert into gan_vai_tro(loai_chu_the,nguoi_dung_id,vai_tro_id,scope_type,scope_id,ke_thua) values('USER',$1,$2,'ORG',$3,true)", adminID, vtAdmin, nhanhA)

	// Người đích + vai trò thường R + vai trò hệ thống.
	targetID, _ := themNguoiMatKhau(t, pool, "NOI_BO", "Target#Pass123")
	var roleR int64
	pool.QueryRow(ctx, "insert into vai_tro(ma,ten) values($1,$1) returning id", "R_"+rnd()).Scan(&roleR)
	var roleHT int64
	if err := pool.QueryRow(ctx, "select id from vai_tro where ma='QUAN_TRI_HE_THONG'").Scan(&roleHT); err != nil {
		t.Fatalf("thiếu vai trò hệ thống seed: %v", err)
	}

	c := newClient(h)
	c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": tenAdmin, "matKhau": mk})

	gan := func(vaiTro, scopeID int64, scopeType string) int {
		body := map[string]any{"loaiChuThe": "USER", "nguoiDungId": targetID, "vaiTroId": vaiTro, "scopeType": scopeType}
		if scopeType != "SYSTEM" {
			body["scopeId"] = scopeID
		}
		w, _ := c.do("POST", "/gan-vai-tro", body)
		return w.Code
	}

	// (1) Gán R NGOÀI nhánh (nhanhB) → 403.
	if code := gan(roleR, nhanhB, "ORG"); code != 403 {
		t.Fatalf("gán ngoài nhánh phải 403, nhận %d", code)
	}
	// (2) Gán R phạm vi SYSTEM → 403.
	if code := gan(roleR, 0, "SYSTEM"); code != 403 {
		t.Fatalf("admin ORG gán phạm vi SYSTEM phải 403, nhận %d", code)
	}
	// (3) Gán VAI TRÒ HỆ THỐNG ở nhánh của mình → 403.
	if code := gan(roleHT, laA, "ORG"); code != 403 {
		t.Fatalf("admin ORG gán vai trò hệ thống phải 403, nhận %d", code)
	}
	// (4) Gán R TRONG nhánh (laA, hậu duệ) → 201.
	if code := gan(roleR, laA, "ORG"); code != 201 {
		t.Fatalf("gán trong nhánh phải 201, nhận %d", code)
	}

	// (5) Admin SYSTEM gán R phạm vi SYSTEM → 201 (đối chứng).
	const mkSys = "SysAdmin#2026"
	sysID, tenSys := themNguoiMatKhau(t, pool, "NOI_BO", mkSys)
	capVaiTroSystem(t, pool, sysID, "PERM.VII.3.ASSIGN_ROLE")
	cs := newClient(h)
	cs.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": tenSys, "matKhau": mkSys})
	wbody := map[string]any{"loaiChuThe": "USER", "nguoiDungId": targetID, "vaiTroId": roleR, "scopeType": "SYSTEM"}
	if w, _ := cs.do("POST", "/gan-vai-tro", wbody); w.Code != 201 {
		t.Fatalf("admin SYSTEM gán phạm vi SYSTEM phải 201, nhận %d", w.Code)
	}
}

// TestL2DoiMatKhauDongPhienKhac kiểm ASVS V3.3.3: đổi mật khẩu đóng mọi phiên KHÁC,
// giữ phiên hiện tại.
func TestL2DoiMatKhauDongPhienKhac(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)

	const mk = "ChangeMe#Pass123"
	_, ten := themNguoiMatKhau(t, pool, "NOI_BO", mk)

	c1 := newClient(h)
	c1.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	c2 := newClient(h)
	c2.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})

	// Cả hai phiên đều hoạt động trước khi đổi.
	if w, _ := c2.do("GET", "/auth/phien-hien-tai", nil); w.Code != 200 {
		t.Fatalf("phiên c2 phải hoạt động trước khi đổi, nhận %d", w.Code)
	}

	// c1 đổi mật khẩu.
	if w, _ := c1.do("POST", "/auth/doi-mat-khau", map[string]string{"matKhauCu": mk, "matKhauMoi": "NewPass#Strong1"}); w.Code != 204 {
		t.Fatalf("đổi mật khẩu phải 204, nhận %d", w.Code)
	}
	// c1 (phiên hiện tại) vẫn hoạt động.
	if w, _ := c1.do("GET", "/auth/phien-hien-tai", nil); w.Code != 200 {
		t.Fatalf("phiên hiện tại (c1) phải được giữ, nhận %d", w.Code)
	}
	// c2 (phiên khác) bị đóng.
	if w, _ := c2.do("GET", "/auth/phien-hien-tai", nil); w.Code != 401 {
		t.Fatalf("phiên khác (c2) phải bị đóng sau đổi mật khẩu, nhận %d", w.Code)
	}
}
