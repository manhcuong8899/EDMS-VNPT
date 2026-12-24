package application

import (
	"context"
	"strconv"

	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/baomat"
	"edms/src/shared/errs"
)

// NhomRepo — nhóm người dùng + thành viên (VII.2) và membership tổ chức (REQ-59).
type NhomRepo interface {
	TaoNhom(ctx context.Context, ma, ten string, active bool) (int64, error)
	SuaNhom(ctx context.Context, id int64, ma, ten string, active bool) error
	XoaNhom(ctx context.Context, id int64) error
	TraCuuNhom(ctx context.Context, where, order string, args []any, limit, offset int) ([]NhomRow, int, error)
	ThemThanhVien(ctx context.Context, nhomID int64, nguoiDungIDs []int64) error
	GoThanhVien(ctx context.Context, nhomID, nguoiDungID int64) error
}

// NhomRow là một dòng nhóm người dùng (lưới/chi tiết).
type NhomRow struct {
	ID     int64
	Ma     string
	Ten    string
	Active bool
}

// UserAdmin hiện thực quản trị vòng đời tài khoản + nhóm (VII.1/VII.2).
type UserAdmin struct {
	ndRepo   NguoiDungRepo
	nhomRepo NhomRepo
	session  *SessionManager
}

// NewUserAdmin tạo dịch vụ quản trị tài khoản.
func NewUserAdmin(ndRepo NguoiDungRepo, nhomRepo NhomRepo, session *SessionManager) *UserAdmin {
	return &UserAdmin{ndRepo: ndRepo, nhomRepo: nhomRepo, session: session}
}

// TaoTaiKhoan tạo tài khoản nội bộ/đối tác với mật khẩu TẠM ngẫu nhiên (phải đổi lần đầu).
// Trả id + mật khẩu tạm (hiển thị một lần cho admin cấp phát ngoài kênh an toàn).
func (u *UserAdmin) TaoTaiKhoan(ctx context.Context, g NguoiDungGhi) (int64, string, error) {
	if g.LoaiTk != domain.LoaiNoiBo && g.LoaiTk != domain.LoaiDoiTac {
		return 0, "", errs.DuLieuSai("loaiTk phải là NOI_BO hoặc DOI_TAC")
	}
	if g.TenDangNhap == "" || g.HoTen == "" {
		return 0, "", errs.DuLieuSai("tenDangNhap và hoTen bắt buộc")
	}
	if g.NgonNgu == "" {
		g.NgonNgu = "vi"
	}
	matKhauTam := sinhMatKhauTam()
	bam, err := domain.BamMatKhau(matKhauTam)
	if err != nil {
		return 0, "", err
	}
	id, err := u.ndRepo.Tao(ctx, g, bam, true)
	if err != nil {
		return 0, "", err
	}
	return id, matKhauTam, nil
}

// CapNhat sửa thông tin tài khoản.
func (u *UserAdmin) CapNhat(ctx context.Context, id int64, g NguoiDungGhi) error {
	return u.ndRepo.CapNhat(ctx, id, g)
}

// DatActive kích hoạt/vô hiệu hoá; vô hiệu hoá kèm ĐÓNG mọi phiên.
func (u *UserAdmin) DatActive(ctx context.Context, id int64, active bool) error {
	if err := u.ndRepo.DatActive(ctx, id, active); err != nil {
		return err
	}
	if !active {
		return u.session.DongTatCaPhien(ctx, id)
	}
	return nil
}

// DatLaiMatKhau đặt mật khẩu tạm mới, mở khoá, buộc đổi lần sau; đóng mọi phiên hiện có.
func (u *UserAdmin) DatLaiMatKhau(ctx context.Context, id int64) (string, error) {
	matKhauTam := sinhMatKhauTam()
	bam, err := domain.BamMatKhau(matKhauTam)
	if err != nil {
		return "", err
	}
	if err := u.ndRepo.DatMatKhau(ctx, id, bam, true, true); err != nil {
		return "", err
	}
	if err := u.session.DongTatCaPhien(ctx, id); err != nil {
		return "", err
	}
	return matKhauTam, nil
}

// TraCuu danh sách tài khoản (lưới, đã áp whitelist ở presentation).
func (u *UserAdmin) TraCuu(ctx context.Context, where, order string, args []any, limit, offset int) ([]domain.NguoiDung, int, error) {
	return u.ndRepo.TraCuu(ctx, where, order, args, limit, offset)
}

// LayTheoID chi tiết tài khoản.
func (u *UserAdmin) LayTheoID(ctx context.Context, id int64) (*domain.NguoiDung, error) {
	nd, err := u.ndRepo.TimTheoID(ctx, id)
	if err != nil {
		return nil, err
	}
	if nd == nil {
		return nil, errs.KhongTimThay("Không tìm thấy tài khoản")
	}
	return nd, nil
}

// DongTatCaPhien buộc kết thúc mọi phiên của tài khoản (VII.5.19).
func (u *UserAdmin) DongTatCaPhien(ctx context.Context, id int64) error {
	return u.session.DongTatCaPhien(ctx, id)
}

// --- Nhóm người dùng (VII.2) ---

func (u *UserAdmin) TaoNhom(ctx context.Context, ma, ten string, active bool) (int64, error) {
	if ma == "" || ten == "" {
		return 0, errs.DuLieuSai("ma và ten nhóm bắt buộc")
	}
	return u.nhomRepo.TaoNhom(ctx, ma, ten, active)
}
func (u *UserAdmin) SuaNhom(ctx context.Context, id int64, ma, ten string, active bool) error {
	return u.nhomRepo.SuaNhom(ctx, id, ma, ten, active)
}
func (u *UserAdmin) XoaNhom(ctx context.Context, id int64) error { return u.nhomRepo.XoaNhom(ctx, id) }
func (u *UserAdmin) TraCuuNhom(ctx context.Context, where, order string, args []any, limit, offset int) ([]NhomRow, int, error) {
	return u.nhomRepo.TraCuuNhom(ctx, where, order, args, limit, offset)
}
func (u *UserAdmin) ThemThanhVien(ctx context.Context, nhomID int64, ids []int64) error {
	return u.nhomRepo.ThemThanhVien(ctx, nhomID, ids)
}
func (u *UserAdmin) GoThanhVien(ctx context.Context, nhomID, nguoiDungID int64) error {
	return u.nhomRepo.GoThanhVien(ctx, nhomID, nguoiDungID)
}

func sinhMatKhauTam() string {
	// 18 ký tự an toàn từ CSPRNG bằng REJECTION SAMPLING (bỏ modulo bias — L-3).
	const bang = "ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnpqrstuvwxyz23456789"
	n := len(bang)
	gioiHan := 256 - (256 % n) // loại các byte ≥ gioiHan để phân phối đều
	out := make([]byte, 0, 18)
	for len(out) < 18 {
		b := baomat.NgauNhien(24) // dư để ít khi phải lấy thêm lần nữa
		for _, x := range b {
			if int(x) >= gioiHan {
				continue // loại bỏ → không thiên lệch
			}
			out = append(out, bang[int(x)%n])
			if len(out) == 18 {
				break
			}
		}
	}
	// bổ sung ký tự đặc biệt + chữ số để chắc chắn mạnh.
	return "Ed@" + string(out)
}

func itoa(n int) string     { return strconv.Itoa(n) }
func itoa64(n int64) string { return strconv.FormatInt(n, 10) }
