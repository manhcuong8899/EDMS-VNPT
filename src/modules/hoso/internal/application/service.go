package application

import (
	"context"
	"io"

	"edms/src/modules/hoso/internal/domain"
	"edms/src/shared/errs"
)

// Service gom use case nghiệp vụ hồ sơ/tài liệu (CRUD + nối tệp). Kiểm quyền/phạm vi do
// tầng presentation (PDP) thực hiện; service nhận where/args phạm vi đã dựng.
type Service struct {
	duAn    DuAnRepository
	thuMuc  ThuMucRepository
	boHoSo  BoHoSoRepository
	taiLieu TaiLieuRepository
	tep     TepGateway
}

// New lắp ráp service.
func New(duAn DuAnRepository, thuMuc ThuMucRepository, boHoSo BoHoSoRepository,
	taiLieu TaiLieuRepository, tep TepGateway) *Service {
	return &Service{duAn: duAn, thuMuc: thuMuc, boHoSo: boHoSo, taiLieu: taiLieu, tep: tep}
}

// --- Dự án ---

func (s *Service) TaoDuAn(ctx context.Context, g DuAnGhi, createdBy int64) (*domain.DuAn, error) {
	if g.Ma == "" || g.Ten == "" {
		return nil, errs.DuLieuSai("Thiếu mã/tên dự án")
	}
	id, err := s.duAn.Tao(ctx, g, createdBy)
	if err != nil {
		return nil, err
	}
	return s.duAn.Lay(ctx, id)
}

func (s *Service) XemDuAn(ctx context.Context, id int64) (*domain.DuAn, error) {
	d, err := s.duAn.Lay(ctx, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errs.KhongTimThay("Không tìm thấy dự án")
	}
	return d, nil
}

func (s *Service) CapNhatDuAn(ctx context.Context, id int64, g DuAnGhi) (*domain.DuAn, error) {
	if err := s.duAn.CapNhat(ctx, id, g); err != nil {
		return nil, err
	}
	return s.duAn.Lay(ctx, id)
}

func (s *Service) DoiTrangThaiDuAn(ctx context.Context, id int64, tt string) error {
	if !domain.TrangThaiDuAnHopLe(tt) {
		return errs.DuLieuSai("Trạng thái dự án không hợp lệ")
	}
	return s.duAn.DoiTrangThai(ctx, id, tt)
}

func (s *Service) TraCuuDuAn(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.DuAn, int, error) {
	return s.duAn.TraCuu(ctx, where, order, args, limit, offset)
}

// --- Thư mục ---

func (s *Service) TaoThuMuc(ctx context.Context, g ThuMucGhi) (*domain.ThuMuc, error) {
	if g.DuAnID <= 0 || g.Ten == "" {
		return nil, errs.DuLieuSai("Thiếu dự án/tên thư mục")
	}
	return s.thuMuc.Tao(ctx, g)
}

func (s *Service) SuaThuMuc(ctx context.Context, id int64, ten string, thuTu int) (*domain.ThuMuc, error) {
	if err := s.thuMuc.DoiTen(ctx, id, ten, thuTu); err != nil {
		return nil, err
	}
	return s.thuMuc.Lay(ctx, id)
}

func (s *Service) XoaThuMuc(ctx context.Context, id, boi int64) error {
	return s.thuMuc.XoaMem(ctx, id, boi)
}

func (s *Service) DatKeThuaThuMuc(ctx context.Context, id int64, keThua bool) error {
	return s.thuMuc.DatKeThua(ctx, id, keThua)
}

func (s *Service) CayThuMuc(ctx context.Context, duAnID int64, pvSQL string, pvArgs []any) ([]domain.ThuMuc, error) {
	return s.thuMuc.Cay(ctx, duAnID, pvSQL, pvArgs)
}

// --- Bộ hồ sơ ---

func (s *Service) TaoBoHoSo(ctx context.Context, g BoHoSoGhi, nguoiLapID int64) (*domain.BoHoSo, error) {
	if g.DuAnID <= 0 || g.ThuMucID <= 0 || g.Ma == "" || g.Ten == "" {
		return nil, errs.DuLieuSai("Thiếu trường bắt buộc của bộ hồ sơ")
	}
	id, err := s.boHoSo.Tao(ctx, g, nguoiLapID)
	if err != nil {
		return nil, err
	}
	return s.boHoSo.Lay(ctx, id)
}

func (s *Service) XemBoHoSo(ctx context.Context, id int64) (*domain.BoHoSo, error) {
	b, err := s.boHoSo.Lay(ctx, id)
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, errs.KhongTimThay("Không tìm thấy bộ hồ sơ")
	}
	return b, nil
}

func (s *Service) CapNhatBoHoSo(ctx context.Context, id int64, g BoHoSoGhi) (*domain.BoHoSo, error) {
	if err := s.boHoSo.CapNhat(ctx, id, g); err != nil {
		return nil, err
	}
	return s.boHoSo.Lay(ctx, id)
}

func (s *Service) XoaBoHoSo(ctx context.Context, id, boi int64) error {
	return s.boHoSo.XoaMem(ctx, id, boi)
}

func (s *Service) TraCuuBoHoSo(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.BoHoSo, int, error) {
	return s.boHoSo.TraCuu(ctx, where, order, args, limit, offset)
}

// --- Tài liệu ---

func (s *Service) TaoTaiLieu(ctx context.Context, g TaiLieuGhi, createdBy int64) (*domain.TaiLieu, error) {
	if g.BoHoSoID <= 0 || g.Ma == "" || g.Ten == "" || g.LoaiTaiLieu == "" {
		return nil, errs.DuLieuSai("Thiếu trường bắt buộc của tài liệu")
	}
	// Nếu gắn tệp phiên bản đầu → tệp phải tồn tại (đã hoàn tất tải lên).
	if g.TepID != nil {
		if ok, err := s.tep.TonTai(ctx, *g.TepID); err != nil || !ok {
			return nil, errs.DuLieuSai("Tệp phiên bản đầu không tồn tại")
		}
	}
	id, err := s.taiLieu.Tao(ctx, g, createdBy)
	if err != nil {
		return nil, err
	}
	return s.taiLieu.Lay(ctx, id)
}

func (s *Service) XemTaiLieu(ctx context.Context, id int64) (*domain.TaiLieu, error) {
	t, err := s.taiLieu.Lay(ctx, id)
	if err != nil {
		return nil, err
	}
	if t == nil {
		return nil, errs.KhongTimThay("Không tìm thấy tài liệu")
	}
	return t, nil
}

func (s *Service) CapNhatTaiLieu(ctx context.Context, id int64, ten, loai string) (*domain.TaiLieu, error) {
	if err := s.taiLieu.CapNhat(ctx, id, ten, loai); err != nil {
		return nil, err
	}
	return s.taiLieu.Lay(ctx, id)
}

func (s *Service) XoaTaiLieu(ctx context.Context, id, boi int64) error {
	return s.taiLieu.XoaMem(ctx, id, boi)
}

func (s *Service) TraCuuTaiLieu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.TaiLieu, int, error) {
	return s.taiLieu.TraCuu(ctx, where, order, args, limit, offset)
}

func (s *Service) ThemPhienBan(ctx context.Context, taiLieuID, tepID, createdBy int64, ghiChu *string) (*domain.PhienBan, error) {
	if ok, err := s.tep.TonTai(ctx, tepID); err != nil || !ok {
		return nil, errs.DuLieuSai("Tệp không tồn tại")
	}
	return s.taiLieu.ThemPhienBan(ctx, taiLieuID, tepID, createdBy, ghiChu)
}

func (s *Service) DanhSachPhienBan(ctx context.Context, taiLieuID int64) ([]domain.PhienBan, error) {
	return s.taiLieu.DanhSachPhienBan(ctx, taiLieuID)
}

func (s *Service) KhoaTaiLieu(ctx context.Context, id, boi int64) error {
	return s.taiLieu.Khoa(ctx, id, boi)
}

func (s *Service) MoKhoaTaiLieu(ctx context.Context, id int64, buoc bool, boi int64) error {
	return s.taiLieu.MoKhoa(ctx, id, buoc, boi)
}

// --- Tải xuống (kiểm quyền theo tài liệu do presentation gọi trước) ---

// MoTepTaiLieu trả tệp của tài liệu (stream). Caller PHẢI đã kiểm phạm vi tài liệu.
func (s *Service) MoTepTaiLieu(ctx context.Context, taiLieuID int64) (ten, contentType string, rc io.ReadCloser, err error) {
	tepID, err := s.taiLieu.TepCuaTaiLieu(ctx, taiLieuID)
	if err != nil {
		return "", "", nil, err
	}
	if tepID == 0 {
		return "", "", nil, errs.KhongTimThay("Tài liệu chưa có tệp phiên bản hiện tại")
	}
	return s.tep.MoLuong(ctx, tepID)
}

// --- Kiểm phạm vi (Lớp 2) cho một đối tượng cụ thể ---

func (s *Service) TaiLieuTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return s.taiLieu.TonTaiTrongPhamVi(ctx, id, pvSQL, pvArgs)
}

func (s *Service) BoHoSoTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return s.boHoSo.TonTaiTrongPhamVi(ctx, id, pvSQL, pvArgs)
}

func (s *Service) ThuMucTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return s.thuMuc.TonTaiTrongPhamVi(ctx, id, pvSQL, pvArgs)
}

func (s *Service) DuAnTrongPhamVi(ctx context.Context, id int64, pvSQL string, pvArgs []any) (bool, error) {
	return s.duAn.TonTaiTrongPhamVi(ctx, id, pvSQL, pvArgs)
}

// DuongDanThuMuc phơi cho PDP (phạm vi FOLDER/DOC).
func (s *Service) DuongDanThuMuc(ctx context.Context, ids []int64) (map[int64]string, error) {
	return s.thuMuc.DuongDanThuMuc(ctx, ids)
}
