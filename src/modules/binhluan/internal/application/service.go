package application

import (
	"context"
	"encoding/json"
	"strconv"

	"edms/src/modules/binhluan/internal/domain"
	"edms/src/platform/sse"
	"edms/src/shared/errs"
)

// Service điều phối bình luận + ý kiến + fan-out SSE đã lọc phạm vi.
type Service struct {
	repo Repo
	hub  *sse.Hub
	tb   Notifier // tuỳ chọn
}

// New tạo service.
func New(repo Repo, hub *sse.Hub, tb Notifier) *Service {
	return &Service{repo: repo, hub: hub, tb: tb}
}

// ------------------------- KÊNH SSE (lọc phạm vi theo kênh) -------------------------
//
// Mỗi tài liệu có 3 họ kênh. Phiên đang xem CHỈ đăng ký các kênh mình đủ điều kiện nên
// không bao giờ nhận sự kiện ngoài phạm vi (lọc ở máy chủ — BR-06, REQ-38):
//   doc:{id}:all       → bình luận ALL (mọi người có quyền xem tài liệu)
//   doc:{id}:internal  → bình luận INTERNAL (chỉ tài khoản nội bộ)
//   doc:{id}:u:{uid}   → bình luận GROUP đẩy riêng tới từng người được liệt kê (+ người tạo)

func kenhAll(taiLieuID int64) string      { return "doc:" + itoa(taiLieuID) + ":all" }
func kenhInternal(taiLieuID int64) string { return "doc:" + itoa(taiLieuID) + ":internal" }
func kenhNguoi(taiLieuID, uid int64) string {
	return "doc:" + itoa(taiLieuID) + ":u:" + itoa(uid)
}

// KenhCuaPhien trả danh sách kênh một phiên được phép đăng ký trên một tài liệu.
func (s *Service) KenhCuaPhien(taiLieuID, nguoiXemID int64, laNoiBo bool) []string {
	kenhs := []string{kenhAll(taiLieuID), kenhNguoi(taiLieuID, nguoiXemID)}
	if laNoiBo {
		kenhs = append(kenhs, kenhInternal(taiLieuID))
	}
	return kenhs
}

// Hub trả hub SSE (phục vụ handler stream).
func (s *Service) Hub() *sse.Hub { return s.hub }

// ------------------------- BÌNH LUẬN -------------------------

// ThemBinhLuan (II.6.01) thêm một bình luận trực tiếp rồi phát SSE ĐÃ LỌC PHẠM VI.
func (s *Service) ThemBinhLuan(ctx context.Context, in ThemBinhLuanInput) (domain.BinhLuan, error) {
	if in.Loai == "" {
		in.Loai = domain.LoaiText
	}
	if !domain.LoaiHopLe(in.Loai) {
		return domain.BinhLuan{}, errs.DuLieuSai("loại bình luận không hợp lệ")
	}
	if in.PhamVi == "" {
		in.PhamVi = domain.PhamViAll
	}
	if !domain.PhamViHopLe(in.PhamVi) {
		return domain.BinhLuan{}, errs.DuLieuSai("phạm vi nhìn thấy không hợp lệ")
	}
	bl, err := s.repo.Them(ctx, in)
	if err != nil {
		return domain.BinhLuan{}, err
	}
	s.phatBinhLuan(bl, in.NhomNhin)
	// Nhắc tên @ qua hộp thông báo (nếu có Notifier).
	if s.tb != nil {
		for _, uid := range in.Nhac {
			if uid == in.NguoiTaoID {
				continue
			}
			_ = s.tb.Gui(ctx, uid, "Bạn được nhắc trong bình luận", "", "")
		}
	}
	return bl, nil
}

// phatBinhLuan đẩy sự kiện tới đúng họ kênh theo phạm vi. Payload CHỈ id + metadata (không
// chứa nội dung nhạy cảm) — nội dung đầy đủ tải qua API có PDP (chống rò qua payload sự kiện).
func (s *Service) phatBinhLuan(bl domain.BinhLuan, nhomNhin []int64) {
	if s.hub == nil {
		return
	}
	data, _ := json.Marshal(map[string]any{
		"id": bl.ID, "taiLieuId": bl.TaiLieuID, "phienBanId": bl.PhienBanID,
		"loai": bl.Loai, "phamVi": bl.PhamVi, "nguoiTaoId": bl.NguoiTaoID, "chaId": bl.ChaID,
	})
	sk := sse.SuKien{Ten: "binh-luan", ID: itoa(bl.ID), Data: data}
	switch bl.PhamVi {
	case domain.PhamViAll:
		s.hub.Phat(kenhAll(bl.TaiLieuID), sk)
	case domain.PhamViInternal:
		s.hub.Phat(kenhInternal(bl.TaiLieuID), sk)
	case domain.PhamViGroup:
		daGui := map[int64]struct{}{bl.NguoiTaoID: {}}
		s.hub.Phat(kenhNguoi(bl.TaiLieuID, bl.NguoiTaoID), sk)
		for _, uid := range nhomNhin {
			if _, ok := daGui[uid]; ok {
				continue
			}
			daGui[uid] = struct{}{}
			s.hub.Phat(kenhNguoi(bl.TaiLieuID, uid), sk)
		}
	}
}

// ThongTin trả chi tiết một bình luận (kiểm quyền/hiển thị).
func (s *Service) ThongTin(ctx context.Context, id int64) (*domain.BinhLuan, error) {
	bl, err := s.repo.ThongTin(ctx, id)
	if err != nil {
		return nil, err
	}
	if bl == nil {
		return nil, errs.KhongTimThay("Không tìm thấy bình luận")
	}
	return bl, nil
}

// NguoiCoTheThay kiểm một người xem có được thấy một bình luận không (dùng quy tắc thuần).
func (s *Service) NguoiCoTheThay(ctx context.Context, bl *domain.BinhLuan, nguoiXemID int64, laNoiBo bool) (bool, error) {
	if bl.NguoiTaoID == nguoiXemID {
		return true, nil
	}
	laNhom := false
	if bl.PhamVi == domain.PhamViGroup {
		nhom, err := s.repo.NhomNhin(ctx, bl.ID)
		if err != nil {
			return false, err
		}
		for _, id := range nhom {
			if id == nguoiXemID {
				laNhom = true
				break
			}
		}
	}
	return domain.NhinThayDuoc(bl.PhamVi, laNoiBo, laNhom, false), nil
}

// SuaBinhLuan (II.6.07) sửa bình luận của CHÍNH mình.
func (s *Service) SuaBinhLuan(ctx context.Context, id, nguoiTaoID int64, noiDung string) error {
	return s.repo.Sua(ctx, id, nguoiTaoID, noiDung)
}

// XoaBinhLuan (II.6.07) xoá mềm bình luận của CHÍNH mình.
func (s *Service) XoaBinhLuan(ctx context.Context, id, nguoiTaoID int64) error {
	return s.repo.Xoa(ctx, id, nguoiTaoID)
}

// DongMoBinhLuan (II.6.08) đóng/mở lại một bình luận.
func (s *Service) DongMoBinhLuan(ctx context.Context, id int64, trangThai string, boi int64) error {
	if trangThai != domain.TTOpen && trangThai != domain.TTClosed && trangThai != domain.TTAnswered {
		return errs.DuLieuSai("trạng thái không hợp lệ")
	}
	return s.repo.DongMo(ctx, id, trangThai, boi)
}

// DanhSach (II.6.09) liệt kê bình luận NHÌN THẤY ĐƯỢC của người xem trên một tài liệu.
func (s *Service) DanhSach(ctx context.Context, taiLieuID, nguoiXemID int64, laNoiBo bool, limit, offset int) ([]map[string]any, int, error) {
	return s.repo.DanhSach(ctx, taiLieuID, nguoiXemID, laNoiBo, limit, offset)
}

// TaiLieuTrongPhamVi kiểm tài liệu trong mảnh phạm vi (chống IDOR) — uỷ repo.
func (s *Service) TaiLieuTrongPhamVi(ctx context.Context, taiLieuID int64, sql string, args []any) (bool, error) {
	return s.repo.TaiLieuTrongPhamVi(ctx, taiLieuID, sql, args)
}

// BoTrongPhamVi kiểm bộ hồ sơ trong mảnh phạm vi (chống IDOR) — uỷ repo.
func (s *Service) BoTrongPhamVi(ctx context.Context, boHoSoID int64, sql string, args []any) (bool, error) {
	return s.repo.BoTrongPhamVi(ctx, boHoSoID, sql, args)
}

// ------------------------- Ý KIẾN KIỂM TRA (II.4) -------------------------

// ThemYKien (II.4.01/03) thêm một ý kiến kiểm tra gắn vòng trình gần nhất của bộ hồ sơ.
func (s *Service) ThemYKien(ctx context.Context, in ThemYKienInput) (int64, error) {
	if in.MucDo != domain.MucDoMustFix && in.MucDo != domain.MucDoNote {
		return 0, errs.DuLieuSai("mức độ phải MUST_FIX/NOTE")
	}
	theHienID, ok, err := s.repo.TheHienMoiNhat(ctx, in.BoHoSoID)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, errs.Moi("CHUA_TRINH", 409, "Bộ hồ sơ chưa có vòng trình để gắn ý kiến")
	}
	return s.repo.ThemYKien(ctx, in, theHienID)
}

// DongMoYKien (II.4.07) đóng / mở lại một ý kiến kiểm tra.
func (s *Service) DongMoYKien(ctx context.Context, id int64, trangThai string, boi int64) error {
	if trangThai != domain.TTOpen && trangThai != domain.TTClosed && trangThai != domain.TTAnswered {
		return errs.DuLieuSai("trạng thái không hợp lệ")
	}
	return s.repo.DongMoYKien(ctx, id, trangThai, boi)
}

func itoa(v int64) string { return strconv.FormatInt(v, 10) }
