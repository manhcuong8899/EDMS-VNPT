# EDMS — Hệ thống Quản lý Hồ sơ Dự án (trên nền Platform quản trị doanh nghiệp)

Module nghiệp vụ đầu tiên của một **Platform phát triển các module quản trị doanh nghiệp**, xây dựng theo quy trình **vnpt-sdlc** (phân tích → thiết kế → lập trình → kiểm thử → đóng gói, với vòng Xem xét – Kiểm thử – Thẩm định).

> Trạng thái: **Đợt 1 đã hoàn thành lập trình** (máy chủ + giao diện), qua biên dịch, kiểm thử tự động và xem xét mã độc lập (0 lỗi lớn). Các cổng chất lượng vnpt-sdlc (G0–G7) do người có thẩm quyền ký.

## Kiến trúc

- **Máy chủ (Go 1.27):** Modular **Clean Architecture** + Interface + **Repository Pattern** + **Dependency Injection** (lắp tay) làm nền tảng dùng lại. Biên dịch + che mã (garble) để đóng gói cho khách hàng.
- **CSDL:** PostgreSQL. Nhật ký thao tác **băm móc xích append-only** + điểm neo (chống giả mạo).
- **Giao diện (React 19 + Ant Design 6 + AG Grid Community):** Web App đa thiết bị (PWA), lưới dữ liệu **lọc & tra cứu ngay trên từng cột**. Không phát hành source map.
- **Security Middleware Platform** dùng chung 10 lớp (Request ID/Recovery, Security Headers, Size/Timeout, Rate Limit, Auth, Authz, Input Validation, Business, Audit/Response Control, HTTP Response).

## Phân quyền

Admin cấu hình trên giao diện (không viết cứng), **hai lớp**:
1. Quyền tới từng **chức năng × thao tác** (gồm nhập/xuất Excel, bình luận, thẩm định, trình, kiểm tra, phê duyệt, phát hành, tải tệp…).
2. Quyền theo **phạm vi dữ liệu** (hệ thống / đơn vị theo cây tổ chức / dự án / thư mục / bộ hồ sơ / hồ sơ).

Kiểm tra quyền ở **máy chủ** cho mọi truy vấn (lưới, tìm kiếm, tải tệp, SSE). Mỗi module **tự khai báo quyền**.

## Chức năng đợt 1

Quản trị hệ thống & tài khoản (đăng nhập 2 bước + 2FA TOTP), cơ cấu tổ chức đa cấp (thêm/sửa/di chuyển/ngừng), quản lý tệp (chống mã độc / path-traversal / SSRF), hồ sơ – tài liệu – phiên bản, **quy trình động cấu hình theo từng dự án** (ghim phiên bản, phân giải người xử lý động, tách bạch vai trò), phát hành (khoá sửa), **bình luận trực tiếp trên tài liệu** (SSE), thông báo, nhập/xuất Excel.

## Cấu trúc kho

```
src/        Mã nguồn máy chủ Go (platform, shared, modules, bootstrap)
web/        Giao diện React (Vite + TypeScript)
docs/       Tài liệu nghiệp vụ, thiết kế (SAD, CSDL, OpenAPI, ADR), ATTT, truy vết
```

## Chạy thử (môi trường phát triển)

```bash
# Máy chủ
export EDMS_DB_URL="postgres://<user>@<host>/<db>?sslmode=disable"
export EDMS_HMAC_KEY=$(openssl rand -hex 32) EDMS_KEK=$(openssl rand -hex 32)
go run ./src/bootstrap migrate
go run ./src/bootstrap set-admin-password '<mật khẩu quản trị>'   # mở khoá tài khoản 'quantri'
go run ./src/bootstrap serve

# Giao diện (cửa sổ khác)
cd web && EDMS_API_PROXY=http://127.0.0.1:8090 npm install --legacy-peer-deps && npm run dev
```

Kiểm thử: `make check` (máy chủ) · `cd web && npm run build && npx vitest run` (giao diện).
