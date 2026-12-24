// Kiểm thử lớp API phát hành bổ sung (III): hẹn giờ phát hành + huỷ hẹn; phát hành cho tôi +
// xác nhận đã nhận (đúng endpoint /phat-hanh/{id}/xac-nhan-nhan).
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { henPhatHanh, huyHenPhatHanh, xacNhanDaNhan } from './phathanh';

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

describe('Hẹn giờ phát hành (III.2.02/03)', () => {
  it('henPhatHanh POST /bo-ho-so/{id}/hen-phat-hanh với henLuc + CSRF', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 42 });
      }),
    );
    const kq = await henPhatHanh(55, { henLuc: '2026-12-31T09:00:00.000Z', mucDich: 'FOR_CONSTRUCTION' });
    expect(kq.id).toBe(42);
    expect(goi[0].url).toBe('/bo-ho-so/55/hen-phat-hanh');
    expect((goi[0].init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok-csrf');
    const body = JSON.parse(goi[0].init.body as string);
    expect(body.henLuc).toBe('2026-12-31T09:00:00.000Z');
    expect(body.mucDich).toBe('FOR_CONSTRUCTION');
  });

  it('huyHenPhatHanh POST /phat-hanh/{id}/huy-hen (204)', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await huyHenPhatHanh(42);
    expect(goi[0].url).toBe('/phat-hanh/42/huy-hen');
    expect(goi[0].init.method).toBe('POST');
  });
});

describe('Phát hành cho tôi — xác nhận đã nhận (III.3.03)', () => {
  it('xacNhanDaNhan POST /phat-hanh/{id}/xac-nhan-nhan (204)', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await xacNhanDaNhan(7);
    expect(goi[0].url).toBe('/phat-hanh/7/xac-nhan-nhan');
    expect(goi[0].init.method).toBe('POST');
  });
});
