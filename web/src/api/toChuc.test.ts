// Kiểm thử lớp API CRUD cơ cấu tổ chức (VI.14): gửi ĐÚNG endpoint + payload + CSRF; xử lý 409
// (chống vòng khi di chuyển / còn ràng buộc khi ngừng).
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import {
  taoDonViToChuc,
  suaDonViToChuc,
  diChuyenDonViToChuc,
  ngungDonViToChuc,
} from './admin';
import { ApiError } from './client';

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

describe('CRUD tổ chức — endpoint + payload + CSRF', () => {
  it('taoDonViToChuc POST /api/to-chuc với trường cho phép (chaId con)', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 10 });
      }),
    );
    const kq = await taoDonViToChuc({ ma: 'P1', ten: 'Phòng 1', loaiCapId: 3, chaId: 2, laPhapNhan: false });
    expect(kq.id).toBe(10);
    expect(goi[0].url).toBe('/api/to-chuc');
    expect(goi[0].init.method).toBe('POST');
    expect((goi[0].init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok-csrf');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({
      ma: 'P1',
      ten: 'Phòng 1',
      loaiCapId: 3,
      chaId: 2,
      laPhapNhan: false,
    });
  });

  it('suaDonViToChuc PUT /api/to-chuc/{id}', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await suaDonViToChuc(5, { ma: 'P1B', ten: 'Phòng 1B', loaiCapId: 3 });
    expect(goi[0].url).toBe('/api/to-chuc/5');
    expect(goi[0].init.method).toBe('PUT');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({ ma: 'P1B', ten: 'Phòng 1B', loaiCapId: 3 });
  });

  it('ngungDonViToChuc POST /api/to-chuc/{id}/ngung với active', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await ngungDonViToChuc(7, false);
    expect(goi[0].url).toBe('/api/to-chuc/7/ngung');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({ active: false });
  });
});

describe('CRUD tổ chức — xử lý 409', () => {
  it('diChuyenDonViToChuc trả 409 (chống vòng) → ApiError status 409', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        resp(409, { status: 409, maLoi: 'XUNG_DOT', detail: 'Di chuyển tạo vòng trong cây.' }),
      ),
    );
    await expect(diChuyenDonViToChuc(3, 9)).rejects.toMatchObject({ status: 409 });
    try {
      await diChuyenDonViToChuc(3, 9);
    } catch (e) {
      expect(e).toBeInstanceOf(ApiError);
      expect((e as ApiError).detail).toContain('vòng');
    }
  });

  it('ngungDonViToChuc trả 409 (còn ràng buộc) → ApiError status 409', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        resp(409, { status: 409, maLoi: 'XUNG_DOT', detail: 'Đơn vị còn đơn vị con.' }),
      ),
    );
    await expect(ngungDonViToChuc(7, false)).rejects.toMatchObject({ status: 409 });
  });
});
