import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { ApiError } from './client';
import { taiLenTep, type TienTrinhTaiLen } from './taiLen';

// Mock lớp CSRF để kèm token mà không phụ thuộc cookie jsdom (prefix __Host-).
vi.mock('./csrf', () => ({
  COOKIE_CSRF: '__Host-edms_csrf',
  HEADER_CSRF: 'X-CSRF-Token',
  laGhi: (m: string) => ['POST', 'PUT', 'DELETE', 'PATCH'].includes(m.toUpperCase()),
  layCSRF: () => 'tok-csrf',
  docCookie: () => null,
}));

function resp(status: number, body: unknown, json = true): Response {
  return {
    ok: status >= 200 && status < 300,
    status,
    headers: { get: (k: string) => (k.toLowerCase() === 'content-type' && json ? 'application/json' : null) },
    json: async () => body,
    text: async () => JSON.stringify(body),
    blob: async () => body,
  } as unknown as Response;
}

const duLieu = new File([new Uint8Array(12)], 'ban-ve.pdf', { type: 'application/pdf' });

beforeEach(() => vi.restoreAllMocks());
afterEach(() => vi.restoreAllMocks());

describe('taiLenTep — tải lên theo phần: tiến trình + CSRF + hoàn tất', () => {
  it('gửi đủ các phần, báo tiến trình 0→100, kèm header CSRF ở phần nhị phân', async () => {
    const goiFetch: { url: string; init: RequestInit }[] = [];
    const fetchMock = vi.fn(async (url: string, init: RequestInit) => {
      goiFetch.push({ url, init });
      if (url.endsWith('/tai-len')) return resp(201, { phienId: 'p1', soPhan: 3 });
      if (/\/tai-len\/p1\/phan\/\d+$/.test(url)) return resp(204, undefined, false);
      if (url.endsWith('/tai-len/p1/hoan-tat'))
        return resp(200, { tepId: 7, sha256: 'ab', loaiTep: 'application/pdf', trangThaiQuet: 'CHUA_QUET' });
      throw new Error('URL không mong đợi: ' + url);
    });
    vi.stubGlobal('fetch', fetchMock);

    const tienTrinh: TienTrinhTaiLen[] = [];
    const kq = await taiLenTep(duLieu, { onTienTrinh: (t) => tienTrinh.push(t) });

    expect(kq.tepId).toBe(7);
    expect(kq.trangThaiQuet).toBe('CHUA_QUET');
    // 4 báo tiến trình: khởi tạo 0, rồi sau mỗi phần.
    expect(tienTrinh.map((t) => t.phanTram)).toEqual([0, 33, 67, 100]);

    // Phần nhị phân là PUT octet-stream kèm X-CSRF-Token.
    const phan = goiFetch.filter((g) => /\/phan\/\d+$/.test(g.url));
    expect(phan).toHaveLength(3);
    const h = phan[0].init.headers as Record<string, string>;
    expect(phan[0].init.method).toBe('PUT');
    expect(h['Content-Type']).toBe('application/octet-stream');
    expect(h['X-CSRF-Token']).toBe('tok-csrf');
  });

  it('lỗi 415 ở bước hoàn tất (magic-bytes không hợp lệ) → ném ApiError status 415', async () => {
    const fetchMock = vi.fn(async (url: string) => {
      if (url.endsWith('/tai-len')) return resp(201, { phienId: 'p9', soPhan: 1 });
      if (/\/phan\/\d+$/.test(url)) return resp(204, undefined, false);
      if (url.endsWith('/hoan-tat'))
        return resp(415, { status: 415, maLoi: 'LOAI_TEP_SAI', detail: 'Loại tệp không được hỗ trợ' });
      throw new Error('URL không mong đợi');
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(taiLenTep(duLieu)).rejects.toMatchObject({ status: 415 });
    await expect(taiLenTep(duLieu)).rejects.toBeInstanceOf(ApiError);
  });
});
