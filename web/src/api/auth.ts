// Lớp gọi API xác thực/2FA — khớp handler backend (auth_handler.go).
import { api } from './client';
import { EP } from './endpoints';
import type {
  KetQuaDangNhap,
  DanhTinhPhien,
  GhiDanhTOTP,
  XacNhanGhiDanh,
  YeuTo2YT,
  PhuongThuc2YT,
} from './types';

/** Bước 1: đăng nhập nội bộ. */
export function dangNhap(tenDangNhap: string, matKhau: string): Promise<KetQuaDangNhap> {
  return api.post<KetQuaDangNhap>(EP.dangNhap, { tenDangNhap, matKhau }, { boQua401: true });
}

/** OTP đối tác — yêu cầu phát mã. */
export function yeuCauOTP(tenDangNhap: string): Promise<void> {
  return api.post<void>(EP.otpYeuCau, { tenDangNhap }, { boQua401: true });
}

/** OTP đối tác — xác thực mã, mở phiên. */
export function xacThucOTP(tenDangNhap: string, code: string): Promise<KetQuaDangNhap> {
  return api.post<KetQuaDangNhap>(EP.otpXacThuc, { tenDangNhap, code }, { boQua401: true });
}

/** Bước 2: xác minh yếu tố thứ hai (TOTP/RECOVERY), mở phiên. */
export function xacMinh2YT(
  thachThuc: string,
  phuongThuc: PhuongThuc2YT,
  code: string,
): Promise<KetQuaDangNhap> {
  return api.post<KetQuaDangNhap>(
    EP.xacMinh2yt,
    { thachThuc, phuongThuc, code },
    { boQua401: true },
  );
}

/** Bắt đầu ghi danh TOTP (trong luồng GHI_DANH_2YT dùng thách thức; trong phiên thì không). */
export function batDauGhiDanhTOTP(opts: {
  thachThuc?: string;
  nhan?: string;
}): Promise<GhiDanhTOTP> {
  return api.post<GhiDanhTOTP>(
    EP.ghiDanh2yt,
    { phuongThuc: 'TOTP', thachThuc: opts.thachThuc ?? '', nhan: opts.nhan ?? null },
    { boQua401: true },
  );
}

/** Xác nhận ghi danh TOTP → nhận mã khôi phục; nếu trong luồng GHI_DANH thì mở phiên. */
export function xacNhanGhiDanhTOTP(opts: {
  yeuToId: number;
  code: string;
  thachThuc?: string;
}): Promise<XacNhanGhiDanh> {
  return api.post<XacNhanGhiDanh>(
    EP.ghiDanh2ytXacNhan,
    { yeuToId: opts.yeuToId, code: opts.code, thachThuc: opts.thachThuc ?? '' },
    { boQua401: true },
  );
}

/** Danh tính phiên hiện tại + CSRF token + tập quyền. */
export function phienHienTai(): Promise<DanhTinhPhien> {
  return api.get<DanhTinhPhien>(EP.phienHienTai, { boQua401: true });
}

/** Đổi mật khẩu của chính mình. */
export function doiMatKhau(matKhauCu: string, matKhauMoi: string): Promise<void> {
  return api.post<void>(EP.doiMatKhau, { matKhauCu, matKhauMoi });
}

/** Quên mật khẩu (luôn 202, không tiết lộ tồn tại tài khoản). */
export function quenMatKhau(tenDangNhap: string): Promise<void> {
  return api.post<void>(EP.quenMatKhau, { tenDangNhap }, { boQua401: true });
}

/** Đăng xuất phiên hiện tại. */
export function dangXuat(): Promise<void> {
  return api.post<void>(EP.dangXuat);
}

/** Liệt kê yếu tố thứ hai đã ghi danh của chính mình. */
export function lietKe2YT(): Promise<YeuTo2YT[]> {
  return api.get<YeuTo2YT[]>(EP.lietKe2yt);
}
