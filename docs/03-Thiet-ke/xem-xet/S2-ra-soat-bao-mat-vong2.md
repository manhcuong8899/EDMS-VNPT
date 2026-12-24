# Báo cáo xem xét S2 – Rà soát bảo mật bộ THIẾT KẾ HỆ THỐNG (VÒNG 2)

- Phạm vi: kiểm chứng việc khép 1 Major + 5 Minor của vòng 1 (`S2-ra-soat-bao-mat.md`) trên
  `SD-01..05`, `csdl/schema.sql` + `csdl/V2__du_lieu_nen.sql`, `api/openapi.yaml`, `adr/ADR-009-sso.md`, DEV-01.
- Chuẩn đối chiếu: OWASP ASVS 4.0.3 (mục tiêu mức 2, mức 3 cho phê duyệt/nhật ký), OWASP Top 10, STRIDE, CWE.
- Người xem xét: security-auditor · Thời điểm: 24/12/2026 · Vòng: 2 (sau khi sửa theo báo cáo vòng 1).
- Phương pháp: chỉ đọc tài liệu + lược đồ + đặc tả API; không chạy công cụ quét (chưa có mã EDMS — thuộc S3/S4/S5).

## 1. Kết quả tổng

**ĐẠT (PASS)** để khép S2: **0 Critical, 0 Major mở, 0 Minor mở.** Toàn bộ 6 phát hiện vòng 1 đã được hiện thực
hoá đúng ở mức thiết kế. Đáng chú ý nhất, lỗ hổng Major F-S2-01 (thiếu yếu tố thứ hai cho tài khoản nội bộ/quản
trị) đã được khắc phục triệt để bằng thiết kế 2FA đầy đủ (TOTP mã hoá KEK, passkey/WebAuthn, mã khôi phục một
lần), chính sách bắt buộc suy ở máy chủ, và luồng đăng nhập hai bước — đạt yêu cầu ADR-009 F-03.

## 2. Trạng thái từng phát hiện vòng 1

| Mã | Mức (v1) | Kiểm chứng vòng 2 | Trạng thái |
|---|---|---|---|
| **F-S2-01** | Major | **ĐÃ KHÉP.** `schema.sql` §2.7 thêm `yeu_to_totp` (`bi_mat_ma_hoa bytea` — bí mật TOTP mã hoá AEAD bằng KEK ngoài CSDL, không lưu rõ), `khoa_passkey` (chỉ khoá công khai COSE + `sign_count` chống nhân bản), `ma_khoi_phuc_2yt` (lưu băm, dùng một lần). Cờ `vai_tro.bat_buoc_2yt` + tham số `2yt.bat_buoc_quan_tri=true`, `2yt.bat_buoc_dang_nhap_internet=true` (V2 §478-479; `bat_buoc_2yt=true` cho QUAN_TRI_HE_THONG/QUAN_TRI_NGHIEP_VU, V2 §346). Chính sách **suy ở máy chủ** (`BatBuoc2YT(..., quaInternet)` với `quaInternet` suy từ RP-01, SD-02 lõi §3.3 dòng 305 — KHÔNG nhận từ client). Luồng đăng nhập hai bước ở OpenAPI (`/auth/dang-nhap` bước 1 → `GHI_DANH_2YT`/`CAN_2YT` + `thachThuc` gắn phiên → `/xac-thuc/2yt/xac-minh` CHƯA mở phiên cho tới khi xác minh) + endpoint ghi danh/xác nhận/thu hồi; `quantri` khoá tới khi đặt mật khẩu **và** ghi danh 2FA. Phương án bù có văn bản + lộ trình. **Đạt ADR-009 F-03.** | **Đã khép** |
| F-S2-02 | Minor | **ĐÃ KHÉP.** `ma_otp` thêm `da_dung_luc timestamptz` (dùng một lần) + `ngu_canh_phien char(64) not null` (gắn phiên); xác thực nguyên tử `UPDATE ... WHERE da_dung_luc IS NULL RETURNING` (chống đua) ghi rõ tại §2.6 dòng 204-205. | **Đã khép** |
| F-S2-03 | Minor | **ĐÃ KHÉP.** `tg_nktc_chan_truncate` đã thêm trên `nhat_ky_truy_cap` (schema §9 dòng 715-716); `neo_nhat_ky` cũng có cả `tg_neo_chan_sua` + `tg_neo_chan_truncate`. Append-only nhất quán trên mọi bảng nhật ký. | **Đã khép** |
| F-S2-04 | Minor | **ĐÃ KHÉP.** `/nguoi-dung/{id}/dong-phien` đổi từ `PERM.VII.5.VIEW` sang `PERM.VII.5.UPDATE` (openapi dòng 443) — hết lệch đặc quyền tối thiểu. | **Đã khép** |
| F-S2-05 | Minor | **ĐÃ KHÉP.** Bảng `neo_nhat_ky` (schema §9.1 dòng 723-741): `bam_goc`, `chu_ky_tsa` (RFC 3161), `nguon_neo` (TSA/S3_WORM_EXTERNAL/…), `bang_chung jsonb`; append-only; tham số `nhat_ky.anchor_lich_cron`. AuditVerifier đối chiếu chuỗi băm tính lại với neo đã lưu/ngoài — kiểm toàn vẹn độc lập với quản trị viên khách hàng. | **Đã khép** |
| F-S2-06 | Minor | **ĐÃ KHÉP.** `/tai-len/hoan-tat` kiểm loại tệp bằng **magic bytes** theo danh sách trắng VI.15 (`danh_muc` loai=`FILE_FORMAT`, V2 §564-571 có cột `magic` hex cho từng định dạng), **không tin `content_type` client** (OpenAPI dòng 2241 ghi rõ "chỉ gợi ý"), loại ngoài whitelist → **415** (`Loi415`). Tham số `tep.bat_buoc_kiem_dinh_dang=true`. SD-02 nghiệp vụ §142-143 mô tả. | **Đã khép** |

## 3. Phát hiện bảo mật MỚI

Không có phát hiện Critical/Major/Minor mới chặn cổng. Các quan sát (không tính phát hiện, xử lý ở S3/S4):

- **Chống dò TOTP (quan sát):** mã TOTP 6 chữ số có không gian 10^6; `/xac-thuc/2yt/xac-minh` có `429` (giới hạn
  tốc độ), nhưng lược đồ chưa có bộ đếm thử/khoá riêng cho 2FA như `ma_otp.so_lan_thu`. Khuyến nghị S3/S4: áp
  giới hạn số lần xác minh 2FA theo tài khoản + khoá tạm, tương tự OTP. Không chặn S2 (đã có 429 + làm chậm).
- **Định dạng chia sẻ magic bytes (quan sát):** OOXML/ZIP cùng `504B0304`; OLE/DOC/RVT cùng `D0CF11E0A1B11AE1`.
  Seed đã ghi chú kiểm sâu (`[Content_Types].xml` cho OOXML, "RVT là OLE compound"). Việc phân biệt sâu để ở lớp
  hiện thực Gateway (S3/S4). Whitelist mức thiết kế hợp lý.
- **Không có bí mật cứng:** rà lại `schema.sql`/`V2`/`openapi.yaml` không thấy mật khẩu/khoá/token nhúng; bí mật
  TOTP/passkey lưu mã hoá/khoá công khai; `quantri` khoá bằng sentinel. Đạt.

## 4. Rủi ro tồn dư cần chủ dự án chấp nhận bằng văn bản

1. **Phương án bù 2FA nếu khách hàng hoãn (F-S2-01):** nếu không bật 2FA ngay đợt 1, phải giới hạn admin ở mạng
   nội bộ (không qua RP-01) + lịch bật TOTP/passkey + chấp nhận văn bản; không đạt điều kiện giữ PA1 ⇒ chuyển
   Keycloak (ADR-009). Thiết kế đã nêu phương án; cần chủ dự án chốt lựa chọn bằng văn bản.
2. **Toàn vẹn pháp lý phụ thuộc anchor ngoài + TSA (F-S2-05):** đã có bảng `neo_nhat_ky` + chữ ký TSA; hiệu lực
   chứng cứ cần Pháp chế xác nhận (Luật 20/2023/QH15) và vận hành neo ngoài thực tế (S5).
3. **Lộ mô hình dữ liệu khi chạy + ba ngoại lệ danh mục (Go, hàng đợi PostgreSQL, LDAPS tự viết) + điều kiện G2**
   (kế thừa vòng trước): cần Kiến trúc sư + ATTT/chủ dự án chấp thuận; kiểm thực thi ở S3/S4/S5.

## 5. Kết luận

**ĐẠT (PASS).** Toàn bộ 1 Major + 5 Minor của vòng 1 đã khép đúng ở mức thiết kế; không phát sinh Critical/Major
mới. 2FA nội bộ/quản trị đã thiết kế đầy đủ và đúng yêu cầu ADR-009 F-03 (chính sách suy ở máy chủ, không nhận
từ client; luồng hai bước; TOTP mã hoá KEK + passkey + mã khôi phục). OTP một lần + gắn phiên, append-only nhất
quán mọi bảng nhật ký + neo/TSA, đặc quyền tối thiểu cho dong-phien, và kiểm loại tệp bằng magic bytes (415) đều
vững. Các quan sát (dò TOTP, magic bytes chia sẻ) chuyển S3/S4; các rủi ro tồn dư cần chủ dự án chấp nhận văn bản.

**Giới hạn:** rà ở mức tài liệu thiết kế; chưa chạy `make security`/govulncheck/quét image/SBOM (chưa có mã EDMS);
kiểm thực thi (tham số hoá thật, PDP thật, trigger thật, giới hạn dò 2FA, phân biệt sâu định dạng) thuộc S3/S4/S5.

```sdlc-review
target: S2
result: PASS
critical_open: 0
major_open: 0
minor_open: 0
reviewer: security-auditor
```
