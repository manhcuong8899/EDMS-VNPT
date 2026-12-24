import { describe, it, expect } from 'vitest';
import { xacThucNguoiDung, hopLeNguoiDung } from './nguoiDungQuyTac';

describe('xacThucNguoiDung — kiểm hợp lệ form tạo người dùng (khớp tag backend)', () => {
  it('rỗng → báo thiếu tên đăng nhập, họ tên, loại tài khoản', () => {
    const loi = xacThucNguoiDung({});
    expect(loi.tenDangNhap).toBeTruthy();
    expect(loi.hoTen).toBeTruthy();
    expect(loi.loaiTk).toBeTruthy();
  });

  it('tên đăng nhập < 3 ký tự → lỗi min', () => {
    expect(xacThucNguoiDung({ tenDangNhap: 'ab' }).tenDangNhap).toBe('Tối thiểu 3 ký tự');
  });

  it('email sai định dạng → lỗi', () => {
    const loi = xacThucNguoiDung({
      tenDangNhap: 'abc',
      hoTen: 'Nguyễn A',
      loaiTk: 'NOI_BO',
      email: 'khong-hop-le',
    });
    expect(loi.email).toBe('Email không hợp lệ');
  });

  it('loại tài khoản ngoài oneof → lỗi', () => {
    const loi = xacThucNguoiDung({
      tenDangNhap: 'abc',
      hoTen: 'A',
      loaiTk: 'ADMIN' as never,
    });
    expect(loi.loaiTk).toBeTruthy();
  });

  it('hợp lệ đầy đủ → không lỗi', () => {
    const v = {
      tenDangNhap: 'nguyena',
      hoTen: 'Nguyễn Văn A',
      loaiTk: 'NOI_BO' as const,
      email: 'a@edms.vn',
    };
    expect(xacThucNguoiDung(v)).toEqual({});
    expect(hopLeNguoiDung(v)).toBe(true);
  });
});
