# S2 — Biên bản xem xét độc lập bộ THIẾT KẾ HỆ THỐNG (VÒNG 2)

- **Đối tượng:** S2 — SD-01 (SAD), SD-02 (lõi + nghiệp vụ + tóm tắt), SD-03 (CSDL) + `csdl/schema.sql` + `csdl/V2__du_lieu_nen.sql`, SD-04 (tích hợp) + `api/openapi.yaml`, SD-05 (hạ tầng/vận hành), DEV-01, ADR-001..014, `GIA-DINH-to-chuc.md`.
- **Chuẩn đối chiếu:** ISO/IEC/IEEE 42010, IEEE 1016, OpenAPI 3.1, RFC 9457, ISO/IEC/IEEE 29148 (truy vết), ISO/IEC 25010, OWASP ASVS; IEEE 1028 (xem xét).
- **Mục tiêu vòng 2:** KIỂM CHỨNG việc khép MJ-01 + MN-01..05 của vòng 1 và rà phần MỚI (2FA nội bộ/admin, neo nhật ký, magic-bytes, OTP một lần). Chỉ đọc, không sửa.
- **Người xem xét:** doc-reviewer (độc lập, không tham gia soạn).

> **Lưu ý công cụ:** môi trường **không có** CLI `./sdlc` và **không có máy chủ PostgreSQL** → kiểm **tĩnh** (đếm bảng/trigger, rà cú pháp, đối chiếu chéo). OpenAPI kiểm bằng `yaml.safe_load` + rà `$ref`/`x-perm`. Truy vết PERM kiểm bằng so tập (openapi ⊆ BA-04; seed `quyen` ↔ BA-04).

---

## 1. Kết luận tổng

**KẾT QUẢ: PASS.** Toàn bộ **01 Major + 05 Minor** của vòng 1 đã được xử lý đúng và kiểm chứng được bằng chứng khách quan. Phần mới bổ sung (2FA nội bộ/quản trị, neo/anchor nhật ký, kiểm loại tệp bằng magic-bytes, OTP dùng-một-lần nguyên tử) **nhất quán** trên trục schema ↔ SD-02 ↔ openapi ↔ ADR-009. Không phát sinh Critical/Major mới. Theo quy tắc "ĐẠT chỉ khi 0 Major mở" → **PASS**. Bộ S2 **đủ DoR cho S3** (lõi + nghiệp vụ chính); các luồng phụ còn lại theo dõi như residual không chặn.

---

## 2. Trạng thái các phát hiện vòng 1

### MJ-01 — Thiếu chặn TRUNCATE `nhat_ky_truy_cap`; số liệu "4 trigger" sai → **ĐÃ KHÉP (ĐÓNG)**
- `csdl/schema.sql` nay có **6 `create trigger`** (dòng 696–741): cả **ba** bảng append-only — `nhat_ky_thao_tac` (696/698), `nhat_ky_truy_cap` (713/715), `neo_nhat_ky` (738/740) — đều chặn **UPDATE/DELETE** (`for each row`) **và TRUNCATE** (`for each statement`) qua `f_chan_sua_xoa()`. Khoảng trống `nhat_ky_truy_cap`-TRUNCATE của vòng 1 đã lấp.
- Số liệu đính chính nhất quán: SD-03 (dòng 6, 162–163), SD-05 (265–267), SD-02-lõi (398, 536) đều ghi **"52 bảng, 6 trigger"** và nêu phân rã đúng (2 bảng nhật ký × 2 + neo × 2). `grep -c '^create table'` = **52**; `grep -c 'create trigger'` = **6**. **Không còn** chuỗi "4 trigger"/"48 bảng"/"3 trigger" tồn dư trong tài liệu.
- Bằng chứng tự kiểm (SD-03 §9) đã sửa: mô tả thử TRUNCATE **cả hai** bảng nhật ký **và** `neo_nhat_ky` đều bị chặn.

### MN-01 — Lệch PERM "Huỷ bộ hồ sơ nháp" (I.5.06) → **ĐÃ KHÉP**
- `traceability.md` dòng 45: I.5.06 → `PERM.I.5.DISCARD`. `api/openapi.yaml` `DELETE /bo-ho-so/{id}` (dòng 1125): `x-perm: PERM.I.5.DISCARD`. Hai nguồn **khớp**; `PERM.I.5.DELETE` giữ cho xoá thực thể (BA-04 vẫn có cả hai mã).

### MN-02 — Thiếu endpoint RESUBMIT → **ĐÃ KHÉP**
- `openapi.yaml` thêm `POST /bo-ho-so/{id}/trinh-lai` (dòng 1361) với `x-perm: PERM.II.1.RESUBMIT` (1370), tách khỏi `/trinh` (SUBMIT) và tham chiếu `dinh_nghia_quy_trinh.trinh_lai_tu`. `traceability.md` dòng 84 cập nhật ánh xạ II.1.03 → `/bo-ho-so/{id}/trinh-lai`. `PERM.II.1.RESUBMIT` có trong BA-04 (dòng 85).

### MN-03 — `PROJECT_ORG` phụ thuộc CH-S2-09 → **GIẢI QUYẾT BẰNG GIẢ ĐỊNH, ghi rõ (residual)**
- `GIA-DINH-to-chuc.md` GĐ-03 nêu rõ là **giả định** (dự án gắn `du_an.don_vi_id` đơn vị chủ trì; `PROJECT_ORG` dùng đơn vị chủ trì), để đổi được, mở CR nếu đã baseline. Đạt yêu cầu minh bạch. Không chặn S3.

### MN-04 — Luồng phụ (II.5/III.4/I.10/VI.*/VIII.2) chưa đủ hợp đồng API → **residual, không chặn**
- Vẫn để lại theo khuôn chuẩn SD-04 §2; bổ sung khi mở màn hình tương ứng. Không chặn S3 phần lõi/nghiệp vụ chính.

### MN-05 — CSDL chạy PostgreSQL 16, mục tiêu 17 → **residual, đã ghi (REQ-N10)**
- SD-03 §9, SD-05 §7 giữ ghi chú "chạy lại trên 17 trước G". Theo dõi ở kiểm thử tích hợp S4.

---

## 3. Kiểm phần MỚI (nhất quán đa tầng)

- **2FA nội bộ/admin — NHẤT QUÁN.** Schema (`schema.sql`): `yeu_to_totp` (bí mật `bi_mat_ma_hoa bytea` mã hoá KEK ngoài CSDL, không lưu rõ), `khoa_passkey` (chỉ `public_key`/`credential_id`, WebAuthn), `ma_khoi_phuc_2yt` (băm, `da_dung_luc` một lần), cờ `vai_tro.bat_buoc_2yt`. OpenAPI: `/xac-thuc/2yt/ghi-danh`, `.../ghi-danh/xac-nhan`, `/xac-thuc/2yt/xac-minh`, `GET`/`DELETE /xac-thuc/2yt{,/{id}}`; trạng thái đăng nhập `GHI_DANH_2YT`/`CAN_2YT` + `thachThuc`; chặn thu hồi yếu tố cuối cùng (409). SD-02-lõi §3.3/§3.5b: luồng hai bước (mật khẩu → GHI_DANH_2YT/CAN_2YT → XacMinh → mới MoPhien), cổng `BatBuoc2YT/DaGhiDanh/GhiDanhPasskey`. ADR-009 (dòng 59–61): quyết định F-03, khớp tên schema/endpoint/tham số `2yt.bat_buoc_*`. Bốn nguồn mô tả **cùng một cơ chế**.
- **OTP một lần nguyên tử — NHẤT QUÁN.** `ma_otp.da_dung_luc` (schema 204) + xác thực nguyên tử `UPDATE … WHERE da_dung_luc IS NULL … RETURNING` (SD-02-lõi 313–314), giữ email-OTP cho đối tác.
- **Neo/anchor nhật ký — NHẤT QUÁN.** `neo_nhat_ky` append-only (2 trigger), `chu_ky_tsa` (RFC 3161); SD-02-lõi §… (dòng 402–411) mô tả kiểm toàn vẹn độc lập đối chiếu anchor; SD-05 §4.3 đồng bộ.
- **Magic-bytes kiểm loại tệp — NHẤT QUÁN.** OpenAPI `.../hoan-tat` (1289–1305) + lỗi danh sách trắng VI.15 (1781) + `contentType` chỉ gợi ý không tin (2241); SD-04 §… và SD-02-nghiệp-vụ mô tả đọc chữ ký đầu tệp đối chiếu `danh_muc` loai=`FILE_FORMAT`/`thuoc_tinh.magic`; seed V2 §7.9 (dòng 560–561) + tham số `tep.bat_buoc_kiem_dinh_dang`. (F-S2-06).

---

## 4. Nhất quán tổng thể & phát hiện mới

Không có phát hiện Critical/Major/Minor mới. Các bất biến tự động đều đạt:

- OpenAPI **3.1.0 hợp lệ**; **105 path / 124 operation**; **0** op thiếu `x-perm`; **68 `$ref`, 0 gãy**.
- Truy vết PERM: **85** PERM phân biệt trong OpenAPI ⊆ **273** PERM trong `BA-04-quyen.csv`; **0** PERM ngoài BA-04.
- Seed `insert into quyen` = **273** PERM = BA-04 (hiệu đối xứng rỗng cả hai chiều) → không regress do thêm 2FA.
- Schema: **52 bảng, 6 trigger** (đếm khớp tài liệu).
- `GIA-DINH-to-chuc.md` đánh dấu rõ ba điểm (GĐ-01/02/03) là **giả định** chưa khách hàng xác nhận, có hướng đổi.

---

## 5. Đánh giá DoR cho S3

**ĐỦ ĐIỀU KIỆN.** Lõi (phanquyen RBAC 2 lớp + PDP, tochuc ltree + OrgResolver, quytrinh tự xây Go ghim phiên bản, taikhoan/2FA/OTP, tep/magic-bytes, nhatky append-only + neo) và nghiệp vụ chính (hoso/tailieu, trình–duyệt–phát hành, bình luận/thẩm định) đủ chi tiết, nhất quán, truy vết đầy đủ để vào lập trình S3. Residual không chặn: MN-03 (giả định PROJECT_ORG — đóng CH-S2-09 trước khi lập trình kiểu phân giải đó), MN-04 (hợp đồng API luồng phụ — bổ sung khi mở màn hình), MN-05 (chạy lại PG17 trước G).

---

## 6. Bằng chứng kiểm tự động (vòng 2)

- `grep -c '^create table' schema.sql` = **52**; `grep -c 'create trigger'` = **6** (3 bảng × UPDATE/DELETE + TRUNCATE).
- Không còn chuỗi `4 trigger`/`48 bảng`/`3 trigger` trong `*.md`/`*.sql`/`*.yaml` (trừ thư mục `xem-xet/`).
- `yaml.safe_load(openapi.yaml)`: 3.1.0; 105 path; 124 op; 0 thiếu `x-perm`; 68 `$ref`, 0 gãy.
- PERM: openapi(85) ⊆ BA-04(273); seed `quyen`(273) = BA-04(273), hiệu đối xứng = ∅.
- trinh-lai (1361/1370 → RESUBMIT), I.5.06 → DISCARD (trace 45 ↔ openapi 1125), 2FA endpoint & schema `yeu_to_totp/khoa_passkey/ma_khoi_phuc_2yt`, `ma_otp.da_dung_luc`, `neo_nhat_ky` + TSA — đối chiếu khớp.

---

```sdlc-review
target: S2
result: PASS
critical_open: 0
major_open: 0
minor_open: 2
reviewer: doc-reviewer
```

> Ghi chú: 2 Minor còn mở là **residual không chặn** (MN-04 hợp đồng API luồng phụ; MN-05 chạy lại PG17 trước G). MN-01/MN-02 đã đóng; MN-03 chuyển thành giả định có ghi rõ. Không còn Critical/Major → PASS.
