// Lớp gọi API quản trị — khớp handler backend thật. Mọi thao tác GHI đi qua api.* để tự gắn
// CSRF double-submit; lỗi problem+json → ApiError (xem client.ts/errors.ts).
import { api } from './client';
import { EP } from './endpoints';
import type {
  DanhMucGhi,
  DanhMucRow,
  GanVaiTroGhi,
  KetQuaKiemToan,
  KetQuaLuoi,
  KetQuaNhapToChuc,
  NguoiDungGhi,
  NguoiDungRow,
  NutToChuc,
  QuyenHieuLuc,
  QuyenRow,
  TaoNguoiDungKetQua,
  ThamSoRow,
  VaiTroChiTiet,
} from './adminTypes';

// ===== Người dùng (VII.1) =====
export const xemNguoiDung = (id: number) => api.get<NguoiDungRow>(EP.ndXem(id));
export const taoNguoiDung = (d: NguoiDungGhi) => api.post<TaoNguoiDungKetQua>(EP.ndTao, d);
export const capNhatNguoiDung = (id: number, d: NguoiDungGhi) =>
  api.put<NguoiDungRow>(EP.ndCapNhat(id), d);
export const khoaMoNguoiDung = (id: number, active: boolean) =>
  api.post<void>(EP.ndKhoaMo(id), { active });
export const datLaiMatKhau = (id: number) =>
  api.post<{ matKhauTam_dev?: string }>(EP.ndDatLaiMatKhau(id));
export const dongPhienNguoiDung = (id: number) => api.post<void>(EP.ndDongPhien(id));

// ===== Nhóm (VII.2) =====
export const taoNhom = (ma: string, ten: string, active: boolean) =>
  api.post<{ id: number }>(EP.nhomTao, { ma, ten, active });
export const suaNhom = (id: number, ma: string, ten: string, active: boolean) =>
  api.put<{ id: number }>(EP.nhomSua(id), { ma, ten, active });
export const xoaNhom = (id: number) => api.del<void>(EP.nhomXoa(id));
export const themThanhVien = (id: number, nguoiDungIds: number[]) =>
  api.post<void>(EP.nhomThemThanhVien(id), { nguoiDungIds });

// ===== Vai trò & quyền (VII.3 / VII.8) =====
export const xemVaiTro = (id: number) => api.get<VaiTroChiTiet>(EP.vaiTroXem(id));
export const taoVaiTro = (d: { ma: string; ten: string; moTa?: string | null; active?: boolean }) =>
  api.post<{ id: number }>(EP.vaiTroTao, d);
export const suaVaiTro = (
  id: number,
  d: { ma: string; ten: string; moTa?: string | null; active?: boolean },
) => api.put<{ id: number }>(EP.vaiTroSua(id), d);
export const xoaVaiTro = (id: number) => api.del<void>(EP.vaiTroXoa(id));
export const datQuyenVaiTro = (id: number, permMa: string[]) =>
  api.put<void>(EP.vaiTroDatQuyen(id), { permMa });

/** Danh mục quyền (registry) — trả mảng QuyenRow (backend bọc trong { rows, tongSo }). */
export async function danhMucQuyenDay(phanHe?: string): Promise<QuyenRow[]> {
  const kq = await api.get<KetQuaLuoi<QuyenRow>>(EP.danhMucQuyen, {
    query: phanHe ? { phanHe } : undefined,
  });
  return kq?.rows ?? [];
}

// ===== Gán vai trò theo phạm vi (Lớp 2) =====
export const ganVaiTro = (d: GanVaiTroGhi) => api.post<{ id: number }>(EP.ganVaiTro, d);
export const thuVaiTro = (id: number) => api.del<void>(EP.thuVaiTro(id));
export const quyenHieuLuc = (nguoiDungId: number) =>
  api.get<QuyenHieuLuc>(EP.ndQuyenHieuLuc(nguoiDungId));

// ===== Tham số (VII.5) =====
export const capNhatThamSo = (khoa: string, giaTri: string) =>
  api.put<void>(EP.thamSoCapNhat(khoa), { giaTri });

// ===== Danh mục dùng chung (VI.8) =====
export const taoDanhMuc = (d: DanhMucGhi) => api.post<{ id: number }>(EP.danhMucTao, d);
export const suaDanhMuc = (id: number, d: DanhMucGhi) => api.put<void>(EP.danhMucSua(id), d);
export const xoaDanhMuc = (id: number) => api.del<void>(EP.danhMucXoa(id));

// ===== Nhật ký (VII.4) =====
export const kiemToanVen = (tu?: string, den?: string) =>
  api.post<KetQuaKiemToan>(EP.kiemToanVen, { tu, den });

// ===== Cơ cấu tổ chức (VI.14) =====
export const cayToChuc = () => api.get<KetQuaLuoi<NutToChuc>>(EP.toChucCay);

/** DTO tạo đơn vị tổ chức (chỉ trường client được phép gửi — chống Mass Assignment). */
export interface DonViToChucGhi {
  ma: string;
  ten: string;
  loaiCapId: number;
  chaId?: number | null;
  laPhapNhan?: boolean;
}
/** Thêm đơn vị con/gốc trực tiếp trên cây (VI.14.02). */
export const taoDonViToChuc = (d: DonViToChucGhi) => api.post<{ id: number }>(EP.toChucTao, d);
/** Sửa tên/mã/loại cấp của đơn vị (VI.14.03). */
export const suaDonViToChuc = (id: number, d: { ma: string; ten: string; loaiCapId: number }) =>
  api.put<void>(EP.toChucSua(id), d);
/** Di chuyển nhánh (đổi cha) — máy chủ chống tạo vòng (409). (VI.14.04) */
export const diChuyenDonViToChuc = (id: number, chaMoiId: number) =>
  api.post<void>(EP.toChucDiChuyen(id), { chaMoiId });
/** Ngừng/khôi phục hoạt động đơn vị (máy chủ báo 409 nếu còn ràng buộc khi ngừng). */
export const ngungDonViToChuc = (id: number, active: boolean) =>
  api.post<void>(EP.toChucNgung(id), { active });
/** Nhập Excel tổ chức (dryRun=1 để xem trước). Thân là tệp .xlsx nhị phân. */
export async function nhapToChuc(file: File, dryRun: boolean): Promise<KetQuaNhapToChuc> {
  const url =
    (import.meta.env?.VITE_API_BASE_URL ?? '') + EP.toChucNhap + (dryRun ? '?dryRun=1' : '');
  const headers: Record<string, string> = {
    'Content-Type': 'application/octet-stream',
    Accept: 'application/json',
  };
  const m = (typeof document !== 'undefined' ? document.cookie : '').match(
    /__Host-edms_csrf=([^;]+)/,
  );
  if (m) headers['X-CSRF-Token'] = decodeURIComponent(m[1]);
  const res = await fetch(url, { method: 'POST', credentials: 'include', headers, body: file });
  const body = (await res.json().catch(() => ({}))) as KetQuaNhapToChuc & { detail?: string };
  if (!res.ok) throw new Error(body?.detail || 'Nhập Excel thất bại');
  return body;
}

export type { DanhMucRow, ThamSoRow };
