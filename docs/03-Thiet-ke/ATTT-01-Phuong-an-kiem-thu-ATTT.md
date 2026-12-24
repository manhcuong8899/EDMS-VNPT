# ATTT-01 — Phương án kiểm thử An toàn thông tin ứng dụng (PA-ATTT) + Rà soát 14 tiêu chí bảo mật

- **Phạm vi:** EDMS/Security Middleware Platform (đợt 1 — lõi nền tảng) tại `/home/user/edms-dot1/`.
- **Chuẩn đối chiếu:** OWASP ASVS 4.0.3, OWASP Top 10 (2021), STRIDE, CWE.
- **Người lập:** security-auditor (độc lập, khách quan).
- **Ngày:** 2026-12-24.
- **Tham chiếu:** ADR-015 (Security Middleware & thư viện), SD-01 SAD, SD-02 (PDP hai lớp + data-scope), BA-04 (Ma trận phân quyền).

> **Lưu ý phạm vi đợt 1:** Chưa có module tệp (File Storage Gateway / bộ chuyển đổi CAD) và frontend. Do đó các nguy cơ **SSRF, Path Traversal, File Upload, XSS output-encoding** mới chỉ có *nền phòng thủ chung* (CSP, size limit, validation) và sẽ được rà kỹ khi có module nghiệp vụ tương ứng. Mục này được đánh dấu rõ trong bảng.

---

## 1. Kết quả XÁC MINH độc lập (không chỉ tin báo cáo dev)

Thực hiện trực tiếp trên mã nguồn hiện có, có dựng PostgreSQL 16 tạm (unix socket, user thường) + `EDMS_TEST_DSN` để chạy test tích hợp thật.

| Hạng mục | Lệnh | Kết quả |
|---|---|---|
| Biên dịch | `go build ./...` | **PASS** (0 lỗi) |
| Phân tích tĩnh vet | `go vet ./...` | **PASS** (0 cảnh báo) |
| Định dạng | `gofmt -l src/` | **PASS** (không tệp lệch chuẩn) |
| Cổng chất lượng | `make check` (build+vet+test, có DB) | **PASS** — gồm `src/tests/integration` chạy thật 4.7s |
| Race Detector | `go test -race -count=1 ./...` (có DB) | **PASS** — 0 DATA RACE; integration 17.7s |
| Số test | `go test -v` RUN | **76** lượt chạy (unit + tích hợp), tất cả PASS |
| SAST | `gosec ./...` | 16 phát hiện — phân loại ở §3 (0 đúng-dương Critical/High trong mã sản phẩm) |
| SCA | `govulncheck ./...` | **Không chạy được ở môi trường này** (proxy chặn `vuln.go.dev` — 403). Phải chạy ở **CI có mạng**. |
| Lint | `golangci-lint` | có sẵn (`.golangci.yml`) — chạy trong cổng CI |

### 1.1 Kiểm chứng từng lớp Security Middleware (đọc mã + chạy thật)

Đã **dựng máy chủ thật** (`serve`) và dùng `curl` xác nhận hành vi (không chỉ đọc khung):

- **Lớp 2 — Security Headers** (`headers.go`): phản hồi thực tế trả đủ và đúng giá trị:
  `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`,
  `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'`,
  `Cross-Origin-Opener-Policy/Resource-Policy/Embedder-Policy`, `X-Permitted-Cross-Domain-Policies: none`.
  Header lộ hạ tầng (`Server`, `X-Powered-By`) **đã bị gỡ** (xác nhận không xuất hiện). HSTS chỉ bật khi cấu hình (an toàn khi thử HTTP cục bộ).
- **Lớp 3 — Size/Timeout** (`limits.go`): `MaxBytesReader` chặn thân vượt ngưỡng (test `TestGioiHanThanChan413` → 413); `TimeoutHandler` trả 503 problem+json (`TestThoiHanTraVe503`).
- **Lớp 4 — Rate Limit** (`ratelimit.go`,`ip.go`): chạy thật với burst=3 → quan sát `200 200 429 429 ...` kèm `Retry-After: 1`, `Content-Type: application/problem+json`. Nhóm `/xac-thuc`,`/auth` áp bộ chặt hơn (`TestRateLimitNhomNhayCamChatHon`). **Lấy IP an toàn:** khi `SoProxyTinCay=0` **không tin** `X-Forwarded-For`, luôn dùng `RemoteAddr` (`TestIPKhachKhongTinHeaderKhiKhongCoProxy`); khi n>0 lấy đúng phần tử thứ n từ phải (chống chèn IP giả né bucket). Có dọn rác bucket chống rò bộ nhớ.
- **Lớp 5 — Authentication/CSRF** (`taikhoan/.../middleware.go`): phiên cookie `__Host-` (HttpOnly, Secure, SameSite=Lax), token lưu dạng **băm SHA-256** trong DB; CSRF double-submit HMAC so **hằng thời gian** cho mọi thao tác ghi khi có phiên. Không nhận danh tính/đặc quyền từ client.
- **Lớp 6 — Authorization** (`authz.go` + PDP): PDP **hai lớp** — Lớp 1 quyền chức năng (`Can`), Lớp 2 ràng buộc đối tượng (`Authorize` + data-scope ltree `duong_dan <@ any(...)`) chống IDOR/BOLA.
- **Lớp 7 — Input Validation** (`validate.go`): `DisallowUnknownFields` chặn trường lạ (`TestDocVaXacThucChanMassAssignment`), sai kiểu/thiếu tag → **422** kèm danh sách vi phạm (`TestDocVaXacThucTruongSai`); thông điệp lỗi an toàn (không lộ chi tiết parser).
- **Lớp 9 — Audit & Response Control** (`response.go`): `Cache-Control: no-store` + `Pragma: no-cache` cho API (xác nhận live), bỏ qua `/static`,`/assets`; `Che`/`CheEmail` masking **không lộ bí mật** cho chuỗi ngắn (`TestCheKhongLoBiMat`). Nhật ký truy cập có request_id; nhật ký kiểm toán băm móc xích append-only + AuditVerifier (`TestAuditVerifierPhatHienGiaMao`).
- **Lắp chuỗi** (`bootstrap/app.go` → `secmw.LapChuoi`): đúng thứ tự 10 lớp ngoài→trong; prod **bắt buộc** `EDMS_HMAC_KEY`+`EDMS_KEK` (≥32 byte) — xác nhận máy chủ từ chối khởi động khi khoá yếu/thiếu ở prod.

### 1.2 Quản lý bí mật — quét mã & lịch sử

- Không có tệp `.env`, `*.pem`, `*.key` trong cây nguồn.
- Không có bí mật mã hoá cứng; khoá HMAC/KEK nạp từ **môi trường** (`baomat.NapTuMoiTruong`), dev cho phép ephemeral kèm cảnh báo, prod bắt buộc.
- Lịch sử git (3 commit) không chứa khoá/bí mật.

---

## 2. Rà soát 14 TIÊU CHÍ bảo mật (yêu cầu khách hàng)

| # | Nguy cơ | Biện pháp kiểm soát | Vị trí trong mã (file:dòng) | Cách kiểm chứng | Kết quả |
|---|---|---|---|---|---|
| 1 | **SQL Injection** | Parameterized SQL (pgx `$N`); định danh bảng/cột **whitelist**; DataGrid tham số hoá | `shared/grid/grid.go`; `tochuc/.../repo.go:50,63`; `hethong/.../repo_*.go`; `phanquyen/.../pdp.go:228` | Đọc mã: mọi giá trị qua `$N`; không nối chuỗi từ input người dùng; fuzz `FuzzDungLuoi` | **Đạt** |
| 2 | **XSS** | API JSON thuần (`default-src 'none'`), CSP chặt, `X-Content-Type-Options: nosniff`; output-encoding thuộc frontend | `secmw/headers.go:11,16-19` | `curl -I` xác nhận CSP + nosniff | **Một phần** (output-encoding gắn **frontend** — chưa có đợt này) |
| 3 | **CSRF** | Cookie `__Host-` + SameSite=Lax + double-submit CSRF HMAC, so hằng thời gian cho mọi thao tác ghi | `taikhoan/.../middleware.go:34-50`; `session.go:71-77`; `dto.go:62-76` | Đọc mã + integration | **Đạt** |
| 4 | **SSRF** | Chưa có kết nối outbound nào từ nghiệp vụ; chuỗi phòng thủ chung sẵn sàng | — (chưa có module gọi ngoài) | N/A đợt này | **Chưa áp dụng** (gắn module tệp + bộ chuyển đổi CAD; cần allowlist đích/outbound khi có) |
| 5 | **IDOR/BOLA** | PDP Lớp 2 kiểm quyền theo **đối tượng** + data-scope ltree lọc theo nhánh tổ chức | `phanquyen/.../pdp.go:94-141,180-233`; `authz.go` (chú thích thiết kế) | integration `TestM2ChanLeoThangGanVaiTro`, `TestM1ThuHoiYeuToNguoiKhac` | **Đạt** |
| 6 | **Broken Authentication** | argon2id (hằng thời gian); 2FA TOTP (RFC 6238) + khoá dò; OTP một lần; phiên hạn trượt/tuyệt đối; token băm SHA-256 | `taikhoan/.../matkhau.go:44-54`; `totp.go`; `otp.go`; `session.go` | integration `TestH1KhoaThuSai2FA...`, `TestDangNhapAdmin2FAFlow`, `TestL2DoiMatKhauDongPhienKhac` | **Đạt** |
| 7 | **Path Traversal** | Ngưỡng/CSP chung; đọc tệp hệ thống chỉ từ thư mục migration do vận hành kiểm soát | `platform/migrate/migrate.go:37` (G304 — đường dẫn do operator cấu hình) | Đọc mã | **Chưa áp dụng** nghiệp vụ (gắn module tệp: cần chuẩn hoá & giới hạn phạm vi lưu trữ khi có) |
| 8 | **File Upload Attack** | — | — | — | **Chưa áp dụng** (gắn module tệp: kiểm định dạng/magic-byte, dung lượng, quét mã độc qua File Storage Gateway) |
| 9 | **Sensitive Data Exposure** | Masking log (`Che`/`CheEmail`); `no-store`; mã hoá KEK; không lộ chi tiết lỗi; header fingerprint bị gỡ | `secmw/response.go:11-55`; `headers.go:28-29`; `baomat/baomat.go` | `TestCheKhongLoBiMat`, `TestKhongLuuTru`, live curl | **Đạt** |
| 10 | **Denial of Service** | Rate limit token-bucket theo IP + nhóm nhạy cảm; MaxBytes; TimeoutHandler; Read/WriteTimeout tầng server; dọn rác bucket | `secmw/ratelimit.go`,`limits.go`,`ip.go`; `httpx/server.go` | live 429+Retry-After; `TestRateLimitChanVaHoiPhuc`, `TestThoiHanTraVe503` | **Đạt** |
| 11 | **Dependency Vulnerability** | `govulncheck` trong cổng `make security`; go.mod gọn | `Makefile` (security), `.golangci.yml` | **Cần CI có mạng** — môi trường này proxy chặn vuln.go.dev | **Một phần** (công cụ sẵn sàng; chạy ở CI) |
| 12 | **Race Condition** | Go Race Detector trong CI; khoá mutex ở rate limiter/session | `secmw/ratelimit.go:31,64-98`; `make race` | `go test -race ./...` → **0 DATA RACE** | **Đạt** |
| 13 | **Business Logic Abuse** | Kiểm nghiệp vụ tại backend: khoá dò 2FA, OTP một-lần, chống phát lại TOTP theo bước, đóng phiên khác khi đổi mật khẩu | `taikhoan/.../thachthuc.go`; `totp.go:64-79` (KiemTOTPBuoc); `session.go:92-95` | integration H1/L2 | **Đạt** |
| 14 | **Mass Assignment** | DTO riêng + `DisallowUnknownFields` (từ chối field ngoài DTO như `isAdmin`,`id`) | `secmw/validate.go:42-54`; DTO `taikhoan/.../dto.go` | `TestDocVaXacThucChanMassAssignment` | **Đạt** |

**Tổng hợp:** 9/14 **Đạt**; 2/14 **Một phần** (XSS output-encoding → frontend; Dependency → CI); 3/14 **Chưa áp dụng** đợt này (SSRF, Path Traversal, File Upload — gắn module tệp/CAD). Không có tiêu chí nào **Chưa** do thiếu sót trong phạm vi hiện có.

---

## 3. Phân loại phát hiện SAST (gosec) — phân biệt dương tính giả

| Mức | Rule (CWE) | Vị trí | Đánh giá |
|---|---|---|---|
| HIGH | G115 (CWE-190) tràn số khi ép kiểu | `totp.go:43,56,74`; `otp.go:20`; `matkhau.go:50` | **Dương tính giả.** Các phép ép đều **bị chặn miền giá trị**: `uint64(t.Unix())` (thời gian dương), bộ đếm TOTP, `byte('0'+0..9)`, `uint32(len(hash))`. Không tràn thực tế. |
| MEDIUM | G505 (CWE-327) import crypto/sha1 | `totp.go:5` | **Dương tính giả.** HMAC-SHA1 là **mặc định bắt buộc RFC 6238/4226** (tương thích Google Authenticator); mã có hỗ trợ SHA256/SHA512. HMAC-SHA1 không bị phá. |
| MEDIUM | G124 (CWE-614) cookie thiếu Secure | `dto.go:64,72,79` | **Dương tính giả có điều kiện.** Cờ `Secure` do cấu hình `CookieSecure` điều khiển; `__Host-` **yêu cầu** Secure. **Khuyến nghị:** đảm bảo `EDMS_COOKIE_SECURE=true` ở prod (ghi vào checklist vận hành). |
| MEDIUM | G304 (CWE-22) đọc tệp theo biến | `migrate.go:37` | **Chấp nhận được.** Thư mục migration do vận hành cấu hình, không phải input người dùng. Rủi ro thấp. |
| LOW | G104 (CWE-703) bỏ lỗi | `grid.go:324` (`Sscanf`) | **Minor.** Chuỗi đầu vào do hệ thống sinh (đã lọc chỉ chữ số); lỗi → n=0 vô hại. Nên bọc `_ =` cho sạch. |
| MED/LOW | G114,G303,G104 | `docs/.../thu-nghiem/ma-nguon/poc-go2/main.go` | **Ngoài phạm vi sản phẩm** (mã PoC thử nghiệm trong `docs/`). Nên loại khỏi phạm vi quét CI (`exclude` thư mục `docs/`). |

**Kết luận SAST:** 0 phát hiện đúng-dương mức Critical/High trong mã sản phẩm. Các HIGH của gosec đều là dương tính giả về ép kiểu số bị chặn miền.

### Phát hiện mới (phân mức)
- **Low-1 (Cấu hình):** Bảo đảm `CookieSecure=true` ở môi trường prod (G124). Vị trí: `dto.go:63-82` + cấu hình vận hành. *Khuyến nghị: thêm vào checklist triển khai + chặn khởi động prod nếu CookieSecure=false.*
- **Low-2 (Vệ sinh mã):** Bọc lỗi `fmt.Sscanf` tại `grid.go:324` (`_ =`), và cấu hình gosec/golangci **loại trừ `docs/`** để báo cáo CI sạch, tránh nhiễu dương tính giả.
- **Thông tin:** `govulncheck` chưa chạy ở môi trường này (proxy chặn) — **phải** là cổng bắt buộc ở CI có mạng trước khi phát hành.

Không có phát hiện mới mức Critical hoặc High.

---

## 4. PHƯƠNG ÁN KIỂM THỬ ATTT (gắn vào S3/S4)

### 4.1 Phạm vi & mục tiêu
Kiểm chứng chuỗi Security Middleware 10 lớp và 14 nguy cơ theo OWASP ASVS 4.0.3 (mức L2 cho ứng dụng nghiệp vụ nội bộ). Bao phủ: xác thực, phân quyền (RBAC/ABAC khớp BA-04), mã hoá truyền/lưu, quản lý bí mật, nhật ký kiểm toán, rate limit, kiểm tra đầu vào, (khi có) an toàn tải tệp.

### 4.2 Lớp công cụ & tần suất

| Loại | Công cụ | Chạy ở đâu | Ngưỡng ĐẠT | Tần suất |
|---|---|---|---|---|
| SAST | `gosec ./...` (loại `docs/`) | Môi trường này **+** CI | 0 đúng-dương Critical/High | Mỗi PR |
| Lint | `golangci-lint` (`.golangci.yml`) | Môi trường này **+** CI | 0 lỗi lint chặn | Mỗi PR |
| SCA | `govulncheck ./...` | **CI có mạng** (proxy chặn local) | 0 lỗ hổng known có đường gọi | Mỗi PR + hằng ngày (scheduled) |
| Race | `go test -race ./...` | Môi trường này + CI | 0 DATA RACE | Mỗi PR |
| Fuzz | `go test -fuzz` (mẫu `FuzzDungLuoi`) | CI (nightly) | 0 crash/panic mới | Nightly ≥ 15s/target, mở rộng dần |
| Unit/IT | `make check` (cần `EDMS_TEST_DSN`) | Môi trường này + CI | 100% PASS | Mỗi PR |
| DAST | OWASP ZAP (baseline/active) | Môi trường staging chạy được | 0 High; Medium có vé xử lý | Trước mỗi release |
| Thủ công | Checklist OWASP ASVS L2 + 14 nguy cơ | Trước release lớn | 0 Critical/High mở | Theo mốc |

### 4.3 Kịch bản kiểm thử thủ công (trích, theo 14 nguy cơ)
1. **AuthN/Session:** đăng nhập sai → khoá dò; 2FA sai → khoá; cookie `__Host-` HttpOnly/Secure; thử tái dùng token sau logout; đổi mật khẩu → phiên khác bị đóng.
2. **AuthZ/IDOR:** người dùng nhánh A truy cập đối tượng nhánh B → 403; thử leo thang gán vai trò vượt nhánh.
3. **CSRF:** POST/PUT/DELETE không kèm `X-CSRF-Token` hợp lệ → 403.
4. **Mass Assignment:** gửi JSON kèm trường ngoài DTO (`isAdmin`,`id`) → 422.
5. **DoS:** bắn vượt ngưỡng → 429 + Retry-After; thân > MaxBytes → 413; request chậm → 503 timeout.
6. **SQLi:** chèn payload vào tham số DataGrid/lọc → không đổi ngữ nghĩa truy vấn.
7. **Sensitive Data:** kiểm log không lộ email/mật khẩu/token (masking); header phản hồi `no-store`, không `Server`.
8. **(Khi có module tệp)** SSRF (allowlist đích), Path Traversal (chuẩn hoá đường dẫn, chroot logic), File Upload (magic-byte, kích thước, quét mã độc qua File Storage Gateway), XSS (output-encoding frontend + CSP).

### 4.4 Trách nhiệm & báo cáo
- **Dev:** chạy `make security` + `make check` trước khi mở PR; sửa mọi Critical/High.
- **CI:** chạy toàn bộ cổng (SAST, SCA, Race, Lint, Fuzz nightly); **chặn merge** nếu còn Critical/High hoặc govulncheck báo lỗ hổng có đường gọi.
- **security-auditor:** rà độc lập theo mốc; phát hành báo cáo khối `sdlc-review`.
- **Tiêu chí phát hành (Gate):** 0 Critical, 0 High mở; Medium/Low có vé theo dõi.

---

## 5. Kết luận

Chuỗi Security Middleware Platform 10 lớp **đã được triển khai đúng theo kiến trúc yêu cầu** (không chỉ khung): mỗi lớp có hiện thực, test đơn vị và được xác minh **chạy thật** (build/vet/gofmt sạch; 76 test PASS; race sạch; header/rate-limit/no-store xác nhận qua `curl`). SAST không có phát hiện đúng-dương Critical/High trong mã sản phẩm. Các nguy cơ phụ thuộc module nghiệp vụ (SSRF, Path Traversal, File Upload) và output-encoding frontend, cùng SCA `govulncheck`, được ghi rõ là **thực hiện ở công đoạn/môi trường tương ứng**.

```sdlc-review
target: S2
result: PASS
critical_open: 0
major_open: 0
minor_open: 2
reviewer: security-auditor
```
