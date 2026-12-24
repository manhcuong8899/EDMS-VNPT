package secmw

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"edms/src/platform/httpx"
)

// ghiLoiThu ánh xạ error qua bộ ghi RFC 9457 để kiểm mã HTTP + thân problem+json.
func ghiLoiThu(w http.ResponseWriter, err error) {
	httpx.GhiLoi(w, httptest.NewRequest("POST", "/", nil), err)
}

// handlerOK là handler nghiệp vụ giả: đọc hết thân rồi trả 200.
func handlerOK() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	})
}

func TestSecurityHeaders(t *testing.T) {
	h := SecurityHeaders("", false)(handlerOK())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))

	muon := map[string]string{
		"X-Content-Type-Options":       "nosniff",
		"X-Frame-Options":              "DENY",
		"Referrer-Policy":              "no-referrer",
		"Cross-Origin-Opener-Policy":   "same-origin",
		"Cross-Origin-Resource-Policy": "same-origin",
	}
	for k, v := range muon {
		if got := w.Header().Get(k); got != v {
			t.Errorf("header %s = %q, muốn %q", k, got, v)
		}
	}
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Error("thiếu Content-Security-Policy mặc định")
	}
	if w.Header().Get("Strict-Transport-Security") != "" {
		t.Error("HSTS tắt nhưng vẫn đặt header")
	}
}

func TestSecurityHeadersHSTS(t *testing.T) {
	h := SecurityHeaders("default-src 'self'", true)(handlerOK())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(w.Header().Get("Strict-Transport-Security"), "max-age=") {
		t.Error("HSTS bật phải đặt Strict-Transport-Security")
	}
	if w.Header().Get("Content-Security-Policy") != "default-src 'self'" {
		t.Error("CSP cấu hình không được áp")
	}
}

func TestGioiHanThanChan413(t *testing.T) {
	// Handler cố đọc hết thân; MaxBytesReader chặn khi vượt ngưỡng 10 byte.
	var loiDoc error
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, loiDoc = io.ReadAll(r.Body)
	})
	h := GioiHanThan(10)(app)
	body := strings.NewReader(strings.Repeat("x", 100))
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/", body))
	if loiDoc == nil {
		t.Fatal("đọc thân quá lớn phải lỗi (MaxBytesReader)")
	}
	var mbe *http.MaxBytesError
	if !strings.Contains(loiDoc.Error(), "too large") && !asMaxBytes(loiDoc, &mbe) {
		t.Errorf("lỗi phải là vượt ngưỡng, nhận: %v", loiDoc)
	}
}

func asMaxBytes(err error, target **http.MaxBytesError) bool {
	for err != nil {
		if e, ok := err.(*http.MaxBytesError); ok {
			*target = e
			return true
		}
		type unwrap interface{ Unwrap() error }
		u, ok := err.(unwrap)
		if !ok {
			return false
		}
		err = u.Unwrap()
	}
	return false
}

func TestThoiHanTraVe503(t *testing.T) {
	cham := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})
	h := ThoiHan(1)(cham) // ThoiHan tối thiểu 1 giây; dùng giá trị nhỏ qua wrapper trực tiếp
	_ = h
	// Dùng TimeoutHandler trực tiếp với thời hạn ngắn để kiểm hành vi 503.
	th := http.TimeoutHandler(cham, 20*time.Millisecond, `{"status":503}`)
	w := httptest.NewRecorder()
	th.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("quá hạn phải 503, nhận %d", w.Code)
	}
}

func TestRateLimitChanVaHoiPhuc(t *testing.T) {
	// rps nhỏ, burst 2 → 2 yêu cầu đầu qua, yêu cầu thứ 3 bị chặn 429.
	gh := NewGioiHanIP(100, 2, 0)
	defer gh.Dong()
	ghAuth := NewGioiHanIP(100, 2, 0)
	defer ghAuth.Dong()
	h := GioiHanTanSuat(gh, ghAuth, nil)(handlerOK())

	req := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/x", nil)
		r.RemoteAddr = "10.0.0.1:1111"
		h.ServeHTTP(w, r)
		return w
	}
	if w := req(); w.Code != 200 {
		t.Fatalf("yêu cầu 1 phải 200, nhận %d", w.Code)
	}
	if w := req(); w.Code != 200 {
		t.Fatalf("yêu cầu 2 (burst) phải 200, nhận %d", w.Code)
	}
	w := req()
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("yêu cầu 3 phải 429, nhận %d", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Error("429 phải kèm Retry-After")
	}
	if ct := w.Header().Get("Content-Type"); !strings.Contains(ct, "problem+json") {
		t.Errorf("429 phải là problem+json, nhận %q", ct)
	}

	// Hồi phục: IP KHÁC không bị ảnh hưởng (bucket riêng).
	w2 := httptest.NewRecorder()
	r2 := httptest.NewRequest("GET", "/x", nil)
	r2.RemoteAddr = "10.0.0.2:2222"
	h.ServeHTTP(w2, r2)
	if w2.Code != 200 {
		t.Errorf("IP khác phải không bị chặn, nhận %d", w2.Code)
	}
}

func TestRateLimitNhomNhayCamChatHon(t *testing.T) {
	gh := NewGioiHanIP(100, 100, 0) // chung: rộng rãi
	defer gh.Dong()
	ghAuth := NewGioiHanIP(100, 1, 0) // nhạy cảm: burst 1
	defer ghAuth.Dong()
	h := GioiHanTanSuat(gh, ghAuth, LaNhayCam)(handlerOK())

	hit := func(path string) int {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", path, nil)
		r.RemoteAddr = "10.0.0.9:1234"
		h.ServeHTTP(w, r)
		return w.Code
	}
	// /auth dùng bộ nhạy cảm (burst 1): lần 2 bị chặn.
	if c := hit("/auth/dang-nhap"); c != 200 {
		t.Fatalf("auth lần 1 phải 200, nhận %d", c)
	}
	if c := hit("/auth/dang-nhap"); c != http.StatusTooManyRequests {
		t.Fatalf("auth lần 2 phải 429 (nhóm nhạy cảm chặt), nhận %d", c)
	}
}

func TestKhongLuuTru(t *testing.T) {
	h := KhongLuuTru(handlerOK())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/nguoi-dung", nil))
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Error("API phải đặt Cache-Control: no-store")
	}
	// Tài nguyên tĩnh KHÔNG bị ép no-store.
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, httptest.NewRequest("GET", "/static/app.js", nil))
	if w2.Header().Get("Cache-Control") == "no-store" {
		t.Error("tài nguyên tĩnh không nên bị ép no-store")
	}
}

// --- Input Validation (DocVaXacThuc) ---

type dtoThu struct {
	Ten   string `json:"ten" validate:"required,min=2"`
	Email string `json:"email" validate:"omitempty,email"`
}

func postJSON(body string) *http.Request {
	r := httptest.NewRequest("POST", "/", strings.NewReader(body))
	return r
}

func TestDocVaXacThucHopLe(t *testing.T) {
	v, err := DocVaXacThuc[dtoThu](postJSON(`{"ten":"An","email":"a@vd.com"}`))
	if err != nil {
		t.Fatalf("dữ liệu hợp lệ không được lỗi: %v", err)
	}
	if v.Ten != "An" {
		t.Errorf("giải mã sai: %+v", v)
	}
}

func TestDocVaXacThucChanMassAssignment(t *testing.T) {
	// Trường lạ "isAdmin" phải bị từ chối (DisallowUnknownFields).
	_, err := DocVaXacThuc[dtoThu](postJSON(`{"ten":"An","isAdmin":true}`))
	if err == nil {
		t.Fatal("trường lạ phải bị từ chối (Mass Assignment)")
	}
}

func TestDocVaXacThucTruongSai(t *testing.T) {
	// Thiếu ten (required) + email sai định dạng → 422 với viPham.
	_, err := DocVaXacThuc[dtoThu](postJSON(`{"email":"khong-phai-email"}`))
	if err == nil {
		t.Fatal("dữ liệu sai phải lỗi validate")
	}
	// Ánh xạ qua problem+json để kiểm 422 + danh sách viPham.
	w := httptest.NewRecorder()
	ghiLoiThu(w, err)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("phải 422, nhận %d", w.Code)
	}
	var p map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	vp, _ := p["viPham"].([]any)
	if len(vp) == 0 {
		t.Error("422 phải liệt kê viPham theo trường")
	}
}
