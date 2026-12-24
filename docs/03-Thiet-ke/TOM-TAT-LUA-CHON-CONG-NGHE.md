# Tóm tắt lựa chọn công nghệ EDMS

Dự thảo 24/12/2026. **Chưa được phê duyệt**, chờ Kiến trúc sư và ATTT. Chi tiết, điểm số ở `adr/ADR-001` đến `ADR-013`.

**Kết luận:** đề xuất viết phần máy chủ bằng Go và che mã, thay cho Java trong thuyết minh. Lý do chính: phần mềm cài trên máy khách hàng, mà bản Java thông thường dịch ngược được gần như nguyên mã nguồn.

## 1. Mười ba lựa chọn

| # | Thành phần | Đề xuất | Vì sao |
|---|---|---|---|
| 1 | Kiến trúc | Một ứng dụng chia module; bộ chuyển đổi CAD/3D nối qua module tích hợp | Đủ cho 100 phiên đồng thời, dễ vận hành hơn 6 dịch vụ rời |
| 2 | Ngôn ngữ máy chủ | Go 1.27, che mã bằng garble `-literals` (không `-tiny`) | Đạt yêu cầu bảo vệ mã trong bản thử; gọn, khởi động nhanh. **Chủ đầu tư (Ban KHDN) đã chọn hướng Go + biên dịch + che mã** (thẻ quyết định 24/12/2026) |
| 3 | Giao diện web | React 19.3 + Ant Design 6.7 + **AG Grid Community 37.0 (DataGrid)** + pdf.js | Khớp thuyết minh, hợp với trình xem và bình luận; **lưới lọc/tra cứu ngay trên lưới** (yêu cầu mới của khách hàng), miễn phí (MIT). Phong cách bám mẫu khdn-vinaphone.vn |
| 4 | Cơ sở dữ liệu | PostgreSQL 17 | Miễn phí, hỗ trợ dài hơn bản 16 |
| 5 | Bộ nhớ đệm | Không dùng máy chủ riêng | Quy mô nhỏ; thêm Valkey 8 khi tải tăng |
| 6 | Kho tệp | SeaweedFS | Giấy phép mở; MinIO AIStor Free không đúng danh mục của đơn vị |
| 7 | Tìm kiếm | Có sẵn trong PostgreSQL | Lọc đúng quyền ngay khi tìm, không thêm máy chủ |
| 8 | Hàng đợi | Bảng tác vụ trong PostgreSQL | Không mất việc khi phát hành hồ sơ |
| 9 | Đăng nhập | AD qua LDAPS; đối tác dùng mật khẩu và OTP | Khớp thuyết minh; vẫn phải nhập mật khẩu tại EDMS |
| 10 | Báo cáo | Dựng trong EDMS, mẫu Word/Excel | Người dùng tự sửa mẫu, không thêm hệ thống |
| 11 | Giám sát | Prometheus, Grafana, Loki | Khớp thuyết minh và danh mục |
| 12 | Đóng gói | Docker, Docker Compose, gói có chữ ký | Dễ cài, dễ quay lui trên hai máy chủ |
| 13 | Điện thoại | Web App thêm được vào màn hình chính (PWA) | Một phần mềm cho mọi thiết bị |

## 2. Mức bảo vệ mã nguồn (Kết quả tìm chuỗi)

Bảng dưới là **kết quả tìm chuỗi** trên tệp nằm yên, không phải đánh giá dịch ngược toàn diện.

| Phương án | Khách hàng lấy được gì | Kết luận | Điểm |
|---|---|---|---|
| Java thông thường (thuyết minh) | Gần như nguyên mã nguồn (đã thử) | Loại | Không chấm |
| Java JAR + che tên | Luồng xử lý, tên đã đổi (chưa thử) | Loại | 3,85 |
| Java biên dịch mã máy, bản miễn phí | Không còn mã dịch ngược về Java; còn thấy tên (`PocController` 31 lần), câu SQL. Bản thử lỗi khi tạo Excel | Dự phòng, cần thử bản Oracle | 2,85 |
| .NET 10 mã máy | Chưa thử, đánh giá theo tài liệu | Không chọn | 3,25 |
| **Go + garble `-literals`** | Mã máy; **không** thấy tên hàm nghiệp vụ, thông báo tiếng Việt, câu SQL; **vẫn còn** tên trường JSON/cột CSDL (cần cho giao tiếp) | **Đề xuất** | **3,90** |

- Không cách nào chặn tuyệt đối. Người có tay nghề và thời gian vẫn phân tích được mã máy; người có root đọc được bộ nhớ tiến trình khi chạy.
- **Che mã không làm mất tên trường JSON của API và tên cột CSDL** (chúng cần cho giao tiếp, và khách hàng đọc được qua lược đồ/OpenAPI). Đây là mức lộ chấp nhận được nhưng **chủ dự án cần chấp nhận bằng văn bản**. Khuyến nghị bỏ thẻ `db:`, đọc cột theo vị trí, tách kiểu API khỏi kiểu nghiệp vụ (ADR-002, chi tiết SD-01).
- Che mã là **rào cản đọc hiểu, không phải mã hoá**.
- Mã giao diện web luôn tải về trình duyệt. Vì vậy quy tắc nghiệp vụ và phân quyền đặt ở máy chủ; giao diện được rút gọn, không kèm source map.
- Cần thêm hợp đồng cấm dịch ngược, gói cài có chữ ký, danh sách thư viện và giấy phép (SBOM từ `go.mod` + `govulncheck`, cổng chặn nếu SBOM có 0 thư viện Go — ADR-012).
- Toàn vẹn hồ sơ pháp lý trước quản trị viên khách hàng: chuỗi băm móc xích + ký số + anchor ngoài (ADR-004/006/012).

## 3. Việc phải xong trước khi duyệt

1. Xác nhận đội có người biết Go. Đây là điểm yếu lớn nhất: Văn phòng điện tử dùng Java, năng lực Go chưa khảo sát.
2. **Ba ngoại lệ ngoài danh mục chuẩn cần Kiến trúc sư/ATTT chấp thuận (F-08 doc):**
   - **Go** làm ngôn ngữ máy chủ (ADR-002) — ngoài danh mục ngôn ngữ; thử dịch ngược bằng công cụ chuyên dụng (Ghidra/IDA).
   - **Hàng đợi trên PostgreSQL** (ADR-008) — ngoài danh mục hàng đợi tham chiếu (RabbitMQ/Kafka/NATS).
   - **LDAPS tự viết phần đăng nhập/OTP** (ADR-009) — ngoài hai phương án SSO tham chiếu (Keycloak, SSO khách hàng).
3. Thử trên Go: **đã đạt vòng 2** kho tệp 2 GB (S3), đóng dấu PDF (pdfcpu), bình luận tức thời SSE 100 phiên; **còn lại** đăng nhập AD (LDAPS), E-LIB (Graph), mẫu Word (DOCX) phải thử trước G2.
4. T&T cho biết có cần đăng nhập một lần thật sự không. Nếu có, hoặc nếu không làm được đầy đủ 2FA/OTP/phiên theo ADR-009, dùng Keycloak.
5. Pháp chế xác nhận giấy phép và điều khoản hợp đồng; đối chiếu **Luật Giao dịch điện tử 20/2023/QH15** về giá trị chứng cứ của hồ sơ, nhật ký.

## 4. Chỗ thuyết minh cần sửa

| Mục HS-01 | Đang ghi | Sửa thành |
|---|---|---|
| 1.4.1; Hình ở 1.4.1 | Microservices 6 dịch vụ; dùng chung nền tảng Văn phòng điện tử | Một ứng dụng chia module; nền tảng riêng, vẫn chung React, PostgreSQL |
| 1.4.1, bảng mô hình phân lớp (Hình image4) | Controller, Service, Repository, Entity; hình có Redis, MinIO | **Bốn lớp** của ADR-001 (presentation, application, domain, infrastructure); hình **bỏ Redis, MinIO** |
| 1.4.1, bảng bảo mật | BouncyCastle, Spring Security, OAuth2 liên kết | **Thư viện Go tương ứng** (phiên ở máy chủ, go-ldap, mã hoá chuẩn Go) |
| 1.4.1, 1.4.2, 1.4.4, 2.5.4, 2.5.5 (a), 2.6.2 | Java 17, Spring Boot 2.7.4 và thư viện Java (Hibernate, Graph SDK, PDFBox, POI, Jasypt), OpenJDK | Go 1.27 và thư viện tương ứng (pgx, go-ldap, excelize, pdfcpu); **bỏ OpenJDK** |
| 1.4.1; hình luồng xử lý | JWT, RSA | Phiên lưu ở máy chủ, cookie bảo mật `__Host-`, chống CSRF |
| 1.4.1 | React 18.3 | React 19; **AG Grid Community 37 (DataGrid lọc/tra cứu trong lưới)** |
| 1.4.1, 1.4.2, 1.4.4 (Hình 3), 1.4.5, 1.4.6, 2.5.1, 2.5.2, 2.5.4, 2.6.2 | Redis, Sentinel; cổng 6379, 26379, 9121 | Bỏ; dùng PostgreSQL + Valkey khi vượt ngưỡng. Kênh tức thời **SSE + LISTEN/NOTIFY** |
| 2.5.1 và Hình 16 | CONV-01 lấy việc từ hàng đợi, ghi thẳng OBJ-01; nhãn ODA SDK | CONV-01 **lấy việc qua API nội bộ, dùng URL ký** (không nối hàng đợi/OBJ trực tiếp) |
| 2.5.2 dòng 4 | CONV-01 → DB-01/02, cổng 5432 | **Bỏ luồng CONV-01 → DB** (ADR-001 không cho CONV-01 giữ mật khẩu CSDL) — F-13 bảo mật |
| 2.5.2 dòng 6 | CONV-01 → APP, cổng 6379 | Đổi thành **HTTPS tới API nội bộ** |
| 2.5.2, thêm dòng | Chưa có | **Kho siêu dữ liệu:** OBJ-01 → DB cổng 5432; **etcd/Patroni** giữa DB-01/02 và nút bầu chọn thứ ba |
| 1.4.1, 1.4.2, 1.4.5, 1.4.6, 2.5.1, 2.5.2, 2.6.2, 2.9 | MinIO AIStor Free, erasure coding | SeaweedFS trên RAID6/RAIDZ2; đổi cổng 9000; bảo vệ cổng S3 (TLS/mTLS/JWT, ADR-006) |
| 1.4.2, 1.4.5, 2.6.2 | PostgreSQL 16; Patroni trên hai máy | PostgreSQL 17; **thêm nút bầu chọn thứ ba** |
| 2.5.4, 2.6.2 (BAK-01, cấu hình DB) | Sentinel thứ ba; cấu hình DB 8 vCPU/16 GB/500 GB | **Nút bầu chọn** thay Sentinel; cấu hình DB **tính lại sau khi cộng tải** (F-05) và dung lượng nhật ký 10 năm |
| 1.4.4.1, 1.4.4.4, 2.6.2 (c), Hình 3 | Chỉ quyền ứng dụng Sites.Selected | Thêm **quyền uỷ quyền của người dùng** nếu giữ tìm E-LIB theo quyền cá nhân (OIDC/PKCE) |
| 1.4.4.3 | Tìm E-LIB bằng quyền của người dùng | Bổ sung đăng nhập Microsoft 365 (OIDC) ở đợt 3 |
| 1.4.5 | RTO kho tệp 8 giờ; mở rộng bằng MinIO 4 node | **Tách RTO** "máy hỏng, đĩa còn" (≈8 giờ) và "mất toàn kho" (≈35 giờ @ 1 Gbps, F-04); mở rộng bằng **SeaweedFS nhiều máy** |
| 1.4.2 | Responsive, không cài ứng dụng | Thích ứng điện thoại, PWA; "không cần cài từ kho; có thể thêm vào màn hình chính" |
| 1.4.2, 1.4.6, 2.5.4, 2.5.5 (c), 2.6.2, 2.9 | Bộ ODA có bản quyền là thành phần giải pháp | EDMS chỉ có module tích hợp; **bỏ OpenJDK khỏi so sánh HĐH; ODA mua riêng**, bên mua chưa chốt |
| 2.7 | Kế hoạch, thời gian phát triển | **Ước lượng lại** sau khi đổi nền tảng sang Go (F-16); liên kết RR-01, CH-12 |
| Giao diện (mới) | Chưa có | Phong cách bám **mẫu khdn-vinaphone.vn**; chi tiết chốt S1/S2 khi có ảnh chụp từ khách hàng |
| 2.8 | Giao "tài liệu thiết kế" | Nói rõ mức chi tiết; không giao mã nguồn |
| 2.8 hoặc hợp đồng | Chưa có | Cấm dịch ngược; danh sách giấy phép; gói có chữ ký; quyền kiểm thử ATTT, thời hạn vá, trách nhiệm root, gửi mã bên thứ ba giữ hộ (F-11 bảo mật) |
