# Báo cáo xem xét T-S2-01 – 13 ADR lựa chọn công nghệ và bản tóm tắt

- **Phạm vi:** `adr/ADR-001` đến `ADR-013`, `TOM-TAT-LUA-CHON-CONG-NGHE.md`, `thu-nghiem/` (kết quả, mã, lệnh đo). Bản dự thảo S2 ngày 24/12/2026.
- **Chuẩn đối chiếu:** ISO/IEC/IEEE 42010; `lua-chon-cong-nghe.md`, `kien-truc-ma-nguon.md`, `web-app-di-dong.md`; HS-01, HS-02, HS-03, PM-01.
- **Người xem xét:** doc-reviewer · Thời điểm: 24/12/2026
- **Phương pháp:**
  - Đọc toàn văn; tính lại điểm bằng script; đếm lại HS-02; tra các mục và hình liên quan của HS-01.
  - Quét lại các tệp chạy còn trên máy thử; dựng thêm một bản Go chỉ dùng `-literals` trong thư mục tạm.
  - Đọc README của garble và SeaweedFS.
- **Giới hạn:**
  - Không chạy `./sdlc check-doc`, `./sdlc trace`: bộ ADR nằm ngoài kho dự án có công cụ.
  - Không truy cập được endoflife.date nên chưa kiểm chứng các mốc hết hỗ trợ.
  - Chưa dịch ngược mã máy bằng Ghidra hoặc IDA.

Trạng thái "Đề xuất – chờ phê duyệt" là đúng, không tính là lỗi.

## Kết quả theo danh mục xem xét

| # | Hạng mục | Kết luận | Ghi chú |
|---|---|---|---|
| 1 | Đủ 13 thành phần, từ 2 phương án | Đạt | Mỗi ADR có 3–4 phương án |
| 2 | 9 tiêu chí, đúng trọng số, đúng tổng điểm | Đạt | 13/13 ADR, 41 tổng điểm khớp phép tính lại |
| 3 | Điểm có lý giải, công bằng | Không đạt | F-01, F-10 |
| 4 | Số đo có nguồn, khớp tệp thử nghiệm | Không đạt | F-02 |
| 5 | Tuyên bố bảo vệ mã nguồn đúng mức | Không đạt | F-03. Phần còn lại thận trọng, có nêu không chặn được tuyệt đối |
| 6 | Nhất quán với năng lực, HA, RPO/RTO của HS-01 | Không đạt | F-04, F-05 |
| 7 | Bình luận trực tiếp | Không đạt | F-06 |
| 8 | Module tích hợp bộ chuyển đổi CAD/3D | Đạt | Có giao diện, cách nhận việc, bộ giả lập; còn F-12 |
| 9 | ADR Frontend, Web App di động | Không đạt | F-07. Phần PWA, thích ứng điện thoại đạt |
| 10 | Tuân thủ danh mục, nêu ngoại lệ | Không đạt | F-08 |
| 11 | Danh sách chỗ sửa thuyết minh | Không đạt | F-09 |

## Phát hiện

| Mã | Mức | Vị trí | Mô tả | Khuyến nghị | Trạng thái |
|---|---|---|---|---|---|
| F-01 | Major | ADR-002, "Điều kiện loại trừ (b)", bảng điểm, "Độ nhạy" | Tiêu chí áp dụng không đều giữa Go, Java mã máy và .NET (chi tiết ở mục dưới) | Định nghĩa lại (b) có mức đo được; thử .NET cùng 4 việc; phân tích độ nhạy hai chiều | Mở |
| F-02 | Major | `KQ-thu-nghiem`, mục 1–3; ADR-002, dòng 2 bảng điểm; ADR-010, "Kết luận" | Bằng chứng không lặp lại được và có số liệu không khớp (chi tiết ở mục dưới) | Lưu nhật ký gốc, `go.mod`, lệnh dựng; sửa số liệu; ghi rõ hai ứng dụng thử không tương đương | Mở |
| F-03 | Major | ADR-002, "Mức bảo vệ đã kiểm chứng", "Phần garble không che hết"; TOM-TAT mục 2 | Bản đã che vẫn lộ tên trường dữ liệu và khoá JSON; tài liệu không nêu. Cấu hình đề xuất khác cấu hình đã thử, TOM-TAT cũng không nêu | Bổ sung loại lộ này; đo lại đúng cấu hình đề xuất; đổi tên bảng thành "Kết quả tìm chuỗi" | Mở |
| F-04 | Major | ADR-006, Hệ quả: "RTO 8 giờ như HS-01" | Không khả thi khi mất toàn bộ kho. Mạng nội bộ 1 Gbps (HS-01 mục 1.4.2) chép 14 TB mất khoảng 35 giờ; trong 8 giờ chỉ được khoảng 3,2 TB. HS-01 đã có mâu thuẫn này, ADR nhắc lại mà không nêu | Nêu mâu thuẫn; tách RTO "máy hỏng, đĩa còn" và "mất dữ liệu"; chọn kho dự phòng, mạng 10 Gbps hoặc đổi cam kết; đưa vào danh sách sửa | Mở |
| F-05 | Major | ADR-004, 005, 006, 007, 008, 009 | Sáu ADR cùng dồn việc vào PostgreSQL: nghiệp vụ, nhật ký 10 năm, toàn văn theo trang, phiên, hàng đợi, NOTIFY, siêu dữ liệu SeaweedFS. Mỗi ADR đánh giá riêng; không ADR nào cộng tải hoặc xét lại cấu hình DB 8 vCPU, 16 GB, 500 GB. Bối cảnh ADR-004 còn thiếu siêu dữ liệu SeaweedFS | Thêm ước lượng tổng về kết nối, ghi, dung lượng 3 và 10 năm vào ADR-004; thử tải gộp 100 phiên; xét lại HS-01 mục 2.6.2 | Mở |
| F-06 | Major | ADR-001, 003, 005 (yêu cầu bình luận trực tiếp) | Chưa ADR nào chọn kênh đẩy tới trình duyệt (SSE, WebSocket hay hỏi định kỳ). Chưa có cách hiển thị "ai đang xem" (HS-01 mục 1.4.7), cách đi qua RP-01/WAF, nối lại khi đổi máy. ADR-005 vẫn ghi "Đều đáp ứng" dù chưa có số đo | Thêm quyết định kênh, có so sánh; xử lý hiện diện, nối lại, đọc bù; thử 100 phiên qua Nginx và khi tắt một máy | Mở |
| F-07 | Major | ADR-003, "Đánh giá" | Thiếu tiêu chí kỹ thuật bắt buộc trong bảng chấm theo quy tắc 3 của chuẩn: WCAG 2.1 AA, tuỳ biến giao diện, TypeScript và kích thước gói, chu kỳ hỗ trợ; vi-VN chỉ nêu cho PA1. Chưa ghi phiên bản Ant Design | Thêm bảng tiêu chí kỹ thuật cho cả ba tổ hợp, có nguồn; ghi phiên bản; đo gói ban đầu so với 200 KB | Mở |
| F-08 | Major | ADR-009; TOM-TAT mục 3 | LDAPS tự viết nằm ngoài hai phương án tham chiếu của SSO (Keycloak, SSO khách hàng) nhưng ADR-009 không ghi là ngoại lệ. TOM-TAT chỉ xin ATTT ý kiến về Go, bỏ sót hàng đợi PostgreSQL (ADR-008) và LDAPS | Ghi ngoại lệ trong ADR-009; TOM-TAT mục 3 liệt kê đủ ba ngoại lệ | Mở |
| F-09 | Major | TOM-TAT mục 4 | Danh sách sửa thuyết minh thiếu nhiều chỗ (chi tiết ở mục dưới) | Bổ sung theo bảng dưới | Mở |
| F-10 | Minor | ADR-005, 006, 008, 009 | Khoảng cách chỉ 0,05–0,10 điểm. Một mức điểm ở một tiêu chí 10% đủ đổi hoặc cân bằng thứ hạng. ADR có nêu khoảng cách nhỏ nhưng thiếu phân tích độ nhạy | Thêm một dòng độ nhạy cho mỗi ADR | Mở |
| F-11 | Minor | ADR-004, 011 | BAK-01 (4 vCPU, 8 GB) kiêm sao lưu, giám sát, nút etcd thứ ba. ADR-011 cảnh báo thiếu RAM nhưng không tính etcd | Tính chung tài nguyên hoặc đặt nút bầu chọn ở máy khác | Mở |
| F-12 | Minor | ADR-001, 007, 010 | Chưa rõ LibreOffice chạy ở CONV-01 (theo HS-01) hay APP-01/02, và chuyển tệp văn phòng có thuộc EDMS không | Ghi rõ: phần mở (LibreOffice, IFC) do EDMS giao; chỉ CAD/BIM độc quyền là bộ ngoài | Mở |
| F-13 | Minor | ADR-001, "Hệ quả" | Dùng `internal/` để chặn import chéo nhưng cấu trúc thư mục không có `internal/`, nên trình biên dịch không chặn | Đổi thành `src/modules/<phân hệ>/internal/{…}` và gói API công khai | Mở |
| F-14 | Minor | ADR-006, "Hệ quả" | Quét ClamAV cho tệp tới 2 GB chưa nằm trong việc phải thử. ClamAV có giới hạn kích thước tệp; tệp vượt mức có thể bị bỏ qua | Kiểm tra giới hạn, thử tệp 2 GB; quy định cách xử lý tệp không quét được | Mở |
| F-15 | Minor | ADR-003, tiêu chí 1 và 7 | "PA1 nhiều thư viện ghép với trình xem" không có nguồn và trái câu "phải tự xây với mọi phương án". "PA1 không phải đổi thuyết minh" sai vì React 18.3 đổi thành 19. Không làm đổi thứ hạng | Nêu thư viện cụ thể hoặc cho điểm bằng nhau; sửa câu căn cứ | Mở |
| F-16 | Minor | ADR-002; TOM-TAT | Không nêu ảnh hưởng của việc viết lại bằng Go tới thời gian, giá, đào tạo, dù đây là lựa chọn trái nền tảng dùng chung của HS-01 | Thêm ước lượng sơ bộ hoặc điều kiện ước lượng lại; liên kết RR-01, CH-12 | Mở |

### Chi tiết F-01: tiêu chí áp dụng không đều

- Theo câu chữ của điều kiện (b), gói giao không chứa mã nguồn, bytecode hoặc IL. Java mã máy và bản Go **không** che đều thoả. ADR vẫn xếp Java mã máy là "đạt một phần" vì còn thấy tên và chuỗi, tức là dùng một tiêu chí chưa viết ra.
- .NET bị trừ vì "chưa thử". Go được 4 điểm tiêu chí 1 dù LDAPS, Graph, S3, DOCX, đóng dấu PDF có sẵn cũng chưa thử.
- Độ nhạy chỉ hạ điểm của Go. Nếu .NET thử đạt và lên 4 ở tiêu chí 1, 3, 5 thì được 3,70, bằng Go khi tiêu chí 1 của Go còn 3. Vì vậy kết luận Go hơn .NET chưa chắc.
- .NET 10 là bản LTS, có trong danh mục chuẩn, nên cần được thử trước khi loại.

Phát hiện này không kết luận Go là lựa chọn sai. Nó cho thấy bằng chứng hiện có chưa đủ để loại .NET.

### Chi tiết F-02: bằng chứng thử nghiệm

| Nội dung | Tài liệu ghi | Kết quả kiểm tra |
|---|---|---|
| Bản Java dùng để đo | Java 21 | Nhật ký chạy ghi Java 25.0.2 |
| `PocController` trong tệp mã máy | 14 lần | Tệp hiện còn: 31 lần, chạy đúng `tim.py`; `vn.vnpt.edms` 60 lần là khớp |
| Tên gói không thấy ở bản Go | Đã tìm | `tim.py` không có chuỗi tên gói nào của bản Go. Người xem xét tìm thêm `excelize`, `gopdf`, `jackc`: không thấy, nên kết luận đúng nhưng thiếu bằng chứng |
| Câu SQL ở bản Go | Không nêu | `tim.py` tìm câu SQL chỉ có trong bản Java. Người xem xét tìm đúng câu của bản Go: không thấy |
| Thư viện PDF | ADR-010 chọn pdfcpu, dẫn bản thử Go | Bản thử dùng gopdf; pdfcpu chưa được thử |
| Khởi động, bộ nhớ | Căn cứ chấm Go 5, Java 4 | Bản Java có thêm khung bảo mật, nhật ký, Flyway. Tệp kết quả có nêu, ADR-002 không nhắc |
| Thông lượng | Không dùng để xếp hạng | Go thấp nhất (1.474); ADR-002 nên nói rõ |

Kho tài liệu không có nhật ký chạy, `go.mod`, lệnh biên dịch garble và GraalVM.

### Chi tiết F-03: chuỗi còn thấy trong bản Go đã che

Người xem xét tìm trên bản đã thử (`-literals -tiny`) và bản tự dựng chỉ có `-literals` (garble 0.18.0, Go 1.27.5):

| Chuỗi | `-literals -tiny` | `-literals` |
|---|---|---|
| Tên hàm, thông báo tiếng Việt, câu SQL, đường dẫn API | Không thấy | Không thấy |
| `soYKienMo`, `trangThai`, `ketQua`, `updatedAt`, `group_name` | **Còn thấy** | **Còn thấy** |
| `POC_DB` (tên biến môi trường) | **Còn thấy** | **Còn thấy** |

- Tên trường nằm trong nhãn `json`, `db` của cấu trúc dữ liệu. Với EDMS, chúng cho biết mô hình dữ liệu, không phải mã xử lý. Mức lộ thấp vì khách hàng cũng đọc được lược đồ CSDL và API, nhưng phải nêu.
- Bỏ `-tiny` không làm lộ thêm trong các chuỗi đã tìm. Kết quả này ủng hộ đề xuất của ADR-002, nhưng nhóm soạn cần tự đo và lưu bằng chứng.

### Chi tiết F-09: chỗ thuyết minh còn thiếu trong danh sách sửa

| Mục HS-01 | Đang ghi | Cần sửa |
|---|---|---|
| 1.4.1, bảng mô hình phân lớp và hình image4 | Controller, Service, Repository, Entity | Bốn lớp của ADR-001; hình bỏ Redis, MinIO |
| 1.4.1, bảng bảo mật | BouncyCastle, Spring Security, OAuth2 liên kết | Thư viện Go tương ứng |
| 2.5.1 và Hình 16 | CONV-01 lấy việc từ hàng đợi, ghi thẳng OBJ-01; nhãn ODA SDK | Lấy việc qua API, dùng URL ký |
| 2.5.2 dòng 4 | CONV-01 → DB-01/02, cổng 5432 | Bỏ CONV-01, vì ADR-001 không cho giữ mật khẩu CSDL |
| 2.5.2 dòng 6 | CONV-01 → APP, cổng 6379 | Đổi thành HTTPS tới API nội bộ |
| 2.5.2, thêm dòng | Chưa có | Kho siêu dữ liệu: OBJ-01 → DB 5432; etcd, Patroni giữa DB-01/02 và nút thứ ba |
| 2.5.4, 2.6.2 (BAK-01, DB) | Sentinel thứ ba; cấu hình DB | Nút bầu chọn; cấu hình sau khi tính lại tải (F-05) |
| 2.5.5 mục a, c | OpenJDK; ODA SDK trong so sánh hệ điều hành | Bỏ OpenJDK; ODA là thành phần mua riêng |
| 1.4.4.1, 1.4.4.4, 2.6.2 mục c và Hình 3 | Chỉ quyền ứng dụng Sites.Selected | Thêm quyền uỷ quyền của người dùng nếu giữ tìm E-LIB theo quyền cá nhân |
| 1.4.5 | RTO kho tệp 8 giờ; mở rộng bằng MinIO 4 node | Sửa theo F-04; mở rộng bằng SeaweedFS nhiều máy |
| 2.7 | Kế hoạch, thời gian phát triển | Ước lượng lại sau khi đổi nền tảng (F-16) |

Các dòng đã có trong danh sách trỏ đúng nội dung. Riêng Redis và MinIO ghi gộp "2.5"; nên tách thành 2.5.1, 2.5.2, 2.5.4, 2.5.5.

## Điểm làm tốt

- Tổng điểm đúng; các mã chức năng HS-02 đầy đủ (dạng `I.1.03`) được trích dẫn đều tồn tại; 394 dòng, 10 phân hệ, 76 nhóm, 35 dòng nhập, xuất tệp khớp.
- Đã tự phát hiện lỗi của HS-01: hai máy không đủ cho Patroni, LDAPS không tạo được token E-LIB, cách chịu lỗi ổ đĩa của MinIO không áp dụng cho SeaweedFS.
- Nói rõ không có cách chặn tuyệt đối, mã giao diện luôn xem được, ký gói không ngăn sao chép.
- Có điều kiện dừng và phương án dự phòng cho Go.

## Kết luận

**KHÔNG ĐẠT.** Không có phát hiện Critical; còn 9 Major và 7 Minor. Bộ ADR có hướng hợp lý, nhưng chưa đủ căn cứ để trình phê duyệt, trước hết là lựa chọn Go. Có thể sửa ngay trên tài liệu với F-03, F-04, F-07, F-08, F-09. F-01, F-02, F-05, F-06 cần thử nghiệm bổ sung.

```sdlc-review
target: T-S2-01
result: FAIL
critical_open: 0
major_open: 9
minor_open: 7
reviewer: doc-reviewer
```
