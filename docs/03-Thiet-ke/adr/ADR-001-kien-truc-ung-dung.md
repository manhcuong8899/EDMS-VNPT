# ADR-001: Lựa chọn kiến trúc ứng dụng

- **Thành phần:** Kiến trúc ứng dụng
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Modular Monolith theo **Clean Architecture module hoá**, kết hợp **Interface (cổng), Repository Pattern và Dependency Injection (DI)**; một tệp chạy với hai chế độ `serve` và `worker`; bộ chuyển đổi CAD/3D là dịch vụ ngoài, nối qua module tích hợp
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-01 mục 1.4.1 nêu kiến trúc Microservices gồm 6 nhóm dịch vụ. Quy mô thật nhỏ: 300 tài khoản, 100 phiên đồng thời, 2 máy chủ ứng dụng (HS-01 mục 2.6).
HS-02 có 10 phân hệ, 76 nhóm chức năng. Trình, duyệt, phát hành và nhật ký dùng chung dữ liệu, cần nằm trong cùng một giao dịch.
Tiêu chuẩn của đơn vị mặc định dùng Modular Monolith (PM-01, RB-03, CH-05).

## Phương án

### Phương án 1: Modular Monolith

- Mỗi phân hệ là một module có bốn lớp: presentation, application, domain, infrastructure.
- `serve` phục vụ API; `worker` chạy tác vụ nền trong tiến trình riêng. Đợt phát hành lớn không chiếm tài nguyên của luồng tra cứu.
- Module gọi nhau qua giao diện công khai hoặc sự kiện, không đọc bảng của nhau.

### Phương án 2: Microservices 6 nhóm dịch vụ (theo HS-01)

- Mở rộng và phát hành từng dịch vụ độc lập.
- Phải xử lý giao dịch phân tán, phiên bản API nội bộ, theo dõi lỗi qua nhiều dịch vụ.
- Có nhiều gói chạy phải che mã, ký và cập nhật hơn.

### Phương án 3: Monolith phân tầng, không chia module

- Làm nhanh nhất lúc đầu.
- Với 76 nhóm chức năng, ranh giới nghiệp vụ dễ bị phá, khó bảo trì và khó tách sau này.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 4 | 3 | PA1, PA2 đều đáp ứng; PA3 khó giữ ranh giới dữ liệu nội bộ, đối tác |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 5 | 3 | PA2 mở rộng từng phần; PA1 thêm máy chủ ứng dụng |
| 3. Bảo mật & tuân thủ (15%) | 4 | 3 | 3 | PA2 thêm nhiều kết nối nội bộ phải bảo vệ |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 5 | Không khác biệt |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 4 | 5 | PA2 cần thêm công cụ điều phối |
| 6. Năng lực đội ngũ (10%) | 3 | 2 | 4 | PA2 đòi hỏi kỹ năng vận hành phân tán |
| 7. Chi phí sở hữu (TCO) (10%) | 4 | 2 | 4 | PA2 nhiều gói, nhiều giám sát |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 2 | 5 | Ít tiến trình thì dễ vận hành |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 3 | 2 | Mặc định của tiêu chuẩn là PA1 |
| **Tổng điểm** | **4,20** | **3,55** | **3,65** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Nhu cầu mở rộng độc lập chưa được chứng minh nên chưa đủ lý do dùng microservices.

## Hệ quả

- Cấu trúc: mỗi phân hệ là `src/modules/<phân hệ>/internal/{presentation,application,domain,infrastructure}` kèm một gói API công khai `src/modules/<phân hệ>/<tên>` (chỉ chứa giao diện, kiểu dùng chung); ngoài ra `src/platform`, `src/shared`, `src/bootstrap`.
- **Đặt bốn lớp trong `internal/` (khắc phục F-13):** chỉ khi bốn lớp nằm dưới `internal/` thì trình biên dịch Go mới chặn module khác import thẳng chi tiết nội bộ; module ngoài chỉ gọi được gói API công khai. Bổ sung kiểm thử kiến trúc bằng `go list` hoặc go-arch-lint, vì danh mục công cụ chuẩn chưa có công cụ cho Go.
- **Module chuyển đổi CAD/3D (yêu cầu c):**
  - Phần mềm chỉ định nghĩa giao diện `BoChuyenDoi`: khai báo định dạng, gửi việc, nhận kết quả, báo lỗi, chuyển đổi lại.
  - Máy chủ CONV-01 lấy việc qua API nội bộ có xác thực và nhận URL ký có thời hạn. CONV-01 **không giữ mật khẩu CSDL**, không mở kết nối 5432 (khắc phục F-13 bảo mật; cập nhật HS-01 mục 2.5.2 dòng 4).
  - **Phạm vi chuyển đổi (khắc phục F-12):** phần chuyển tệp **mở** (LibreOffice cho tệp văn phòng, IfcOpenShell/IFC, Poppler, Tesseract) là **việc của EDMS**, chạy trong tác vụ nền/container riêng do EDMS giao qua hàng đợi nội bộ (ADR-008); **không** đặt ở CONV-01. Chỉ bộ chuyển đổi CAD/BIM **độc quyền** (DWG, RVT qua ODA SDK) mới là **bộ ngoài** đặt ở CONV-01, nhận việc qua API và URL ký.
  - Kiểm thử bằng bộ chuyển đổi giả lập và IfcOpenShell cho IFC. Bộ có bản quyền được gắn vào sau; giá, bên mua chưa chốt (CH-09).
- **Bình luận trực tiếp (yêu cầu d):**
  - Là module riêng, lưu tách khỏi tệp gốc, gắn với phiên bản tài liệu.
  - Lọc phạm vi nhìn thấy ở máy chủ trước khi gửi tới trình duyệt, kể cả kênh cập nhật tức thời.
  - **Kênh đẩy đã chọn: SSE một chiều (máy chủ → trình duyệt) + PostgreSQL `LISTEN/NOTIFY`**; thao tác người dùng đi qua REST. Quyết định và số đo ở ADR-005 (đã thử 100 phiên, 5000 lượt, p95 ≈ 1 ms — khắc phục F-06 doc).
- **Nguyên tắc kiến trúc bắt buộc (yêu cầu của chủ đầu tư 24/12/2026) — làm nền tảng dùng lại cho các hệ thống lớn:**
  - **Clean Architecture:** phụ thuộc hướng vào trong (presentation → application → domain; infrastructure phụ thuộc vào domain qua giao diện). Lớp `domain` không nhập thư viện hạ tầng (CSDL, HTTP, SeaweedFS).
  - **Interface (cổng):** mỗi ranh giới ra ngoài (CSDL, kho tệp, hàng đợi, LDAP, Graph, bộ chuyển đổi) được khai báo bằng một giao diện Go đặt ở lớp `application`/`domain`; lớp `infrastructure` hiện thực giao diện đó. Module gọi nhau chỉ qua giao diện của gói API công khai.
  - **Repository Pattern:** truy cập dữ liệu nghiệp vụ đi qua giao diện repository (ví dụ `HoSoRepository`), giấu chi tiết SQL/pgx; lớp application chỉ làm việc với repository, không viết SQL trực tiếp. Thuận cho thay thế và kiểm thử bằng bản giả lập (mock/fake).
  - **Dependency Injection (DI):** hiện thực cụ thể được "tiêm" vào qua hàm khởi tạo (constructor injection) tại `src/bootstrap`; không dùng biến toàn cục, không `init()` ẩn phụ thuộc. Dùng wire/fx hoặc lắp tay tường minh — chốt ở DEV-01.
  - Ràng buộc này áp cho cả phân tích công nghệ, thiết kế (SD-01/02), **tiêu chuẩn lập trình DEV-01** và mã Go; kiểm thử kiến trúc (go-arch-lint) phải kiểm chiều phụ thuộc và việc truy cập dữ liệu chỉ qua repository.
- Lỗi nặng ở một module có thể ảnh hưởng cả tiến trình. Giảm thiểu: tách `worker`, chạy hai máy, giới hạn tài nguyên.
- Xem lại quyết định khi một phân hệ cần chu kỳ phát hành riêng, hoặc tải vượt khả năng thêm máy chủ ứng dụng.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.1, 1.4.6, 1.4.7, 2.5, 2.6; HS-02; PM-01 mục 7.3, 7.4.
- Giấy phép IfcOpenShell (LGPL) và công cụ go-arch-lint: cần kiểm tra lại.
