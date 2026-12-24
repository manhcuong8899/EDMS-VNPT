// Tích hợp: mock fetch → api.dangNhap → buocTiepTheo, kiểm nhánh GHI_DANH_2YT / CAN_2YT.
import { describe, it, expect, afterEach, vi } from 'vitest';
import * as authApi from '../api/auth';
import { buocTiepTheo } from './loginFlow';

function moResponse(json: unknown): Response {
  return {
    ok: true,
    status: 200,
    headers: new Headers({ 'content-type': 'application/json' }),
    json: async () => json,
  } as unknown as Response;
}

describe('đăng nhập (mock fetch) → rẽ nhánh', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('backend trả GHI_DANH_2YT → bước ghi danh', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        moResponse({
          trangThai: 'GHI_DANH_2YT',
          canOTP: false,
          can2yt: true,
          ghiDanh2yt: true,
          phaiDoiMk: false,
          thachThuc: 'TT-GHIDANH',
        }),
      ),
    );
    const kq = await authApi.dangNhap('quantri', 'mat-khau');
    const b = buocTiepTheo(kq, 'quantri');
    expect(b.loai).toBe('GHI_DANH_2YT');
    if (b.loai === 'GHI_DANH_2YT') expect(b.thachThuc).toBe('TT-GHIDANH');
  });

  it('backend trả CAN_2YT → bước xác minh', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        moResponse({
          trangThai: 'CAN_2YT',
          canOTP: false,
          can2yt: true,
          ghiDanh2yt: false,
          phaiDoiMk: false,
          thachThuc: 'TT-XACMINH',
          phuongThuc2yt: ['TOTP'],
        }),
      ),
    );
    const kq = await authApi.dangNhap('nguoidung', 'mat-khau');
    const b = buocTiepTheo(kq, 'nguoidung');
    expect(b.loai).toBe('XAC_MINH_2YT');
    if (b.loai === 'XAC_MINH_2YT') {
      expect(b.thachThuc).toBe('TT-XACMINH');
      expect(b.phuongThuc).toEqual(['TOTP']);
    }
  });
});
