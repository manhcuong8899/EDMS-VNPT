// Lớp gọi API Bình luận & Ý kiến kiểm tra (II.4/II.6) — khớp binhluan/module.go.
// Bình luận gắn TÀI LIỆU + PHIÊN BẢN + VỊ TRÍ (neo). Nhận tức thời qua SSE (event binh-luan).
import { api } from './client';
import { EP } from './endpoints';
import { ketNoiSSE, type SuKienSSE } from './sse';

const BASE_URL = (import.meta.env?.VITE_API_BASE_URL ?? '').replace(/\/$/, '');

/** Trạng thái một bình luận (đồng bộ domain: OPEN/ANSWERED/CLOSED). */
export type TrangThaiBinhLuan = 'OPEN' | 'ANSWERED' | 'CLOSED';
export type LoaiBinhLuan = 'TEXT' | 'PIN' | 'AREA';
export type PhamViBinhLuan = 'INTERNAL' | 'GROUP' | 'ALL';

/** Một bình luận trả về từ danh sách (repo.DanhSach — đã lọc phạm vi ở máy chủ). */
export interface BinhLuanRow {
  id: number;
  phienBanId: number;
  chaId: number | null;
  loai: LoaiBinhLuan;
  noiDung: string;
  phamVi: PhamViBinhLuan;
  trangThai: TrangThaiBinhLuan;
  nguoiTaoId: number;
  createdAt: string;
}

/** Vị trí neo bình luận trên tài liệu (trang + toạ độ chuẩn hoá) — gửi trong `neo`. */
export interface NeoViTri {
  trang?: number;
  x?: number;
  y?: number;
  [k: string]: unknown;
}

/** Đầu vào thêm bình luận (chỉ trường client được phép — khớp DTO máy chủ). */
export interface ThemBinhLuanInput {
  phienBanId: number;
  chaId?: number | null;
  loai?: LoaiBinhLuan;
  noiDung: string;
  trichDan?: string;
  neo?: NeoViTri;
  phamVi?: PhamViBinhLuan;
  nhomNhin?: number[];
  nhac?: number[];
}

/** Payload sự kiện SSE `binh-luan` (service.phatBinhLuan — CHỈ metadata, không nội dung). */
export interface SuKienBinhLuan {
  id: number;
  taiLieuId: number;
  phienBanId: number;
  loai: LoaiBinhLuan;
  phamVi: PhamViBinhLuan;
  nguoiTaoId: number;
  chaId: number | null;
}

interface KetQuaBinhLuan {
  rows: BinhLuanRow[];
  tongSo: number;
}

// ===== Bình luận (II.6) =====
export const danhSachBinhLuan = (taiLieuId: number) =>
  api.get<KetQuaBinhLuan>(EP.blDanhSach(taiLieuId));

export const themBinhLuan = (taiLieuId: number, input: ThemBinhLuanInput) =>
  api.post<{ id: number; taiLieuId: number; phienBanId: number; phamVi: PhamViBinhLuan }>(
    EP.blThem(taiLieuId),
    input,
  );

export const suaBinhLuan = (id: number, noiDung: string) =>
  api.put<void>(EP.blSua(id), { noiDung });

export const xoaBinhLuan = (id: number) => api.del<void>(EP.blXoa(id));

export const dongMoBinhLuan = (id: number, trangThai: TrangThaiBinhLuan) =>
  api.post<void>(EP.blDongMo(id), { trangThai });

// ===== Ý kiến kiểm tra (II.4) =====
export const themYKien = (
  boHoSoId: number,
  d: { phienBanId?: number | null; mucDo: 'MUST_FIX' | 'NOTE'; noiDung: string; maKetQua?: string },
) => api.post<{ id: number }>(EP.ykThem(boHoSoId), d);

export const dongMoYKien = (id: number, trangThai: TrangThaiBinhLuan) =>
  api.post<void>(EP.ykDongMo(id), { trangThai });

// ===== SSE: nhận bình luận tức thời =====
export interface TuyChonStreamBinhLuan {
  onBinhLuan: (sk: SuKienBinhLuan) => void;
  onMo?: () => void;
  onLoi?: (e: unknown) => void;
  fetchFn?: typeof fetch;
}

/**
 * Mở luồng SSE của một tài liệu; gọi onBinhLuan khi có `event: binh-luan`. Trả hàm dọn dẹp.
 */
export function moLuongBinhLuan(taiLieuId: number, opts: TuyChonStreamBinhLuan): () => void {
  return ketNoiSSE(BASE_URL + EP.blStream(taiLieuId), {
    fetchFn: opts.fetchFn,
    onMo: opts.onMo,
    onLoi: opts.onLoi,
    onSuKien: (sk: SuKienSSE) => {
      if (sk.event !== 'binh-luan') return;
      try {
        opts.onBinhLuan(JSON.parse(sk.data) as SuKienBinhLuan);
      } catch {
        // payload hỏng — bỏ qua
      }
    },
  });
}
