import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';
import { api, goiTho, ApiError } from './client';
import { HEADER_CSRF, COOKIE_CSRF } from './csrf';

function moResponse(opts: {
  status?: number;
  json?: unknown;
  contentType?: string;
  headers?: Record<string, string>;
}): Response {
  const status = opts.status ?? 200;
  const ct = opts.contentType ?? 'application/json';
  const h = new Headers({ 'content-type': ct, ...opts.headers });
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: h,
    json: async () => opts.json,
  } as unknown as Response;
}

describe('api client — CSRF double-submit', () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(() => {
    // Giả lập cookie CSRF do backend đặt.
    Object.defineProperty(document, 'cookie', {
      configurable: true,
      get: () => `${COOKIE_CSRF}=token-csrf-123; other=abc`,
    });
    fetchMock = vi.fn().mockResolvedValue(moResponse({ json: { ok: true } }));
    vi.stubGlobal('fetch', fetchMock);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('GẮN header X-CSRF-Token cho POST', async () => {
    await api.post('/auth/doi-mat-khau', { matKhauCu: 'a', matKhauMoi: 'b' });
    const [, init] = fetchMock.mock.calls[0];
    expect((init.headers as Record<string, string>)[HEADER_CSRF]).toBe('token-csrf-123');
    expect(init.credentials).toBe('include');
    expect(init.method).toBe('POST');
  });

  it('GẮN header X-CSRF-Token cho PUT/DELETE/PATCH', async () => {
    await api.put('/x', {});
    await api.del('/x');
    await api.patch('/x', {});
    for (const [, init] of fetchMock.mock.calls) {
      expect((init.headers as Record<string, string>)[HEADER_CSRF]).toBe('token-csrf-123');
    }
  });

  it('KHÔNG gắn header CSRF cho GET', async () => {
    await api.get('/auth/phien-hien-tai');
    const [, init] = fetchMock.mock.calls[0];
    expect((init.headers as Record<string, string>)[HEADER_CSRF]).toBeUndefined();
  });

  it('không gắn CSRF nếu không có cookie', async () => {
    Object.defineProperty(document, 'cookie', { configurable: true, get: () => 'khac=1' });
    await api.post('/x', {});
    const [, init] = fetchMock.mock.calls[0];
    expect((init.headers as Record<string, string>)[HEADER_CSRF]).toBeUndefined();
  });
});

describe('api client — phân tích lỗi problem+json', () => {
  afterEach(() => vi.unstubAllGlobals());

  it('ném ApiError với maLoi + viPham + detail', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        moResponse({
          status: 422,
          contentType: 'application/problem+json',
          json: {
            status: 422,
            title: 'Dữ liệu không hợp lệ',
            detail: 'Mật khẩu yếu',
            maLoi: 'MAT_KHAU_YEU',
            viPham: [{ truong: 'matKhauMoi', ly: 'Tối thiểu 10 ký tự' }],
          },
        }),
      ),
    );
    await expect(goiTho('/auth/doi-mat-khau', { method: 'POST', body: {} })).rejects.toMatchObject({
      status: 422,
      maLoi: 'MAT_KHAU_YEU',
    });
    try {
      await goiTho('/auth/doi-mat-khau', { method: 'POST', body: {} });
    } catch (e) {
      const err = e as ApiError;
      expect(err.loiTheoTruong()).toEqual({ matKhauMoi: 'Tối thiểu 10 ký tự' });
    }
  });

  it('đọc Retry-After cho 429', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        moResponse({
          status: 429,
          contentType: 'application/problem+json',
          json: { status: 429, maLoi: 'QUA_NHIEU' },
          headers: { 'retry-after': '30' },
        }),
      ),
    );
    try {
      await goiTho('/x', { method: 'GET' });
      expect.unreachable();
    } catch (e) {
      expect((e as ApiError).retryAfter).toBe(30);
    }
  });

  it('gọi xử lý 401 toàn cục khi không boQua401', async () => {
    const { dangKyXuLy401 } = await import('./client');
    const h = vi.fn();
    dangKyXuLy401(h);
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(moResponse({ status: 401, json: { status: 401 } })),
    );
    await expect(goiTho('/bao-ve', { method: 'GET' })).rejects.toBeInstanceOf(ApiError);
    expect(h).toHaveBeenCalledOnce();
    dangKyXuLy401(null);
  });
});
