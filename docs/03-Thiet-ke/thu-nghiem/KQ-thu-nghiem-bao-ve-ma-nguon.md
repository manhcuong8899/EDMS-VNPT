# Kết quả thử nghiệm đóng gói và bảo vệ mã nguồn (vòng 1)

Ngày thử: 24/12/2026. Máy thử: Linux x86_64, 4 nhân, 15 GB RAM. Mã thử nghiệm và lệnh đo ở thư mục `ma-nguon/`. Thử nghiệm bổ sung (vòng 2) ở `KQ-thu-nghiem-bo-sung.md`.

Các bản cùng làm 4 việc: đọc bảng tham số từ PostgreSQL 16, kiểm tra một quy tắc phê duyệt, tạo PDF có chữ tiếng Việt, tạo và đọc lại tệp Excel. Riêng bản Java có thêm khung bảo mật, nhật ký vào CSDL và Flyway. Bản Go không đọc lại PDF bằng thư viện Go; chữ trong PDF được kiểm tra bằng `pdftotext`.

**Lưu ý về hai ứng dụng thử không tương đương (khắc phục F-02 vòng 1):** bản Java có thêm Spring Security, nhật ký vào CSDL và Flyway; bản Go không có các phần này. Vì vậy số đo khởi động, bộ nhớ, kích thước tệp **không** so sánh ngang hàng tuyệt đối, chỉ cho thấy khác biệt bậc độ lớn. Chúng không được dùng làm căn cứ xếp hạng chính trong ADR-002.

**SHA-256 (8 ký tự đầu) của các tệp chạy đã đo** (khắc phục F-14): `go-garble` = `c889d720`, `go-thuong` = `95298846`, `edms` (Java mã máy) = `b09f9244`. Nhật ký chạy, `go.mod`, `go.sum` và lệnh dựng lưu ở `ma-nguon/poc-go2/` (vòng 2); mã Java ở `ma-nguon/PocController.java.txt`.

## 1. Mức lộ mã nguồn

| Bản đóng gói | Cách kiểm tra | Kết quả |
|---|---|---|
| Java (chạy thực GraalVM CE 25.0.2) + Spring Boot 4.2.1, tệp JAR thường | Dịch ngược bằng Vineflower 1.11.1 (miễn phí) | Lấy lại gần như nguyên mã nguồn: tên lớp, tên hàm, điều kiện `if`, câu SQL, thông báo tiếng Việt |
| Java biên dịch mã máy (GraalVM CE 25.0.2, cùng ứng dụng) | Tìm chuỗi trong tệp chạy (`tim.py` trên tệp `edms`, SHA-256 `b09f9244…`) | Không còn bytecode để dịch ngược về Java. Vẫn thấy tên lớp (`PocController` **31 lần**, `vn.vnpt.edms` 60 lần), câu SQL, thông báo |
| Go 1.27.5 build thường, bỏ ký hiệu gỡ lỗi | Tìm chuỗi trong tệp chạy | Mã máy, nhưng còn tên hàm (`kiemTraPheDuyet`), thông báo |
| Go 1.27.5 + garble (`-literals -tiny`) | Tìm chuỗi trong tệp chạy | Mã máy; không tìm thấy tên hàm, tên gói, thông báo tiếng Việt trong các chuỗi đã tìm |

Tìm chuỗi không phải là đánh giá xâm nhập. Chưa thử dịch ngược mã máy bằng Ghidra hoặc IDA. Người có tay nghề và thời gian vẫn phân tích được mã máy, và tài liệu garble cho biết chuỗi đã che có thể khôi phục. Tài liệu Oracle nêu che tên nâng cao cho Native Image không có trong bản Community.

## 2. Độ ổn định của bản đóng gói

| Bản | Kết quả chạy |
|---|---|
| Java JAR | Đạt 4/4 việc |
| Java mã máy, cấu hình mặc định | Tạo PDF làm **cả tiến trình dừng** (thiếu khai báo AWT, lỗi JNI). Đạt đọc tham số |
| Java mã máy, có khai báo do công cụ dò tự sinh | Đạt PDF, phê duyệt, tham số. Tạo Excel **vẫn lỗi 500** dù đã chạy qua chức năng này khi dò |
| Go + garble | Đạt 4/4 việc ngay lần đầu |

Cấu hình điều kiện của Spring (ví dụ chọn loại kho tệp) bị cố định lúc biên dịch với bản Java mã máy: đổi biến môi trường khi chạy không có tác dụng.

## 3. Số đo vận hành

| Chỉ số | Java JAR | Java mã máy | Go + garble |
|---|---|---|---|
| Thời gian khởi động | 4.774 ms | 337–485 ms | 39 ms |
| Bộ nhớ sau khi đo tải | 386 MB | 239 MB | 53 MB |
| Thời gian biên dịch | khoảng 11 giây | khoảng 4 phút, đỉnh 6,2 GB RAM | dưới 2 phút |
| Kích thước tệp chạy | 73 MB, cần thêm JRE | 146 MB cùng nhiều thư viện `.so` | 46 MB, một tệp |

Thông lượng đọc tham số (20 luồng): Java JAR 1.621, Java mã máy 2.162, Go 1.474 yêu cầu/giây; p95 18–28 ms. Công cụ phát tải viết bằng Python là điểm nghẽn nên không dùng số này để xếp hạng.

## 4. Giới hạn

- Chưa thử .NET 10 Native AOT; đánh giá .NET dựa trên tài liệu.
- Ứng dụng thử nhỏ hơn EDMS nhiều; kích thước, thời gian biên dịch sẽ tăng.
- Chưa thử LDAP, Microsoft Graph, S3 trên bản Go.
