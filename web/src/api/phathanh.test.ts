import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { phatHanh, huyHieuLuc, kiemDieuKienPhatHanh } from './phathanh';

vi.mock('./csrf', () => ({
  COOKIE_CSRF: '__Host-edms_csrf',
  HEADER_CSRF: 'X-CSRF-Token',
  laGhi: (m: string) => ['POST', 'PUT', 'DELETE', 'PATCH'].includes(m.toUpperCase()),
  layCSRF: () => 'tok-csrf',
  docCookie: () => null,
}));

function resp(status: number, body: unknown): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: { get: (k: string) => (k.toLowerCase() === 'content-type' ? 'application/json' : null) },
    json: async () => body,
    text: async () => JSON.stringify(body),
  } as unknown as Response;
}

beforeEach(() => vi.restoreAllMocks());
afterEach(() => vi.restoreAllMocks());

describe('phatHanh — gọi đúng endpoint + CSRF; KHÔNG gửi số phiếu (máy chủ sinh)', () => {
  it('POST /bo-ho-so/{id}/phat-hanh với mucDich/ghiChu', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 7 });
      }),
    );
    const kq = await phatHanh(55, { mucDich: 'FOR_CONSTRUCTION', ghiChu: 'Lần 1' });
    expect(kq.id).toBe(7);
    expect(goi[0].url).toBe('/bo-ho-so/55/phat-hanh');
    expect((goi[0].init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok-csrf');
    const body = JSON.parse(goi[0].init.body as string);
    expect(body).toEqual({ mucDich: 'FOR_CONSTRUCTION', ghiChu: 'Lần 1' });
    expect(body.soPhieu).toBeUndefined();
    expect(body.revision).toBeUndefined();
  });
});

describe('kiemDieuKienPhatHanh / huyHieuLuc', () => {
  it('kiemDieuKien POST /bo-ho-so/{id}/kiem-dieu-kien-phat-hanh', async () => {
    const goi: { url: string }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        goi.push({ url });
        return resp(200, { duDieuKien: true });
      }),
    );
    const kq = await kiemDieuKienPhatHanh(55);
    expect(kq.duDieuKien).toBe(true);
    expect(goi[0].url).toBe('/bo-ho-so/55/kiem-dieu-kien-phat-hanh');
  });

  it('huyHieuLuc POST /phat-hanh/{id}/huy-hieu-luc với lyDo (204)', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await huyHieuLuc(7, 'Sai số liệu');
    expect(goi[0].url).toBe('/phat-hanh/7/huy-hieu-luc');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({ lyDo: 'Sai số liệu' });
  });
});
