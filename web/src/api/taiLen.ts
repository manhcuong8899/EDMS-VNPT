// Tải lên tệp theo PHẦN (multipart/chunked) khớp tep/module.go:
//   POST /tai-len            → mở phiên { phienId, soPhan }
//   PUT  /tai-len/{id}/phan/{so} (octet-stream) → nhận từng phần
//   POST /tai-len/{id}/hoan-tat → kiểm magic-bytes + SHA-256 → { tepId, loaiTep, trangThaiQuet }
// Backend kiểm magic-bytes ở HoanTat → loại tệp không hợp lệ trả 415 (ApiError).
// LOGIC THUẦN (fetch tiêm được) để kiểm thử đơn vị tiến trình + lỗi 415.
import { api, ApiError } from './client';
import { EP } from './endpoints';
import { layCSRF, HEADER_CSRF } from './csrf';
import type { KetQuaTaiLen, PhienTaiLen } from './hosoTypes';

const BASE_URL = (import.meta.env?.VITE_API_BASE_URL ?? '').replace(/\/$/, '');

/** Kích thước phần mặc định (5 MiB). */
export const KICH_THUOC_PHAN_MAC_DINH = 5 * 1024 * 1024;

export interface TienTrinhTaiLen {
  /** Số phần đã gửi xong. */
  daGui: number;
  /** Tổng số phần. */
  tong: number;
  /** Phần trăm 0..100. */
  phanTram: number;
}

export interface TuyChonTaiLen {
  kichThuocPhan?: number;
  onTienTrinh?: (t: TienTrinhTaiLen) => void;
  signal?: AbortSignal;
  /** Hàm fetch tiêm vào (test). Mặc định global fetch. */
  fetchFn?: typeof fetch;
}

/** Gửi một phần nhị phân (octet-stream) kèm CSRF double-submit. */
async function guiPhan(
  phienId: string,
  so: number,
  phan: Blob,
  fetchFn: typeof fetch,
  signal?: AbortSignal,
): Promise<void> {
  const headers: Record<string, string> = { 'Content-Type': 'application/octet-stream' };
  const token = layCSRF();
  if (token) headers[HEADER_CSRF] = token;
  const res = await fetchFn(BASE_URL + EP.tepGuiPhan(phienId, so), {
    method: 'PUT',
    credentials: 'include',
    headers,
    body: phan,
    signal,
  });
  if (!res.ok) {
    throw new ApiError({
      status: res.status,
      maLoi: 'LOI_GUI_PHAN',
      detail: (await thanLoi(res)) || 'Gửi phần tải lên thất bại',
    });
  }
}

async function thanLoi(res: Response): Promise<string> {
  try {
    const j = (await res.json()) as { detail?: string };
    return j?.detail ?? '';
  } catch {
    return '';
  }
}

/**
 * Tải lên một tệp theo phần; báo tiến trình sau mỗi phần; trả kết quả hoàn tất.
 * Ném ApiError (status 415) khi backend từ chối loại tệp (magic-bytes).
 */
export async function taiLenTep(file: File, opts: TuyChonTaiLen = {}): Promise<KetQuaTaiLen> {
  const fetchFn = opts.fetchFn ?? fetch;
  const kichThuocPhan = opts.kichThuocPhan ?? KICH_THUOC_PHAN_MAC_DINH;

  const phien = await api.post<PhienTaiLen>(EP.tepBatDau, {
    tenTep: file.name,
    dungLuong: file.size,
    kichThuocPhan,
    contentType: file.type || 'application/octet-stream',
  });

  const tong = phien.soPhan > 0 ? phien.soPhan : 1;
  opts.onTienTrinh?.({ daGui: 0, tong, phanTram: 0 });

  for (let so = 0; so < tong; so++) {
    if (opts.signal?.aborted)
      throw new ApiError({ status: 0, maLoi: 'HUY', detail: 'Đã huỷ tải lên' });
    const dau = so * kichThuocPhan;
    const cuoi = Math.min(dau + kichThuocPhan, file.size);
    await guiPhan(phien.phienId, so, file.slice(dau, cuoi), fetchFn, opts.signal);
    const daGui = so + 1;
    opts.onTienTrinh?.({ daGui, tong, phanTram: Math.round((daGui / tong) * 100) });
  }

  // HoanTat: magic-bytes + SHA-256 (415 nếu loại tệp không hợp lệ).
  return api.post<KetQuaTaiLen>(EP.tepHoanTat(phien.phienId), undefined);
}
