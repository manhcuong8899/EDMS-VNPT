import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { ketLuanNhiemVu, themBuoc, themChuyenTiep, trinhHoSo, taoUyQuyen } from './quytrinh';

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

describe('ketLuanNhiemVu — POST đúng endpoint + CSRF + payload', () => {
  it('gửi ketLuan/ghiChu/maKetQua kèm X-CSRF-Token', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(200, { ketQua: 'ADVANCED', theHienId: 42 });
      }),
    );

    const kq = await ketLuanNhiemVu(7, { ketLuan: 'RETURN', ghiChu: 'Thiếu bản vẽ', maKetQua: 'NG' });
    expect(kq.theHienId).toBe(42);

    const g = goi[0];
    expect(g.url).toBe('/nhiem-vu/7/ket-luan');
    expect(g.init.method).toBe('POST');
    expect((g.init.headers as Record<string, string>)['X-CSRF-Token']).toBe('tok-csrf');
    const body = JSON.parse(g.init.body as string);
    expect(body).toEqual({ ketLuan: 'RETURN', ghiChu: 'Thiếu bản vẽ', maKetQua: 'NG' });
  });
});

describe('themBuoc / themChuyenTiep — cấu hình luồng động', () => {
  it('themBuoc POST /quy-trinh/{id}/buoc với payload bước', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 100 });
      }),
    );
    const kq = await themBuoc(3, {
      thuTu: 1,
      ten: 'Kiểm tra',
      loaiBuoc: 'CHECK',
      cheDo: 'ANY',
      hanNgay: 3,
      kieuPhanGiai: 'ROLE',
      vaiTroDuAnId: 9,
    });
    expect(kq.id).toBe(100);
    expect(goi[0].url).toBe('/quy-trinh/3/buoc');
    const body = JSON.parse(goi[0].init.body as string);
    expect(body.kieuPhanGiai).toBe('ROLE');
    expect(body.vaiTroDuAnId).toBe(9);
  });

  it('themChuyenTiep POST /quy-trinh/{id}/chuyen-tiep với tuyến PASS', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 5 });
      }),
    );
    await themChuyenTiep(3, { tuBuocId: null, denBuocId: 100, ketQua: 'PASS' });
    expect(goi[0].url).toBe('/quy-trinh/3/chuyen-tiep');
    const body = JSON.parse(goi[0].init.body as string);
    expect(body).toEqual({ tuBuocId: null, denBuocId: 100, ketQua: 'PASS' });
  });
});

describe('trinhHoSo / taoUyQuyen', () => {
  it('trinhHoSo POST /bo-ho-so/{id}/trinh', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { theHienId: 1 });
      }),
    );
    await trinhHoSo(55, { mucDich: 'Trình duyệt' });
    expect(goi[0].url).toBe('/bo-ho-so/55/trinh');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({ mucDich: 'Trình duyệt' });
  });

  it('taoUyQuyen KHÔNG gửi người uỷ quyền (máy chủ gán người đăng nhập)', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(201, { id: 1 });
      }),
    );
    await taoUyQuyen({ denNguoi: 9, tuNgay: '2026-01-01', denNgay: '2026-02-01', lyDo: 'Nghỉ phép' });
    const body = JSON.parse(goi[0].init.body as string);
    expect(body).toEqual({ denNguoi: 9, tuNgay: '2026-01-01', denNgay: '2026-02-01', lyDo: 'Nghỉ phép' });
    expect(body.tuNguoi).toBeUndefined();
  });
});
