import { describe, it, expect } from 'vitest';
import { buocTiepTheo, daMoPhien } from './loginFlow';
import type { KetQuaDangNhap } from '../api/types';

function kq(p: Partial<KetQuaDangNhap>): KetQuaDangNhap {
  return {
    trangThai: 'DA_DANG_NHAP',
    canOTP: false,
    can2yt: false,
    ghiDanh2yt: false,
    phaiDoiMk: false,
    ...p,
  };
}

describe('buocTiepTheo — rẽ nhánh luồng đăng nhập', () => {
  it('DA_DANG_NHAP → DA_XONG (phiên mở)', () => {
    expect(buocTiepTheo(kq({ trangThai: 'DA_DANG_NHAP' }), 'u').loai).toBe('DA_XONG');
  });

  it('PHAI_DOI_MK → DOI_MAT_KHAU', () => {
    expect(buocTiepTheo(kq({ trangThai: 'PHAI_DOI_MK', phaiDoiMk: true }), 'u').loai).toBe(
      'DOI_MAT_KHAU',
    );
  });

  it('GHI_DANH_2YT → bước ghi danh kèm thách thức', () => {
    const b = buocTiepTheo(
      kq({ trangThai: 'GHI_DANH_2YT', ghiDanh2yt: true, can2yt: true, thachThuc: 'TT-1' }),
      'u',
    );
    expect(b.loai).toBe('GHI_DANH_2YT');
    if (b.loai === 'GHI_DANH_2YT') expect(b.thachThuc).toBe('TT-1');
  });

  it('CAN_2YT → xác minh kèm thách thức + phương thức', () => {
    const b = buocTiepTheo(
      kq({ trangThai: 'CAN_2YT', can2yt: true, thachThuc: 'TT-9', phuongThuc2yt: ['TOTP'] }),
      'u',
    );
    expect(b.loai).toBe('XAC_MINH_2YT');
    if (b.loai === 'XAC_MINH_2YT') {
      expect(b.thachThuc).toBe('TT-9');
      expect(b.phuongThuc).toContain('TOTP');
    }
  });

  it('CAN_2YT không có phương thức → mặc định TOTP', () => {
    const b = buocTiepTheo(kq({ trangThai: 'CAN_2YT', can2yt: true, thachThuc: 'x' }), 'u');
    if (b.loai === 'XAC_MINH_2YT') expect(b.phuongThuc).toEqual(['TOTP']);
  });

  it('CAN_OTP → nhập OTP kèm tên đăng nhập', () => {
    const b = buocTiepTheo(kq({ trangThai: 'CAN_OTP', canOTP: true }), 'doitac01');
    expect(b.loai).toBe('NHAP_OTP');
    if (b.loai === 'NHAP_OTP') expect(b.tenDangNhap).toBe('doitac01');
  });

  it('daMoPhien đúng cho DA_DANG_NHAP và PHAI_DOI_MK', () => {
    expect(daMoPhien(kq({ trangThai: 'DA_DANG_NHAP' }))).toBe(true);
    expect(daMoPhien(kq({ trangThai: 'PHAI_DOI_MK' }))).toBe(true);
    expect(daMoPhien(kq({ trangThai: 'CAN_2YT' }))).toBe(false);
  });
});
