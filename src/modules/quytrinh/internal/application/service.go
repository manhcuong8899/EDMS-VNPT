package application

import (
	"context"

	"edms/src/modules/quytrinh/internal/domain"
	"edms/src/shared/errs"
)

// Service điều phối cấu hình + thực thi máy quy trình.
type Service struct {
	repo Repo
	org  OrgResolver
	tb   Notifier // tuỳ chọn (có thể nil)
}

// New tạo service.
func New(repo Repo, org OrgResolver, tb Notifier) *Service {
	return &Service{repo: repo, org: org, tb: tb}
}

// NguCanh là bối cảnh phân giải người cho một bước.
type NguCanh struct {
	DuAnID       int64
	DuAnDonViID  *int64
	NguoiTrinhID int64
}

// PhanGiaiNguoi phân giải danh sách người thực hiện của một bước theo 5 kiểu (UC-ORG-01).
// KHÔNG nhận người từ client — luôn suy từ cấu hình bước + mô hình tổ chức (BR-06).
func (s *Service) PhanGiaiNguoi(ctx context.Context, b domain.Buoc, nc NguCanh) ([]int64, error) {
	switch b.KieuPhanGiai {
	case domain.KieuUSER:
		if b.NguoiDungID == nil {
			return nil, nil
		}
		return []int64{*b.NguoiDungID}, nil
	case domain.KieuROLE:
		if b.VaiTroDuAnID == nil {
			return nil, nil
		}
		return s.repo.NguoiTheoVaiTroDuAn(ctx, nc.DuAnID, *b.VaiTroDuAnID)
	case domain.KieuORGPosition:
		return s.org.NguoiTheoViTri(ctx, domain.KieuORGPosition, b.ChucDanhID, b.DonViID, nil, nil, "")
	case domain.KieuProjectOrg:
		return s.org.NguoiTheoViTri(ctx, domain.KieuProjectOrg, b.ChucDanhID, nil, nil, nc.DuAnDonViID, "")
	case domain.KieuRelToSubmitter:
		loai := ""
		if b.ChucDanhID != nil {
			lv, err := s.repo.LoaiViTriChucDanh(ctx, *b.ChucDanhID)
			if err != nil {
				return nil, err
			}
			loai = lv
		}
		nt := nc.NguoiTrinhID
		return s.org.NguoiTheoViTri(ctx, domain.KieuRelToSubmitter, nil, nil, &nt, nil, loai)
	}
	return nil, errs.DuLieuSai("kiểu phân giải không hợp lệ")
}

// nguoiThucHien phân giải + tách bạch người trình + dự phòng khi rỗng (E1).
func (s *Service) nguoiThucHien(ctx context.Context, b domain.Buoc, nc NguCanh) ([]int64, error) {
	raw, err := s.PhanGiaiNguoi(ctx, b, nc)
	if err != nil {
		return nil, err
	}
	people := raw
	if domain.CanTachBach(b.LoaiBuoc) {
		people = domain.LocTachBach(raw, nc.NguoiTrinhID)
	} else {
		people = domain.LocTachBach(raw, -1) // chỉ gộp trùng
	}
	if len(people) == 0 && b.NguoiDuPhongID != nil {
		people = []int64{*b.NguoiDuPhongID}
	}
	if len(people) == 0 {
		return nil, errs.Moi("KHONG_PHAN_GIAI_NGUOI", 409, "Không phân giải được người xử lý cho bước "+b.Ten)
	}
	return people, nil
}

// ------------------------- CẤU HÌNH ĐỊNH NGHĨA -------------------------

// TaoDinhNghia tạo một định nghĩa quy trình (DRAFT, phiên bản 1 do repo quản).
func (s *Service) TaoDinhNghia(ctx context.Context, ma, ten, trinhLaiTu string) (int64, error) {
	if trinhLaiTu == "" {
		trinhLaiTu = domain.TrinhLaiReturnedStep
	}
	if trinhLaiTu != domain.TrinhLaiReturnedStep && trinhLaiTu != domain.TrinhLaiStart {
		return 0, errs.DuLieuSai("trinhLaiTu không hợp lệ")
	}
	return s.repo.TaoDinhNghia(ctx, ma, ten, trinhLaiTu)
}

// ThemBuoc thêm một bước vào định nghĩa (DRAFT).
func (s *Service) ThemBuoc(ctx context.Context, b domain.Buoc) (int64, error) {
	if b.LoaiBuoc != domain.BuocCheck && b.LoaiBuoc != domain.BuocApprove {
		return 0, errs.DuLieuSai("loại bước không hợp lệ")
	}
	if b.CheDo != domain.CheDoAny && b.CheDo != domain.CheDoAll {
		return 0, errs.DuLieuSai("chế độ không hợp lệ")
	}
	if b.HanNgay <= 0 {
		return 0, errs.DuLieuSai("hạn ngày phải > 0")
	}
	if err := s.guardDraft(ctx, b.QuyTrinhID); err != nil {
		return 0, err
	}
	return s.repo.TaoBuoc(ctx, b)
}

// ThemChuyenTiep thêm một tuyến chuyển bước.
func (s *Service) ThemChuyenTiep(ctx context.Context, ct domain.ChuyenTiep) (int64, error) {
	if ct.KetQua != domain.BuocPass && ct.KetQua != domain.BuocReturn {
		return 0, errs.DuLieuSai("kết quả tuyến phải là PASS/RETURN")
	}
	if err := s.guardDraft(ctx, ct.QuyTrinhID); err != nil {
		return 0, err
	}
	return s.repo.TaoChuyenTiep(ctx, ct)
}

// KichHoat đặt một định nghĩa thành ACTIVE (version pinning: chỉ 1 ACTIVE/mã).
func (s *Service) KichHoat(ctx context.Context, id int64) error {
	return s.repo.KichHoat(ctx, id)
}

// ------------------------- THỰC THI -------------------------

// KiemTraDieuKienTrinh (II.1.01) trả nil nếu đủ điều kiện trình (có quy trình + trạng thái hợp lệ).
func (s *Service) KiemTraDieuKienTrinh(ctx context.Context, boHoSoID int64) error {
	bo, err := s.repo.ThongTinBo(ctx, boHoSoID)
	if err != nil {
		return err
	}
	if bo == nil {
		return errs.KhongTimThay("Không tìm thấy bộ hồ sơ")
	}
	if bo.TrangThai != domain.QTTrangThaiDraft && bo.TrangThai != domain.QTTrangThaiReturned {
		return errs.Moi("TRANG_THAI_SAI", 409, "Chỉ trình bộ ở trạng thái DRAFT/RETURNED")
	}
	if _, err := s.repo.QuyTrinhApDung(ctx, boHoSoID); err != nil {
		return err
	}
	return nil
}

// Trinh (II.1.02) khởi tạo thể hiện quy trình cho bộ hồ sơ: GHIM phiên bản ACTIVE, phân
// giải người bước đầu động, sinh nhiệm vụ. laLai=true cho trình lại (II.1.03).
func (s *Service) Trinh(ctx context.Context, boHoSoID int64, mucDich string, phienBanIDs []int64, nguoiTrinhID int64, ip, tenDangNhap string) (int64, error) {
	bo, err := s.repo.ThongTinBo(ctx, boHoSoID)
	if err != nil {
		return 0, err
	}
	if bo == nil {
		return 0, errs.KhongTimThay("Không tìm thấy bộ hồ sơ")
	}
	if bo.TrangThai != domain.QTTrangThaiDraft && bo.TrangThai != domain.QTTrangThaiReturned {
		return 0, errs.Moi("TRANG_THAI_SAI", 409, "Chỉ trình bộ ở trạng thái DRAFT/RETURNED")
	}
	dn, err := s.repo.QuyTrinhApDung(ctx, boHoSoID)
	if err != nil {
		return 0, err
	}
	if dn == nil {
		return 0, errs.Moi("THIEU_QUY_TRINH", 409, "Bộ hồ sơ/dự án chưa gán quy trình ACTIVE")
	}
	buoc, err := s.repo.BuocCua(ctx, dn.ID)
	if err != nil {
		return 0, err
	}
	cts, err := s.repo.ChuyenTiepCua(ctx, dn.ID)
	if err != nil {
		return 0, err
	}
	denID, _, tim := domain.BuocKeTiep(cts, nil, domain.BuocPass)
	if !tim || denID == nil {
		return 0, errs.Moi("QUY_TRINH_RONG", 409, "Quy trình không có bước bắt đầu")
	}
	buocDau, ok := timBuoc(buoc, *denID)
	if !ok {
		return 0, errs.Moi("QUY_TRINH_LOI", 409, "Bước bắt đầu không tồn tại")
	}
	nc := NguCanh{DuAnID: bo.DuAnID, DuAnDonViID: bo.DuAnDonViID, NguoiTrinhID: nguoiTrinhID}
	assignees, err := s.nguoiThucHien(ctx, buocDau, nc)
	if err != nil {
		return 0, err
	}
	theHienID, err := s.repo.KhoiTao(ctx, KhoiTaoParams{
		BoHoSoID: boHoSoID, QuyTrinhID: dn.ID, Vong: bo.SoVongHienCo + 1,
		MucDich: mucDich, NguoiTrinhID: nguoiTrinhID, BuocDau: buocDau,
		Assignees: assignees, PhienBanIDs: phienBanIDs, IP: ip, TenDangNhap: tenDangNhap,
	})
	if err != nil {
		return 0, err
	}
	s.baoNhieu(ctx, assignees, "Có việc mới", "Bạn có nhiệm vụ xử lý bộ hồ sơ")
	return theHienID, nil
}

// KetLuan (II.3.02/II.3.03) kết luận một nhiệm vụ: PASS/PASS_NOTE/RETURN. Kiểm quyền bước ở
// handler (PERM + chủ sở hữu). Điều khiển máy trạng thái trong giao dịch repo; phân giải
// người bước kế qua OrgResolver khi cần.
func (s *Service) KetLuan(ctx context.Context, p KetLuanParams, ct *ChiTietNhiemVu) (KetLuanKetQua, error) {
	if !domain.KetLuanHopLe(p.KetLuan) {
		return KetLuanKetQua{}, errs.DuLieuSai("kết luận phải PASS/PASS_NOTE/RETURN")
	}
	nc := NguCanh{DuAnID: ct.DuAnID, DuAnDonViID: ct.DuAnDonViID, NguoiTrinhID: ct.NguoiTrinhID}
	nt := ct.NguoiTrinhID
	kq, err := s.repo.KetLuan(ctx, p, &nt, func(ctx context.Context, b domain.Buoc) ([]int64, error) {
		return s.nguoiThucHien(ctx, b, nc)
	})
	if err != nil {
		return kq, err
	}
	switch kq.Loai {
	case KQReturned:
		s.baoNhieu(ctx, kq.NguoiCanBao, "Hồ sơ bị trả lại", "Bộ hồ sơ của bạn bị trả lại để chỉnh sửa")
	case KQAdvanced:
		s.baoNhieu(ctx, kq.NguoiCanBao, "Có việc mới", "Bạn có nhiệm vụ xử lý bộ hồ sơ")
	}
	return kq, nil
}

// MoNhiemVu (II.3.01) trả chi tiết nhiệm vụ để kiểm quyền + hiển thị.
func (s *Service) MoNhiemVu(ctx context.Context, nhiemVuID int64) (*ChiTietNhiemVu, error) {
	ct, err := s.repo.ChiTietNhiemVu(ctx, nhiemVuID)
	if err != nil {
		return nil, err
	}
	if ct == nil {
		return nil, errs.KhongTimThay("Không tìm thấy nhiệm vụ")
	}
	return ct, nil
}

// ------------------------- UỶ QUYỀN -------------------------

func (s *Service) TaoUyQuyen(ctx context.Context, tuNguoi, denNguoi int64, tuNgay, denNgay, lyDo string) (int64, error) {
	if tuNguoi == denNguoi {
		return 0, errs.DuLieuSai("không thể uỷ quyền cho chính mình")
	}
	return s.repo.TaoUyQuyen(ctx, tuNguoi, denNguoi, tuNgay, denNgay, lyDo)
}

func (s *Service) HuyUyQuyen(ctx context.Context, id, tuNguoi int64) error {
	return s.repo.HuyUyQuyen(ctx, id, tuNguoi)
}

func (s *Service) ChuyenNguoiXuLy(ctx context.Context, nhiemVuID, nguoiMoi, boi int64) error {
	return s.repo.ChuyenNguoiXuLy(ctx, nhiemVuID, nguoiMoi, boi)
}

// ViecCuaToi (II.2.01) tra cứu nhiệm vụ của người dùng qua lưới (where/order do grid dựng).
func (s *Service) TraCuuNhiemVu(ctx context.Context, where, order string, args []any, limit, offset int) ([]map[string]any, int, error) {
	return s.repo.TraCuuNhiemVu(ctx, where, order, args, limit, offset)
}

// BoTrongPhamVi kiểm bộ hồ sơ nằm trong mảnh phạm vi (chống IDOR) — uỷ cho repo.
func (s *Service) BoTrongPhamVi(ctx context.Context, boHoSoID int64, sql string, args []any) (bool, error) {
	return s.repo.BoTrongPhamVi(ctx, boHoSoID, sql, args)
}

func (s *Service) baoNhieu(ctx context.Context, ids []int64, td, nd string) {
	if s.tb == nil {
		return
	}
	for _, id := range ids {
		_ = s.tb.Gui(ctx, id, td, nd, "")
	}
}

func timBuoc(bs []domain.Buoc, id int64) (domain.Buoc, bool) {
	for _, b := range bs {
		if b.ID == id {
			return b, true
		}
	}
	return domain.Buoc{}, false
}
