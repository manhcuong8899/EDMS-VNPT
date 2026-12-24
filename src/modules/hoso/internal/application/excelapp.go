package application

import (
	"context"

	"edms/src/modules/hoso/internal/domain"
	"edms/src/shared/errs"
	"edms/src/shared/excel"
)

// TranDongNhap là trần số dòng một lần nhập (chống DoS; tệp quá lớn đã chặn ở secmw size).
const TranDongNhap = 5000

// ---- Thành viên dự án (I.2) ----

// ThanhVienRow là một dòng thành viên dự án (phục vụ xuất Excel).
type ThanhVienRow struct {
	DuAnID      int64
	NguoiDungID int64
	TenDangNhap string
	HoTen       string
	VaiTroMa    string
	VaiTroTen   string
}

// ThanhVienRepo là cổng dữ liệu thành viên dự án (thanh_vien_du_an + tra cứu khoá ngoại).
type ThanhVienRepo interface {
	// NguoiDungIDTheoTen phân giải tên đăng nhập → id (coMat=false nếu không tồn tại).
	NguoiDungIDTheoTen(ctx context.Context, tenDangNhap string) (id int64, coMat bool, err error)
	// VaiTroDuAnIDTheoMa phân giải mã vai trò dự án → id.
	VaiTroDuAnIDTheoMa(ctx context.Context, ma string) (id int64, coMat bool, err error)
	// ThemNhieu chèn nhiều dòng thành viên trong MỘT giao dịch (all-or-nothing); trùng khoá bỏ qua.
	ThemNhieu(ctx context.Context, duAnID int64, rows []ThanhVienGhi) (int, error)
	// LietKe trả thành viên của dự án (xuất Excel), đã kèm họ tên + tên vai trò.
	LietKe(ctx context.Context, duAnID int64) ([]ThanhVienRow, error)
}

// ThanhVienGhi là dữ liệu GHI một dòng thành viên (đã phân giải khoá ngoại).
type ThanhVienGhi struct {
	NguoiDungID  int64
	VaiTroDuAnID int64
}

// DongThanhVienNhap là một dòng nhập thành viên đã map cột từ Excel.
type DongThanhVienNhap struct {
	SoDong      int
	TenDangNhap string
	VaiTroMa    string
}

// KetQuaNhap là kết quả dry-run / ghi thật của một lần nhập Excel.
type KetQuaNhap struct {
	TongDong int             `json:"tongDong"`
	HopLe    int             `json:"hopLe"`
	DaGhi    int             `json:"daGhi"`
	DryRun   bool            `json:"dryRun"`
	Loi      []excel.LoiDong `json:"loi"`
}

// NhapThanhVien kiểm hợp lệ TỪNG DÒNG (bắt buộc, khoá ngoại tồn tại) rồi:
//   - dryRun=true: CHỈ trả báo cáo (không ghi).
//   - dryRun=false và KHÔNG có lỗi: ghi all-or-nothing trong một giao dịch.
//   - có lỗi: KHÔNG ghi gì, trả danh sách lỗi theo dòng/cột.
//
// Caller (presentation) ĐÃ kiểm quyền IMPORT + phạm vi dự án đích trước khi gọi.
func (s *Service) NhapThanhVien(ctx context.Context, tv ThanhVienRepo, duAnID int64, rows []DongThanhVienNhap, dryRun bool) (*KetQuaNhap, error) {
	if len(rows) > TranDongNhap {
		return nil, errs.DuLieuSai("Số dòng vượt trần cho phép")
	}
	kq := &KetQuaNhap{TongDong: len(rows), DryRun: dryRun, Loi: []excel.LoiDong{}}
	var bo excel.BoLoi
	var hopLe []ThanhVienGhi

	// Bộ nhớ đệm phân giải khoá ngoại (giảm truy vấn lặp).
	nguoiCache := map[string]int64{}
	vaiTroCache := map[string]int64{}

	for _, d := range rows {
		coLoiDong := false
		// Bắt buộc.
		if d.TenDangNhap == "" {
			bo.Them(d.SoDong, "tenDangNhap", "bắt buộc")
			coLoiDong = true
		}
		if d.VaiTroMa == "" {
			bo.Them(d.SoDong, "vaiTroDuAn", "bắt buộc")
			coLoiDong = true
		}
		if coLoiDong {
			continue
		}
		// Khoá ngoại: tên đăng nhập tồn tại.
		ndID, ok := nguoiCache[d.TenDangNhap]
		if !ok {
			id, coMat, err := tv.NguoiDungIDTheoTen(ctx, d.TenDangNhap)
			if err != nil {
				return nil, err
			}
			if !coMat {
				bo.Them(d.SoDong, "tenDangNhap", "tài khoản không tồn tại")
				continue
			}
			ndID = id
			nguoiCache[d.TenDangNhap] = id
		}
		// Khoá ngoại: mã vai trò dự án tồn tại.
		vtID, ok := vaiTroCache[d.VaiTroMa]
		if !ok {
			id, coMat, err := tv.VaiTroDuAnIDTheoMa(ctx, d.VaiTroMa)
			if err != nil {
				return nil, err
			}
			if !coMat {
				bo.Them(d.SoDong, "vaiTroDuAn", "mã vai trò dự án không tồn tại")
				continue
			}
			vtID = id
			vaiTroCache[d.VaiTroMa] = id
		}
		hopLe = append(hopLe, ThanhVienGhi{NguoiDungID: ndID, VaiTroDuAnID: vtID})
	}

	kq.HopLe = len(hopLe)
	kq.Loi = bo.DanhSach()

	if dryRun {
		return kq, nil
	}
	if bo.Co() {
		// All-or-nothing: còn lỗi → KHÔNG ghi.
		return kq, nil
	}
	n, err := tv.ThemNhieu(ctx, duAnID, hopLe)
	if err != nil {
		return nil, err
	}
	kq.DaGhi = n
	return kq, nil
}

// XuatThanhVien trả danh sách thành viên của dự án (xuất Excel). Caller đã kiểm quyền + phạm vi.
func (s *Service) XuatThanhVien(ctx context.Context, tv ThanhVienRepo, duAnID int64) ([]ThanhVienRow, error) {
	return tv.LietKe(ctx, duAnID)
}

// ---- Xuất danh sách (tài liệu/bộ hồ sơ/dự án) áp bộ lọc lưới + phạm vi ----
// Dùng lại TraCuu* với trần lớn (export cap). Caller dựng where/order/args từ grid + DataScopeFilter.

// ---- Nhập tài liệu (metadata) (I.6) ----

// DongTaiLieuNhap là một dòng nhập tài liệu đã map cột từ Excel.
type DongTaiLieuNhap struct {
	SoDong   int
	BoHoSoID string
	Ma       string
	Ten      string
	Loai     string
}

// NhapTaiLieu kiểm hợp lệ từng dòng (bắt buộc, kiểu số của boHoSoId, bộ hồ sơ tồn tại +
// TRONG PHẠM VI qua kiemBoHoSo), rồi dry-run hoặc ghi all-or-nothing.
// kiemBoHoSo trả (true) khi bộ hồ sơ tồn tại và nằm trong phạm vi người dùng.
func (s *Service) NhapTaiLieu(ctx context.Context, rows []DongTaiLieuNhap, uid int64, dryRun bool,
	kiemBoHoSo func(ctx context.Context, boHoSoID int64) (bool, error)) (*KetQuaNhap, error) {
	if len(rows) > TranDongNhap {
		return nil, errs.DuLieuSai("Số dòng vượt trần cho phép")
	}
	kq := &KetQuaNhap{TongDong: len(rows), DryRun: dryRun, Loi: []excel.LoiDong{}}
	var bo excel.BoLoi
	var hopLe []DuLieuTL
	scopeCache := map[int64]bool{}

	for _, d := range rows {
		loiDong := false
		bhsID, coMat, err := excel.ParseSo(d.BoHoSoID)
		if err != nil {
			bo.Them(d.SoDong, "boHoSoId", "không phải số nguyên hợp lệ")
			loiDong = true
		} else if !coMat {
			bo.Them(d.SoDong, "boHoSoId", "bắt buộc")
			loiDong = true
		}
		if d.Ma == "" {
			bo.Them(d.SoDong, "ma", "bắt buộc")
			loiDong = true
		}
		if d.Ten == "" {
			bo.Them(d.SoDong, "ten", "bắt buộc")
			loiDong = true
		}
		if d.Loai == "" {
			bo.Them(d.SoDong, "loaiTaiLieu", "bắt buộc")
			loiDong = true
		}
		if loiDong {
			continue
		}
		// Bộ hồ sơ tồn tại + trong phạm vi.
		trong, ok := scopeCache[bhsID]
		if !ok {
			t, err := kiemBoHoSo(ctx, bhsID)
			if err != nil {
				return nil, err
			}
			trong = t
			scopeCache[bhsID] = t
		}
		if !trong {
			bo.Them(d.SoDong, "boHoSoId", "bộ hồ sơ không tồn tại hoặc ngoài phạm vi")
			continue
		}
		hopLe = append(hopLe, DuLieuTL{BoHoSoID: bhsID, Ma: d.Ma, Ten: d.Ten, Loai: d.Loai})
	}

	kq.HopLe = len(hopLe)
	kq.Loi = bo.DanhSach()
	if dryRun || bo.Co() {
		return kq, nil
	}
	for _, g := range hopLe {
		if _, err := s.taiLieu.Tao(ctx, TaiLieuGhi{
			BoHoSoID: g.BoHoSoID, Ma: g.Ma, Ten: g.Ten, LoaiTaiLieu: g.Loai,
		}, uid); err != nil {
			return nil, err
		}
		kq.DaGhi++
	}
	return kq, nil
}

// DuLieuTL là một dòng tài liệu đã phân giải, sẵn sàng ghi.
type DuLieuTL struct {
	BoHoSoID int64
	Ma       string
	Ten      string
	Loai     string
}

// XuatTaiLieu trả tài liệu theo bộ lọc + phạm vi đã dựng (giới hạn trần xuất).
func (s *Service) XuatTaiLieu(ctx context.Context, where, order string, args []any) ([]domain.TaiLieu, error) {
	rows, _, err := s.taiLieu.TraCuu(ctx, where, order, args, excel.TranDongXuat, 0)
	return rows, err
}

// XuatBoHoSo trả bộ hồ sơ theo bộ lọc + phạm vi đã dựng.
func (s *Service) XuatBoHoSo(ctx context.Context, where, order string, args []any) ([]domain.BoHoSo, error) {
	rows, _, err := s.boHoSo.TraCuu(ctx, where, order, args, excel.TranDongXuat, 0)
	return rows, err
}

// XuatDuAn trả dự án theo bộ lọc + phạm vi đã dựng.
func (s *Service) XuatDuAn(ctx context.Context, where, order string, args []any) ([]domain.DuAn, error) {
	rows, _, err := s.duAn.TraCuu(ctx, where, order, args, excel.TranDongXuat, 0)
	return rows, err
}
