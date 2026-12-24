import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import {
  danhDauDoc,
  danhDauDocHet,
  danhSachThongBao,
  moLuongThongBao,
  type SuKienThongBao,
} from './thongbao';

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

describe('danhDauDoc — POST /thong-bao/{id}/doc + CSRF (204)', () => {
  it('đánh dấu một thông báo đã đọc', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await danhDauDoc(12);
    expect(goi[0].url).toBe('/thong-bao/12/doc');
    expect(goi[0].init.method).toBe('POST');
    expect((goi[0].init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok-csrf');
  });
});

describe('danhDauDocHet — POST /thong-bao/doc-het trả số đã đọc', () => {
  it('trả soDaDoc', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => resp(200, { soDaDoc: 5 })));
    const kq = await danhDauDocHet();
    expect(kq.soDaDoc).toBe(5);
  });
});

describe('danhSachThongBao — query chuaDoc', () => {
  it('chuaDoc=true thêm query ?chuaDoc=true', async () => {
    const goi: { url: string }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        goi.push({ url });
        return resp(200, { rows: [], tongSo: 0 });
      }),
    );
    await danhSachThongBao(true);
    expect(goi[0].url).toContain('chuaDoc=true');
  });
});

describe('moLuongThongBao — nhận event thong-bao qua SSE', () => {
  it('phân tích payload và gọi onThongBao', async () => {
    const payload: SuKienThongBao = { id: 9, tieuDe: 'Có việc mới', lienKet: '/viec-cua-toi' };
    const stream = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(new TextEncoder().encode(`event: thong-bao\ndata: ${JSON.stringify(payload)}\n\n`));
        c.close();
      },
    });
    const fetchFn = vi.fn(async () => ({ ok: true, body: stream }) as unknown as Response);

    const nhan = await new Promise<SuKienThongBao>((resolve) => {
      const dong = moLuongThongBao({
        fetchFn,
        onThongBao: (sk) => {
          dong();
          resolve(sk);
        },
      });
    });
    expect(nhan).toEqual(payload);
    expect(fetchFn).toHaveBeenCalledWith(
      '/thong-bao/stream',
      expect.objectContaining({ credentials: 'include' }),
    );
  });
});
