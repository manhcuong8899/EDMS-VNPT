// Đọc token CSRF từ cookie __Host-edms_csrf do backend đặt (HttpOnly=false để JS đọc được)
// và gắn lại qua header X-CSRF-Token cho thao tác GHI — đúng cơ chế double-submit của
// src/modules/taikhoan/taikhoan/middleware.go (MiddlewareCSRF).

export const COOKIE_CSRF = '__Host-edms_csrf';
export const HEADER_CSRF = 'X-CSRF-Token';

/** Phương thức HTTP cần kèm token CSRF (mọi thao tác ghi). */
const PHUONG_THUC_GHI = new Set(['POST', 'PUT', 'DELETE', 'PATCH']);

export function laGhi(method: string): boolean {
  return PHUONG_THUC_GHI.has(method.toUpperCase());
}

/** Đọc giá trị một cookie theo tên từ document.cookie (null nếu không có). */
export function docCookie(ten: string, cookieStr?: string): string | null {
  const nguon = cookieStr ?? (typeof document !== 'undefined' ? document.cookie : '');
  if (!nguon) return null;
  for (const phan of nguon.split(';')) {
    const i = phan.indexOf('=');
    if (i < 0) continue;
    const k = phan.slice(0, i).trim();
    if (k === ten) return decodeURIComponent(phan.slice(i + 1).trim());
  }
  return null;
}

/** Lấy token CSRF hiện tại (từ cookie). */
export function layCSRF(cookieStr?: string): string | null {
  return docCookie(COOKIE_CSRF, cookieStr);
}
