// Kiểm thử lớp API cấu hình/quản lý quy trình (IV): danh sách + đọc chi tiết định nghĩa; gán quy
// trình cho dự án/bộ hồ sơ; đọc tiến trình thể hiện.
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import {
  traCuuDinhNghia,
  chiTietDinhNghia,
  suaBuoc,
  xoaBuoc,
  nhanBanDinhNghia,
  ganQuyTrinhDuAn,
  ganQuyTrinhBo,
  tienTrinhBo,
} from './quytrinh';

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

describe('Danh sách & đọc định nghĩa quy trình (IV.1)', () => {
  it('traCuuDinhNghia POST /quy-trinh/tra-cuu trả rows/tongSo', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(200, {
          rows: [{ id: 1, ma: 'QT1', ten: 'Duyệt thiết kế', phienBan: 2, trangThai: 'ACTIVE', trinhLaiTu: 'RETURNED_STEP' }],
          tongSo: 1,
        });
      }),
    );
    const kq = await traCuuDinhNghia({ trang: 1, kichThuoc: 25 });
    expect(goi[0].url).toBe('/quy-trinh/tra-cuu');
    expect(kq.rows[0].trangThai).toBe('ACTIVE');
    expect(kq.tongSo).toBe(1);
  });

  it('chiTietDinhNghia GET /quy-trinh/{id} trả dinhNghia + buoc + chuyenTiep', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(200, {
          dinhNghia: { id: 3, ma: 'QT3', ten: 'Luồng', phienBan: 1, trangThai: 'DRAFT', trinhLaiTu: 'START' },
          buoc: [{ id: 11, thuTu: 1, ten: 'Kiểm tra', loaiBuoc: 'CHECK', cheDo: 'ANY', hanNgay: 3, kieuPhanGiai: 'ROLE', vaiTroDuAnId: 9, nguoiDungId: null, chucDanhId: null, donViId: null, quyenMa: null, nguoiDuPhongId: null }],
          chuyenTiep: [{ id: 21, tuBuocId: null, denBuocId: 11, ketQua: 'PASS' }],
        });
      }),
    );
    const ct = await chiTietDinhNghia(3);
    expect(goi[0].url).toBe('/quy-trinh/3');
    expect(goi[0].init.method).toBe('GET');
    expect(ct.dinhNghia.trangThai).toBe('DRAFT');
    expect(ct.buoc[0].ten).toBe('Kiểm tra');
    expect(ct.chuyenTiep[0].ketQua).toBe('PASS');
  });

  it('suaBuoc PUT /quy-trinh/{id}/buoc/{buocId}; xoaBuoc DELETE', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await suaBuoc(3, 11, { thuTu: 1, ten: 'Kiểm tra lại', loaiBuoc: 'CHECK', cheDo: 'ANY', hanNgay: 2, kieuPhanGiai: 'ROLE', vaiTroDuAnId: 9 });
    expect(goi[0].url).toBe('/quy-trinh/3/buoc/11');
    expect(goi[0].init.method).toBe('PUT');
    await xoaBuoc(3, 11);
    expect(goi[1].url).toBe('/quy-trinh/3/buoc/11');
    expect(goi[1].init.method).toBe('DELETE');
  });

  it('nhanBanDinhNghia POST /quy-trinh/{id}/phien-ban-moi trả id mới', async () => {
    vi.stubGlobal('fetch', vi.fn(async () => resp(201, { id: 99 })));
    const kq = await nhanBanDinhNghia(3);
    expect(kq.id).toBe(99);
  });
});

describe('Gán quy trình (IV.3)', () => {
  it('ganQuyTrinhDuAn PUT /du-an/{id}/quy-trinh', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await ganQuyTrinhDuAn(5, 7);
    expect(goi[0].url).toBe('/du-an/5/quy-trinh');
    expect(goi[0].init.method).toBe('PUT');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({ quyTrinhId: 7 });
  });

  it('ganQuyTrinhBo PUT /bo-ho-so/{id}/quy-trinh', async () => {
    const goi: { url: string; init: RequestInit }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        goi.push({ url, init });
        return resp(204, null);
      }),
    );
    await ganQuyTrinhBo(8, 7);
    expect(goi[0].url).toBe('/bo-ho-so/8/quy-trinh');
    expect(JSON.parse(goi[0].init.body as string)).toEqual({ quyTrinhId: 7 });
  });
});

describe('Theo dõi tiến trình (II.2)', () => {
  it('tienTrinhBo GET /bo-ho-so/{id}/the-hien trả thể hiện + nhiệm vụ', async () => {
    const goi: { url: string }[] = [];
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string) => {
        goi.push({ url });
        return resp(200, {
          rows: [
            { id: 1, quyTrinhId: 3, vong: 1, mucDich: 'Trình duyệt', trangThai: 'RUNNING', buocHienTai: 1, nguoiTrinhId: 2, nhiemVu: [{ id: 10, buocThuTu: 1, tenBuoc: 'Kiểm tra', trangThai: 'OPEN', nguoiXuLyId: 5, ketLuan: null }] },
          ],
        });
      }),
    );
    const kq = await tienTrinhBo(8);
    expect(goi[0].url).toBe('/bo-ho-so/8/the-hien');
    expect(kq.rows[0].nhiemVu[0].nguoiXuLyId).toBe(5);
  });
});
