# EDMS Web — Khung giao diện (đợt 1)

App shell + đăng nhập 2 bước/2FA + điều hướng theo quyền. Vite + React 19 + TypeScript +
Ant Design 6 + React Router 7 + PWA. Ngôn ngữ vi-VN (AntD `vi_VN`).

## Lệnh

```bash
npm install            # cài phụ thuộc (dùng --legacy-peer-deps nếu cần)
npm run dev            # phát triển — cổng 5173 (proxy API sang EDMS_API_PROXY)
npm run build          # tsc --noEmit + vite build (PWA sinh sw.js)
npm run typecheck      # tsc --noEmit
npm run lint           # eslint
npm run test           # vitest run
node scripts/gen-icons.mjs   # sinh lại biểu tượng PWA
```

## Cấu hình

- `VITE_API_BASE_URL` — base URL API (mặc định rỗng = same-origin). KHÔNG gán cứng URL.
- `EDMS_API_PROXY` — đích proxy backend khi dev (mặc định `http://localhost:8080`).

Cookie `__Host-` yêu cầu same-site + Secure; dev nên chạy same-origin qua proxy của Vite
(đã cấu hình `/auth`, `/xac-thuc`, `/api`, `/healthz`).

## Cấu trúc

- `src/api` — client fetch (`credentials: include`), CSRF double-submit (`X-CSRF-Token` từ
  cookie `__Host-edms_csrf`), phân tích lỗi RFC 9457 (problem+json), DTO, endpoint.
- `src/auth` — context phiên, máy trạng thái đăng nhập 2 bước/2FA, route bảo vệ, kiểm quyền.
- `src/layout` — App Shell (sider/menu máy tính, BottomNav di động), menu lọc theo quyền.
- `src/pages` — Đăng nhập (+ `login/`), đổi mật khẩu, dashboard, placeholder.
- `src/components/ui` — lớp bọc Ant Design (ADR-003) + thành phần di động.
- `src/i18n`, `src/theme.ts` — chuỗi vi-VN, theme token (chờ ảnh khdn-vinaphone.vn).

## Chờ chốt / để lại

- Màu & bố cục chi tiết theo khdn-vinaphone.vn (chưa có ảnh chụp) — chỉnh qua `src/theme.ts`.
- Slice sau: màn hình quản trị, lưới AG Grid (hợp đồng DataGrid), trình xem pdf.js + bình
  luận, luồng duyệt/phát hành, en-US, tách mã theo tuyến (gói hiện ~291 KB gzip một chunk).
