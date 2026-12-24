package secmw

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"edms/src/platform/httpx"
	"edms/src/shared/errs"
)

// BoGioiHan (LỚP 4) trừu tượng hoá bộ giới hạn tần suất theo khoá (thường là IP).
// Hiện có bản in-memory (token bucket, x/time/rate). Khi chạy NHIỀU MÁY, thay bằng
// backend Redis (INCR + EXPIRE / GCRA) mà không đụng middleware — chỉ cần hiện thực lại.
type BoGioiHan interface {
	// Cho báo khoá có còn hạn mức không; nếu hết, retryAfter là thời gian nên chờ.
	Cho(khoa string) (ok bool, retryAfter time.Duration)
}

// gioiHanIP là bộ giới hạn in-memory theo IP: mỗi khoá một token bucket, dọn rác định kỳ
// các bucket lâu không dùng để tránh rò rỉ bộ nhớ (một trục tấn công DoS).
type gioiHanIP struct {
	rps           rate.Limit
	burst         int
	soProxyTinCay int

	mu      sync.Mutex
	buckets map[string]*oBucket
	dung    chan struct{}
	ticker  *time.Ticker
}

type oBucket struct {
	lim     *rate.Limiter
	lanCuoi time.Time
}

// NewGioiHanIP tạo bộ giới hạn in-memory (rps yêu cầu/giây, burst tức thời). soProxyTinCay
// truyền vào để middleware lấy IP an toàn. Chạy goroutine dọn rác mỗi phút.
func NewGioiHanIP(rps float64, burst, soProxyTinCay int) *gioiHanIP {
	if rps <= 0 {
		rps = 20
	}
	if burst <= 0 {
		burst = int(rps) + 1
	}
	g := &gioiHanIP{
		rps:           rate.Limit(rps),
		burst:         burst,
		soProxyTinCay: soProxyTinCay,
		buckets:       make(map[string]*oBucket),
		dung:          make(chan struct{}),
		ticker:        time.NewTicker(time.Minute),
	}
	go g.donRac()
	return g
}

func (g *gioiHanIP) Cho(khoa string) (bool, time.Duration) {
	g.mu.Lock()
	b, ok := g.buckets[khoa]
	if !ok {
		b = &oBucket{lim: rate.NewLimiter(g.rps, g.burst)}
		g.buckets[khoa] = b
	}
	b.lanCuoi = time.Now()
	g.mu.Unlock()

	rsv := b.lim.Reserve()
	if !rsv.OK() {
		return false, time.Second
	}
	delay := rsv.Delay()
	if delay > 0 {
		rsv.Cancel() // không tiêu token: yêu cầu bị từ chối, không trừ hạn mức oan
		return false, delay
	}
	return true, 0
}

func (g *gioiHanIP) donRac() {
	for {
		select {
		case <-g.dung:
			return
		case <-g.ticker.C:
			cutoff := time.Now().Add(-10 * time.Minute)
			g.mu.Lock()
			for k, b := range g.buckets {
				if b.lanCuoi.Before(cutoff) {
					delete(g.buckets, k)
				}
			}
			g.mu.Unlock()
		}
	}
}

// Dong dừng goroutine dọn rác (gọi khi tắt máy).
func (g *gioiHanIP) Dong() {
	g.ticker.Stop()
	close(g.dung)
}

// LaNhayCam nhận diện nhóm endpoint nhạy cảm (đăng nhập/xác thực) để áp hạn mức CHẶT hơn
// (chống brute-force thông tin đăng nhập). Cấu hình đường dẫn tại đây giữ chuỗi dùng chung.
func LaNhayCam(r *http.Request) bool {
	p := r.URL.Path
	return strings.HasPrefix(p, "/xac-thuc") || strings.HasPrefix(p, "/auth")
}

// GioiHanTanSuat (LỚP 4) áp giới hạn tần suất theo IP. Yêu cầu vào nhóm nhạy cảm (nhayCam)
// dùng bộ chặt ghAuth; còn lại dùng bộ chung gh. Vượt hạn → 429 problem+json + Retry-After.
func GioiHanTanSuat(gh, ghAuth *gioiHanIP, nhayCam func(*http.Request) bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			bo := gh
			if nhayCam != nil && nhayCam(r) {
				bo = ghAuth
			}
			ip := IPKhach(r, bo.soProxyTinCay)
			if ok, ra := bo.Cho(ip); !ok {
				giay := int(ra.Seconds())
				if giay < 1 {
					giay = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(giay))
				httpx.GhiLoi(w, r, errs.Moi(errs.MaQuaNhieuYeuCau, http.StatusTooManyRequests, "Quá nhiều yêu cầu, thử lại sau"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
