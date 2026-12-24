// Bộ gọi API dùng chung.
// - credentials: 'include' → gửi/nhận cookie __Host- (phiên + CSRF).
// - Tự gắn header X-CSRF-Token (đọc cookie __Host-edms_csrf) cho POST/PUT/DELETE/PATCH.
// - Phân tích problem+json thành ApiError.
// - KHÔNG lưu token ở JS; phiên nằm ở cookie __Host- do máy chủ quản lý.

import { laGhi, layCSRF, HEADER_CSRF } from './csrf';
import { ApiError, tuResponse } from './errors';

/** Base URL API — từ biến môi trường, mặc định same-origin (''). KHÔNG gán cứng. */
const BASE_URL = (import.meta.env?.VITE_API_BASE_URL ?? '').replace(/\/$/, '');

/** Hook xử lý 401 toàn cục (đăng xuất/điều hướng) — AuthProvider đăng ký. */
let onChuaXacThuc: (() => void) | null = null;
export function dangKyXuLy401(fn: (() => void) | null): void {
  onChuaXacThuc = fn;
}

export interface TuyChonGoi {
  method?: string;
  /** Thân JSON (sẽ được JSON.stringify). */
  body?: unknown;
  /** Query string dạng đối tượng. */
  query?: Record<string, string | number | boolean | undefined>;
  signal?: AbortSignal;
  /** Bỏ qua xử lý 401 toàn cục (dùng cho chính endpoint đăng nhập/phiên). */
  boQua401?: boolean;
  headers?: Record<string, string>;
}

function dungURL(path: string, query?: TuyChonGoi['query']): string {
  const url = BASE_URL + path;
  if (!query) return url;
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v !== undefined) sp.set(k, String(v));
  }
  const qs = sp.toString();
  return qs ? `${url}?${qs}` : url;
}

/** Gọi API cấp thấp — trả Response thô đã kiểm lỗi. */
export async function goiTho(path: string, opts: TuyChonGoi = {}): Promise<Response> {
  const method = (opts.method ?? 'GET').toUpperCase();
  const headers: Record<string, string> = { Accept: 'application/json', ...opts.headers };

  let body: BodyInit | undefined;
  if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(opts.body);
  }

  // Double-submit CSRF: gắn header cho mọi thao tác ghi khi có cookie CSRF.
  if (laGhi(method)) {
    const token = layCSRF();
    if (token) headers[HEADER_CSRF] = token;
  }

  const res = await fetch(dungURL(path, opts.query), {
    method,
    headers,
    body,
    credentials: 'include',
    signal: opts.signal,
  });

  if (!res.ok) {
    const err = await tuResponse(res);
    if (err.status === 401 && !opts.boQua401) {
      onChuaXacThuc?.();
    }
    throw err;
  }
  return res;
}

/** Gọi API và trả JSON đã parse (hoặc undefined nếu 204/không có thân). */
export async function goi<T = unknown>(path: string, opts: TuyChonGoi = {}): Promise<T> {
  const res = await goiTho(path, opts);
  if (res.status === 204) return undefined as T;
  const ct = res.headers.get('content-type') ?? '';
  if (!ct.includes('json')) return undefined as T;
  return (await res.json()) as T;
}

export const api = {
  get: <T>(path: string, opts?: Omit<TuyChonGoi, 'method' | 'body'>) =>
    goi<T>(path, { ...opts, method: 'GET' }),
  post: <T>(path: string, body?: unknown, opts?: Omit<TuyChonGoi, 'method'>) =>
    goi<T>(path, { ...opts, method: 'POST', body }),
  put: <T>(path: string, body?: unknown, opts?: Omit<TuyChonGoi, 'method'>) =>
    goi<T>(path, { ...opts, method: 'PUT', body }),
  del: <T>(path: string, opts?: Omit<TuyChonGoi, 'method'>) =>
    goi<T>(path, { ...opts, method: 'DELETE' }),
  patch: <T>(path: string, body?: unknown, opts?: Omit<TuyChonGoi, 'method'>) =>
    goi<T>(path, { ...opts, method: 'PATCH', body }),
};

export { ApiError };
