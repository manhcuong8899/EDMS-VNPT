// Quy tắc hợp lệ phía client cho form người dùng — KHỚP validate tag của backend
// (nguoiDungGhiDTO: tenDangNhap required min=3 max=64; hoTen required max=128; email omitempty
// email max=128; loaiTk required oneof NOI_BO DOI_TAC). Kiểm phía client CHỈ để phản hồi nhanh;
// máy chủ vẫn là nguồn sự thật (Lớp 7 Input Validation).
import type { NguoiDungGhi } from '../../api/adminTypes';

const RE_EMAIL = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

/** Trả map { trường: thông điệp lỗi }. Rỗng = hợp lệ. */
export function xacThucNguoiDung(v: Partial<NguoiDungGhi>): Record<string, string> {
  const loi: Record<string, string> = {};
  const tdn = (v.tenDangNhap ?? '').trim();
  if (!tdn) loi.tenDangNhap = 'Vui lòng nhập tên đăng nhập';
  else if (tdn.length < 3) loi.tenDangNhap = 'Tối thiểu 3 ký tự';
  else if (tdn.length > 64) loi.tenDangNhap = 'Tối đa 64 ký tự';

  const ht = (v.hoTen ?? '').trim();
  if (!ht) loi.hoTen = 'Vui lòng nhập họ tên';
  else if (ht.length > 128) loi.hoTen = 'Tối đa 128 ký tự';

  const email = (v.email ?? '').trim();
  if (email) {
    if (email.length > 128) loi.email = 'Tối đa 128 ký tự';
    else if (!RE_EMAIL.test(email)) loi.email = 'Email không hợp lệ';
  }

  if (!v.loaiTk) loi.loaiTk = 'Vui lòng chọn loại tài khoản';
  else if (v.loaiTk !== 'NOI_BO' && v.loaiTk !== 'DOI_TAC')
    loi.loaiTk = 'Loại tài khoản không hợp lệ';

  return loi;
}

/** Có hợp lệ không. */
export function hopLeNguoiDung(v: Partial<NguoiDungGhi>): boolean {
  return Object.keys(xacThucNguoiDung(v)).length === 0;
}
