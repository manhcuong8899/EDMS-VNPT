# Báo cáo xem xét S2 – Rà soát bảo mật bộ THIẾT KẾ HỆ THỐNG (dự thảo, đợt 1)

- Phạm vi: `SD-01-SAD.md`, `SD-02-Thiet-ke-chi-tiet-loi.md`, `SD-02-Thiet-ke-chi-tiet-nghiep-vu.md`,
  `SD-03-CSDL.md` + `csdl/schema.sql` + `csdl/V2__du_lieu_nen.sql`, `SD-04-Tich-hop.md` + `api/openapi.yaml`,
  `SD-05-Ha-tang-Van-hanh.md`, `DEV-01`, `Makefile.local`, ADR-001..014. Đối chiếu HS-01 và
  `xem-xet/ADR-ra-soat-bao-mat-vong2.md` (xác nhận F-01..F-06, F-15 đã hiện thực hoá trong thiết kế).
- Chuẩn đối chiếu: OWASP ASVS 4.0.3 (mục tiêu mức 2, mức 3 cho phê duyệt/nhật ký), OWASP Top 10, STRIDE, CWE.
- Người xem xét: security-auditor · Thời điểm: 24/12/2026 · Vòng: S2 (sau khi lập bộ SD).
- Phương pháp: đọc toàn văn SD-01..05; đối chiếu từng quyết định bảo mật vòng 2 (F-01..F-06, F-15) với lược đồ
  `schema.sql`, seed `V2`, đặc tả `openapi.yaml`, hợp đồng DataGrid SD-04; rà bí mật cứng trong tài liệu + mã thử
  + lịch sử git; đọc điểm rủi ro (xác thực/phiên/OTP, PDP hai lớp, lọc lưới/tham số hoá, tải tệp/quét mã độc,
  nhật ký băm, hàng đợi, vai trò CSDL, seed quản trị). Chưa có mã Go EDMS thật → kiểm thực thi thuộc S3/S4.

> Đây là rà soát **tài liệu thiết kế (S2)**. `make security`/quét image/quét SBOM là cổng S3/S4/S5 (chưa có mã
> nguồn EDMS); các quyết định F-05/F-06/chuỗi cung ứng ở đây chỉ kiểm **mức thiết kế**.

## 1. Kết quả tổng

**KHÔNG ĐẠT (FAIL)** để khép S2: **0 Critical, 1 Major mở, 5 Minor mở.** Phần lớn các quyết định bảo mật vòng 2
đã được **hiện thực hoá đúng** trong thiết kế chi tiết (PDP hai lớp + DataScopeFilter áp sau bộ lọc người dùng,
whitelist cột/toán tử + tham số hoá, nhật ký băm móc xích append-only, kho tệp sau Gateway + URL ký 15', cô lập
container quét mã độc, 3 vai trò CSDL quyền tối thiểu, seed không nhúng bí mật, tài khoản quản trị khoá tới khi
đặt mật khẩu). Tồn tại **một lỗ hổng Major**: thiết kế chi tiết đợt 1 **không có cơ chế yếu tố thứ hai cho tài
khoản nội bộ/quản trị**, trái với QUYẾT ĐỊNH ADR-009 (khắc phục F-03) — trong khi admin phơi ra Internet qua
RP-01. ĐẠT chỉ khi khép Major này (hiện thực 2FA cho nội bộ/admin **hoặc** ghi rõ biện pháp bù + chủ dự án chấp
nhận bằng văn bản).

## 2. Đối chiếu quyết định vòng 2 (F-01..F-06, F-15) → hiện thực trong thiết kế

| Mã | Quyết định (vòng 2) | Hiện thực trong SD | Kết luận |
|---|---|---|---|
| F-01 | Tách DTO/domain, bỏ thẻ `db:`, đọc cột theo vị trí, garble `-literals` | SD-02 §0/§6.7; DEV-01; schema không có nghiệp vụ trong trigger/hàm (chỉ `f_chan_sua_xoa`, `f_khong_dau`) | **Đạt** (mức thiết kế) |
| F-02 | Băm móc xích append-only + TSA + anchor ngoài + kiểm toàn vẹn độc lập | `nhat_ky_thao_tac`/`nhat_ky_truy_cap` + trigger `f_chan_sua_xoa`; `AuditVerifier`/`/nhat-ky/kiem-toan-ven`; tham số `nhat_ky.anchor_lich_cron` | **Đạt một phần** (xem F-S2-03, F-S2-05) |
| F-03 | Bắt buộc yếu tố thứ hai cho đăng nhập qua RP-01 + mọi quản trị viên; OTP CSPRNG ≤10', 1 lần, ≤5 thử, HMAC, gắn phiên | OTP **chỉ cho DOI_TAC** (SD-02 §3.5; `/auth/otp/*`); **không có TOTP/passkey cho NOI_BO/admin** | **KHÔNG đạt → F-S2-01 (Major)** |
| F-04 | Phân vùng mạng, TLS/mTLS/JWT, danh tính S3 riêng, CORS theo tên miền, KEK tách CSDL, URL ký qua Gateway | SD-05 §2.1/§2.2/§3 đầy đủ; `security.toml` mặc định bị loại trừ; KEK OpenBao/ngoài CSDL | **Đạt** |
| F-05 | SBOM từ go.mod + npm lock, govulncheck mã nguồn, cổng chặn SBOM 0 thư viện Go | SD-05 §8 đầy đủ | **Đạt** (mức thiết kế; thực thi S5) |
| F-06 | Container cô lập (không mạng/root, FS chỉ đọc, seccomp), ClamAV giới hạn + "chưa quét được" | SD-05 §2.3; `tep_luu_tru.trang_thai_quet` {SACH/NHIEM/CHUA_QUET_DUOC/DANG_QUET}; tham số `clamav.max_file_mb`, `coi_vuot_gioi_han_la_sach=false` | **Đạt** (xem F-S2-06 về kiểm loại tệp) |
| F-15 | DataGrid: whitelist cột/toán tử + tham số hoá + DataScopeFilter áp SAU bộ lọc người dùng; không nhận phạm vi từ client | SD-02 §2.4 (4 điểm chèn); SD-04 §2.3/§2.4 (13 lưới whitelist, ánh xạ cột→CSDL, tham số hoá, AND phạm vi sau); OpenAPI `YeuCauLuoi`/`LocCot` enum toán tử đóng | **Đạt** |

**Đánh giá PDP/phân quyền (STRIDE: Elevation/Tampering; A01/A03):** cổng `PDP.BuildDataScopeFilter` trả mảnh WHERE
tham số hoá + `Args`, `AllowAll` cho SCOPE.SYSTEM; thứ tự "bộ lọc người dùng TRƯỚC, AND phạm vi SAU" nhất quán ở
SD-01 §6.2, SD-02 §2.4 và SD-04 §2.3; Export Excel tôn trọng cùng `DataScopeFilter`; `objectType` do module khai
báo (PDP lõi không biết bảng nghiệp vụ). Suy phạm vi từ danh tính phiên, OpenAPI ghi rõ client không gửi/sửa mảnh
phạm vi. Kiểm thử ma trận quyền (golden test) + chống lách DataGrid nêu ở SD-02 §2.6. **Thiết kế vững.**

## 3. Phát hiện

| Mã | Mức | Vị trí | Mô tả & bằng chứng | Khuyến nghị | Trạng thái |
|---|---|---|---|---|---|
| F-S2-01 | **Major** | ADR-009 Hệ quả (F-03); SD-02 §3.1/§3.3/§3.5; `schema.sql` `nguoi_dung`/`ma_otp`; `openapi.yaml` `/auth/*`; SD-05 §1 (RP-01 443) | ADR-009 QUYẾT ĐỊNH (khắc phục F-03) **bắt buộc yếu tố thứ hai cho mọi đăng nhập qua RP-01 và mọi quản trị viên** (ưu tiên TOTP/passkey). Thiết kế chi tiết đợt 1 **chỉ hiện thực OTP cho DOI_TAC**: `AuthService.YeuCauOTP/XacThucOTP` và `/auth/otp/*` chỉ cho đối tác; `nguoi_dung` **không có cột bí mật TOTP**, **không có bảng credential passkey/WebAuthn**; không endpoint ghi danh/thẩm tra yếu tố thứ hai cho NOI_BO. Trong khi đó RP-01 phơi 443 ra người dùng/Internet (SD-05 §1) và tài khoản `quantri` có SCOPE.SYSTEM. ⇒ **quản trị viên đăng nhập chỉ bằng mật khẩu** — trái quyết định đã chấp nhận ở vòng 2, trái mục tiêu ASVS L2/L3 cho phê duyệt/quản trị, và trái yêu cầu "module quản trị phải thật chuẩn". STRIDE: Spoofing/Elevation; CWE-308/CWE-287; ASVS V2.2/V2.8. | (1) Bổ sung cơ chế yếu tố thứ hai cho NOI_BO/admin ngay đợt 1: bảng lưu bí mật TOTP (mã hoá) hoặc bảng credential passkey + API ghi danh/thu hồi/thẩm tra, bắt buộc với tài khoản có phạm vi SYSTEM/ORG quản trị; **hoặc** (2) ghi rõ biện pháp bù trong SD (admin chỉ truy cập từ mạng nội bộ, không qua RP-01) **và** chủ dự án chấp nhận bằng văn bản + lịch bật 2FA đợt 1–2 (nếu không đạt → Keycloak như ADR-009). | Mở |
| F-S2-02 | Minor | `schema.sql` §2.6 `ma_otp`; ADR-009; SD-02 §3.3 | `ma_otp(id, nguoi_dung_id, code_hash, expires_at, so_lan_thu)` **thiếu cột đánh dấu đã dùng** (used_at/da_dung) và **ràng buộc phiên**; yêu cầu "dùng một lần + gắn phiên" (ADR-009) chưa thể hiện ở lược đồ. Nếu dựa vào xoá dòng khi xác thực thì chưa tài liệu hoá, và dễ có đua tranh (race) khi nhiều yêu cầu đồng thời. CWE-287/CWE-367. | Thêm `used_at` + mã/băm ngữ cảnh phiên vào `ma_otp`; xác thực bằng `UPDATE ... WHERE used_at IS NULL AND so_lan_thu < n RETURNING` (nguyên tử) hoặc ghi rõ chiến lược delete-on-use chống race. | Mở |
| F-S2-03 | Minor | `schema.sql` §9 (trigger); SD-03/SD-05 ("4 trigger") | Trigger chặn TRUNCATE chỉ đặt trên `nhat_ky_thao_tac` (`tg_nktt_chan_truncate`); **`nhat_ky_truy_cap` không có trigger chặn TRUNCATE** (chỉ chặn UPDATE/DELETE). Append-only không nhất quán: chủ sở hữu lược đồ (`edms_migrate`) có thể TRUNCATE nhật ký truy cập (đăng nhập/đăng xuất/OTP) — xoá dấu vết, không để lại chuỗi băm gãy giữa chừng. (serve/worker đã REVOKE TRUNCATE nhưng thiếu phòng thủ theo lớp.) Số trigger thực đếm được = 3, tài liệu ghi "4 trigger" → cũng cần rà lại. ADR-004 F-02; CWE-778. | Thêm `create trigger tg_nktc_chan_truncate before truncate on nhat_ky_truy_cap ...`; rà lại con số "4 trigger" trong SD-03/SD-05. | Mở |
| F-S2-04 | Minor | `openapi.yaml` `/nguoi-dung/{id}/dong-phien` | Thao tác **buộc kết thúc mọi phiên của tài khoản** (thay đổi trạng thái, VII.5.19) gắn `x-perm: PERM.VII.5.VIEW` — **quyền chỉ-đọc**. Lệch đặc quyền tối thiểu: người chỉ có quyền XEM tham số/phiên có thể buộc đăng xuất người khác (từ chối dịch vụ/lạm dụng). OWASP A01; CWE-285. | Dùng `PERM.VII.5.UPDATE` hoặc tạo PERM riêng (ví dụ `PERM.VII.5.FORCE_LOGOUT`) cho thao tác này; đồng bộ với `SessionManager.DongTatCaPhien`. | Mở |
| F-S2-05 | Minor | ADR-004 F-02; SD-05 §4.3; `schema.sql` §9; SD-02 §5.1 | Yêu cầu F-02 gồm **ký số TSA + neo (anchor) giá trị băm gốc ra ngoài** để kiểm toàn vẹn **độc lập với quản trị viên khách hàng**. Lược đồ **không có bảng lưu anchor/chữ ký TSA/bản kê** để `AuditVerifier` đối chiếu; SD-05 §4.3 nói "đối chiếu với anchor" nhưng không có nơi lưu anchor. Vì root có thể tính lại toàn chuỗi băm nội bộ, kiểm toàn vẹn **chỉ bằng tính lại chuỗi** không phát hiện giả mạo — hiệu lực chứng cứ phụ thuộc anchor ngoài (củng cố rủi ro tồn dư #2). CWE-345. | Thêm bảng `neo_nhat_ky` (mốc, băm gốc, chữ ký TSA/ngoài, nguồn) và cho `AuditVerifier` đối chiếu với anchor đã lưu/truy xuất ngoài; đặc tả ở SD-05/triển khai trước G. | Mở |
| F-S2-06 | Minor | SD-02 §5.5 `FileGateway`; `openapi.yaml` `/tai-len*`, `/hoan-tat`; `schema.sql` `tep_luu_tru.content_type`; danh mục VI.15 | An toàn tải tệp đã có **kích thước** (tham số 2 GB) + **SHA-256** + **quét mã độc** + trạng thái "chưa quét được". Nhưng **chưa nêu kiểm loại tệp theo danh sách trắng** (VI.15 tồn tại dạng danh mục nhưng không ràng buộc ở `BatDauTaiLen`/`HoanTat`); `content_type` lưu từ client, không xác thực magic bytes. OWASP A05/A08; CWE-434. | Xác thực loại tệp tại Gateway theo danh mục định dạng VI.15 bằng **magic bytes** (không tin `content_type` client); từ chối loại ngoài danh sách trắng; ghi rõ trong SD-02 §5.5. | Mở |

**Quan sát (không tính phát hiện):**
- **Không có bí mật cứng:** rà `schema.sql`/`V2`/`openapi.yaml`/`*.env`/mã thử + lịch sử git (`13ed29f`) không
  thấy mật khẩu/khoá/token nhúng; mọi giá trị là placeholder (`__sinh_tai_noi_cai__`, `!SET_AT_INSTALL_DISABLED`,
  `:'serve_pwd'`). Tài khoản `quantri` khoá bằng sentinel không xác thực được (Argon2id không khớp), `bi_khoa=true`
  — đúng ADR-012. 3 vai trò CSDL quyền tối thiểu (serve/worker/migrate), serve/worker REVOKE UPDATE/DELETE/TRUNCATE
  trên bảng nhật ký — đúng F-08.
- Nhật ký không ghi SQL đầy đủ/token/mật khẩu (SD-05 §5; ADR-011). SSE kiểm `Origin` + lọc phạm vi trước khi đẩy;
  cookie `__Host-` + CSRF cho mọi ghi; URL ký 15'; hàng đợi `tham_chieu` chỉ mã tham chiếu (F-08). Đạt.
- SSRF/deserialization: đợt 1 không deserialize đối tượng không tin cậy (JSON→DTO, jsonb cấu hình); URL ký chỉ nội
  bộ; callback chuyển đổi là đợt 2/3 (chưa mở endpoint). Không có phát hiện đợt 1.

## 4. Kết quả theo danh mục xem xét
| # | Hạng mục | Kết luận | Ghi chú |
|---|---|---|---|
| 1 | Mức ASVS xác định (L2, L3 phê duyệt/nhật ký) | Đạt | SD-02 §3.3; ADR-009 |
| 2 | Xác thực/phiên/CSRF | Đạt | `__Host-`, băm token, 15'+tuyệt đối, CSRF, Origin SSE |
| 3 | Yếu tố thứ hai (admin/nội bộ) | **Không đạt** | F-S2-01 (Major) |
| 4 | OTP (CSPRNG/HMAC/≤10'/1 lần/≤5 thử) | Đạt một phần | thiếu cột dùng-một-lần/phiên — F-S2-02 |
| 5 | Phân quyền máy chủ PDP hai lớp + DataGrid chống lách (F-15) | Đạt | SD-02 §2.4; SD-04 §2.3/§2.4 |
| 6 | Chống SQL injection/IDOR (whitelist + tham số hoá) | Đạt | enum toán tử đóng, ánh xạ cột, tham số hoá |
| 7 | Toàn vẹn nhật ký (băm móc xích append-only) | Đạt một phần | F-S2-03, F-S2-05 |
| 8 | Kho tệp (phân vùng/mTLS/JWT/S3 riêng/CORS/KEK) | Đạt | SD-05 §2 |
| 9 | Xử lý tệp tải lên (cô lập/ClamAV/kiểm loại-kích thước) | Đạt một phần | thiếu kiểm loại — F-S2-06 |
| 10 | Chuỗi cung ứng (SBOM/govulncheck/cổng chặn) | Đạt (thiết kế) | SD-05 §8; thực thi S5 |
| 11 | Bảo vệ mã (DTO/domain, garble, mức rủi ro tồn dư) | Đạt | nêu đúng mức |
| 12 | Vai trò CSDL tối thiểu; seed không bí mật; admin khoá | Đạt | V2 §0/§9 |
| 13 | Không bí mật trong mã/lịch sử | Đạt | rà sạch |

## 5. Rủi ro tồn dư cần chủ dự án chấp nhận bằng văn bản
1. **Yếu tố thứ hai cho nội bộ/admin (F-S2-01):** nếu đợt 1 không hiện thực 2FA, phải giới hạn admin ở mạng nội bộ
   (không qua RP-01) và có lịch bật TOTP/passkey đợt 1–2; không đạt → Keycloak (ADR-009). **Phải chấp nhận văn bản.**
2. **Toàn vẹn pháp lý phụ thuộc anchor ngoài + TSA (F-S2-05):** quản trị viên khách hàng can thiệp được CSDL; bất
   biến dựa vào băm + anchor ngoài + ký số; cần bảng lưu anchor/chữ ký và Pháp chế xác nhận hiệu lực chứng cứ
   (Luật 20/2023/QH15).
3. **Lộ mô hình dữ liệu khi chạy (kế thừa vòng 2):** tên trường JSON/tên cột còn lộ; garble tăng công sức dịch
   ngược, không ngăn tuyệt đối (ADR-002).
4. **Ba ngoại lệ ngoài danh mục** (Go, hàng đợi PostgreSQL, LDAPS tự viết) cần Kiến trúc sư + ATTT chấp thuận.
5. **Điều kiện G2 còn mở:** thử dịch ngược garble (Ghidra/IDA); chốt multipart SeaweedFS; RTO kịch bản B (~35h);
   `make security`/quét SBOM/image chạy thật ở S3/S4/S5.

## 6. Kết luận
**KHÔNG ĐẠT (FAIL)** để khép S2: còn **1 Major mở (F-S2-01)** — thiếu yếu tố thứ hai cho tài khoản nội bộ/quản
trị, trái quyết định ADR-009 đã chấp nhận ở vòng 2 và trái yêu cầu "module quản trị phải thật chuẩn" với bề mặt
phơi Internet. Các quyết định F-01/F-02/F-04/F-05/F-06/F-15 đã hiện thực hoá đúng ở mức thiết kế; PDP hai lớp,
chống lách DataGrid, kho tệp, cô lập quét mã độc, vai trò CSDL tối thiểu và seed không bí mật đều vững. 5 Minor
(F-S2-02..06) cần khép hoặc chấp nhận có điều kiện. **Để ĐẠT:** hiện thực 2FA nội bộ/admin **hoặc** ghi rõ biện
pháp bù + chủ dự án chấp nhận bằng văn bản (hạ F-S2-01), và xử lý/chấp nhận các Minor.

**Giới hạn:** rà ở mức tài liệu thiết kế; chưa chạy `make security`/govulncheck/quét image (chưa có mã EDMS);
kiểm thực thi (tham số hoá thật, PDP thật, trigger thật) thuộc S3/S4.

```sdlc-review
target: S2
result: FAIL
critical_open: 0
major_open: 1
minor_open: 5
reviewer: security-auditor
```
