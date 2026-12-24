# SD-01 — Tài liệu kiến trúc phần mềm (SAD) — EDMS ĐỢT 1

- Mã tài liệu: SD-01 (bản dự thảo S2, staging)
- Chuẩn áp dụng: **ISO/IEC/IEEE 42010** (mô tả kiến trúc), **C4 model** (bối cảnh/container/thành phần),
  **arc42** (bố cục); gắn SD-03 (CSDL), SD-02/04/05 (sẽ lập sau).
- Căn cứ: BA-01/02/04 (S1 đã xem xét ĐẠT nội bộ), YC-bo-sung-khach-hang, ADR-001..014.
- Trạng thái: DỰ THẢO, chờ thẩm định. Không tự thẩm định.

---

## 1. Giới thiệu và mục tiêu (arc42 §1)

EDMS là môi trường dữ liệu chung (CDE theo ISO 19650) quản lý vòng đời hồ sơ kỹ thuật: lập → trình → kiểm tra –
phê duyệt → phát hành, kèm bình luận/ý kiến tức thời, trên nền **mô hình tổ chức cấu hình được** và **phân quyền
hai lớp** kiểm ở máy chủ. Mục tiêu kiến trúc chủ đạo (từ NFR/REQ-N):

| Mục tiêu | Yêu cầu dẫn dắt | Nguồn |
|---|---|---|
| Module hoá để dùng lại cho hệ lớn (sau: phân hệ văn bản) | Modular Clean Architecture + Interface + Repository + DI | REQ-N11; ADR-001 |
| Phân quyền tới **chi tiết chức năng và dữ liệu**, cấu hình trên giao diện | RBAC hai lớp, registry quyền, kiểm ở máy chủ mọi đường ra | REQ-07..13,60,61; BR-06,07,09 |
| Triển khai linh hoạt theo cơ cấu doanh nghiệp (Tập đoàn/Tổng công ty) | Mô hình tổ chức đa cấp, SCOPE.ORG kế thừa, quy trình động | REQ-51,59..64; YC mục 7 |
| Luồng nghiệp vụ cấu hình được, không Dev lại, kế thừa cho văn bản | Máy quy trình tự xây trên Go, có phiên bản | REQ-46,47,62; ADR-014 |
| Bảo vệ mã nguồn khi cài tại khách hàng | Go + garble `-literals`, tách DTO khỏi domain | ADR-002 |
| Hiệu năng vừa phải, vận hành on-premise đơn giản | Modular Monolith, 2 máy app, PostgreSQL + SeaweedFS | REQ-N01..08; ADR-001,004,006,008 |

**Bên liên quan:** Ban KHDN (chủ đầu tư), Quản trị hệ thống/nghiệp vụ, các vai dự án (AC-01..11), ATTT, đội vận
hành on-premise.

---

## 2. Ràng buộc kiến trúc (arc42 §2)

- Ngôn ngữ **Go 1.27**, đóng gói **garble -literals** (ADR-002); CSDL **PostgreSQL 17** (ADR-004, REQ-N10);
  không dùng hệ CSDL khác.
- Frontend **React + AG Grid Community (MIT)** + PWA (ADR-003, ADR-013).
- Kho tệp **SeaweedFS** qua **S3 API** (ADR-006); cache/kênh realtime **Valkey + SSE/LISTEN-NOTIFY** (ADR-005).
- Hàng đợi **trên bảng PostgreSQL** (ADR-008); tìm kiếm cơ bản PostgreSQL (toàn văn ở đợt 2 — ADR-007).
- **Modular Monolith** một tệp chạy hai chế độ `serve`/`worker` (ADR-001). Bộ chuyển đổi CAD/BIM độc quyền là
  dịch vụ ngoài **CONV-01** (đợt 2/3).
- Đợt 1: tài khoản **nội bộ** + **thông báo trong ứng dụng**; AD/Exchange/E-LIB/ký số là **đợt 2/3**.

---

## 3. Bối cảnh hệ thống — C4 Mức 1 (arc42 §3)

```mermaid
C4Context
title Bối cảnh hệ thống EDMS (đợt 1)
Person(nguoiDung, "Người dùng nghiệp vụ", "QLDA, lập HS, kiểm tra, phê duyệt, phát hành, thành viên dự án")
Person(doiTac, "Đối tác (AC-11)", "Đăng nhập có OTP; xem/bình luận theo quyền")
Person(admin, "Quản trị hệ thống/nghiệp vụ", "Tài khoản, phân quyền, tổ chức, danh mục, quy trình")
System(edms, "EDMS", "CDE: hồ sơ, kiểm tra-phê duyệt, phát hành, bình luận, phân quyền, tổ chức")
System_Ext(conv, "CONV-01 (đợt 2/3)", "Bộ chuyển đổi CAD/BIM độc quyền (DWG/RVT)")
System_Ext(ad, "AD / Exchange (đợt 2)", "Đăng nhập AD, email thông báo")
System_Ext(elib, "E-LIB (đợt 2/3)", "Đồng bộ thư viện; ký số")
Rel(nguoiDung, edms, "Dùng qua Web App/PWA", "HTTPS")
Rel(doiTac, edms, "Xem/bình luận", "HTTPS + OTP")
Rel(admin, edms, "Cấu hình, quản trị", "HTTPS")
Rel(edms, conv, "Giao việc chuyển đổi + URL ký", "API nội bộ (đợt 2/3)")
Rel(edms, ad, "Xác thực/email (đợt 2)", "LDAPS/Graph")
Rel(edms, elib, "Đồng bộ/ký (đợt 2/3)", "API")
```

Đợt 1 dùng **tài khoản nội bộ** (không AD), **thông báo trong ứng dụng** (không email), **bộ chuyển tệp mở**
(LibreOffice/Poppler chạy trong worker của EDMS — ADR-001). Các hệ ngoài vẽ ở trên để khoanh vùng, **không**
thuộc phạm vi nghiệm thu đợt 1.

---

## 4. Container — C4 Mức 2 (arc42 §5)

```mermaid
C4Container
title Container EDMS (đợt 1)
Person(user, "Người dùng / Admin / Đối tác")
Container(spa, "Web App React + PWA", "React, AG Grid, pdf.js", "Lưới, trình xem, bình luận; mobile-first, SSE client")
Container(serve, "edms serve", "Go (garble)", "API REST/OpenAPI 3.1, xác thực/phiên, kiểm quyền 2 lớp, SSE, URL ký")
Container(worker, "edms worker", "Go (garble)", "Hàng đợi: chuyển đổi, OCR, quét mã độc, đóng dấu PDF, hẹn giờ phát hành, nhắc hạn")
ContainerDb(pg, "PostgreSQL 17", "CSDL + hàng đợi tác vụ", "Nghiệp vụ, RBAC, tổ chức, quy trình, nhật ký băm, LISTEN/NOTIFY")
ContainerDb(valkey, "Valkey", "Cache", "Phiên, tập phạm vi ORG, fan-out SSE (ADR-005)")
Container(seaweed, "SeaweedFS", "S3 API", "Tệp gốc + bản chuyển đổi; URL ký hết hạn 15 phút")
System_Ext(conv, "CONV-01 (đợt 2/3)", "Chuyển đổi CAD/BIM")
Rel(user, spa, "HTTPS")
Rel(spa, serve, "REST + SSE", "HTTPS/TLS1.2+")
Rel(serve, pg, "SQL (pgx)", "tài khoản CSDL quyền tối thiểu")
Rel(serve, valkey, "Cache/pub-sub")
Rel(serve, seaweed, "S3 + URL ký")
Rel(worker, pg, "Lấy việc FOR UPDATE SKIP LOCKED")
Rel(worker, seaweed, "Đọc/ghi tệp, bản render")
Rel(serve, pg, "LISTEN/NOTIFY → SSE")
Rel(worker, conv, "Giao việc + URL ký (đợt 2/3)")
```

- **`serve`** và **`worker`** là cùng một tệp chạy, hai chế độ (ADR-001): đợt phát hành/chuyển đổi lớn không
  chiếm luồng tra cứu. Chạy **2 bản** sau cân bằng tải (REQ-N01, HS-01 2.6).
- **PostgreSQL** đồng thời là CSDL nghiệp vụ, **hàng đợi** (ADR-008) và kênh **LISTEN/NOTIFY** cho SSE (ADR-005)
  → ghi nghiệp vụ và tạo việc nền trong **cùng một giao dịch**.
- **SeaweedFS** truy cập qua **File Storage Gateway + URL ký** (không lộ khoá, hết hạn 15 phút — BR-12, REQ-27).

---

## 5. Phân rã module — Clean Architecture (arc42 §5)

### 5.1. Cấu trúc gói (ADR-001)

Mỗi phân hệ là một module tại `src/modules/<tên>/` gồm **4 lớp đặt trong `internal/`** + **gói API công khai**:

```
src/
  modules/
    tochuc/            # org: cây đơn vị, chức danh, membership
      tochuc/          # API công khai (interface + kiểu dùng chung) — module khác chỉ import gói này
      internal/
        presentation/  # HTTP handler, DTO API, ánh xạ cột lưới
        application/   # use case, cổng (interface) ra ngoài, repository interface
        domain/        # thực thể, quy tắc; KHÔNG import hạ tầng/HTTP/pgx
        infrastructure/# hiện thực repository (pgx), S3, LISTEN/NOTIFY
    phanquyen/  quytrinh/  hoso/  tailieu/  binhluan/  danhmuc/
  platform/            # xác thực/phiên, SSE, nhật ký băm, URL ký, hàng đợi, registry quyền
  shared/              # kiểu/tiện ích thuần, không nghiệp vụ
  bootstrap/           # DI: lắp ráp hiện thực vào interface (constructor injection)
```

Vì bốn lớp nằm dưới `internal/`, trình biên dịch Go **chặn** module khác import thẳng chi tiết nội bộ (khắc phục
F-13); module ngoài chỉ gọi được **gói API công khai**. Kiểm thử kiến trúc (`go-arch-lint`) kiểm chiều phụ thuộc
và việc truy cập dữ liệu **chỉ qua repository** (DEV-01 §kiểm thử).

### 5.2. Quy tắc phụ thuộc (hướng vào trong)

```mermaid
flowchart LR
  P[presentation] --> A[application]
  A --> D[domain]
  I[infrastructure] --> A
  I -.hiện thực interface.-> D
  subgraph "Phụ thuộc chỉ hướng vào domain"
    A --- D
  end
```

- `domain` không nhập thư viện hạ tầng (CSDL, HTTP, SeaweedFS).
- Mỗi ranh giới ra ngoài (CSDL, kho tệp, hàng đợi, bộ chuyển đổi) khai báo bằng **interface** ở
  `application`/`domain`; `infrastructure` hiện thực. Truy cập dữ liệu qua **Repository** (ví dụ `HoSoRepository`),
  giấu SQL/pgx (DIP).
- Module gọi nhau **chỉ qua interface của gói API công khai** hoặc sự kiện; không đọc bảng của nhau (ADR-001).

### 5.3. Module nền và quan hệ

```mermaid
flowchart TD
  platform[platform: xác thực, SSE, nhật ký băm, hàng đợi, registry quyền]
  tochuc[tochuc: cây đơn vị, chức danh, membership]
  phanquyen[phanquyen: registry + RBAC 2 lớp + enforcement]
  quytrinh[quytrinh: máy quy trình có phiên bản]
  hoso[hoso: dự án, thư mục, bộ hồ sơ, phát hành]
  tailieu[tailieu: tài liệu, phiên bản, tệp, chuyển đổi]
  binhluan[binhluan: bình luận tức thời + ý kiến]
  phanquyen --> tochuc
  quytrinh --> tochuc
  quytrinh --> phanquyen
  hoso --> phanquyen
  hoso --> quytrinh
  tailieu --> hoso
  binhluan --> tailieu
  phanquyen --> platform
  quytrinh --> platform
```

**Module tổ chức là gói độc lập, dùng lại** cho phân hệ văn bản và hệ khác (YC mục 7). **Module quy trình độc
lập với nghiệp vụ hồ sơ** để văn bản kế thừa định nghĩa luồng (ADR-014).

### 5.4. Kiến trúc nền tảng (lõi) và module nghiệp vụ

EDMS được xây là **một Platform** để phát triển nhiều module quản trị doanh nghiệp; **Quản lý hồ sơ dự án
(EDMS) là module nghiệp vụ ĐẦU TIÊN**. Vì nhiều module sau (phân hệ văn bản, quản lý hợp đồng…) sẽ dùng lại
phần dùng chung, kiến trúc tách **hai tầng** với quy tắc phụ thuộc một chiều:

**(a) Tầng Lõi nền tảng dùng lại** — độc lập với mọi nghiệp vụ cụ thể:

| Gói lõi | Trách nhiệm | Tài liệu chi tiết |
|---|---|---|
| `tochuc` | Cây tổ chức đa cấp (ltree), loại cấp tuỳ biến, chức danh, membership; phân giải nhánh/kế thừa và phân giải người theo vị trí/quan hệ | SD-02 §1 |
| `phanquyen` | PermissionRegistry (module tự khai báo quyền), PDP hai lớp, RBAC theo phạm vi, 4 điểm chèn enforcement | SD-02 §2 |
| `taikhoan` | Vòng đời tài khoản, đăng nhập nội bộ + OTP, phiên/CSRF (nằm trong `phanquyen`/`platform`) | SD-02 §3 |
| `quytrinh` | Máy quy trình động có phiên bản; phân giải người thực hiện từ `tochuc` tại runtime | SD-02 §4 (ADR-014) |
| `tep` | File Storage Gateway: tải lên theo phần, SHA-256, quét mã độc, URL ký, rendition | SD-02 §5.5 |
| `binhluan` | Bình luận tức thời + ý kiến/thẩm định; phạm vi nhìn thấy kiểm ở máy chủ | SD-02 §5 (binhluan) |
| `thongbao` | Thông báo trong ứng dụng; fan-out qua SSE | SD-02 §5.2 |
| `nhatky` | Nhật ký băm móc xích append-only + kiểm tra toàn vẹn | SD-02 §5.1 |
| `luoi` (DataGrid) | Hợp đồng lọc/sắp xếp/phân trang phía máy chủ + danh sách trắng + điểm chèn phân quyền; nhập/xuất Excel dùng chung | SD-02 §5.3 |
| `platform` | Khung chạy (bootstrap/DI), hàng đợi tác vụ, tham số/danh mục hệ thống, **điểm mở rộng đăng ký module** | SD-02 §4 (QTHT) |

**(b) Tầng Module nghiệp vụ** — EDMS gồm `hoso`, `tailieu`, `phathanh`… **phụ thuộc lõi**; lõi **KHÔNG** phụ
thuộc ngược. Đây là ranh giới kiến trúc quan trọng nhất của Platform.

```mermaid
flowchart TD
  subgraph NV["Tầng Module nghiệp vụ (EDMS = module đầu tiên)"]
    hoso[hoso]
    tailieu[tailieu]
    phathanh[phathanh]
    vb["(văn bản — module sau)"]:::future
  end
  subgraph LOI["Tầng Lõi nền tảng dùng lại — độc lập nghiệp vụ"]
    tochuc[tochuc]
    phanquyen[phanquyen]
    quytrinh[quytrinh]
    tep[tep]
    binhluan[binhluan]
    thongbao[thongbao]
    nhatky[nhatky]
    luoi[luoi/DataGrid]
    platform[platform]
  end
  hoso --> phanquyen & quytrinh & tep & luoi & tochuc
  tailieu --> tep & binhluan & phanquyen
  phathanh --> thongbao & nhatky & phanquyen
  vb -.kế thừa.-> quytrinh & tochuc & phanquyen
  classDef future stroke-dasharray: 4 4;
```

**(c) Điểm mở rộng để thêm module mới** (không sửa lõi — Open/Closed): mỗi module nghiệp vụ, khi nạp qua
`bootstrap`/DI, tự đăng ký với lõi bốn thứ:
1. **Quyền** — hiện thực `KhaiBaoQuyen` → nạp PERM.* vào PermissionRegistry (`phanquyen`).
2. **Loại đối tượng có phạm vi dữ liệu** — hiện thực `KhaiBaoLoaiDoiTuong` → đăng ký với PDP cách dựng bộ lọc
   phạm vi (`BuildDataScopeFilter`) cho loại đối tượng của mình (ví dụ `hoso` đăng ký `DOCSET`→bảng `bo_ho_so`).
3. **Bước quy trình / kiểu phân giải** — đăng ký loại bước và điều kiện chuyển tiếp mà máy `quytrinh` hiểu được.
4. **Menu / định tuyến** — đăng ký mục menu + route với `platform` để Web App hiển thị động theo quyền.

**(d) Quy tắc phụ thuộc và cách kiểm:**
- Lõi **không import** gói nào của tầng nghiệp vụ; module nghiệp vụ chỉ import **gói API công khai** của lõi.
- Giao tiếp từ lõi "xuống" nghiệp vụ chỉ qua **interface đăng ký** (điểm mở rộng) hoặc **sự kiện**, không gọi
  thẳng.
- Kiểm bằng `go-arch-lint` (DEV-01 §kiểm thử kiến trúc): quy tắc cấm cạnh `platform|phanquyen|quytrinh|tochuc →
  hoso|tailieu|phathanh`; chạy trong CI, hỏng build nếu vi phạm.

---

## 6. Khía cạnh xuyên suốt (arc42 §8)

### 6.1. Xác thực & phiên (UC-VIII-01)
Tài khoản nội bộ; đối tác bắt buộc OTP email (BR-13). **Yếu tố thứ hai (2FA — ADR-009 F-03):** bắt buộc TOTP/
passkey cho **mọi quản trị viên** và **mọi đăng nhập qua RP-01/Internet** (đăng nhập hai bước — SD-02 §3.3/§3.5b;
bảng `yeu_to_totp`/`khoa_passkey`/`ma_khoi_phuc_2yt`). Phiên lưu `phien_lam_viec` (hash token), tự hết hạn 15
phút, làm chậm theo tài khoản+IP. Mọi yêu cầu tiếp theo mang danh tính phiên cho kiểm quyền.

### 6.2. Kiểm tra phân quyền ở máy chủ cho mọi đường ra (UC-SEC-01, REQ-10..12)
Middleware `platform` + `phanquyen` áp cho **lưới DataGrid, kết quả tìm kiếm, tải tệp**:
1. Xác định `PERM.*` của thao tác; thiếu → 403.
2. Áp **bộ lọc người dùng trước** (danh sách trắng cột/toán tử, tham số hoá), rồi **bộ lọc phân quyền (Lớp 1 +
   Lớp 2) sau cùng** để client không bỏ qua được (BR-07).
3. Suy phạm vi từ danh tính (không nhận từ client); SCOPE.ORG dựng **union nhánh** từ `ltree` (UC-ORG-01).

```mermaid
sequenceDiagram
  participant SPA as Web App
  participant API as serve (middleware)
  participant RBAC as phanquyen
  participant ORG as tochuc
  participant DB as PostgreSQL
  SPA->>API: GET /ho-so?loc=...&trang=...
  API->>RBAC: cần PERM.I.5.VIEW? (Lớp 1)
  RBAC-->>API: có quyền
  API->>ORG: tập nhánh ORG hiệu lực (union, ltree)
  ORG-->>API: nhánh {A.*, P.KT}
  API->>DB: lọc người dùng + AND (Lớp2 scope) tham số hoá
  DB-->>API: trang dữ liệu trong phạm vi
  API-->>SPA: 200 + tổng số dòng
```

### 6.3. Realtime bình luận (UC-II-06, ADR-005)
Thao tác qua REST; đẩy một chiều **SSE** từ `serve`, fan-out bằng **PostgreSQL LISTEN/NOTIFY** (đo p95≈1ms, 100
phiên). Lọc **phạm vi nhìn thấy ở máy chủ trước khi đẩy** (BR-06).

### 6.4. Lưu tệp qua Gateway + URL ký (BR-12, REQ-27)
Tải lên theo phần tới 2 GB (`phien_tai_len`), SHA-256 + quét mã độc trước khi ghi kho (BR-14). Tải xuống/xem qua
**URL ký hết hạn 15 phút**; mọi lượt xem/tải ghi nhật ký.

### 6.5. Nhật ký băm móc xích (REQ-53, ADR-004 F-02)
`nhat_ky_thao_tac`/`nhat_ky_truy_cap` append-only (trigger chặn sửa/xoá); mỗi bản ghi `bam = hash(nội dung ⊕
bam_truoc)` tính ở tầng ứng dụng → phát hiện sửa lịch sử.

### 6.6. Hàng đợi & tác vụ nền (ADR-008)
`hang_doi_tac_vu` trên bảng, `FOR UPDATE SKIP LOCKED`; cùng giao dịch với ghi nghiệp vụ; **kiểm lại quyền/trạng
thái phê duyệt tại thời điểm chạy** (tác vụ hẹn giờ phát hành). Export >100.000 dòng / gói >1 GB chạy nền
(REQ-N06).

### 6.7. Bảo vệ mã nguồn (ADR-002)
`garble -literals`; **tách DTO API khỏi kiểu nghiệp vụ**; đọc cột theo vị trí, không thẻ `db:` (chi tiết DEV-01).

---

## 7. Máy quy trình động đọc mô hình tổ chức (ADR-014)

Kiến trúc máy quy trình (module `quytrinh`) phân giải người thực hiện tại **runtime** từ `tochuc`:

```mermaid
sequenceDiagram
  participant BHS as hoso (trình bộ hồ sơ)
  participant QT as quytrinh (máy quy trình)
  participant ORG as tochuc
  BHS->>QT: Trình (ghim phiên bản định nghĩa)
  QT->>QT: đọc buoc_quy_trinh.kieu_phan_giai
  alt ORG_POSITION / REL_TO_SUBMITTER / PROJECT_ORG
    QT->>ORG: phân giải người theo vị trí/quan hệ (ltree + membership)
    ORG-->>QT: danh sách người xử lý (runtime)
  end
  QT->>QT: tạo nhiem_vu cho người xử lý (hoặc người dự phòng nếu rỗng)
```

Ghim phiên bản (`the_hien_quy_trinh.quy_trinh_id`) giải quyết "hồ sơ đang chạy khi sửa luồng"; phân giải runtime
giải quyết "đổi nhân sự/tổ chức không sửa luồng" (REQ-62, UC-ORG-01 TC). Chi tiết bảng ở SD-03 §5.

---

## 8. Ánh xạ UC → module → API → bảng (trích; đầy đủ ở SD-04)

| UC | Module | API (OpenAPI, SD-04) | Bảng chính (SD-03) |
|---|---|---|---|
| UC-VII-03 Phân quyền | phanquyen | `/vai-tro`, `/gan-vai-tro`, `/quyen` | `vai_tro`, `vai_tro_quyen`, `gan_vai_tro`, `quyen` |
| UC-VI-07 Tổ chức | tochuc | `/to-chuc/don-vi`, `/chuc-danh`, `/membership` | `don_vi_to_chuc`, `chuc_danh`, `nguoi_dung_don_vi` |
| UC-ORG-01 Phân giải | tochuc/platform | (nội bộ) | `don_vi_to_chuc`, `nguoi_dung_don_vi`, `gan_vai_tro` |
| UC-I-05/06 Hồ sơ/tài liệu | hoso/tailieu | `/bo-ho-so`, `/tai-lieu`, `/tai-len` | `bo_ho_so`, `tai_lieu`, `phien_ban_tai_lieu`, `tep_luu_tru` |
| UC-II-01/03 Trình/duyệt | quytrinh | `/trinh`, `/nhiem-vu` | `the_hien_quy_trinh`, `nhiem_vu` |
| UC-II-06 Bình luận | binhluan | `/binh-luan` + SSE `/su-kien` | `binh_luan`, `binh_luan_nhom_nhin` |
| UC-III-02 Phát hành | hoso | `/phat-hanh` | `phat_hanh`, `phat_hanh_nguoi_nhan` |
| UC-SEC-01/GRID-01 | platform | mọi endpoint danh sách | (áp cho mọi bảng có `*_kd`) |

---

## 9. Web App và PWA (ADR-013; mục dành SD-01 §Kiến trúc Web App)

- **Mobile-first, adaptive, PWA** (không chỉ responsive). Thanh tab dưới 5 mục (Trang làm việc, Việc của tôi,
  Tra cứu, Thông báo, Thêm); danh sách dạng thẻ trên điện thoại; AG Grid cho màn hình lưới.
- PWA: manifest, biểu tượng, cài màn hình chính, trang báo mất mạng, thông báo có phiên bản mới. **Không xem hồ
  sơ ngoại tuyến** (rủi ro lộ bản vẽ/bản bị thay thế); API nghiệp vụ/bản vẽ/bình luận/quyền đặt `no-store`.
- **Thông báo trong ứng dụng là kênh chính** (Web Push đợt sau). Trình xem cảm ứng, vùng chạm ≥44×44 px.
- Lighthouse di động ≥80, LCP ≤2,5s (REQ-N14). Chi tiết ADR "Web App di động" (ADR-013).

---

## 10. Quyết định kiến trúc & rủi ro (arc42 §9, §11)

- ADR chốt: ADR-001 (Modular Clean Arch), ADR-002 (Go+garble), ADR-004 (PostgreSQL), ADR-003 (React+AG Grid),
  ADR-005 (SSE), ADR-006 (SeaweedFS), ADR-008 (hàng đợi bảng), ADR-014 (workflow tự xây), ADR-013 (PWA).
- **Rủi ro:** lỗi nặng một module ảnh hưởng cả tiến trình (giảm thiểu: tách worker, 2 máy, giới hạn tài nguyên);
  năng lực Go (RR-01/CH-12); hiệu năng lọc SCOPE.ORG nhiều nhánh (giảm thiểu: `ltree` + GiST + cache phiên).
- **Để lại:** SD-02 (thiết kế chi tiết từng module + ERD cụm), SD-04 (OpenAPI + API lọc DataGrid), SD-05 (triển
  khai/migration/sao lưu). Câu hỏi mở CH-S2-01..09 (SRS §9) ảnh hưởng điều kiện trình/phát hành, đa pháp nhân,
  dự án↔tổ chức.

## 11. Truy vết

REQ-N11→§5; REQ-07..13,60,61→§6.2; REQ-51,59..64→§5.3,§7; REQ-46,47,62→§7; REQ-36..38→§6.3; REQ-27,BR-12→§6.4;
REQ-53→§6.5; REQ-57,N06→§6.6. Đối chiếu đầy đủ ở `traceability.md` cột Thiết kế (cập nhật khi mở cổng S2).
