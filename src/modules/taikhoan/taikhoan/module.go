// Package taikhoan là GÓI API CÔNG KHAI của module tài khoản/xác thực/2FA (SD-02 §3):
// phơi Module lắp sẵn, cổng khai báo quyền, middleware PHIÊN THẬT + CSRF, và API truy
// vấn người dùng cho module khác.
package taikhoan

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/taikhoan/internal/application"
	"edms/src/modules/taikhoan/internal/infrastructure"
	"edms/src/modules/taikhoan/internal/presentation"
	"edms/src/platform/baomat"
)

// CauHinh gom cấu hình HTTP/bảo mật của module (nạp từ môi trường ở bootstrap).
type CauHinh struct {
	LaDev          bool
	CookieSecure   bool   // __Host- yêu cầu Secure=true; chỉ hạ khi thử nghiệm cục bộ
	HeaderInternet string // header do RP-01 đặt → suy quaInternet (không nhận từ client)
	PhatHanh       string // issuer hiển thị trên app xác thực TOTP
}

// Module lắp ráp nội bộ module tài khoản và phơi cổng công khai.
type Module struct {
	auth    *application.AuthService
	twoFA   *application.TwoFactorService
	session *application.SessionManager
	admin   *application.UserAdmin
	ndRepo  *infrastructure.NguoiDungRepo
	params  *infrastructure.ParamStore
	khoa    *baomat.Khoa
	cfg     CauHinh
}

// Moi lắp ráp module tài khoản (constructor injection — DEV-01 §3).
func Moi(pool *pgxpool.Pool, khoa *baomat.Khoa, cfg CauHinh) *Module {
	if cfg.PhatHanh == "" {
		cfg.PhatHanh = "EDMS"
	}
	ndRepo := infrastructure.NewNguoiDungRepo(pool)
	otpRepo := infrastructure.NewOTPRepo(pool)
	yeuToRepo := infrastructure.NewYeuToRepo(pool)
	phienRepo := infrastructure.NewPhienRepo(pool)
	nhomRepo := infrastructure.NewNhomRepo(pool)
	thachThucRepo := infrastructure.NewThachThucRepo(pool)
	params := infrastructure.NewParamStore(pool)
	kiem := infrastructure.NewKiemToan(pool)

	session := application.NewSession(phienRepo, ndRepo, params, khoa)
	twoFA := application.NewTwoFactor(yeuToRepo, ndRepo, params, khoa, cfg.PhatHanh)
	auth := application.NewAuth(ndRepo, otpRepo, thachThucRepo, twoFA, session, params, kiem, khoa)
	admin := application.NewUserAdmin(ndRepo, nhomRepo, session)

	return &Module{auth: auth, twoFA: twoFA, session: session, admin: admin,
		ndRepo: ndRepo, params: params, khoa: khoa, cfg: cfg}
}

// ThamSoDoc phơi bộ đọc tham số (dùng chung cho module hethong nếu cần).
func (m *Module) ThamSoDoc() application.ThamSoDoc { return m.params }

// QuyenCuaModule khai báo quyền của module (REQ-09) — thoả phanquyen.KhaiBaoQuyen.
// Sở hữu phân hệ VII.1 (tài khoản), VII.2 (nhóm), VIII.1/VIII.2 (tự phục vụ).
func (m *Module) QuyenCuaModule() []phanquyen.MoTaQuyen {
	q := func(ma, phanHe, nhom, tt, mo string) phanquyen.MoTaQuyen {
		return phanquyen.MoTaQuyen{Ma: ma, PhanHe: phanHe, Nhom: nhom, ThaoTac: tt, MoTa: mo, Module: "taikhoan"}
	}
	return []phanquyen.MoTaQuyen{
		q("PERM.VII.1.VIEW", "VII", "VII.1", "VIEW", "Tài khoản người dùng — Xem / Tra cứu"),
		q("PERM.VII.1.CREATE", "VII", "VII.1", "CREATE", "Tài khoản người dùng — Thêm / Tạo mới"),
		q("PERM.VII.1.UPDATE", "VII", "VII.1", "UPDATE", "Tài khoản người dùng — Sửa / Cập nhật"),
		q("PERM.VII.1.TOGGLE_ACCOUNT", "VII", "VII.1", "TOGGLE_ACCOUNT", "Tài khoản người dùng — Kích hoạt / Vô hiệu hoá"),
		q("PERM.VII.1.RESET_PWD", "VII", "VII.1", "RESET_PWD", "Tài khoản người dùng — Đặt lại mật khẩu / Mở khoá"),
		q("PERM.VII.1.IMPORT_EXCEL", "VII", "VII.1", "IMPORT_EXCEL", "Tài khoản người dùng — Nhập Excel"),
		q("PERM.VII.1.EXPORT_EXCEL", "VII", "VII.1", "EXPORT_EXCEL", "Tài khoản người dùng — Xuất Excel"),
		q("PERM.VII.2.VIEW", "VII", "VII.2", "VIEW", "Nhóm người dùng — Xem / Tra cứu"),
		q("PERM.VII.2.CREATE", "VII", "VII.2", "CREATE", "Nhóm người dùng — Thêm / Tạo mới"),
		q("PERM.VII.2.UPDATE", "VII", "VII.2", "UPDATE", "Nhóm người dùng — Sửa / Cập nhật"),
		q("PERM.VII.2.TOGGLE_ACTIVE", "VII", "VII.2", "TOGGLE_ACTIVE", "Nhóm người dùng — Kích hoạt / Ngừng"),
		q("PERM.VII.2.DELETE", "VII", "VII.2", "DELETE", "Nhóm người dùng — Xoá / Gỡ"),
		q("PERM.VII.2.IMPORT_EXCEL", "VII", "VII.2", "IMPORT_EXCEL", "Nhóm người dùng — Nhập Excel"),
		q("PERM.VII.2.EXPORT_EXCEL", "VII", "VII.2", "EXPORT_EXCEL", "Nhóm người dùng — Xuất Excel"),
		q("PERM.VIII.1.SELF", "VIII", "VIII.1", "SELF", "Đăng nhập và phiên làm việc — Tự phục vụ"),
		q("PERM.VIII.2.VIEW", "VIII", "VIII.2", "VIEW", "Thông tin cá nhân và thông báo — Xem / Tra cứu"),
		q("PERM.VIII.2.UPDATE", "VIII", "VIII.2", "UPDATE", "Thông tin cá nhân và thông báo — Sửa / Cập nhật"),
		q("PERM.VIII.2.SELF", "VIII", "VIII.2", "SELF", "Thông tin cá nhân và thông báo — Tự phục vụ"),
		q("PERM.VIII.2.DELETE", "VIII", "VIII.2", "DELETE", "Thông tin cá nhân và thông báo — Xoá / Gỡ"),
	}
}

// DangKyHTTP đăng ký endpoint của module vào mux (lắp tay ở bootstrap).
func (m *Module) DangKyHTTP(mux *http.ServeMux, pdp phanquyen.PDP) {
	h := presentation.New(m.auth, m.twoFA, m.session, m.admin, pdp, m.khoa,
		m.cfg.LaDev, m.cfg.CookieSecure, m.cfg.HeaderInternet)

	// Xác thực & phiên (không cần đăng nhập trước; CSRF middleware bỏ qua khi chưa có phiên).
	mux.HandleFunc("POST /auth/dang-nhap", h.DangNhap)
	mux.HandleFunc("POST /auth/otp/yeu-cau", h.OTPYeuCau)
	mux.HandleFunc("POST /auth/otp/xac-thuc", h.OTPXacThuc)
	mux.HandleFunc("POST /xac-thuc/2yt/xac-minh", h.XacMinh2YT)
	mux.HandleFunc("POST /xac-thuc/2yt/ghi-danh", h.GhiDanh2YT)
	mux.HandleFunc("POST /xac-thuc/2yt/ghi-danh/xac-nhan", h.XacNhanGhiDanh2YT)
	mux.HandleFunc("GET /xac-thuc/2yt", h.LietKe2YT)
	mux.HandleFunc("DELETE /xac-thuc/2yt/{id}", h.ThuHoi2YT)
	mux.HandleFunc("POST /auth/dang-xuat", h.DangXuat)
	mux.HandleFunc("GET /auth/phien-hien-tai", h.PhienHienTai)
	mux.HandleFunc("POST /auth/doi-mat-khau", h.DoiMatKhau)
	mux.HandleFunc("POST /auth/quen-mat-khau", h.QuenMatKhau)

	// Người dùng (VII.1).
	mux.HandleFunc("POST /nguoi-dung/tra-cuu", h.TraCuuNguoiDung)
	mux.HandleFunc("POST /nguoi-dung/xuat", h.XuatNguoiDung)
	mux.HandleFunc("POST /nguoi-dung", h.TaoNguoiDung)
	mux.HandleFunc("GET /nguoi-dung/{id}", h.XemNguoiDung)
	mux.HandleFunc("PUT /nguoi-dung/{id}", h.CapNhatNguoiDung)
	mux.HandleFunc("POST /nguoi-dung/{id}/khoa-mo", h.KhoaMoNguoiDung)
	mux.HandleFunc("POST /nguoi-dung/{id}/dat-lai-mat-khau", h.DatLaiMatKhauNguoiDung)
	mux.HandleFunc("POST /nguoi-dung/{id}/dong-phien", h.DongPhienNguoiDung)

	// Nhóm người dùng (VII.2).
	mux.HandleFunc("POST /nhom/tra-cuu", h.TraCuuNhom)
	mux.HandleFunc("POST /nhom", h.TaoNhom)
	mux.HandleFunc("PUT /nhom/{id}", h.SuaNhom)
	mux.HandleFunc("DELETE /nhom/{id}", h.XoaNhom)
	mux.HandleFunc("POST /nhom/{id}/thanh-vien", h.ThemThanhVien)
	mux.HandleFunc("DELETE /nhom/{id}/thanh-vien", h.GoThanhVien)

	// Phiên đăng nhập đang hoạt động (VII.5.19) — cần SessionManager của module này.
	mux.HandleFunc("GET /phien-dang-nhap", h.PhienDangNhap)
}
