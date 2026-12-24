// Package application hiện thực hộp thông báo trong ứng dụng (thong_bao, X.1.07) + đẩy
// SSE theo kênh của từng người. Một chiều máy chủ→client; chỉ chủ nhân nhận thông báo.
package application

import (
	"context"
	"encoding/json"
	"strconv"

	"edms/src/platform/sse"
)

// Repo là cổng dữ liệu thông báo.
type Repo interface {
	Them(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) (int64, error)
	LietKe(ctx context.Context, nguoiDungID int64, chuaDoc bool, limit, offset int) ([]map[string]any, int, error)
	DanhDauDoc(ctx context.Context, id, nguoiDungID int64) error
	DanhDauDocHet(ctx context.Context, nguoiDungID int64) (int, error)
}

// Service điều phối thông báo + fan-out SSE.
type Service struct {
	repo Repo
	hub  *sse.Hub
}

// New tạo service.
func New(repo Repo, hub *sse.Hub) *Service { return &Service{repo: repo, hub: hub} }

// KenhNguoi trả tên kênh SSE của một người dùng.
func KenhNguoi(nguoiDungID int64) string { return "user:" + strconv.FormatInt(nguoiDungID, 10) }

// Gui ghi một thông báo cho người dùng rồi đẩy SSE (thoả Notifier của module khác).
func (s *Service) Gui(ctx context.Context, nguoiDungID int64, tieuDe, noiDung, lienKet string) error {
	id, err := s.repo.Them(ctx, nguoiDungID, tieuDe, noiDung, lienKet)
	if err != nil {
		return err
	}
	if s.hub != nil {
		data, _ := json.Marshal(map[string]any{"id": id, "tieuDe": tieuDe, "lienKet": lienKet})
		s.hub.Phat(KenhNguoi(nguoiDungID), sse.SuKien{Ten: "thong-bao", ID: strconv.FormatInt(id, 10), Data: data})
	}
	return nil
}

// Hub trả hub SSE (phục vụ handler stream).
func (s *Service) Hub() *sse.Hub { return s.hub }

// LietKe trả danh sách thông báo của người dùng.
func (s *Service) LietKe(ctx context.Context, nguoiDungID int64, chuaDoc bool, limit, offset int) ([]map[string]any, int, error) {
	return s.repo.LietKe(ctx, nguoiDungID, chuaDoc, limit, offset)
}

// DanhDauDoc đánh dấu một thông báo đã đọc (chỉ của chính mình).
func (s *Service) DanhDauDoc(ctx context.Context, id, nguoiDungID int64) error {
	return s.repo.DanhDauDoc(ctx, id, nguoiDungID)
}

// DanhDauDocHet đánh dấu tất cả đã đọc.
func (s *Service) DanhDauDocHet(ctx context.Context, nguoiDungID int64) (int, error) {
	return s.repo.DanhDauDocHet(ctx, nguoiDungID)
}
