# DEV-01 — Tiêu chuẩn lập trình — EDMS ĐỢT 1

- Mã tài liệu: DEV-01 (bản dự thảo S2, staging)
- Ngăn xếp: **Go 1.27** (backend, đóng gói garble) + **React/TypeScript** (frontend). Chuẩn liên quan: ADR-001
  (Clean Architecture + Interface + Repository + DI), ADR-002 (bảo vệ mã nguồn), ADR-003 (frontend), OpenAPI
  3.1, OWASP ASVS, RFC 9457 (lỗi API).
- Trạng thái: DỰ THẢO, chờ thẩm định.

---

## 1. Cấu trúc thư mục module (bắt buộc — ADR-001)

```
src/modules/<module>/
  <module>/                 # GÓI API CÔNG KHAI: chỉ interface + kiểu dùng chung (DTO liên module)
  internal/
    presentation/           # HTTP handler, DTO vào/ra JSON, ánh xạ cột lưới → cột CSDL
    application/            # use case (service), interface cổng ra ngoài, interface repository
    domain/                 # thực thể + quy tắc nghiệp vụ thuần; KHÔNG import pgx/http/s3
    infrastructure/         # hiện thực repository (pgx), S3, Valkey, LISTEN/NOTIFY
src/platform/   src/shared/   src/bootstrap/
```

- **Bốn lớp phải nằm dưới `internal/`** để trình biên dịch Go chặn import xuyên module (F-13). Module ngoài chỉ
  import `src/modules/<module>/<module>` (gói API công khai).
- `domain` là trung tâm, **không** import framework/hạ tầng. Chiều phụ thuộc: `presentation → application →
  domain`; `infrastructure → application/domain` (hiện thực interface).

---

## 2. Repository Pattern (bắt buộc)

- Interface repository khai báo ở **application/domain**; hiện thực ở **infrastructure** bằng **pgx** (không
  ORM). Lớp application chỉ làm việc với interface, **không viết SQL trực tiếp**.

```go
// application/ports.go
type HoSoRepository interface {
    LayTheoID(ctx context.Context, id int64) (*domain.BoHoSo, error)
    TraCuu(ctx context.Context, loc GridQuery, scope PhamVi) (Trang[domain.BoHoSo], error)
}
```

- `GridQuery` (lọc/sắp xếp/trang) và `PhamVi` (tập nhánh ORG/dự án/thư mục đã phân giải ở máy chủ) là **tham số
  tường minh** của repository → không nhận phạm vi từ client (BR-06).
- Thuận cho kiểm thử bằng fake/mock repository (không cần CSDL thật cho unit test application).

---

## 3. Dependency Injection (quyết định: **lắp tay tường minh** ở `src/bootstrap`)

- **Chọn lắp tay (manual constructor injection)**, **không** dùng wire/fx ở đợt 1. Lý do:
  1. **garble + sinh mã**: wire sinh mã lúc build, fx dùng reflection lúc chạy → thêm rủi ro khi che mã và khó
     dò dấu vết lỗi (ADR-002). Lắp tay là mã Go thường, che mã và `garble reverse` hoạt động bình thường.
  2. Số module đợt 1 vừa phải (7); đồ thị phụ thuộc đọc được trong một tệp `bootstrap`.
  3. Không biến toàn cục, không `init()` ẩn phụ thuộc (ADR-001).
- Mẫu: mỗi hiện thực nhận phụ thuộc qua **hàm khởi tạo**; `bootstrap` lắp ráp theo thứ tự hạ tầng → repository →
  use case → handler.

```go
// src/bootstrap/wire_tay.go
db := infra.MoKetNoi(cfg.DSN)                 // pgxpool
hoSoRepo := hosoinfra.NewHoSoRepository(db)   // hiện thực interface
hoSoUC   := hosoapp.NewHoSoService(hoSoRepo, nhatKy, quyenChecker)
hoSoAPI  := hosopres.NewHandler(hoSoUC)
```

Xem lại lựa chọn (chuyển sang wire) khi số module/điểm nối tăng mạnh ở các đợt sau.

---

## 4. Quy ước đặt tên, lỗi, nhật ký

- **Go:** gói chữ thường không gạch; export PascalCase; không viết tắt khó hiểu. Thực thể domain tiếng Việt
  không dấu (`BoHoSo`, `NhiemVu`) nhất quán CSDL.
- **Lỗi API theo RFC 9457** (`application/problem+json`): `type`, `title`, `status`, `detail`, `instance`.
  Không lộ chi tiết nội bộ (SQL, stacktrace) cho client. Lỗi nghiệp vụ dùng mã ổn định (ví dụ `tên-tệp-sai-quy-tắc`).
- **Nhật ký kỹ thuật** (`slog`): có `request_id`, không ghi mật khẩu/OTP/URL ký/PII rõ. **Nhật ký nghiệp vụ**
  (append-only băm móc xích) ghi qua `platform` với giá trị trước/sau (BR-10, REQ-53), KHÔNG để quy tắc băm
  trong CSDL.
- `context.Context` truyền xuyên suốt (huỷ/timeout); không dùng `context.Background()` trong request path.

---

## 5. Bảo mật mã nguồn (bắt buộc — ADR-002)

- **Tách DTO API khỏi kiểu nghiệp vụ:** kiểu JSON (`presentation`) riêng khỏi thực thể `domain`. Tên trường JSON
  chỉ xuất hiện ở tầng vào/ra, không in dấu mô hình miền vào tệp chạy.
- **KHÔNG dùng thẻ `db:`** trên struct và **KHÔNG đọc cột theo tên** (`RowToStructByName`); **đọc cột theo vị
  trí** (`rows.Scan(&a, &b, …)` theo đúng thứ tự `SELECT`) để giảm lộ tên cột trong tệp đã che.
- Không đặt bí mật/chuỗi nghiệp vụ tiếng Việt vào hằng; thông báo người dùng qua gói i18n/bảng tham số, không
  hard-code trong hàm.
- **Lệnh dựng (đã chốt):** `garble -literals build -trimpath -ldflags="-s -w"` (KHÔNG `-tiny`). Lưu seed/garble/Go
  version mỗi bản phát hành để `garble reverse` dò dấu vết lỗi.
- Kiểm thử chạy trên **bản đã che**, mỗi bản quét chuỗi nghiệp vụ mẫu (tên hàm/thông báo = 0).

---

## 6. Chuẩn API và lọc DataGrid phía máy chủ (UC-GRID-01, UC-SEC-01)

- **OpenAPI 3.1** là nguồn sự thật cho API; đặt tại `docs/03-Thiet-ke/api/openapi.yaml` (lập ở SD-04). Mọi
  endpoint danh sách nhận `trang`, `kich_thuoc`, `loc[]`, `sap_xep[]`.
- **Lọc/sắp xếp/phân trang đẩy xuống máy chủ.** Mỗi màn hình khai báo **danh sách trắng** `(cột lưới → cột CSDL,
  toán tử cho phép)`; cột/toán tử ngoài danh sách → **từ chối** (REQ-11, UC-SEC-01 E1).
- **Tham số hoá tuyệt đối** (pgx `$1,$2…`); **không ghép chuỗi SQL**. Tra cứu bỏ dấu dùng cột sinh `*_kd` +
  `gin_trgm_ops` (SD-03 §8).
- **Thứ tự áp lọc:** bộ lọc người dùng **trước**, bộ lọc phân quyền (Lớp 1 AND Lớp 2, phạm vi suy ở máy chủ)
  **sau cùng** (BR-07). Áp đồng nhất cho **lưới, tìm kiếm, tải tệp**.

```go
// Ví dụ danh sách trắng + tham số hoá (rút gọn)
var allow = map[string]struct{ Col, Ops string }{
  "tenHoSo":    {"ten_kd", "contains,eq"},
  "trangThai":  {"trang_thai", "eq,in"},
}
// -> dựng WHERE tham số hoá; AND điều kiện phạm vi (ltree tiền tố) do máy chủ thêm.
```

---

## 7. Chuẩn kiểm thử

- **Unit (domain/application):** bảng test `testing`; application test với **fake repository**, không cần CSDL.
- **Integration:** chạy repository thật trên PostgreSQL tạm (`MIGRATE_TEST_CMD` trong `Makefile.local`, lập ở
  SD-05) — áp `schema.sql`, kiểm truy vấn/lọc/phạm vi và append-only nhật ký.
  - **Append-only nhật ký (bắt buộc — F-S2-03):** ca kiểm thử **TRUNCATE** phải bị chặn trên **CẢ HAI** bảng
    `nhat_ky_thao_tac` **và** `nhat_ky_truy_cap` (và `neo_nhat_ky`), cùng ca UPDATE/DELETE bị chặn; khẳng định
    thông điệp "Ban ghi chi duoc ghi them…". (6 trigger tổng.)
  - **2FA (F-S2-01):** ca kiểm thử đăng nhập hai bước (CAN_2YT → `/xac-thuc/2yt/xac-minh`), ép ghi danh
    (GHI_DANH_2YT) khi vai trò buộc 2FA, OTP **dùng-một-lần** (`ma_otp.da_dung_luc`, chống đua tranh).
  - **Magic bytes (F-S2-06):** ca tải tệp sai loại (ví dụ `.exe` đổi đuôi thành `.pdf`) phải bị **415** bất kể
    `content_type` client gửi.
- **Architecture test (bắt buộc):** `go-arch-lint` (hoặc `go list` + quy tắc) kiểm:
  1. `domain` không import `infrastructure`/pgx/http/s3;
  2. `presentation` không import `infrastructure`;
  3. module ngoài chỉ import gói API công khai, không import `internal/` của module khác;
  4. truy cập dữ liệu **chỉ qua repository** (application không import pgx).
- **E2E/mobile:** Playwright 4 khung + iPhone/Android thật (mục tiêu PWA/Lighthouse — ADR-013).
- Chạy test cả trên **bản garble** (ADR-002).

---

## 8. Frontend React/TypeScript (ADR-003, ADR-013)

- **TypeScript strict**; cấu trúc theo tính năng (feature) khớp module backend; gọi API qua client sinh từ
  OpenAPI; không gọi fetch rải rác.
- **AG Grid Community (MIT)**: chế độ server-side (lọc/sắp xếp/trang xuống máy chủ); không lọc nhạy cảm phía
  client.
- **Mobile-first + PWA**: component adaptive (bảng ↔ thẻ), vùng chạm ≥44×44 px; manifest/Service Worker; API
  nghiệp vụ `no-store` (không cache hồ sơ ngoại tuyến).
- **Bảo mật**: CSP không cho script nội tuyến; pdf.js tắt script trong PDF và luôn vá (F-09); không tin dữ liệu
  phạm vi từ client — chỉ hiển thị, máy chủ vẫn kiểm.
- Lint/format: ESLint + Prettier; đa ngôn ngữ VI/EN (REQ-N12), chuỗi qua i18n.

---

## 9. Git, commit, định dạng

- `gofmt`/`goimports` + `golangci-lint` bắt buộc trước commit; không commit bí mật (`.env`, khoá).
- Commit nhỏ, thông điệp tiếng Việt rõ nghĩa, tham chiếu REQ/UC khi phù hợp.
- CI chạy: lint → unit → arch-lint → integration (PostgreSQL) → build garble → quét chuỗi nghiệp vụ.

## 10. Truy vết & để lại

- REQ-N11 (Clean Arch+Repo+DI) → §1..3,7; ADR-002 → §5; BR-06,07,11 → §6; REQ-53 → §4.
- Để lại SD-04: `openapi.yaml`, ánh xạ cột lọc đầy đủ; SD-05: `Makefile.local` (MIGRATE_TEST_CMD), seed dữ liệu
  nền, cấu hình CI.
