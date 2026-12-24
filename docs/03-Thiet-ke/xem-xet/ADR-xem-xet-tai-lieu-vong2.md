# Báo cáo xem xét T-S2-01 (VÒNG 2) – 13 ADR lựa chọn công nghệ và bản tóm tắt

- **Phạm vi:** `adr/ADR-001` đến `ADR-013`, `TOM-TAT-LUA-CHON-CONG-NGHE.md`, `thu-nghiem/KQ-thu-nghiem-bao-ve-ma-nguon.md` (vòng 1, số liệu đã sửa), `thu-nghiem/KQ-thu-nghiem-bo-sung.md` (bằng chứng vòng 2), mã nguồn thử ở `thu-nghiem/ma-nguon/`. Bản đã sửa theo báo cáo vòng 1.
- **Chuẩn đối chiếu:** ISO/IEC/IEEE 42010; HS-01, HS-02, HS-03; báo cáo vòng 1 `xem-xet/ADR-xem-xet-tai-lieu.md` (9 Major F-01..F-09, 7 Minor F-10..F-16).
- **Người xem xét:** doc-reviewer · Thời điểm: 24/12/2026
- **Phương pháp:**
  - Đọc toàn văn 13 ADR + TOM-TAT; **tính lại toàn bộ 13 bảng điểm và các dòng độ nhạy** (khớp 100%).
  - Đọc `KQ-thu-nghiem-bo-sung.md` và đối chiếu với mã nguồn thử: `poc-go2/go.mod`, `poc-go2/main.go` (các hàm `dongDau`/`khoTep`/`tucThoi`), `poc-luoi/`.
  - Kiểm từng phát hiện F-01..F-16 vòng 1 → trạng thái vòng 2; soát mâu thuẫn mới; kiểm bốn quyết định mới đã chốt.
- **Giới hạn khách quan (ghi nhận, không tính lỗi tài liệu):** một số việc hợp lệ chuyển sau (benchmark .NET tuỳ chọn; thử tải gộp 100 phiên, Nginx/RP-01, tắt một máy → S4; LDAPS/Graph/DOCX → trước G2; RAIDZ2/RTO thực → SD-05; CSP/phiên/OTP chi tiết → SD-01; pháp lý → Pháp chế). Giao diện mẫu `khdn-vinaphone.vn` vẫn **chưa xem được** (502) — ADR-003 đã ghi đúng là chưa bịa nội dung.

## Kết quả tổng

**ĐẠT (PASS).** Không còn Critical, **không còn Major mở**. 9/9 Major và 7/7 Minor vòng 1 đã khép. Phát sinh thêm **2 phát hiện Minor mới** (thuần nhất quán tài liệu) và **3 ghi nhận residual** (nhóm soạn đã tự công bố, cần theo dõi ở S2/S4/DEV-01). Bốn quyết định mới chốt (Go+garble `-literals`, SSE, AG Grid Community MIT, Clean Architecture + Interface + Repository + DI) đều được ghi rõ và nhất quán.

- Critical mở: **0**
- Major mở: **0**
- Minor mở: **2** (mới) — không chặn phê duyệt.

## Bảng F vòng 1 → trạng thái vòng 2

| Mã | Mức | Trạng thái | Bằng chứng khép ở vòng 2 |
|---|---|---|---|
| F-01 | Major | **Đã khép** | ADR-002 có mục "Điều kiện loại trừ (b) — định nghĩa đo được" (2 mức đo được, áp đối xứng cho mọi phương án); liệt kê mức lộ chấp nhận được (tên JSON/cột). Thêm "Độ nhạy (phân tích hai chiều, trung thực)": Go hạ tiêu chí 1→3 còn 3,70; .NET nếu thử đạt có thể ~3,70 ≈ Go. ADR **không còn** khẳng định "Go hơn .NET mọi tiêu chí", chốt hướng Go dựa trên (b) đã kiểm chứng + quyết định chủ đầu tư. *Benchmark .NET thực tế vẫn là khuyến nghị tuỳ chọn, nay được đóng khung đúng là không chặn hướng đã chốt.* |
| F-02 | Major | **Đã khép** | `KQ-bo-sung` mục 0 ghi `go1.27.5`, garble `v0.18.0`, lệnh dựng; mã nguồn + `go.mod`/`go.sum` ở `poc-go2/` (đã kiểm: pgx, aws-sdk s3 manager, **pdfcpu v0.16.4**). KQ vòng 1 đã sửa: Java **25.0.2** (GraalVM CE), `PocController` **31 lần** (trước ghi 14), mã băm SHA-256 từng tệp, ghi rõ "hai ứng dụng thử không tương đương". ADR-010 đính chính vòng 1 dùng gopdf, **vòng 2 đã thử đúng pdfcpu**. |
| F-03 | Major | **Đã khép** | ADR-002 bảng "Mức bảo vệ đã kiểm chứng (Kết quả tìm chuỗi)": tên trường JSON/cột CSDL ghi **"Vẫn còn"**; đo lại đúng cấu hình đề xuất `-literals` (không `-tiny`). `KQ-bo-sung` mục 4: tên hàm/thông báo = 0, `DejaVuSans` = 1 (chấp nhận). TOM-TAT §2 nêu rõ "che mã không làm mất tên trường JSON/cột". Thêm quyết định tách DTO/domain, đọc cột theo vị trí. |
| F-04 | Major | **Đã khép** | ADR-006 "RTO — tách hai kịch bản": máy hỏng/đĩa còn ≈8 giờ; mất toàn kho 14 TB @1 Gbps ≈35 giờ (đo ~350 MB/s, `KQ-bo-sung` mục 3). 3 giải pháp, đưa vào danh sách sửa HS-01 1.4.5; TOM-TAT §4 cập nhật. |
| F-05 | Major | **Đã khép** | ADR-004 thêm mục "Tổng tải dồn vào PostgreSQL" (7 nguồn tải gồm siêu dữ liệu SeaweedFS), ước lượng kết nối + dung lượng 3/10 năm, xét lại cấu hình DB; thử tải gộp 100 phiên chuyển S4 (hợp lệ). Khép ở mức tài liệu. |
| F-06 | Major | **Đã khép** | ADR-005 "Kênh bình luận/cập nhật tức thời — quyết định": chọn **SSE một chiều + LISTEN/NOTIFY**, bảng so sánh SSE/WebSocket/polling; số đo `KQ-bo-sung` mục 2 (100 phiên, 5000 lượt, **p95 ≈ 1 ms**, max < 9 ms); hiện diện, nối lại `Last-Event-ID` + đọc bù, qua RP-01/WAF. ADR-001 cũng ghi SSE. Thử Nginx/tắt máy → S4. |
| F-07 | Major | **Đã khép** | ADR-003 "Tiêu chí kỹ thuật bắt buộc" cho cả 3 tổ hợp (WCAG 2.1 AA, theme, TypeScript, kích thước gói, chu kỳ hỗ trợ, vi-VN); phiên bản chốt React 19.3/AntD 6.7/AG Grid 37.0; đo gói **507 KB gzip** so với ngân sách 200 KB → tách mã. |
| F-08 | Major | **Đã khép** | ADR-009 "Ngoại lệ danh mục" nêu LDAPS tự viết; ADR-008 nêu hàng đợi PostgreSQL là ngoại lệ; TOM-TAT §3 liệt kê **đủ ba ngoại lệ** (Go, hàng đợi PostgreSQL, LDAPS). |
| F-09 | Major | **Đã khép** | TOM-TAT §4 mở rộng đủ các dòng F-09 vòng 1: bốn lớp/Hình image4, thư viện Go, 2.5.1/Hình16, 2.5.2 dòng 4/6, dòng kho siêu dữ liệu, BAK-01/DB, OpenJDK/ODA, quyền uỷ quyền E-LIB, RTO, 2.7, giao diện mẫu, 2.8/hợp đồng. |
| F-10 | Minor | **Đã khép** | ADR-004/005/006/008/009 mỗi ADR có dòng "Độ nhạy (khắc phục F-10)" định lượng; tính lại khớp (vd ADR-005 PA1 4,10 < PA2 4,15 khi hạ TCO). |
| F-11 | Minor | **Đã khép** | ADR-004 "Tài nguyên BAK-01" và ADR-011 cùng cộng etcd/nút bầu chọn thứ ba vào 4 vCPU/8 GB; phương án đặt nút ở máy khác; chốt SD-05. |
| F-12 | Minor | **Đã khép** | ADR-001 "Phạm vi chuyển đổi": tệp mở (LibreOffice/IFC/Poppler/Tesseract) là việc EDMS qua hàng đợi, **không** ở CONV-01; chỉ CAD/BIM độc quyền mới là bộ ngoài ở CONV-01. ADR-007 nhắc lại. |
| F-13 | Minor | **Đã khép** | ADR-001 Hệ quả: `src/modules/<phân hệ>/internal/{presentation,application,domain,infrastructure}` + gói API công khai; nêu rõ chỉ `internal/` mới chặn import. |
| F-14 | Minor | **Đã khép** | ADR-006 mục ClamAV: `MaxFileSize`/`MaxScanSize`, `AlertExceedsMax`, trạng thái "chưa quét được", thử EICAR trong tệp >100 MB và ~2 GB. |
| F-15 | Minor | **Đã khép** | ADR-003 Hệ quả "F-15 đã sửa": đính chính trình xem/đánh dấu **phải tự xây với mọi phương án** và HS-01 vẫn phải sửa React 18.3→19. |
| F-16 | Minor | **Đã khép** | ADR-002 "Ảnh hưởng của việc đổi nền tảng": thời gian/giá/đào tạo, điều kiện ước lượng lại, liên kết RR-01, CH-12, HS-01 2.7. |

## Kiểm bốn quyết định mới chốt

1. **Go + garble `-literals` (ADR-002):** ghi nhất quán ở ADR-002 (quyết định + cờ dựng `garble -literals build -trimpath -ldflags="-s -w"`, **không** `-tiny`), TOM-TAT §1/§2, `KQ-bo-sung` mục 0/4. Khớp `poc-go2/go.mod`. **Nhất quán.**
2. **SSE (ADR-005):** quyết định + số đo ở ADR-005; nhắc lại ở ADR-001 (bình luận trực tiếp), ADR-004 (dòng LISTEN/NOTIFY, kết nối riêng), TOM-TAT §4. Mã `main.go` `tucThoi()` dùng `pg_notify` + tính p95 đúng như KQ. **Nhất quán.**
3. **AG Grid Community 37.0 (MIT) + DataGrid lọc/tra cứu từng cột (ADR-003):** quyết định + mục "DataGrid lọc/tra cứu trong lưới — kiểm chứng" (floating filter, Infinite Row Model đẩy lọc/sắp x, bỏ dấu tiếng Việt, Set Filter tự dựng bằng AntD không tốn bản quyền); bằng chứng `KQ-bo-sung` mục 5 + `poc-luoi/`; số giấy phép phải mua = 0; TOM-TAT §1 dòng 3. **Nhất quán.**
4. **Clean Architecture + Interface + Repository Pattern + DI (ADR-001):** mục "Nguyên tắc kiến trúc bắt buộc" nêu rõ: chiều phụ thuộc hướng vào trong (presentation→application→domain; infrastructure phụ thuộc domain qua giao diện; domain không nhập hạ tầng); Interface (cổng) cho mọi ranh giới ngoài; Repository Pattern (vd `HoSoRepository`, giấu SQL/pgx, thuận mock/fake); DI bằng constructor injection ở `src/bootstrap`, không biến toàn cục, wire/fx hoặc lắp tay (chốt DEV-01); kiểm thử kiến trúc go-arch-lint kiểm chiều phụ thuộc + truy cập dữ liệu chỉ qua repository. Áp cho SD-01/02, DEV-01, mã Go. Nhất quán với ADR-002 (tách DTO/domain, đọc cột theo vị trí) và TOM-TAT §4 (bốn lớp). **Ghi rõ và nhất quán.**

## Tính nhất quán điểm/trọng số

Đã tính lại **toàn bộ** 13 bảng (trọng số 20/15/15/10/10/10/10/5/5) và mọi dòng độ nhạy: **khớp 100%**, không có tổng điểm sai. Các đổi điểm do sửa tiêu chí (vd Go tiêu chí 1 = 4 với lý giải "còn LDAPS/Graph/DOCX chưa thử nên chưa cho 5") đều hợp lệ và đồng bộ với bảng F-02 bổ sung. Bảng TOM-TAT §2 (Go 3,90; JAR 3,85; Java mã máy 2,85; .NET 3,25) khớp ADR-002.

## Phát hiện mới (vòng 2)

| Mã | Mức | Vị trí | Mô tả | Khuyến nghị | Trạng thái |
|---|---|---|---|---|---|
| G-01 | Minor | TOM-TAT §1 (dòng 3) vs ADR-003 (Quyết định) | Phiên bản ghi không đồng nhất: TOM-TAT "React 19 / Ant Design 6"; ADR-003 chốt "React 19.3 / Ant Design 6.7". | Thống nhất phiên bản đầy đủ ở TOM-TAT để truy vết đúng bản. | Mở |
| G-02 | Minor | ADR-003, "Phân tích nhu cầu giao diện" (dòng lưới) | Ghi "Khoảng 75 dòng, 56 nhóm" cho lưới trong khi tổng HS-02 là 76 nhóm; dễ nhầm 56 là tổng. | Nêu rõ 56 là số nhóm **có lưới** (tập con của 76). | Mở |

## Ghi nhận residual (nhóm soạn đã tự công bố — theo dõi, không chặn)

- **R-01 (DEV-01/S2):** gói JS ban đầu 507 KB gzip **vượt** ngân sách NFR 200 KB; chỉ đạt sau khi tách mã theo tuyến — cần chứng minh thực tế, đặt ngân sách tách mã ở DEV-01. ADR-003 đã ghi.
- **R-02 (S2/S4):** `InvalidPart` khi multipart Concurrency=4 trên bản SeaweedFS thử nghiệm — điểm nhạy cảm cấu hình; chốt Concurrency/checksum ở S2 và kiểm thử tải lại ở S4. `KQ-bo-sung` mục 3 đã ghi, bản thường + mọi cấu hình khác ĐẠT.
- **R-03 (S4):** bằng chứng chạy trên PostgreSQL 16 / SeaweedFS bản thử; quyết định là PostgreSQL 17 — kiểm thử tích hợp lại trên 17 trước phát hành. ADR-004 đã ghi.

## Điểm làm tốt

- Sửa đúng và đủ cả 9 Major + 7 Minor; bằng chứng vòng 2 **lặp lại được** (có `go.mod`/`go.sum`/lệnh dựng/mã băm, mã nguồn kèm theo).
- Giữ thái độ trung thực: không giấu phần che mã còn lộ, không giấu .NET chưa thử, không giấu 507 KB vượt ngân sách, không giấu `InvalidPart`.
- Bốn quyết định mới (gồm yêu cầu kiến trúc bắt buộc Clean Architecture + Repository + DI) được ghi rõ ràng, có lý do, nhất quán liên ADR.

## Kết luận

**ĐẠT.** Bộ 13 ADR và bản tóm tắt đã đủ căn cứ để trình phê duyệt (cổng G2), với điều kiện thực hiện các việc hợp lệ đã chuyển sang S2/S4/SD-01/SD-05/DEV-01/Pháp chế và trước G2 (LDAPS/Graph/DOCX). Hai Minor mới (G-01, G-02) chỉ là nhất quán phiên bản/diễn đạt, không chặn.

```sdlc-review
target: T-S2-01
result: PASS
critical_open: 0
major_open: 0
minor_open: 2
reviewer: doc-reviewer
```
