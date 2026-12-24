import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { themBinhLuan, moLuongBinhLuan, type SuKienBinhLuan } from './binhluan';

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

describe('themBinhLuan — gắn CSRF + vị trí (neo) + phiên bản', () => {
  it('POST kèm X-CSRF-Token và thân chứa phienBanId + neo.trang', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 100, taiLieuId: 7, phienBanId: 3, phamVi: 'ALL' });
      }),
    );

    const kq = await themBinhLuan(7, {
      phienBanId: 3,
      noiDung: 'Kiểm tra cao độ',
      phamVi: 'ALL',
      loai: 'PIN',
      neo: { trang: 5, x: 0.4, y: 0.6 },
    });
    expect(kq.id).toBe(100);

    const g = goi[0];
    expect(g.url).toBe('/tai-lieu/7/binh-luan');
    expect(g.init.method).toBe('POST');
    const h = g.init.headers as Record<string, string>;
    expect(h['X-CSRF-Token']).toBe('tok-csrf');
    const body = JSON.parse(g.init.body as string);
    expect(body.phienBanId).toBe(3);
    expect(body.neo).toEqual({ trang: 5, x: 0.4, y: 0.6 });
    expect(body.loai).toBe('PIN');
  });
});

describe('moLuongBinhLuan — nhận event binh-luan qua SSE → cập nhật state', () => {
  it('phân tích payload binh-luan và gọi onBinhLuan', async () => {
    const payload: SuKienBinhLuan = {
      id: 55,
      taiLieuId: 7,
      phienBanId: 3,
      loai: 'TEXT',
      phamVi: 'ALL',
      nguoiTaoId: 9,
      chaId: null,
    };
    const stream = new ReadableStream<Uint8Array>({
      start(c) {
        c.enqueue(new TextEncoder().encode(`event: binh-luan\ndata: ${JSON.stringify(payload)}\n\n`));
        c.close();
      },
    });
    const fetchFn = vi.fn(async () => ({ ok: true, body: stream }) as unknown as Response);

    const nhan = await new Promise<SuKienBinhLuan>((resolve) => {
      const dong = moLuongBinhLuan(7, {
        fetchFn,
        onBinhLuan: (sk) => {
          dong();
          resolve(sk);
        },
      });
    });

    expect(nhan).toEqual(payload);
    expect(fetchFn).toHaveBeenCalledWith(
      '/tai-lieu/7/binh-luan/stream',
      expect.objectContaining({ credentials: 'include' }),
    );
  });
});
