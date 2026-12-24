// Lớp gọi API module Hồ sơ / Dự án / Tài liệu (I.*) — khớp handler backend thật.
// Mọi thao tác GHI qua api.* (tự gắn CSRF double-submit). Kiểm quyền THẬT ở máy chủ.
import { api } from './client';
import { EP } from './endpoints';
import { layCSRF, HEADER_CSRF } from './csrf';
import type {
  BoHoSoGhi,
  BoHoSoRow,
  DuAnGhi,
  DuAnRow,
  KetQuaLuoi,
  KetQuaNhapTaiLieu,
  PhienBanRow,
  TaiLieuGhi,
  TaiLieuRow,
  ThuMucGhi,
  ThuMucRow,
  URLTaiXuong,
} from './hosoTypes';

const BASE_URL = (import.meta.env?.VITE_API_BASE_URL ?? '').replace(/\/$/, '');

// ===== Dự án (I.1) =====
export const xemDuAn = (id: number) => api.get<DuAnRow>(EP.daXem(id));
export const taoDuAn = (d: DuAnGhi) => api.post<DuAnRow>(EP.daTao, d);
export const capNhatDuAn = (id: number, d: DuAnGhi) => api.put<DuAnRow>(EP.daCapNhat(id), d);
export const doiTrangThaiDuAn = (id: number, trangThai: string) =>
  api.post<void>(EP.daTrangThai(id), { trangThai });
export const cayThuMuc = (duAnId: number) => api.get<ThuMucRow[]>(EP.daCayThuMuc(duAnId));

// ===== Thư mục (I.3/I.4) =====
export const taoThuMuc = (d: ThuMucGhi) => api.post<ThuMucRow>(EP.thuMucTao, d);
export const suaThuMuc = (id: number, d: ThuMucGhi) => api.put<ThuMucRow>(EP.thuMucSua(id), d);
export const xoaThuMuc = (id: number) => api.del<void>(EP.thuMucXoa(id));

// ===== Bộ hồ sơ (I.5) =====
export const xemBoHoSo = (id: number) => api.get<BoHoSoRow>(EP.bhsXem(id));
export const taoBoHoSo = (d: BoHoSoGhi) => api.post<BoHoSoRow>(EP.bhsTao, d);
export const capNhatBoHoSo = (id: number, d: BoHoSoGhi) => api.put<BoHoSoRow>(EP.bhsCapNhat(id), d);
export const xoaBoHoSo = (id: number) => api.del<void>(EP.bhsXoa(id));

// ===== Tài liệu (I.6/I.7) =====
export const xemTaiLieu = (id: number) => api.get<TaiLieuRow>(EP.tlXem(id));
export const taoTaiLieu = (d: TaiLieuGhi) => api.post<TaiLieuRow>(EP.tlTao, d);
export const capNhatTaiLieu = (
  id: number,
  d: { boHoSoId?: number; ma?: string; ten: string; loaiTaiLieu: string; tepId?: number | null },
) => api.put<TaiLieuRow>(EP.tlCapNhat(id), d);
export const xoaTaiLieu = (id: number) => api.del<void>(EP.tlXoa(id));
export const danhSachPhienBan = (id: number) => api.get<PhienBanRow[]>(EP.tlPhienBan(id));
/** Thêm phiên bản mới cho tài liệu (sau khi đã tải tệp lên → tepId). */
export const themPhienBan = (id: number, tepId: number, ghiChu?: string) =>
  api.post<PhienBanRow>(EP.tlPhienBan(id), { tepId, ghiChu });

/** Lấy URL ký tải xuống (hết hạn 15') — máy chủ đã kiểm quyền + phạm vi. */
export const urlTaiXuong = (id: number) => api.get<URLTaiXuong>(EP.tlURLTai(id));

/** Dựng URL tải xuống tuyệt đối từ URL ký tương đối do backend trả. */
export function urlTuyetDoiTai(urlKy: string): string {
  return BASE_URL + urlKy;
}

/** Nhập Excel metadata tài liệu (dryRun để xem trước). Thân là .xlsx nhị phân. */
export async function nhapTaiLieu(file: File, dryRun: boolean): Promise<KetQuaNhapTaiLieu> {
  const url = BASE_URL + EP.tlNhap + (dryRun ? '?dryRun=1' : '');
  const headers: Record<string, string> = {
    'Content-Type': 'application/octet-stream',
    Accept: 'application/json',
  };
  const token = layCSRF();
  if (token) headers[HEADER_CSRF] = token;
  const res = await fetch(url, { method: 'POST', credentials: 'include', headers, body: file });
  const body = (await res.json().catch(() => ({}))) as KetQuaNhapTaiLieu & { detail?: string };
  if (!res.ok) throw new Error(body?.detail || 'Nhập Excel thất bại');
  return body;
}

// ===== Lưới tra cứu (tiện ích gọi trực tiếp nếu cần ngoài LuoiServer) =====
export const traCuuTaiLieu = (body: unknown) =>
  api.post<KetQuaLuoi<TaiLieuRow>>(EP.tlTraCuu, body);
export const traCuuBoHoSo = (body: unknown) => api.post<KetQuaLuoi<BoHoSoRow>>(EP.bhsTraCuu, body);
export const traCuuDuAn = (body: unknown) => api.post<KetQuaLuoi<DuAnRow>>(EP.daTraCuu, body);
