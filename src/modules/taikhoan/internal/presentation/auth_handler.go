package presentation

import (
	"encoding/json"
	"net/http"

	"edms/src/modules/phanquyen/phanquyen"
	"edms/src/modules/taikhoan/internal/application"
	"edms/src/modules/taikhoan/internal/domain"
	"edms/src/platform/baomat"
	"edms/src/platform/danhtinh"
	"edms/src/platform/httpx"
	"edms/src/shared/errs"
)

// Handler phục vụ các endpoint xác thực + quản trị tài khoản.
type Handler struct {
	auth    *application.AuthService
	twoFA   *application.TwoFactorService
	session *application.SessionManager
	admin   *application.UserAdmin
	pdp     phanquyen.PDP
	khoa    *baomat.Khoa

	laDev          bool
	cookieSecure   bool
	headerInternet string // header do RP-01 đặt → quaInternet (suy ở máy chủ)
}

// New tạo Handler.
func New(auth *application.AuthService, twoFA *application.TwoFactorService, session *application.SessionManager,
	admin *application.UserAdmin, pdp phanquyen.PDP, khoa *baomat.Khoa, laDev, cookieSecure bool, headerInternet string) *Handler {
	return &Handler{auth: auth, twoFA: twoFA, session: session, admin: admin, pdp: pdp, khoa: khoa,
		laDev: laDev, cookieSecure: cookieSecure, headerInternet: headerInternet}
}

func (h *Handler) quaInternet(r *http.Request) bool {
	return h.headerInternet != "" && r.Header.Get(h.headerInternet) != ""
}

func docJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	return json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(v) == nil
}

// DangNhap POST /auth/dang-nhap — bước 1 đăng nhập hai bước.
func (h *Handler) DangNhap(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		TenDangNhap string `json:"tenDangNhap"`
		MatKhau     string `json:"matKhau"`
	}
	if !docJSON(w, r, &yc) || yc.TenDangNhap == "" {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thiếu tên đăng nhập/mật khẩu"))
		return
	}
	kq, err := h.auth.DangNhap(r.Context(), yc.TenDangNhap, yc.MatKhau, h.quaInternet(r), r.UserAgent(), ipCua(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	h.traKetQua(w, kq)
}

// OTPYeuCau POST /auth/otp/yeu-cau — phát OTP cho tài khoản đối tác.
func (h *Handler) OTPYeuCau(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		TenDangNhap string `json:"tenDangNhap"`
	}
	_ = docJSON(w, r, &yc)
	code, err := h.auth.YeuCauOTP(r.Context(), yc.TenDangNhap)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	// Môi trường thật: gửi qua email (không trả mã). Chỉ dev mới phơi mã để thử.
	if h.laDev && code != "" {
		httpx.GhiJSON(w, http.StatusAccepted, map[string]string{"maOTP_dev": code})
		return
	}
	w.WriteHeader(http.StatusAccepted)
}

// OTPXacThuc POST /auth/otp/xac-thuc — xác thực OTP đối tác và mở phiên.
func (h *Handler) OTPXacThuc(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		TenDangNhap string `json:"tenDangNhap"`
		Code        string `json:"code"`
	}
	if !docJSON(w, r, &yc) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	kq, err := h.auth.XacThucOTP(r.Context(), yc.TenDangNhap, yc.Code, r.UserAgent(), ipCua(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	h.traKetQua(w, kq)
}

// XacMinh2YT POST /xac-thuc/2yt/xac-minh — bước 2: xác minh yếu tố thứ hai + mở phiên.
func (h *Handler) XacMinh2YT(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		ThachThuc  string `json:"thachThuc"`
		PhuongThuc string `json:"phuongThuc"`
		Code       string `json:"code"`
	}
	if !docJSON(w, r, &yc) || yc.ThachThuc == "" || yc.PhuongThuc == "" {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thiếu thách thức/phương thức"))
		return
	}
	kq, err := h.auth.XacMinh2YT(r.Context(), yc.ThachThuc, yc.PhuongThuc, yc.Code, r.UserAgent(), ipCua(r))
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	h.traKetQua(w, kq)
}

// GhiDanh2YT POST /xac-thuc/2yt/ghi-danh — bắt đầu ghi danh TOTP/passkey.
func (h *Handler) GhiDanh2YT(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		PhuongThuc string  `json:"phuongThuc"`
		Nhan       *string `json:"nhan"`
		ThachThuc  string  `json:"thachThuc"`
	}
	if !docJSON(w, r, &yc) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	uid, ten, ok := h.chuThe2YT(r, yc.ThachThuc)
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Cần phiên hoặc thách thức ghi danh"))
		return
	}
	switch yc.PhuongThuc {
	case domain.PT2YTTOTP:
		uri, yeuToID, err := h.twoFA.GhiDanhTOTP(r.Context(), uid, ten, yc.Nhan)
		if err != nil {
			httpx.GhiLoi(w, r, err)
			return
		}
		httpx.GhiJSON(w, http.StatusOK, map[string]any{"yeuToId": yeuToID, "otpauthUri": uri})
	case domain.PT2YTPasskey:
		// Khung WebAuthn — trả tuỳ chọn tạo thông tin xác thực (chưa hiện thực đầy đủ).
		httpx.GhiLoi(w, r, errs.Moi("PASSKEY_CHUA_HO_TRO", 501, "Ghi danh passkey/WebAuthn để lại (khung)"))
	default:
		httpx.GhiLoi(w, r, errs.DuLieuSai("phuongThuc phải là TOTP hoặc PASSKEY"))
	}
}

// XacNhanGhiDanh2YT POST /xac-thuc/2yt/ghi-danh/xac-nhan — kích hoạt + trả mã khôi phục.
func (h *Handler) XacNhanGhiDanh2YT(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		YeuToID   int64  `json:"yeuToId"`
		Code      string `json:"code"`
		ThachThuc string `json:"thachThuc"`
	}
	if !docJSON(w, r, &yc) || yc.YeuToID == 0 {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thiếu yeuToId"))
		return
	}
	uid, _, ok := h.chuThe2YT(r, yc.ThachThuc)
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Cần phiên hoặc thách thức ghi danh"))
		return
	}
	maKhoiPhuc, err := h.twoFA.XacNhanGhiDanhTOTP(r.Context(), uid, yc.YeuToID, yc.Code)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	// Nếu đang trong luồng GHI_DANH_2YT (có thách thức ghi danh, chưa có phiên) → mở phiên.
	if _, laPhien := danhtinh.Tu(r.Context()); !laPhien && yc.ThachThuc != "" {
		kq, err := h.auth.HoanTatGhiDanhBuoc2YT(r.Context(), yc.ThachThuc, r.UserAgent(), ipCua(r))
		if err != nil {
			httpx.GhiLoi(w, r, err)
			return
		}
		h.datPhien(w, kq.TokenPhien)
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"maKhoiPhuc": maKhoiPhuc})
}

// LietKe2YT GET /xac-thuc/2yt — liệt kê yếu tố thứ hai của chính mình.
func (h *Handler) LietKe2YT(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	pts, err := h.twoFA.DaGhiDanh(r.Context(), dt.NguoiDungID)
	if err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(pts))
	for _, p := range pts {
		out = append(out, map[string]any{
			"id": p.ID, "loai": p.Loai, "nhan": p.Nhan, "daKichHoat": p.DaKichHoat, "ghiDanhLuc": p.GhiDanhLuc,
		})
	}
	httpx.GhiJSON(w, http.StatusOK, out)
}

// ThuHoi2YT DELETE /xac-thuc/2yt/{id} — thu hồi một yếu tố của chính mình.
func (h *Handler) ThuHoi2YT(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	id, ok := idDuong(r)
	if !ok {
		httpx.GhiLoi(w, r, errs.DuLieuSai("id không hợp lệ"))
		return
	}
	if err := h.twoFA.ThuHoi(r.Context(), dt.NguoiDungID, id, h.quaInternet(r)); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DangXuat POST /auth/dang-xuat — đóng phiên hiện tại.
func (h *Handler) DangXuat(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(CookiePhien); err == nil {
		_ = h.session.DongPhien(r.Context(), c.Value)
	}
	xoaCookie(w, CookiePhien, h.cookieSecure)
	xoaCookie(w, CookieCSRF, h.cookieSecure)
	w.WriteHeader(http.StatusNoContent)
}

// PhienHienTai GET /auth/phien-hien-tai — danh tính + CSRF token.
func (h *Handler) PhienHienTai(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	c, err := r.Cookie(CookiePhien)
	if err != nil {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	csrf := h.session.CSRFToken(c.Value)
	datCookieCSRF(w, csrf, h.cookieSecure)
	nd, _ := h.admin.LayTheoID(r.Context(), dt.NguoiDungID)
	var ndDTO *nguoiDungDTO
	if nd != nil {
		d := toNguoiDungDTO(*nd)
		ndDTO = &d
	}
	httpx.GhiJSON(w, http.StatusOK, map[string]any{"nguoiDung": ndDTO, "csrfToken": csrf})
}

// DoiMatKhau POST /auth/doi-mat-khau — đổi mật khẩu của chính mình.
func (h *Handler) DoiMatKhau(w http.ResponseWriter, r *http.Request) {
	dt, ok := danhtinh.Tu(r.Context())
	if !ok {
		httpx.GhiLoi(w, r, errs.ChuaXacThuc("Chưa xác thực"))
		return
	}
	var yc struct {
		MatKhauCu  string `json:"matKhauCu"`
		MatKhauMoi string `json:"matKhauMoi"`
	}
	if !docJSON(w, r, &yc) {
		httpx.GhiLoi(w, r, errs.DuLieuSai("Thân yêu cầu không hợp lệ"))
		return
	}
	// Giữ phiên hiện tại, đóng mọi phiên khác sau đổi mật khẩu (L-2).
	tokenHienTai := ""
	if c, err := r.Cookie(CookiePhien); err == nil {
		tokenHienTai = c.Value
	}
	if err := h.auth.DoiMatKhau(r.Context(), dt.NguoiDungID, yc.MatKhauCu, yc.MatKhauMoi, tokenHienTai); err != nil {
		httpx.GhiLoi(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// QuenMatKhau POST /auth/quen-mat-khau — không tiết lộ tồn tại tài khoản (202 luôn).
func (h *Handler) QuenMatKhau(w http.ResponseWriter, r *http.Request) {
	var yc struct {
		TenDangNhap string `json:"tenDangNhap"`
	}
	_ = docJSON(w, r, &yc)
	// Đợt 1: khung — gửi liên kết đặt lại qua email để lại (SD-02 §3.5). Luôn trả 202.
	w.WriteHeader(http.StatusAccepted)
}

// --- phụ trợ ---

// chuThe2YT phân giải chủ thể cho endpoint ghi danh 2FA: ưu tiên PHIÊN; nếu chưa có phiên
// thì chấp nhận THÁCH THỨC GHI_DANH (luồng buộc ghi danh trước khi hoàn tất đăng nhập).
func (h *Handler) chuThe2YT(r *http.Request, thachThuc string) (uid int64, ten string, ok bool) {
	if dt, co := danhtinh.Tu(r.Context()); co {
		return dt.NguoiDungID, dt.TenDangNhap, true
	}
	if thachThuc == "" {
		return 0, "", false
	}
	id, muc, _, hopLe := application.MoThachThuc(h.khoa, thachThuc)
	if !hopLe || muc != application.MucThachThucGhiDanh {
		return 0, "", false
	}
	nd, err := h.admin.LayTheoID(r.Context(), id)
	if err != nil || nd == nil {
		return 0, "", false
	}
	return nd.ID, nd.TenDangNhap, true
}

func (h *Handler) traKetQua(w http.ResponseWriter, kq *application.KetQuaDangNhap) {
	if kq.TokenPhien != "" {
		h.datPhien(w, kq.TokenPhien)
	}
	httpx.GhiJSON(w, http.StatusOK, toKetQuaDTO(kq))
}

func (h *Handler) datPhien(w http.ResponseWriter, token string) {
	if token == "" {
		return
	}
	datCookiePhien(w, token, h.cookieSecure)
	datCookieCSRF(w, h.session.CSRFToken(token), h.cookieSecure)
}
