// Lớp gọi API Trung tâm thông báo (X.1.07) — khớp thongbao/module.go thật.
// Danh sách + đánh dấu đã đọc + SSE per-user (event `thong-bao`). Chỉ chủ nhân nhận kênh của
// mình (máy chủ kiểm danh tính + Origin). KHÔNG cache phản hồi (dữ liệu cá nhân).
import { api } from './client';
import { EP } from './endpoints';
import { ketNoiSSE, type SuKienSSE } from './sse';

const BASE_URL = (import.meta.env?.VITE_API_BASE_URL ?? '').replace(/\/$/, '');

/** Một thông báo (repo.LietKe). */
export interface ThongBaoRow {
  id: number;
  tieuDe: string;
  noiDung: string | null;
  lienKet: string | null;
  createdAt: string | null;
  daDoc: boolean;
}

export interface KetQuaThongBao {
  rows: ThongBaoRow[];
  tongSo: number;
}

/** Payload sự kiện SSE `thong-bao` (service.Gui — chỉ metadata). */
export interface SuKienThongBao {
  id: number;
  tieuDe: string;
  lienKet: string;
}

/** Liệt kê thông báo của người đang đăng nhập (chuaDoc=true chỉ lấy chưa đọc). */
export const danhSachThongBao = (chuaDoc = false) =>
  api.get<KetQuaThongBao>(EP.tbDanhSach, chuaDoc ? { query: { chuaDoc: 'true' } } : undefined);

/** Đánh dấu một thông báo đã đọc (chỉ của chính mình). */
export const danhDauDoc = (id: number) => api.post<void>(EP.tbDanhDauDoc(id));

/** Đánh dấu tất cả đã đọc. */
export const danhDauDocHet = () => api.post<{ soDaDoc: number }>(EP.tbDanhDauDocHet);

/** Tuỳ chọn mở luồng SSE thông báo. */
export interface TuyChonStreamThongBao {
  onThongBao: (sk: SuKienThongBao) => void;
  onMo?: () => void;
  onLoi?: (e: unknown) => void;
  fetchFn?: typeof fetch;
}

/**
 * Mở luồng SSE thông báo của người đang đăng nhập; gọi onThongBao khi có `event: thong-bao`.
 * Trả hàm dọn dẹp (huỷ kết nối).
 */
export function moLuongThongBao(opts: TuyChonStreamThongBao): () => void {
  return ketNoiSSE(BASE_URL + EP.tbStream, {
    fetchFn: opts.fetchFn,
    onMo: opts.onMo,
    onLoi: opts.onLoi,
    onSuKien: (sk: SuKienSSE) => {
      if (sk.event !== 'thong-bao') return;
      try {
        opts.onThongBao(JSON.parse(sk.data) as SuKienThongBao);
      } catch {
        // payload hỏng — bỏ qua
      }
    },
  });
}
