package infrastructure

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"edms/src/modules/tep/internal/domain"
)

// KhoSeaweed là hiện thực KhoDoiTuong bằng SeaweedFS filer HTTP API (ADR-006).
//   - PUT    {filer}/{key}   → tải lên
//   - GET    {filer}/{key}   → tải xuống
//   - DELETE {filer}/{key}   → xoá
//
// ĐỊA CHỈ FILER lấy TỪ CẤU HÌNH MÁY CHỦ (EDMS_SEAWEED_FILER_URL), KHÔNG từ input người dùng
// (chống SSRF — ATTT-01). Có timeout + retry nhẹ cho thao tác ghi/đọc.
//
// Ghi chú: phần tải lên theo phần vẫn dùng KhoPhan cục bộ (hợp nhất rồi PUT một lần). Bản
// production đầy đủ có thể dùng S3 multipart của SeaweedFS; đợt 1 giữ giao diện đơn giản, ổn định.
type KhoSeaweed struct {
	base    string // URL filer đã chuẩn hoá, không dấu / cuối
	client  *http.Client
	soRetry int
}

// NewKhoSeaweed tạo adapter filer. filerURL BẮT BUỘC là cấu hình máy chủ (http/https nội bộ).
func NewKhoSeaweed(filerURL string, timeout time.Duration, soRetry int) *KhoSeaweed {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	if soRetry < 0 {
		soRetry = 0
	}
	return &KhoSeaweed{
		base:    strings.TrimRight(filerURL, "/"),
		client:  &http.Client{Timeout: timeout},
		soRetry: soRetry,
	}
}

func (s *KhoSeaweed) urlCho(key string) (string, error) {
	if err := domain.KiemKhoaAnToan(key); err != nil {
		return "", err
	}
	return s.base + "/" + key, nil
}

func (s *KhoSeaweed) Ghi(ctx context.Context, key string, r io.Reader) (int64, error) {
	u, err := s.urlCho(key)
	if err != nil {
		return 0, err
	}
	// Đếm byte qua khi stream lên filer.
	cnt := &demDoc{r: r}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u, cnt)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	resp, err := s.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode >= 300 {
		return 0, fmt.Errorf("seaweed ghi lỗi: %s", resp.Status)
	}
	return cnt.n, nil
}

func (s *KhoSeaweed) Doc(ctx context.Context, key string) (io.ReadCloser, error) {
	u, err := s.urlCho(key)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for attempt := 0; attempt <= s.soRetry; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		resp, err := s.client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(backoff(attempt))
			continue
		}
		if resp.StatusCode >= 300 {
			resp.Body.Close()
			return nil, fmt.Errorf("seaweed đọc lỗi: %s", resp.Status)
		}
		return resp.Body, nil
	}
	return nil, lastErr
}

func (s *KhoSeaweed) Xoa(ctx context.Context, key string) error {
	u, err := s.urlCho(key)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, u, nil)
	if err != nil {
		return err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return nil
}

func backoff(attempt int) time.Duration {
	return time.Duration(attempt*attempt+1) * 100 * time.Millisecond
}

type demDoc struct {
	r io.Reader
	n int64
}

func (d *demDoc) Read(p []byte) (int, error) {
	n, err := d.r.Read(p)
	d.n += int64(n)
	return n, err
}
