# SD-05 — Hạ tầng & Vận hành — EDMS ĐỢT 1

- Mã tài liệu: SD-05 (bản dự thảo S2, staging).
- Chuẩn áp dụng: **arc42 §7** (môi trường triển khai), **C4 Deployment**, IEEE 1016; gắn SD-01 (kiến trúc),
  SD-03 + `csdl/schema.sql` + `csdl/V2__du_lieu_nen.sql` (CSDL/seed), SD-04 (API/tích hợp).
- Căn cứ ADR: **ADR-006** (SeaweedFS, bảo vệ kho tệp, cô lập bộ đọc tệp, ClamAV, RTO), **ADR-011** (giám sát),
  **ADR-012** (đóng gói, SBOM, govulncheck, ký bản kê, chặn cài lùi), **ADR-004** (PostgreSQL, Patroni, băm móc
  xích), **ADR-008** (hàng đợi bảng, 3 vai trò CSDL), **ADR-002** (che mã), **ADR-005** (Valkey/SSE).
- Phạm vi: **đợt 1** (on-premise, 2 máy ứng dụng, 1 kho tệp, 1 sao lưu/giám sát). AD/Exchange/E-LIB/ký số/CONV-01
  là đợt 2/3 — chỉ giữ chỗ.
- Trạng thái: DỰ THẢO, chờ thẩm định. **Không tự thẩm định.**

> Sản phẩm kèm theo: `csdl/V2__du_lieu_nen.sql` (seed đợt 1 — **đã chạy đạt** nối tiếp `schema.sql`, mục 7) và
> `Makefile.local` (`MIGRATE_TEST_CMD`).

---

## 1. Sơ đồ triển khai đợt 1 (C4 Deployment)

```mermaid
flowchart TB
  user["Người dùng / Admin / Đối tác<br/>(trình duyệt, PWA)"]

  subgraph DMZ["Vùng tiếp nhận (reverse proxy)"]
    rp["RP-01 nginx<br/>TLS 1.2+ (443)<br/>cân bằng tải, hết hạn SSE"]
  end

  subgraph APP["Vùng ứng dụng (mạng nội bộ)"]
    s1["APP-01: edms serve (8443→nội bộ 8080)<br/>+ edms worker"]
    s2["APP-02: edms serve<br/>+ edms worker"]
    conv["CONV-01 (đợt 2/3)<br/>container cô lập chuyển đổi"]
  end

  subgraph DATA["Vùng dữ liệu (mạng nội bộ, không phơi ra người dùng)"]
    pg1["DB-01 PostgreSQL 17 Primary (5432)<br/>CSDL + hàng đợi + LISTEN/NOTIFY"]
    pg2["DB-02 PostgreSQL 17 Standby (5432)<br/>sao chép streaming"]
    valkey["Valkey (6379)<br/>phiên, cache ORG, fan-out SSE"]
    subgraph SWFS["SeaweedFS (chỉ nội bộ)"]
      s3api["S3 API (8333, TLS)"]
      master["master (9333)"]
      volume["volume (8080i)"]
      filer["filer (8888)"]
    end
  end

  subgraph OPS["Vùng quản trị (BAK-01)"]
    bak["Sao lưu (pgBackRest) + Giám sát<br/>Prometheus/Grafana/Loki<br/>+ nút bầu chọn thứ ba (etcd)"]
  end

  user -->|HTTPS 443| rp
  rp -->|HTTP nội bộ / SSE| s1 & s2
  s1 & s2 -->|SQL pgx, LISTEN/NOTIFY| pg1
  pg1 -->|streaming| pg2
  s1 & s2 -->|cache/pub-sub| valkey
  s1 & s2 -->|S3 + URL ký TLS| s3api
  conv -->|S3 TLS| s3api
  s1 & s2 -.giao việc.-> conv
  s3api --- master --- volume
  s3api --- filer
  master -. siêu dữ liệu .-> pg1
  pg1 & pg2 -. WAL/backup .-> bak
  s3api -. backup tệp .-> bak
  pg1 & pg2 -. quorum .-> bak
  s1 & s2 & pg1 & s3api -. /metrics, logs .-> bak
```

### 1.1. Nút, vai trò, cổng (ai gọi ai)

| Nút | Thành phần | Cổng | Ai gọi vào | Gọi ra |
|---|---|---|---|---|
| RP-01 | nginx (reverse proxy, TLS) | 443 (ra ngoài) | Người dùng/PWA | APP-01/02 (HTTP nội bộ + SSE) |
| APP-01/02 | `edms serve` + `edms worker` (cùng tệp chạy, 2 chế độ) | 8080 nội bộ; `/health/*`,`/metrics` nội bộ | RP-01; worker nội bộ | DB-01 (pgx), Valkey, SeaweedFS S3 (TLS) |
| DB-01 | PostgreSQL 17 **Primary** | 5432 | APP serve/worker, filer | DB-02 (streaming), BAK-01 (WAL) |
| DB-02 | PostgreSQL 17 **Standby** | 5432 | (dự phòng, bật ghi khi failover) | BAK-01 |
| — | SeaweedFS `s3` | **8333 (TLS)** | APP serve/worker, CONV-01 | master/filer nội bộ |
| — | SeaweedFS `master`/`volume`/`filer` | 9333/8080i/8888 | **chỉ nội bộ SeaweedFS + s3** | DB-01 (siêu dữ liệu filer) |
| — | Valkey | 6379 | APP serve/worker | — |
| CONV-01 | Bộ chuyển đổi (đợt 2/3), container cô lập | — (không mạng ngoài) | worker (giao việc qua API nội bộ EDMS) | S3 TLS (đọc/ghi bản render) |
| BAK-01 | Sao lưu + Giám sát + **nút bầu chọn thứ ba (etcd/Patroni)** | 9090/3000/3100; 2379 | quản trị (nội bộ) | gọi `/health` APP, thu `/metrics` |

> **Chạy 2 bản `serve`** sau cân bằng tải (REQ-N01). `serve` và `worker` là **cùng một tệp chạy, hai chế độ**
> (ADR-001): phát hành/chuyển đổi lớn không chiếm luồng tra cứu.
>
> **Nút bầu chọn thứ ba của Patroni (ADR-004/011, khắc phục F-11):** hai máy CSDL không đủ để bầu máy chính an
> toàn; đặt nút quorum (etcd) thứ ba trên **BAK-01**. Nhưng BAK-01 (4 vCPU/8 GB) đã kiêm sao lưu + giám sát;
> **phải cộng chung nhu cầu ba việc** và đo trong Staging. Nếu 8 GB thiếu → đặt nút quorum trên một máy ứng dụng
> thay vì BAK-01. **Điểm cần hạ tầng chốt (CFG-RTO-02).**

---

## 2. Phân vùng mạng & bảo mật vận hành (ADR-006 F-04, F-06)

### 2.1. Phân vùng và quy tắc tường lửa

1. **Chỉ RP-01 phơi ra mạng người dùng** (443/TLS). Mọi nút dữ liệu nằm trong **mạng nội bộ**, chặn bằng tường
   lửa; không có tuyến từ mạng người dùng tới DB/SeaweedFS/Valkey.
2. **SeaweedFS:** chỉ mở **cổng S3 có TLS (8333)** cho **APP-01/02, worker và CONV-01**. `master` (9333),
   `volume`, `filer` (8888) **chỉ nghe địa chỉ nội bộ** của cụm SeaweedFS, chặn mọi truy cập khác; **tắt liệt kê
   thư mục filer**. `security.toml` mặc định (JWT trống, `CORS *`, REST master mở) **không được dùng**.
3. **CSDL/Valkey:** chỉ APP serve/worker (và filer với DB) kết nối; không phơi ra ngoài vùng dữ liệu.

### 2.2. Xác thực giữa các thành phần và danh tính

- **Yếu tố thứ hai (2FA) cho người dùng (ADR-009 F-03, F-S2-01):** RP-01 phơi 443 ra Internet, nên **mọi đăng
  nhập qua RP-01** và **mọi tài khoản quản trị** bắt buộc 2FA (TOTP/passkey). `serve` suy `quaInternet` từ RP-01
  qua `EDMS_TRUST_PROXY` (không nhận từ client). **KEK giải mã bí mật TOTP** (`yeu_to_totp.bi_mat_ma_hoa`) để ở
  **OpenBao/ngoài CSDL** — root CSDL không tự dùng được bí mật TOTP. Phương án bù: nếu hoãn 2FA, admin **chỉ mạng
  nội bộ**, có lịch bật + chủ dự án chấp nhận văn bản; không đạt ⇒ Keycloak (ADR-009).
- **Đặt đủ khoá JWT** cho SeaweedFS; **bật mTLS nội bộ** giữa các thành phần kho tệp và giữa APP↔S3.
- **Danh tính S3 riêng cho từng dịch vụ** (APP, worker, CONV-01) theo **quyền tối thiểu** — khoá khác nhau, thu
  hồi độc lập.
- **CORS theo tên miền cụ thể** của EDMS, **không `*`**.
- **URL ký** chỉ dùng **trong mạng nội bộ** cho worker/CONV-01; tải/đọc của người dùng **luôn đi qua File Storage
  Gateway** (kiểm `PERM.*.DOWNLOAD` + phạm vi **trước** khi ký, hết hạn 15', ghi `nhat_ky_truy_cap`).

### 2.3. Cô lập bộ đọc/chuyển tệp (ADR-006 F-06)

- **Container xử lý tệp cô lập** (LibreOffice/Poppler/Tesseract/ClamAV/CONV-01): **không mạng ra ngoài, không
  chạy root, hệ tệp chỉ đọc, bỏ hết capability, bật seccomp, giới hạn CPU/RAM/thời gian; không chứa bí mật CSDL.**
- **Khu cách ly (quarantine):** tệp tải lên giữ ở khu cách ly tới khi có kết quả quét; chỉ chuyển sang kho/được
  phát hành khi trạng thái **"sạch"**.
- **ClamAV giới hạn:** mặc định không quét tệp > 100 MB và không quét được tệp gần/trên 2 GB. Đặt `MaxFileSize`/
  `MaxScanSize` phù hợp, **bật `AlertExceedsMax`**; tệp vượt giới hạn rơi vào trạng thái **"chưa quét được"** và
  **KHÔNG được coi là sạch** (tham số `quet_ma_doc.coi_vuot_gioi_han_la_sach=false` trong V2). Chống nén bom: giới
  hạn tỉ lệ giải nén, số trang, kích thước mô hình.
- `tep_luu_tru.trang_thai_quet` dùng tập giá trị: `SACH` / `NHIEM` / `CHUA_QUET_DUOC` / `DANG_QUET`.

### 2.4. Kiểm thử bảo mật vận hành (trước khi duyệt)

- Thử **truy cập không xác thực vào mọi cổng** (master/volume/filer/S3) → phải bị **từ chối**.
- EICAR trong tệp > 100 MB và gần 2 GB → xác nhận rơi **"chưa quét được"** đúng, không bị coi là sạch.
- Thử rút 2 ổ đĩa (RAID6/RAIDZ2) và khôi phục; thử tải tiếp tệp 2 GB (lưu ý `InvalidPart` khi multipart đồng
  thời — chốt Concurrency/checksum phần, kiểm lại ở S4).

---

## 3. Cấu hình (`config.sample.env` — khái niệm)

Cấu hình bằng **biến môi trường**; **bí mật sinh tại nơi cài**, thuộc khách hàng (ADR-012: không nhúng bí mật
dùng chung của nhà cung cấp vào gói). Mẫu biến (giá trị minh hoạ — không phải bí mật thật):

```dotenv
# --- Chế độ chạy ---
EDMS_MODE=serve                 # serve | worker
EDMS_HTTP_ADDR=127.0.0.1:8080
EDMS_TRUST_PROXY=RP-01          # chỉ tin header chuyển tiếp từ RP-01

# --- CSDL (3 vai trò quyền tối thiểu — mục 6) ---
EDMS_DB_URL=postgres://edms_serve@DB-01:5432/edms      # serve
# worker dùng edms_worker; migration dùng edms_migrate (chỉ khi nâng cấp)
EDMS_DB_LISTEN_URL=postgres://edms_serve@DB-01:5432/edms  # kết nối riêng cho LISTEN/NOTIFY (không qua pooler)
EDMS_DB_MAXCONN=20

# --- Valkey ---
EDMS_VALKEY_ADDR=valkey:6379

# --- SeaweedFS S3 (danh tính riêng từng dịch vụ) ---
EDMS_S3_ENDPOINT=https://swfs-s3:8333
EDMS_S3_BUCKET=edms
EDMS_S3_ACCESS_KEY=__sinh_tai_noi_cai__
EDMS_S3_SECRET_KEY=__sinh_tai_noi_cai__
EDMS_S3_TLS_CA=/etc/edms/tls/swfs-ca.pem
EDMS_URLKY_TTL=15m

# --- Bí mật ứng dụng (SINH TẠI NƠI CÀI; không dùng chung) ---
EDMS_SESSION_KEY=__sinh_tai_noi_cai__
EDMS_CSRF_KEY=__sinh_tai_noi_cai__

# --- KEK: TÁCH khỏi CSDL và bản sao lưu CSDL (ADR-006 F-04) ---
EDMS_KEK_PROVIDER=openbao       # openbao (ưu tiên) | file-ngoai-csdl
EDMS_KEK_REF=edms-file-kek

# --- Giám sát ---
EDMS_OTEL_ENDPOINT=http://BAK-01:4318
EDMS_LOG_LEVEL=info             # nhật ký JSON, KHÔNG ghi SQL đầy đủ/token/mật khẩu (ADR-011)
```

- **KEK tách CSDL:** khoá mã hoá tệp **không** nằm chung siêu dữ liệu trong cùng bản sao lưu; ưu tiên **SSE-KMS
  với OpenBao**, hoặc SSE-S3 với KEK giữ ngoài CSDL. Bản sao lưu mã hoá bằng **khoá khác** khoá dữ liệu.
- Tham số nghiệp vụ (hết hạn phiên, giới hạn ClamAV, RPO, backoff…) nằm ở bảng `tham_so` (V2 §6), admin sửa ở
  VII.5 — **không** đặt trong biến môi trường.

---

## 4. Sao lưu – Khôi phục (ADR-004, ADR-006)

### 4.1. Lịch & RPO

| Đối tượng | Cơ chế | Lịch | RPO |
|---|---|---|---|
| CSDL (nghiệp vụ + siêu dữ liệu SeaweedFS) | Streaming WAL + sao lưu nền (pgBackRest) | WAL liên tục; full hằng ngày, incremental mỗi vài giờ | **~15 phút** (REQ-N10; đồng bộ/độ trễ nhỏ) |
| Kho tệp SeaweedFS | Sao chép/nhân bản tệp sang BAK-01 | Hiện 24h; **đề xuất nhiều lần/ngày** (CH-10) | **~4h** đề xuất (`sao_luu.tep_rpo_gio`) |
| Neo băm nhật ký (anchor) | Gửi giá trị băm gốc ra ngoài | Hằng ngày (`nhat_ky.anchor_lich_cron`) | theo lịch |

- **Sao lưu phải khớp thời điểm** giữa CSDL nghiệp vụ, siêu dữ liệu SeaweedFS và tệp — **mất siêu dữ liệu là mất
  cách tìm tệp**. Đồng bộ điểm khôi phục khi phục hồi.
- **RPO CSDL gần 0** chỉ đúng khi sao chép đồng bộ hoặc độ trễ rất nhỏ; nếu đồng bộ, Standby dừng có thể chặn
  ghi — **chọn chế độ và diễn tập** (điểm cần hạ tầng chốt).

### 4.2. Hai kịch bản RTO (ADR-006 — nêu mâu thuẫn & khuyến nghị)

HS-01 ghi "RTO 8 giờ" là **không khả thi khi mất toàn bộ kho tệp**. Tách rõ:

| Kịch bản | Cách khôi phục | RTO thực tế |
|---|---|---|
| **A. Máy hỏng, đĩa còn** (hoặc hỏng ≤ 2 ổ) | RAID6/RAIDZ2 phục hồi tại chỗ; chuyển máy ứng dụng/CSDL | **~8h hợp lý** |
| **B. Mất toàn bộ kho tệp** (chép lại 14 TB từ sao lưu) | Mạng nội bộ **1 Gbps** chép ~350 MB/s → **≈ 35h**; trong 8h chỉ ~3,2 TB | **~35h — vượt cam kết 8h** |

> **Mâu thuẫn:** cam kết 8h chỉ đúng cho kịch bản A. **Khuyến nghị (chọn 1):** (i) **kho tệp dự phòng nóng**
> (nhân bản sẵn, chuyển đổi nhanh); (ii) **nâng đường sao lưu/khôi phục lên 10 Gbps**; hoặc (iii) **đổi cam kết
> RTO** cho kịch bản B. Đưa vào **danh sách sửa thuyết minh** (HS-01 1.4.5) và **chốt RTO thực theo băng thông
> khách hàng** — **điểm cần khách hàng/hạ tầng xác nhận (CFG-RTO-01).**

### 4.3. Toàn vẹn nhật ký: neo băm & kiểm tra (ADR-004 F-02)

- `nhat_ky_thao_tac`/`nhat_ky_truy_cap` append-only — **cả hai** bảng có trigger `f_chan_sua_xoa` chặn
  UPDATE/DELETE **và** TRUNCATE (F-S2-03); mỗi bản ghi `bam = SHA-256(nội dung ⊕ bam_truoc)` (hash chain) tính ở
  **tầng ứng dụng**.
- **Neo (anchor) giá trị băm gốc định kỳ ra nơi quản trị viên khách hàng/EDMS không sửa được** (gửi nhà cung cấp
  hoặc kho chỉ-ghi-thêm bên ngoài) + **ký số kèm dấu thời gian TSA**. **Nơi lưu neo: bảng `neo_nhat_ky`**
  (append-only — 2 trigger) giữ băm gốc khoảng bản ghi, token TSA (RFC 3161) và bằng chứng/biên nhận neo ngoài
  (F-S2-05); lịch neo theo tham số `nhat_ky.anchor_lich_cron`.
- **Quy trình kiểm tra toàn vẹn** (chức năng độc lập, API `/nhat-ky/kiem-toan-ven` — SD-04): tính lại chuỗi băm,
  **đối chiếu với `neo_nhat_ky` + anchor ngoài**; phát hiện sửa/xoá lịch sử giữa chừng. Object Lock SeaweedFS chặn
  sửa/xoá qua S3 nhưng **không** chặn root trên OBJ-01 → tính bất biến pháp lý dựa vào **băm + anchor (neo_nhat_ky)
  + ký số TSA**, không dựa Object Lock.

---

## 5. Giám sát (ADR-011)

- Bộ công cụ: **OpenTelemetry + Prometheus + Grafana + Loki** trên BAK-01; chưa dùng Tempo ở đợt 1 (giữ bộ đo
  OTel để bật sau). Grafana/Loki (AGPLv3) **chạy nguyên bản, tách tiến trình, không nhúng vào giao diện EDMS**;
  kèm giấy phép và nơi lấy mã nguồn.
- Điểm cuối ứng dụng (**chỉ nội bộ**): `/health/live`, `/health/ready`, `/metrics`. Mỗi yêu cầu có `traceId`
  trong nhật ký JSON; lỗi theo RFC 9457.
- **Chỉ số then chốt:** số **phiên** hoạt động; **độ trễ** API (p95) và lỗi 4xx/5xx; **hàng đợi** (`hang_doi_tac_vu`:
  tồn đọng theo `loai`, tác vụ FAILED, tuổi việc chờ); **SSE** (kết nối mở, trễ fan-out LISTEN/NOTIFY); **dung
  lượng** (CSDL, kho tệp — cảnh báo **>80%** của ~16 TB dùng được); sao chép CSDL (độ trễ/đứt); chứng chỉ sắp hết
  hạn; đăng nhập sai bất thường.
- **Bảo vệ mã nguồn:** nhật ký **không ghi** câu SQL đầy đủ, tên hàm nội bộ, mật khẩu, token (ADR-002/011).
- **Điểm mù cần bù:** BAK-01 vừa sao lưu vừa giám sát → nếu BAK-01 dừng thì mất cả cảnh báo. Cần **kiểm tra từ
  bên ngoài** (ví dụ hệ giám sát của khách hàng gọi `/health`). **Điểm cần hạ tầng xác nhận.**

---

## 6. Vai trò CSDL quyền tối thiểu (ADR-008 F-08)

Ba vai trò CSDL tách biệt, **tạo khi cài** (không trong migration lược đồ; cần quyền cao + mật khẩu sinh tại chỗ).
Khối SQL nguồn chuẩn nằm ở đầu `V2__du_lieu_nen.sql` (mục 0, dạng ghi chú để DBA chạy một lần):

| Vai trò | Quyền | Ghi chú |
|---|---|---|
| `edms_serve` | SELECT/INSERT/UPDATE/DELETE bảng nghiệp vụ; **chỉ INSERT** vào bảng nhật ký (trigger chặn sửa/xoá) | Tiến trình `serve` |
| `edms_worker` | Như `serve` cho tác vụ nền (hàng đợi/chuyển đổi/phát hành) | Tiến trình `worker` |
| `edms_migrate` | DDL (chủ sở hữu lược đồ) | **Chỉ khi nâng cấp**, không chạy app |

> Mật khẩu ba vai trò **sinh riêng tại từng nơi cài** (ADR-012). `serve`/`worker` **không** có quyền sửa/xoá
> `nhat_ky_thao_tac`/`nhat_ky_truy_cap` ngoài INSERT (append-only).

---

## 7. Migration & seed — bằng chứng tự kiểm

- `csdl/schema.sql` (**52 bảng, 6 trigger**) + `csdl/V2__du_lieu_nen.sql` **chạy đạt nối tiếp** trên PostgreSQL
  (`initdb` → `createdb` → `psql -v ON_ERROR_STOP=1 -f schema.sql -f V2__du_lieu_nen.sql`). Môi trường kiểm:
  **PostgreSQL 16.16**; **chạy lại trên 17 trước G** (REQ-N10, như SD-03). 6 trigger = 2 bảng nhật ký × (sửa/xoá +
  TRUNCATE) + `neo_nhat_ky` × (sửa/xoá + TRUNCATE).
- **Kết quả đếm sau seed:** `quyen`=**273** (từ BA-04-quyen.csv), `vai_tro`=**11** (2 vai trò quản trị có
  `bat_buoc_2yt=true`), `vai_tro_quyen`=**526** (gán mẫu), `loai_cap_to_chuc`=6, `chuc_danh`=8, `vai_tro_du_an`=6,
  `tham_so`=**23** (+2FA +kiểm định dạng tệp), `danh_muc`=**41** (+8 định dạng tệp VI.15 với magic bytes),
  `ngay_le`=4, `nguoi_dung`=1 (quản trị khởi tạo, **khoá** tới khi đặt mật khẩu **và ghi danh 2FA** lúc cài),
  `gan_vai_tro`=1 (SCOPE.SYSTEM).
- **Idempotent:** chạy lại V2 không lỗi, số lượng không đổi (`ON CONFLICT DO NOTHING/UPDATE`).
- Nội dung seed (V2):
  - **Danh mục quyền** đầy đủ 273 mã `PERM.*` (registry) — mỗi module tự đồng bộ khi khởi động; seed để admin
    cấu hình được ngay sau cài.
  - **11 vai trò chuẩn** (`he_thong=true`) + **gán quyền mẫu** theo cột "Vai trò mặc định" của BA-04 (admin tinh
    chỉnh ở VII.3).
  - **Danh mục nền:** loại cấp tổ chức mẫu (Tập đoàn→Tổ, chỉ cấp cao cho làm gốc), chức danh (`loai_vi_tri` cho
    máy quy trình), vai trò dự án, giai đoạn/bộ môn/loại hồ sơ/loại tài liệu/mục đích, **mã kết quả kiểm tra
    VI.19**, **mẫu dấu phát hành VI.13**, trạng thái hồ sơ hiển thị, **danh mục định dạng tệp VI.15 (danh sách
    trắng + magic bytes — F-S2-06)**, ngày lễ mẫu.
  - **Tham số hệ thống** (hết hạn phiên, **bắt buộc 2FA quản trị/Internet**, giới hạn ClamAV, **kiểm định dạng tệp
    bằng magic bytes**, RPO, backoff hàng đợi, URL ký…).
- `Makefile.local`: biến **`MIGRATE_TEST_CMD`** = nạp `schema.sql` + `V2` vào CSDL tạm (`-v ON_ERROR_STOP=1`) cho
  `make check-design` / `./sdlc task test`.

---

## 8. Phát hành an toàn (ADR-012)

- **SBOM từ nguồn, không từ tệp đã che:** vì `go version -m` trên tệp garble trả `unknown`, tạo **SBOM từ
  `go.mod`/`go.sum`** (syft chế độ nguồn hoặc cyclonedx-gomod) **và** từ **tệp khoá npm** của frontend, gộp với
  SBOM image. Định dạng CycloneDX/SPDX; kèm tệp thông báo bản quyền mọi thư viện.
- **Quét lỗ hổng:** `govulncheck` **chế độ mã nguồn** trên đúng commit phát hành; quét lỗ hổng image trước mỗi
  lần giao — **không giao khi còn HIGH/CRITICAL**.
- **Cổng chặn phát hành (fail) nếu SBOM có 0 thư viện Go** (dấu hiệu SBOM sinh sai từ tệp đã che) — khắc phục
  F-05.
- **Ký bản kê** gắn `mã băm tệp chạy ↔ commit ↔ SBOM ↔ kết quả quét`; khoá ký giữ ngoại tuyến (HSM, hai người
  duyệt). Ký gói chứng minh gói không bị sửa — **không** ngăn sao chép/dịch ngược.
- **Chặn cài lùi (rollback)** về bản có lỗ hổng đã biết; không tải tự động từ Internet khi cài.
- Công cụ GPL/AGPL (Poppler, ClamAV, Grafana, Loki) **chạy riêng, nguyên bản**, kèm giấy phép + cách lấy mã
  nguồn; **không liên kết** vào tệp chạy EDMS. Tiến trình chạy **không root, hệ tệp chỉ đọc**, bí mật để ngoài
  image.
- Đóng gói **Docker image tối giản (chỉ tệp chạy đã che) + Docker Compose**; cài tuần tự từng máy, có kiểm tra
  chữ ký và quay lui. **Chi tiết đóng gói/cài đặt để lại S5.**

---

## 9. Điểm cần khách hàng / hạ tầng xác nhận

| Mã | Nội dung | Vì sao |
|---|---|---|
| CFG-RTO-01 | **RTO thực cho kịch bản B** (mất toàn kho): chấp nhận ~35h, hay đầu tư kho dự phòng nóng / mạng 10 Gbps | 1 Gbps không đạt 8h với 14 TB (ADR-006) |
| CFG-RTO-02 | **Nút quorum Patroni thứ ba** đặt ở BAK-01 hay máy ứng dụng; đo RAM khi BAK-01 kiêm 3 việc | 8 GB có thể thiếu (ADR-004/011 F-11) |
| CFG-REP-01 | Chế độ sao chép CSDL: **đồng bộ** (RPO~0, có thể chặn ghi khi Standby dừng) hay bất đồng bộ | REQ-N10 vs rủi ro chặn ghi |
| CFG-DISK-01 | Ổ đĩa ảo hay gắn trực tiếp → chốt **RAID6 vs RAIDZ2** (ưu tiên RAIDZ2) | Chịu lỗi 2 ổ (ADR-006) |
| CFG-BAK-01 | Kiểm tra `/health` **từ bên ngoài** BAK-01 (hệ giám sát khách hàng) | BAK-01 dừng thì mất cảnh báo (ADR-011) |
| CFG-CAP-01 | Dự toán dung lượng **3 năm & 10 năm** (nhật ký + toàn văn + siêu dữ liệu); 500 GB DB có thể thiếu | ADR-004 |
| CFG-KEK-01 | Hạ tầng KEK: **OpenBao** hay khoá tệp ngoài CSDL; quy trình đổi khoá | ADR-006 F-04 |
| CFG-FREQ-01 | Tần suất sao lưu kho tệp (đề xuất nhiều lần/ngày thay vì 24h) | RPO tệp (CH-10) |

---

## 10. Phần để lại S5 (đóng gói) & câu hỏi mở

- **S5 (đóng gói):** Dockerfile nhiều bước + Compose cụ thể; cấu hình keepalived (RP/VIP); kịch bản cài tuần tự,
  kiểm tra chữ ký, quay lui; cấu hình Prometheus/Grafana/Loki chi tiết; `config.sample.env` đầy đủ; thủ tục tạo 3
  vai trò CSDL + đặt mật khẩu + đặt mật khẩu tài khoản `quantri`; diễn tập khôi phục & failover.
- **Câu hỏi mở kế thừa:** CH-S2-07 (đơn cha cây tổ chức), CH-S2-08 (đa pháp nhân — `tham_so.to_chuc.cho_da_phap_nhan`
  mặc định false, chờ chốt), CH-S2-09 (`du_an.don_vi_id` ↔ nút tổ chức cho `PROJECT_ORG`).
- **Giả định seed:** vai trò chuẩn + gán quyền là **MẪU** (admin tinh chỉnh ở VII.3); loại cấp tổ chức/chức danh/
  danh mục là **ví dụ khởi tạo** cho Tập đoàn/Tổng công ty, cấu hình được; tài khoản `quantri` **khoá** tới khi
  cài đặt (không nhúng mật khẩu — ADR-002/012).

## 11. Truy vết

REQ-N01→§1; REQ-N10→§4,§7; REQ-27/BR-12→§2.2; REQ-53/BR-10→§4.3; REQ-57/N06→§5 (hàng đợi); REQ-09→§7 (registry);
REQ-07..13,60,61→§7 (vai trò/gán); REQ-51,59→§7 (tổ chức/chức danh). Cập nhật cột "Thiết kế" `traceability.md`
khi mở cổng S2 (không sửa ở bản dự thảo này).
