package application

import (
	"context"

	"edms/src/modules/tochuc/internal/domain"
	"edms/src/shared/errs"
)

// mapLoiDomain ánh xạ lỗi domain cây tổ chức sang lỗi miền RFC 9457.
func mapLoiDomain(err error) error {
	switch err {
	case nil:
		return nil
	case domain.ErrTuTroCha, domain.ErrVongToChuc:
		return errs.Moi("VONG_TO_CHUC", 409, "Không thể chuyển nhánh vào chính nó hoặc hậu duệ (tạo vòng)")
	case domain.ErrMaTrung:
		return errs.Moi("MA_TRUNG", 409, "Mã đơn vị đã tồn tại")
	case domain.ErrKhongTonTai:
		return errs.KhongTimThay("Không tìm thấy đơn vị tổ chức")
	case domain.ErrNgoaiPhamVi:
		return errs.PDPDeny("Đơn vị ngoài phạm vi được cấp")
	case domain.ErrLoaiCapSai:
		return errs.DuLieuSai("Loại cấp tổ chức không tồn tại")
	case domain.ErrConRangBuoc:
		return errs.Moi("CON_RANG_BUOC", 409, "Đơn vị (hoặc đơn vị con) còn người/dự án gắn — không thể ngừng hoạt động")
	case domain.ErrThieuCha:
		return errs.PDPDeny("Không đủ quyền tạo nút gốc (thiếu đơn vị cha)")
	default:
		return err
	}
}

// TaoDonVi tạo một đơn vị tổ chức trực tiếp (VI.14.02). Kiểm: mã duy nhất, loại cấp tồn tại,
// cha tồn tại + TRONG PHẠM VI ORG. Nút GỐC (không cha) chỉ cho phép khi AllowAll (SYSTEM).
func (s *Service) TaoDonVi(ctx context.Context, g DonViGhiMoi, pv PhamViORG, nk NhatKy) (int64, error) {
	if g.Ma == "" || g.Ten == "" || g.LoaiCapID <= 0 {
		return 0, errs.DuLieuSai("Mã, tên và loại cấp là bắt buộc")
	}
	ton, err := s.repo.MaTonTai(ctx, g.Ma)
	if err != nil {
		return 0, err
	}
	if ton {
		return 0, mapLoiDomain(domain.ErrMaTrung)
	}
	okLC, err := s.repo.LoaiCapTonTai(ctx, g.LoaiCapID)
	if err != nil {
		return 0, err
	}
	if !okLC {
		return 0, mapLoiDomain(domain.ErrLoaiCapSai)
	}
	if g.ChaID == nil {
		if !pv.AllowAll {
			return 0, mapLoiDomain(domain.ErrThieuCha)
		}
	} else {
		if err := s.kiemNutTrongPhamVi(ctx, *g.ChaID, pv); err != nil {
			return 0, err
		}
	}
	id, err := s.repo.TaoNut(ctx, g, nk)
	if err != nil {
		return 0, err
	}
	return id, nil
}

// SuaDonVi sửa tên/mã/loại cấp của một đơn vị (VI.14.03). Kiểm phạm vi + mã duy nhất (trừ chính nó).
func (s *Service) SuaDonVi(ctx context.Context, id int64, ten, ma string, loaiCapID int64, pv PhamViORG, nk NhatKy) error {
	if ma == "" || ten == "" || loaiCapID <= 0 {
		return errs.DuLieuSai("Mã, tên và loại cấp là bắt buộc")
	}
	if err := s.kiemNutTrongPhamVi(ctx, id, pv); err != nil {
		return err
	}
	ton, err := s.repo.MaTonTaiTruID(ctx, ma, id)
	if err != nil {
		return err
	}
	if ton {
		return mapLoiDomain(domain.ErrMaTrung)
	}
	okLC, err := s.repo.LoaiCapTonTai(ctx, loaiCapID)
	if err != nil {
		return err
	}
	if !okLC {
		return mapLoiDomain(domain.ErrLoaiCapSai)
	}
	return s.repo.CapNhatNut(ctx, id, ten, ma, loaiCapID, nk)
}

// DiChuyenDonVi đổi cha của một nút (VI.14.04) — cập nhật ltree của nút + toàn bộ hậu duệ.
// CHỐNG TẠO VÒNG: không cho chuyển vào chính nó hay hậu duệ (domain.KiemChonCha).
func (s *Service) DiChuyenDonVi(ctx context.Context, id, chaMoiID int64, pv PhamViORG, nk NhatKy) error {
	nut, err := s.repo.TimNut(ctx, id)
	if err != nil {
		return err
	}
	if nut == nil {
		return mapLoiDomain(domain.ErrKhongTonTai)
	}
	chaMoi, err := s.repo.TimNut(ctx, chaMoiID)
	if err != nil {
		return err
	}
	if chaMoi == nil {
		return mapLoiDomain(domain.ErrKhongTonTai)
	}
	// Phạm vi: cả nút lẫn cha mới phải trong phạm vi ORG được cấp.
	if err := s.kiemNutTrongPhamVi(ctx, id, pv); err != nil {
		return err
	}
	if err := s.kiemNutTrongPhamVi(ctx, chaMoiID, pv); err != nil {
		return err
	}
	// Bất biến chống vòng (quy tắc THUẦN ở domain).
	if err := domain.KiemChonCha(id, chaMoiID, nut.DuongDan, chaMoi.DuongDan); err != nil {
		return mapLoiDomain(err)
	}
	return s.repo.DiChuyenNhanh(ctx, id, chaMoiID, nut.DuongDan, chaMoi.DuongDan, nk)
}

// DoiHieuLuc bật/tắt hiệu lực một nút (VI.14 TOGGLE_ACTIVE). Khi NGỪNG (active=false) mà nút
// hoặc hậu duệ còn người/dự án gắn → chặn (ErrConRangBuoc). Khôi phục (active=true) không chặn.
func (s *Service) DoiHieuLuc(ctx context.Context, id int64, active bool, pv PhamViORG, nk NhatKy) error {
	nut, err := s.repo.TimNut(ctx, id)
	if err != nil {
		return err
	}
	if nut == nil {
		return mapLoiDomain(domain.ErrKhongTonTai)
	}
	if err := s.kiemNutTrongPhamVi(ctx, id, pv); err != nil {
		return err
	}
	if !active {
		rb, err := s.repo.CoRangBuoc(ctx, nut.DuongDan)
		if err != nil {
			return err
		}
		if rb {
			return mapLoiDomain(domain.ErrConRangBuoc)
		}
	}
	return s.repo.DoiActive(ctx, id, active, nk)
}

// kiemNutTrongPhamVi kiểm một nút nằm trong phạm vi ORG (bỏ qua khi AllowAll).
func (s *Service) kiemNutTrongPhamVi(ctx context.Context, id int64, pv PhamViORG) error {
	if pv.AllowAll {
		return nil
	}
	ok, err := s.repo.NutTrongPhamVi(ctx, id, pv.SQL, pv.Args)
	if err != nil {
		return err
	}
	if !ok {
		return mapLoiDomain(domain.ErrNgoaiPhamVi)
	}
	return nil
}
