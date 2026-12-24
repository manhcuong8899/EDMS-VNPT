// Máy trạng thái luồng đăng nhập 2 bước/2FA (thuần — tách khỏi UI để kiểm thử nhánh).
// Dựa trên KetQuaDangNhap.trangThai của backend (domain.TrangThai*).
import type { KetQuaDangNhap, PhuongThuc2YT } from '../api/types';

export type BuocDangNhap =
  | { loai: 'NHAP_TAI_KHOAN' }
  | { loai: 'DA_XONG' } // phiên đã mở, tải danh tính
  | { loai: 'DOI_MAT_KHAU' } // phiên mở nhưng buộc đổi mật khẩu lần đầu
  | { loai: 'NHAP_OTP'; tenDangNhap: string } // OTP đối tác
  | { loai: 'XAC_MINH_2YT'; thachThuc: string; phuongThuc: PhuongThuc2YT[] }
  | { loai: 'GHI_DANH_2YT'; thachThuc: string };

/**
 * Suy bước kế tiếp từ kết quả đăng nhập. tenDangNhap cần cho nhánh OTP (API OTP nhận lại tên).
 */
export function buocTiepTheo(kq: KetQuaDangNhap, tenDangNhap: string): BuocDangNhap {
  switch (kq.trangThai) {
    case 'DA_DANG_NHAP':
      return { loai: 'DA_XONG' };
    case 'PHAI_DOI_MK':
      return { loai: 'DOI_MAT_KHAU' };
    case 'CAN_OTP':
      return { loai: 'NHAP_OTP', tenDangNhap };
    case 'CAN_2YT':
      return {
        loai: 'XAC_MINH_2YT',
        thachThuc: kq.thachThuc ?? '',
        phuongThuc: (kq.phuongThuc2yt && kq.phuongThuc2yt.length > 0
          ? kq.phuongThuc2yt
          : ['TOTP']) as PhuongThuc2YT[],
      };
    case 'GHI_DANH_2YT':
      return { loai: 'GHI_DANH_2YT', thachThuc: kq.thachThuc ?? '' };
    default:
      // Trạng thái lạ → quay về nhập tài khoản (an toàn, không giả định đã đăng nhập).
      return { loai: 'NHAP_TAI_KHOAN' };
  }
}

/** Phiên đã được mở ở bước này chưa (cookie __Host- đã đặt phía máy chủ). */
export function daMoPhien(kq: KetQuaDangNhap): boolean {
  return kq.trangThai === 'DA_DANG_NHAP' || kq.trangThai === 'PHAI_DOI_MK';
}
