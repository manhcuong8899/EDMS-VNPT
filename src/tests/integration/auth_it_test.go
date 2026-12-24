package integration

import (
	"bytes"
	"context"
	"encoding/base32"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/hethong/hethong"
	"edms/src/modules/hoso/hoso"
	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/taikhoan/taikhoan"
	"edms/src/modules/tep/tep"
	"edms/src/modules/tochuc/tochuc"
	"edms/src/platform/audit"
	"edms/src/platform/baomat"
)

const (
	cookiePhien = "__Host-edms_session"
	cookieCSRF  = "__Host-edms_csrf"
)

func khoaIT() *baomat.Khoa {
	k, _ := baomat.MoiKhoa(bytes.Repeat([]byte{7}, 32), bytes.Repeat([]byte{9}, 32))
	return k
}

// dungMux lắp mux + module như bootstrap, trả mux thô + các middleware phiên/CSRF.
func dungMux(t *testing.T, pool *pgxpool.Pool) (*http.ServeMux, *taikhoan.Module) {
	t.Helper()
	ctx := context.Background()
	tochucMod := tochuc.Moi(pool)
	pqMod := phanquyen.Moi(pool, tochucMod)
	khoa := khoaIT()
	tk := taikhoan.Moi(pool, khoa, taikhoan.CauHinh{LaDev: true, CookieSecure: false, PhatHanh: "EDMS"})
	ht := hethong.Moi(pool, true)
	tepMod, err := tep.Moi(pool, tep.CauHinh{ThuMucCucBo: t.TempDir()}, nil)
	if err != nil {
		t.Fatalf("lắp module tệp: %v", err)
	}
	hosoMod := hoso.Moi(pool, tepMod.DichVu(), khoa)
	pqMod.DatPhanGiaiThuMuc(hosoMod)

	reg := pqMod.Registry()
	reg.DangKy(tochucMod)
	reg.DangKy(tk)
	reg.DangKy(ht)
	reg.DangKy(hosoMod)
	if _, _, err := reg.DongBo(ctx); err != nil {
		t.Fatalf("đồng bộ quyền: %v", err)
	}
	pdp := pqMod.PDPCong()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	tochucMod.DangKyHTTP(mux, pdp)
	pqMod.DangKyHTTP(mux, true)
	tk.DangKyHTTP(mux, pdp)
	ht.DangKyHTTP(mux, pdp)
	tepMod.DangKyHTTP(mux, pdp)
	hosoMod.DangKyHTTP(mux, pdp)
	return mux, tk
}

// dungStack lắp ráp toàn bộ HTTP stack như bootstrap (phiên thật + CSRF) với khoá cố định.
func dungStack(t *testing.T, pool *pgxpool.Pool) http.Handler {
	t.Helper()
	mux, tk := dungMux(t, pool)
	// Chuỗi middleware: phiên thật → CSRF (giống bootstrap, bỏ middleware log/panic cho test).
	h := tk.MiddlewareCSRF()(mux)
	h = tk.MiddlewarePhien()(h)
	return h
}

// client giữ cookie + CSRF giữa các yêu cầu (mô phỏng trình duyệt).
type client struct {
	h       http.Handler
	cookies map[string]string
	csrf    string
}

func newClient(h http.Handler) *client { return &client{h: h, cookies: map[string]string{}} }

func (c *client) do(method, path string, body any) (*httptest.ResponseRecorder, map[string]any) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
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
	for _, ck := range w.Result().Cookies() {
		if ck.MaxAge < 0 {
			delete(c.cookies, ck.Name)
			if ck.Name == cookieCSRF {
				c.csrf = ""
			}
			continue
		}
		c.cookies[ck.Name] = ck.Value
		if ck.Name == cookieCSRF {
			c.csrf = ck.Value
		}
	}
	var out map[string]any
	if w.Body.Len() > 0 {
		_ = json.Unmarshal(w.Body.Bytes(), &out)
	}
	return w, out
}

func themNguoiMatKhau(t *testing.T, pool *pgxpool.Pool, loaiTk, matKhau string) (int64, string) {
	t.Helper()
	ctx := context.Background()
	ten := "u_" + rnd()
	bam, err := taikhoan.BamMatKhau(matKhau)
	if err != nil {
		t.Fatal(err)
	}
	var id int64
	err = pool.QueryRow(ctx, `
		insert into nguoi_dung(ten_dang_nhap, ho_ten, loai_tk, mat_khau_hash, active, bi_khoa, phai_doi_mk)
		values($1,$1,$2,$3,true,false,false) returning id`, ten, loaiTk, bam).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id, ten
}

// capVaiTroSystem tạo vai trò có 1 quyền + gán SYSTEM cho người dùng.
func capVaiTroSystem(t *testing.T, pool *pgxpool.Pool, nguoiID int64, perm string) {
	t.Helper()
	ctx := context.Background()
	var vt int64
	if err := pool.QueryRow(ctx, "insert into vai_tro(ma, ten) values($1,$1) returning id", "R_"+rnd()).Scan(&vt); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "insert into vai_tro_quyen(vai_tro_id, quyen_ma) values($1,$2)", vt, perm); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx,
		"insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type) values('USER',$1,$2,'SYSTEM')", nguoiID, vt); err != nil {
		t.Fatal(err)
	}
}

func TestDangNhapNoiBoVaPhanQuyenEndpoint(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	c := newClient(h)

	const mk = "MatKhau#Manh123"
	id, ten := themNguoiMatKhau(t, pool, "NOI_BO", mk)

	// Sai mật khẩu → 401.
	if w, _ := c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": "sai"}); w.Code != 401 {
		t.Fatalf("sai mật khẩu phải 401, nhận %d", w.Code)
	}
	// Đúng mật khẩu (không vai trò buộc 2FA) → mở phiên.
	w, body := c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w.Code != 200 || body["trangThai"] != "DA_DANG_NHAP" {
		t.Fatalf("đăng nhập phải 200 DA_DANG_NHAP, nhận %d %v", w.Code, body)
	}
	if c.cookies[cookiePhien] == "" || c.csrf == "" {
		t.Fatal("phải đặt cookie phiên + CSRF")
	}

	// Chưa có vai trò → gọi endpoint quản trị có x-perm → 403 problem+json.
	w, _ = c.do("POST", "/nguoi-dung/tra-cuu", map[string]any{})
	if w.Code != 403 {
		t.Fatalf("thiếu quyền phải 403, nhận %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "application/problem+json") {
		t.Fatalf("lỗi phải là problem+json, nhận %q", ct)
	}

	// Thiếu CSRF cho thao tác ghi → 403.
	csrfLuu := c.csrf
	c.csrf = ""
	if w, _ := c.do("POST", "/nguoi-dung/tra-cuu", map[string]any{}); w.Code != 403 {
		t.Fatalf("thiếu CSRF phải 403, nhận %d", w.Code)
	}
	c.csrf = csrfLuu

	// Cấp quyền PERM.VII.1.VIEW phạm vi SYSTEM → gọi lại → 200.
	capVaiTroSystem(t, pool, id, "PERM.VII.1.VIEW")
	w, body = c.do("POST", "/nguoi-dung/tra-cuu", map[string]any{})
	if w.Code != 200 {
		t.Fatalf("có quyền phải 200, nhận %d %v", w.Code, body)
	}
	if _, ok := body["rows"]; !ok {
		t.Fatalf("thiếu rows: %v", body)
	}

	// Đăng xuất → phiên đóng → gọi lại 401.
	if w, _ := c.do("POST", "/auth/dang-xuat", nil); w.Code != 204 {
		t.Fatalf("đăng xuất phải 204, nhận %d", w.Code)
	}
	if w, _ := c.do("GET", "/auth/phien-hien-tai", nil); w.Code != 401 {
		t.Fatalf("sau đăng xuất phải 401, nhận %d", w.Code)
	}
}

func TestDangNhapAdmin2FAFlow(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	ctx := context.Background()

	// Dùng tài khoản admin riêng có vai trò buộc 2FA (QUAN_TRI_HE_THONG).
	const mk = "AdminPass#2026"
	id, ten := themNguoiMatKhau(t, pool, "NOI_BO", mk)
	if _, err := pool.Exec(ctx,
		`insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type)
		 select 'USER',$1,id,'SYSTEM' from vai_tro where ma='QUAN_TRI_HE_THONG'`, id); err != nil {
		t.Fatal(err)
	}

	c := newClient(h)
	// Bước 1: mật khẩu đúng nhưng chưa ghi danh 2FA → GHI_DANH_2YT + thách thức.
	w, body := c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w.Code != 200 || body["trangThai"] != "GHI_DANH_2YT" {
		t.Fatalf("admin chưa ghi danh phải GHI_DANH_2YT, nhận %d %v", w.Code, body)
	}
	if c.cookies[cookiePhien] != "" {
		t.Fatal("CHƯA được mở phiên trước khi hoàn tất 2FA")
	}
	thachThuc, _ := body["thachThuc"].(string)
	if thachThuc == "" {
		t.Fatal("thiếu thách thức ghi danh")
	}

	// Ghi danh TOTP (không có phiên → dùng thách thức).
	w, body = c.do("POST", "/xac-thuc/2yt/ghi-danh", map[string]any{"phuongThuc": "TOTP", "thachThuc": thachThuc})
	if w.Code != 200 {
		t.Fatalf("ghi danh TOTP phải 200, nhận %d %v", w.Code, body)
	}
	uri, _ := body["otpauthUri"].(string)
	yeuToID := int64(body["yeuToId"].(float64))
	biMat := bimatTuURI(t, uri)

	// Xác nhận ghi danh bằng mã TOTP đầu tiên → kích hoạt + mã khôi phục + MỞ PHIÊN.
	code := taikhoan.MaTOTPChuan(biMat, time.Now())
	w, body = c.do("POST", "/xac-thuc/2yt/ghi-danh/xac-nhan", map[string]any{"yeuToId": yeuToID, "code": code, "thachThuc": thachThuc})
	if w.Code != 200 {
		t.Fatalf("xác nhận ghi danh phải 200, nhận %d %v", w.Code, body)
	}
	maKhoiPhuc := toStrings(body["maKhoiPhuc"])
	if len(maKhoiPhuc) != 10 {
		t.Fatalf("phải trả 10 mã khôi phục, nhận %d", len(maKhoiPhuc))
	}
	if c.cookies[cookiePhien] == "" {
		t.Fatal("hoàn tất ghi danh trong luồng buộc 2FA phải mở phiên")
	}

	// Đăng xuất rồi đăng nhập lại: lần này đã ghi danh → CAN_2YT.
	c.do("POST", "/auth/dang-xuat", nil)
	c2 := newClient(h)
	w, body = c2.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w.Code != 200 || body["trangThai"] != "CAN_2YT" {
		t.Fatalf("đã ghi danh phải CAN_2YT, nhận %d %v", w.Code, body)
	}
	tc2, _ := body["thachThuc"].(string)

	// Sai mã TOTP → 401.
	if w, _ := c2.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc2, "phuongThuc": "TOTP", "code": "000000"}); w.Code != 401 {
		t.Fatalf("mã TOTP sai phải 401, nhận %d", w.Code)
	}
	// Đúng mã TOTP → mở phiên.
	code2 := taikhoan.MaTOTPChuan(biMat, time.Now())
	w, _ = c2.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc2, "phuongThuc": "TOTP", "code": code2})
	if w.Code != 200 || c2.cookies[cookiePhien] == "" {
		t.Fatalf("xác minh TOTP đúng phải mở phiên, nhận %d", w.Code)
	}

	// Mã khôi phục dùng-một-lần: đăng nhập lại → xác minh RECOVERY → lần 2 cùng mã bị từ chối.
	c2.do("POST", "/auth/dang-xuat", nil)
	c3 := newClient(h)
	_, body = c3.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	tc3, _ := body["thachThuc"].(string)
	w, _ = c3.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc3, "phuongThuc": "RECOVERY", "code": maKhoiPhuc[0]})
	if w.Code != 200 {
		t.Fatalf("mã khôi phục lần đầu phải 200, nhận %d", w.Code)
	}
	c3.do("POST", "/auth/dang-xuat", nil)
	c4 := newClient(h)
	_, body = c4.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	tc4, _ := body["thachThuc"].(string)
	if w, _ := c4.do("POST", "/xac-thuc/2yt/xac-minh", map[string]any{"thachThuc": tc4, "phuongThuc": "RECOVERY", "code": maKhoiPhuc[0]}); w.Code != 401 {
		t.Fatalf("mã khôi phục dùng lại phải 401, nhận %d", w.Code)
	}
}

func TestDangNhapDoiTacOTP(t *testing.T) {
	pool := moPool(t)
	h := dungStack(t, pool)
	c := newClient(h)

	const mk = "DoiTac#Pass123"
	_, ten := themNguoiMatKhau(t, pool, "DOI_TAC", mk)

	// Đăng nhập đối tác → CAN_OTP (chưa mở phiên).
	w, body := c.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w.Code != 200 || body["trangThai"] != "CAN_OTP" {
		t.Fatalf("đối tác phải CAN_OTP, nhận %d %v", w.Code, body)
	}
	// Yêu cầu OTP (dev trả mã).
	w, body = c.do("POST", "/auth/otp/yeu-cau", map[string]string{"tenDangNhap": ten})
	if w.Code != 202 {
		t.Fatalf("yêu cầu OTP phải 202, nhận %d", w.Code)
	}
	otp, _ := body["maOTP_dev"].(string)
	if otp == "" {
		t.Fatal("dev phải trả maOTP_dev để thử")
	}
	// Sai OTP → 401.
	if w, _ := c.do("POST", "/auth/otp/xac-thuc", map[string]string{"tenDangNhap": ten, "code": "000000"}); w.Code != 401 {
		t.Fatalf("OTP sai phải 401, nhận %d", w.Code)
	}
	// Đúng OTP → mở phiên.
	w, _ = c.do("POST", "/auth/otp/xac-thuc", map[string]string{"tenDangNhap": ten, "code": otp})
	if w.Code != 200 || c.cookies[cookiePhien] == "" {
		t.Fatalf("OTP đúng phải mở phiên, nhận %d", w.Code)
	}
	// Dùng lại OTP (một lần) → 401.
	c.do("POST", "/auth/dang-xuat", nil)
	c2 := newClient(h)
	c2.do("POST", "/auth/dang-nhap", map[string]string{"tenDangNhap": ten, "matKhau": mk})
	if w, _ := c2.do("POST", "/auth/otp/xac-thuc", map[string]string{"tenDangNhap": ten, "code": otp}); w.Code != 401 {
		t.Fatalf("OTP dùng lại phải 401, nhận %d", w.Code)
	}
}

func TestAuditVerifierPhatHienGiaMao(t *testing.T) {
	pool := moPool(t)
	ctx := context.Background()

	// Mốc: chỉ kiểm phần ta vừa ghi để không phụ thuộc dữ liệu test khác.
	var truocID int64
	pool.QueryRow(ctx, "select coalesce(max(id),0) from nhat_ky_thao_tac").Scan(&truocID)

	for i := 0; i < 3; i++ {
		if _, err := audit.GhiThaoTac(ctx, pool, audit.BanGhiThaoTac{
			HanhDong: "IT_VERIFY", LoaiDoiTuong: "IT", IDDoiTuong: rnd(),
			GiaTriSau: map[string]any{"x": i, "ten": "giá trị " + rnd()},
		}); err != nil {
			t.Fatal(err)
		}
	}
	// Chuỗi toàn vẹn.
	kq, err := audit.KiemToanThaoTac(ctx, pool, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !kq.ToanVen {
		t.Fatalf("chuỗi phải toàn vẹn, lệch tại %v (%s)", kq.ViTriLech, kq.LyDo)
	}

	// Mô phỏng kẻ tấn công ghi thẳng DB (bỏ qua trigger): sửa nội dung một bản ghi.
	var suaID int64
	if err := pool.QueryRow(ctx, "select min(id) from nhat_ky_thao_tac where id > $1", truocID).Scan(&suaID); err != nil {
		t.Fatal(err)
	}
	must(t, pool, "alter table nhat_ky_thao_tac disable trigger user")
	must(t, pool, "update nhat_ky_thao_tac set hanh_dong='HACKED' where id=$1", suaID)
	kq, err = audit.KiemToanThaoTac(ctx, pool, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if kq.ToanVen {
		t.Fatal("sửa nội dung phải bị phát hiện (chuỗi băm lệch)")
	}
	if kq.ViTriLech == nil || *kq.ViTriLech != suaID {
		t.Fatalf("phải chỉ đúng bản ghi lệch %d, nhận %v", suaID, kq.ViTriLech)
	}
	// Dọn dẹp: xoá các bản ghi test rồi bật lại trigger (khôi phục chuỗi cho test khác).
	must(t, pool, "delete from nhat_ky_thao_tac where id > $1", truocID)
	must(t, pool, "alter table nhat_ky_thao_tac enable trigger user")
}

// --- helpers ---

func must(t *testing.T, pool *pgxpool.Pool, sql string, args ...any) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("exec %q: %v", sql, err)
	}
}

func bimatTuURI(t *testing.T, uri string) []byte {
	t.Helper()
	u, err := url.Parse(uri)
	if err != nil {
		t.Fatalf("parse otpauth: %v", err)
	}
	sec := u.Query().Get("secret")
	// base32 chuẩn, có thể thiếu padding.
	if pad := len(sec) % 8; pad != 0 {
		sec += strings.Repeat("=", 8-pad)
	}
	b, err := base32.StdEncoding.DecodeString(sec)
	if err != nil {
		t.Fatalf("giải mã base32 secret: %v", err)
	}
	return b
}

func toStrings(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
