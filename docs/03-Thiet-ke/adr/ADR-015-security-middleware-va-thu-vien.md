# ADR-015: Security Middleware Platform dùng chung và bộ thư viện an toàn thông tin

- **Thành phần:** Lõi nền tảng `src/platform/secmw` + bộ công nghệ ATTT backend (Go)
- **Trạng thái:** Đã triển khai (đợt nền tảng) — chờ Kiến trúc sư + ATTT phê duyệt
- **Quyết định:** Xây **chuỗi Security Middleware 10 lớp dùng chung** (ngoài→trong) cho mọi
  ứng dụng/module mount cùng một mức phòng thủ; chọn bộ thư viện Go thuần, 0 bản quyền,
  hợp đóng gói che mã (ADR-012) và cài tại hạ tầng khách hàng.
- **Ngày / Người quyết định:** 24/12/2026 / chờ duyệt G2

## Bối cảnh và yêu cầu
Yêu cầu khách hàng: một **Security Middleware Platform dùng chung** cho tất cả ứng dụng, theo
cấu trúc: Request ID & Recovery → Security Headers → Request Size & Timeout → Rate Limiting →
Authentication → Authorization → Input Validation → Business Handler → Audit & Response Control →
HTTP Response; đồng thời bảo đảm kiểm soát các mối nguy OWASP (SQLi, XSS, CSRF, SSRF, IDOR/BOLA,
Broken Auth, Path Traversal, File Upload, Sensitive Data Exposure, DoS, Dependency Vuln, Race
Condition, Business Logic Abuse, Mass Assignment).

Hệ đã có một phần chuỗi (RequestID, GhiNhatKy, HoiLoi recover, phiên __Host- thật, CSRF
double-submit, khoá đăng nhập/2FA, DataGrid whitelist tham số hoá, nhật ký băm móc xích). ADR
này gom phần còn thiếu thành **một gói nền tảng `secmw`** và chốt bộ công cụ ATTT.

## Quyết định theo từng hạng mục

### 1. Router: `net/http` stdlib (giữ) — KHÔNG thêm Gin/Chi
- **Bối cảnh:** `net/http` + `ServeMux` (Go 1.22+ hỗ trợ method+path pattern) đã đủ định tuyến.
- **Quyết định:** Giữ stdlib; `secmw` cung cấp hàm `LapChuoi` lắp chuỗi dưới kiểu
  `func(http.Handler) http.Handler` trung lập.
- **Hệ quả:** Không thêm phụ thuộc, dễ che mã/đóng gói; middleware dùng chung mọi module.
- **Loại:** Gin/Chi — thêm bề mặt phụ thuộc mà không có nhu cầu tính năng tương xứng.

### 2. Authorization: PDP tự viết (giữ) — thay Casbin/OPA
- **Quyết định:** Giữ PDP tự viết ở **từng handler** qua `can()`; `secmw.BuocQuyen` chỉ là helper
  TUỲ CHỌN gắn PERM tĩnh cho route không phụ thuộc đối tượng.
- **Lý do:** Phân quyền EDMS cần kiểm theo **đối tượng dữ liệu** (Lớp 2 — chống IDOR/BOLA) và
  mảnh phạm vi ghép vào SQL cuối cùng (BR-07); middleware route-tĩnh không thấy tham số/đối tượng.
- **Hệ quả:** Authorization KHÔNG bị ép thành một middleware chặn đầu chuỗi.
- **Loại:** Casbin/OPA — mô hình chính sách ngoài, khó biểu đạt phạm vi theo cây tổ chức đã có;
  thêm phụ thuộc/bản quyền vận hành.

### 3. Xác thực phiên: Session __Host- (giữ) — thay JWT
- **Quyết định:** Giữ phiên server-side băm SHA-256, cookie `__Host-`, hạn trượt+tuyệt đối, thu
  hồi được; không dùng JWT làm token truy cập.
- **Lý do:** Thu hồi tức thời (đóng phiên khi đổi mật khẩu), không lộ claim, hợp MFA/OIDC sau.
- **Loại:** JWT stateless — khó thu hồi, rủi ro lộ/again-replay; để dành cho liên kết SSO (ADR-009).

### 4. Rate Limiting: `golang.org/x/time/rate` in-memory (+ Redis sau)
- **Quyết định:** Token bucket theo IP + nhóm endpoint nhạy cảm (`/xac-thuc`,`/auth`) qua
  interface `BoGioiHan`; bản in-memory dọn rác định kỳ. IP lấy an toàn theo `SoProxyTinCay`.
- **Hệ quả:** Chống DoS/brute-force; khi chạy **nhiều máy**, thay backend **Redis** (GCRA/INCR+EXPIRE)
  qua cùng interface mà không đụng middleware.
- **Loại:** Chỉ dựa `http.Server` timeout — không đủ chặn tần suất; thư viện ngoài nặng hơn.

### 5. Input Validation: `go-playground/validator/v10` + DisallowUnknownFields
- **Quyết định:** Helper generic `DocVaXacThuc[T]`: giải mã JSON **DisallowUnknownFields**
  (chống **Mass Assignment**) + validate struct tag; lỗi → 422 RFC 9457 kèm danh sách `viPham`.
  DTO GHI RIÊNG cho mỗi thao tác (danh sách trường được phép cập nhật).
- **Hệ quả:** Một điểm kiểm đầu vào thống nhất; migrate handler dần (đã chuyển mẫu: tạo/sửa
  người dùng, cập nhật tham số).
- **Loại:** Tự viết validate rải rác — không nhất quán, dễ bỏ sót.

### 6. SQL Injection: `pgx` + DataGrid whitelist tham số hoá (giữ) + Fuzz
- **Quyết định:** Mọi truy vấn tham số hoá `$N`; builder DataGrid chỉ nhận cột/toán tử trong
  whitelist; thêm **Fuzz** (Go built-in) cho parser filter để chứng minh bất biến tham số hoá.
- **Loại:** ORM sinh SQL động — khó kiểm soát/che mã.

### 7. Secret Management: **OpenBao** (thay Vault) — biến môi trường + KEK/HMAC
- **Quyết định:** Khoá nạp từ môi trường (`EDMS_HMAC_KEY`/`EDMS_KEK`), không nhúng; nơi lưu trữ
  bí mật tập trung chọn **OpenBao** (fork mã nguồn mở của Vault, không ràng buộc BSL).
- **Loại:** HashiCorp Vault — đổi giấy phép BSL, rủi ro bản quyền cho hệ cài tại khách hàng.

### 8. Structured Logging: `slog` (giữ) + Masking
- **Quyết định:** `slog` JSON; helper `Che`/`CheEmail` **masking** dữ liệu nhạy cảm khi ghi log;
  không ghi bí mật/PII rõ. Response Control đặt `Cache-Control: no-store` cho API.
- **Loại:** Zap — `slog` stdlib đủ dùng, ít phụ thuộc.

### 9. Security Headers: tự đặt qua middleware
- **Quyết định:** `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, **CSP** chặt cấu hình
  được, **HSTS** khi HTTPS, nhóm `Cross-Origin-*`, bỏ header lộ phiên bản.

### 10. Bộ công cụ quét ATTT
- **Quyết định:** `make security` chạy **go vet**, **Race Detector** (`go test -race`), **gosec**,
  **golangci-lint** (cấu hình `.golangci.yml`: errcheck/govet/staticcheck/gosec), **govulncheck**,
  **Go Fuzzing**. OpenTelemetry cho distributed tracing (ADR-011) tích hợp sau ở tầng server.
- **Hệ quả tại môi trường này:** go vet / race / gosec / golangci-lint chạy được; **govulncheck**
  cần mạng tới `vuln.go.dev` → chạy ở **CI**. Công cụ quét là THÔNG TIN, không chặn `make check`;
  xử lý phát hiện theo DEV-01, KHÔNG thêm `//nolint`/`#nosec` để qua cổng.

## Ma trận nguy cơ → biện pháp (bố trí trong chuỗi)
| Nguy cơ | Lớp/biện pháp |
|---|---|
| SQL Injection | pgx tham số hoá + DataGrid whitelist + Fuzz |
| XSS | CSP + nosniff + output JSON (không render HTML) |
| CSRF | CSRF double-submit + SameSite (Lớp 5b) |
| SSRF | Kiểm soát URL/đích outbound ở adapter (nguyên tắc; áp khi có tích hợp) |
| IDOR/BOLA | PDP kiểm quyền theo đối tượng ở handler (Lớp 6) |
| Broken Auth | Phiên __Host- + 2FA/TOTP + khoá brute-force; OIDC sau |
| Path Traversal | Kiểm soát đường dẫn trong phạm vi lưu trữ (áp ở module tệp) |
| File Upload | Kiểm định dạng/dung lượng + MaxBytes; quét mã độc ở module tệp |
| Sensitive Data | Masking log + no-store + mã hóa KEK |
| DoS | Rate Limit + Timeout + MaxBytes + Server timeout |
| Dependency Vuln | govulncheck (CI) + cập nhật bản vá |
| Race Condition | Race Detector + kiểm soát goroutine |
| Business Logic Abuse | Kiểm soát nghiệp vụ tại backend (use case) |
| Mass Assignment | DTO ghi riêng + DisallowUnknownFields |

## Phần để lại
- Backend Redis cho rate limit khi chạy nhiều máy (interface đã sẵn).
- OIDC/OAuth2 (go-oidc) cho SSO — ADR-009.
- SSRF guard + File upload scan khi triển khai module tệp.
- OpenTelemetry tracing ở tầng server.
- Migrate toàn bộ handler còn lại sang `DocVaXacThuc`.
