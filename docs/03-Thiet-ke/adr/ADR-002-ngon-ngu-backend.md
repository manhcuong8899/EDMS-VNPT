# ADR-002: Lựa chọn ngôn ngữ backend và cách bảo vệ mã nguồn

- **Thành phần:** Ngôn ngữ backend
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Go 1.27 (BSD-3), biên dịch bằng garble `-literals` (BSD-3, **không** dùng `-tiny`), có điều kiện nêu ở mục "Điều kiện trước khi phê duyệt"
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chủ đầu tư (Ban KHDN) đã chọn hướng **Go + biên dịch + che mã** trên thẻ quyết định ngày 24/12/2026. ADR vẫn ở trạng thái "Đề xuất – chờ phê duyệt"; cổng G2 do người ký phê duyệt sau.

## Bối cảnh

Yêu cầu bắt buộc của chủ dự án: (a) mở rộng được, dễ bảo trì, chạy ổn định; (b) cài trên hạ tầng khách hàng nhưng khách hàng không lấy được mã nguồn.
HS-01 chọn Java 17, Spring Boot 2.7.4 để dùng chung nền tảng với Văn phòng điện tử. Spring Boot 2.7 đã hết hỗ trợ cộng đồng từ 30/6/2023.
Khách hàng là quản trị viên máy chủ nên luôn sao chép được tệp chạy. Không công nghệ nào chặn tuyệt đối việc phân tích; mục tiêu là làm việc này tốn kém và không trả lại mã nguồn đọc được.

**Điều kiện loại trừ (b) — định nghĩa đo được:** gói giao coi là **không đạt (b)** nếu thoả một trong các mức sau khi tìm chuỗi/dịch ngược trên tệp chạy giao cho khách hàng:
1. Còn bytecode hoặc IL dịch ngược được về cấu trúc mã nguồn (tên lớp, thân hàm, điều kiện rẽ nhánh) bằng công cụ miễn phí phổ biến (ví dụ Vineflower, ILSpy).
2. Còn **tên hàm nghiệp vụ** (ví dụ `kiemTraPheDuyet`) hoặc **thông báo nghiệp vụ tiếng Việt** ở dạng chuỗi tĩnh trong tệp chạy.

Các yếu tố sau **không** làm một phương án trượt (b), vì cần cho giao tiếp và đằng nào khách hàng cũng đọc được qua lược đồ CSDL/OpenAPI: tên trường JSON của API, tên cột CSDL, tên phương thức chuẩn thư viện (`ServeHTTP`, `MarshalJSON`). Đây là **mức lộ chấp nhận được**, nhưng phải ghi rõ trong tài liệu (xem mục "Mức bảo vệ đã kiểm chứng").

Áp dụng thước đo trên: Go+garble `-literals` **đạt** (mục 1, 2 đều = 0 — đo lại vòng 2); Java mã máy GraalVM Community **không đạt** (còn tên lớp `PocController`, thông báo); Java JAR **không đạt** (còn bytecode). Phương án không đạt bị loại dù tổng điểm cao.

## Phương án

### Phương án 1: Go 1.27 + garble – đạt điều kiện (b) trong phạm vi đã thử

- Bản thử đạt 4/4 việc. Tìm chuỗi không thấy tên hàm, tên gói, thông báo tiếng Việt trong các chuỗi đã tìm.
- Một tệp 46 MB, khởi động 39 ms, dùng 53 MB bộ nhớ sau khi đo tải.
- Nhược điểm: khác nền tảng Văn phòng điện tử; năng lực đội Go chưa biết; thư viện PDF, trích chữ, DOCX yếu hơn Java; ngoài danh mục ngôn ngữ chuẩn.

### Phương án 2: Java 21 + Spring Boot 4.2 + GraalVM Native Image (bản Community) – đạt một phần

- Không còn bytecode, nhưng vẫn thấy tên lớp, câu SQL, thông báo.
- Bản thử: cấu hình mặc định làm dừng cả tiến trình khi tạo PDF; sau khi khai báo thêm, tạo Excel vẫn lỗi 500.
- Oracle GraalVM có che tên nâng cao mà bản Community không có. Chưa thử; quyền phân phối cho khách hàng phải được Pháp chế xem.

### Phương án 3: Java 21 + Spring Boot 4.2, tệp JAR + công cụ che mã – KHÔNG đạt (b)

- Đủ thư viện nhất, dùng lại kinh nghiệm Java.
- Vẫn giao bytecode. JAR thường đã dịch ngược được gần như nguyên mã. Che mã đổi tên nhưng luồng xử lý vẫn dịch ngược được; Spring dùng reflection nên nhiều tên phải giữ lại. Chưa thử bản đã che.

### Phương án 4: .NET 10 LTS + Native AOT – đạt theo tài liệu, chưa thử

- Không giao IL. Bản LTS hỗ trợ đến 14/11/2028.
- Nhiều thư viện dùng reflection không chạy với AOT; mức hỗ trợ của ASP.NET MVC và EF Core cần kiểm tra lại.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | PA4 | Căn cứ chính |
|---|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 2 | 5 | 3 | PA1 vòng 2 đạt thêm S3 tệp 2 GB, đóng dấu pdfcpu, SSE 100 phiên, lưới; còn LDAPS, Graph, DOCX chưa thử nên chưa cho 5; PA2 lỗi Excel; PA3 4/4 việc; PA4 chưa thử nên để 3 |
| 2. Hiệu năng & khả năng mở rộng (15%) | 5 | 4 | 4 | 4 | Khởi động, bộ nhớ đo được; không xếp hạng theo thông lượng |
| 3. Bảo mật & tuân thủ (15%) | 4 | 3 | 1 | 3 | Mức lộ mã đã thử; PA1 không đạt 5 vì chuỗi khôi phục được |
| 4. Giấy phép & pháp lý (10%) | 4 | 3 | 4 | 4 | PA2 cần bản Oracle nếu muốn che tên |
| 5. Độ trưởng thành & cộng đồng (10%) | 4 | 3 | 5 | 3 | Go ổn định; garble do cộng đồng nhỏ duy trì |
| 6. Năng lực đội ngũ (10%) | 2 | 3 | 4 | 2 | Văn phòng điện tử dùng Java; năng lực Go chưa khảo sát |
| 7. Chi phí sở hữu (TCO) (10%) | 4 | 2 | 4 | 3 | PA2 biên dịch khoảng 4 phút, đỉnh 6,2 GB, phải dò khai báo |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 3 | 3 | 4 | PA1 một tệp, không cần máy ảo Java |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 2 | 3 | 5 | 4 | Go ngoài danh mục chuẩn, cần ý kiến ATTT |
| **Tổng điểm** | **3,90** | **2,85** | **3,85** | **3,25** | Tổng (điểm × trọng số) |

PA3 bị loại vì không đạt (b). Trong các phương án còn lại (PA1, PA2, PA4), PA1 cao nhất.

**Độ nhạy (phân tích hai chiều, trung thực):** kết luận dựa trước hết vào điều kiện (b), không phải khoảng cách điểm.
- *Bất lợi cho Go:* nếu LDAPS/Graph/DOCX thử không đạt và tiêu chí 1 của Go chỉ còn 3, tổng của Go là 3,70 — vẫn cao hơn PA2 (2,85) và PA4 (3,25), và vẫn đạt (b) trong khi PA2 không đạt.
- *Có lợi cho .NET (PA4):* **chưa thử .NET 10 Native AOT.** Nếu thử đạt và PA4 lên 4 ở các tiêu chí 1, 3, 5, tổng PA4 có thể đạt ~3,70, **xấp xỉ** Go khi Go bị hạ tiêu chí 1 xuống 3. Nghĩa là **bằng chứng hiện có chưa đủ để khẳng định tuyệt đối Go hơn .NET về điểm số thuần tuý.**
- *Vì sao vẫn chọn Go:* (i) Go đã **kiểm chứng thực tế** đạt (b) với garble `-literals` (đo vòng 2), còn .NET mới đánh giá theo tài liệu và nhiều thư viện dùng reflection chưa chắc chạy với AOT; (ii) Go chạy ổn định, một tệp, không cần runtime, khởi động nhanh; (iii) **chủ đầu tư (Ban KHDN) đã chọn hướng Go** trên thẻ quyết định 24/12/2026. Kết luận "Go là lựa chọn phù hợp" đứng vững trên các căn cứ này, **không** đứng trên khẳng định "Go hơn .NET về mọi tiêu chí".
- *Nếu bỏ yêu cầu (b):* Java JAR là lựa chọn hợp lý hơn vì gần bằng điểm và dùng lại được đội ngũ.

Để trung thực, nếu ATTT yêu cầu đối chứng .NET trước khi loại, có thể thử .NET 10 Native AOT cùng bốn việc như Go ở một đợt bổ sung; việc này không đảo ngược hướng Go đã chọn mà chỉ củng cố hồ sơ so sánh.

### Mức bảo vệ đã kiểm chứng (Kết quả tìm chuỗi)

Bảng là **kết quả tìm chuỗi** trên tệp nằm yên, không phải đánh giá dịch ngược toàn diện. Đo lại vòng 2 đúng cấu hình đề xuất (`-literals`, **không** `-tiny`), garble v0.18.0, Go 1.27.5.

| Cách đóng gói | Dịch ngược về mã đọc được | Tên hàm nghiệp vụ, thông báo tiếng Việt | Tên trường JSON / cột CSDL | Mã băm tệp đã đo |
|---|---|---|---|---|
| Java JAR thường (cách của HS-01) | Có, gần như nguyên mã | Còn | Còn | – |
| Java mã máy, GraalVM Community | Không còn bytecode | **Còn** (`PocController` 31 lần) | Còn | `b09f9244…` |
| Go build thường | Không có bytecode | Còn (`kiemTraPheDuyet`) | Còn | `95298846…` |
| Go + garble `-literals` | Không có bytecode | **Không thấy** (0 lần) | **Vẫn còn** (cần cho giao tiếp) | `c889d720…` |

**Phần garble KHÔNG che (ghi đúng mức — khắc phục F-03 doc, F-01 bảo mật):**
- Tên trường JSON của API (`trangThai`, `soYKienMo`, `ketQua`, `updatedAt`) và tên cột CSDL (`group_name`, `updated_at`) **vẫn còn** trong tệp đã che. Chúng cho biết mô hình dữ liệu, không phải mã xử lý. Mức lộ thấp vì khách hàng cũng đọc được lược đồ CSDL và OpenAPI, nhưng **phải nêu và chủ dự án chấp nhận bằng văn bản**.
- Biến môi trường (`POC_DB`) còn ở dạng chuỗi.
- Câu SQL nội bộ của thư viện và tên phương thức chuẩn (`ServeHTTP`, `MarshalJSON`) còn.
- **Khi chạy**, người có quyền root đọc bộ nhớ tiến trình thấy được tuyến API, thông báo đã giải mã, hằng trạng thái (`CHO_PHAT_HANH`). Che mã là rào cản đọc hiểu, **không phải mã hoá**.
- Bỏ `-tiny` **không** làm lộ thêm trong các chuỗi đã tìm, nhưng giữ được dấu vết lỗi khi vận hành (`garble reverse`).

### Điều kiện trước khi phê duyệt

1. ATTT có ý kiến về Go ngoài danh mục và thử dịch ngược bản garble bằng Ghidra hoặc IDA.
2. PM xác nhận người có kinh nghiệm Go: đề nghị tối thiểu 2 người chủ chốt, là đề xuất.
3. Bản thử thứ hai (vòng 2, `KQ-thu-nghiem-bo-sung.md`): **đã đạt** S3 với tệp 2 GB, đóng dấu tiếng Việt lên PDF có sẵn (pdfcpu), bình luận tức thời SSE 100 phiên; **còn lại** đăng nhập LDAPS, Microsoft Graph, xuất mẫu DOCX phải thử trước G2.
4. Không đạt mục 2 hoặc 3 thì thử Java + Oracle GraalVM. Không quay về JAR nếu chủ dự án vẫn giữ yêu cầu (b).

## Hệ quả

- **Cờ biên dịch (đã chốt):** `garble -literals build -trimpath -ldflags="-s -w"`, **không** `-tiny`. Vòng 2 đã đo lại đúng cấu hình này: tên hàm nghiệp vụ, thông báo tiếng Việt, câu SQL = 0 lần; giữ được dấu vết lỗi khi vận hành. Bỏ `-tiny` vì README garble nêu `-tiny` làm mất dấu vết lỗi, gây khó hỗ trợ.
- **Quyết định tách kiểu dữ liệu để giảm lộ mô hình (khắc phục F-01 bảo mật):** không gắn thẻ `db:` và không đọc cột theo tên (`RowToStructByName`); **đọc cột theo vị trí**. Tách kiểu dữ liệu API (DTO) khỏi kiểu nghiệp vụ (domain) để tên trường JSON xuất hiện chỉ ở tầng vào/ra, không in dấu mô hình miền vào tệp chạy. Chi tiết quy ước lập trình để ở **SD-01** và DEV-01.
- Lưu mã nguồn, phiên bản Go, garble và seed của từng bản phát hành trong kho nội bộ để đọc được dấu vết lỗi (`garble reverse`).
- **Phần garble không che hết:** hằng số `const`, tên tệp nhúng, câu SQL khi chạy (thấy qua nhật ký CSDL). Không đặt bí mật trong mã; tên tệp migration trung tính; quy tắc nghiệp vụ không đặt trong hàm hoặc trigger CSDL.
- Kiểm thử tự động chạy trên **bản đã che**, không chỉ bản thường. Mỗi bản phát hành phải quét chuỗi nghiệp vụ mẫu.
- Mỗi bản chính của Go được hỗ trợ ngắn hơn bản LTS của Java, .NET; phải nâng cấp Go và garble hằng năm.
- Thư viện dự kiến: pgx, go-ldap, excelize, pdfcpu. Trích chữ PDF, OCR, chuyển tệp văn phòng chạy bằng công cụ ngoài trong container riêng.
- Khung Java đã viết trong `backend/` phải viết lại bằng Go; lược đồ SQL dùng lại được.
- **Ảnh hưởng của việc đổi nền tảng (viết lại bằng Go) — khắc phục F-16:** đây là lựa chọn **trái** nền tảng Java dùng chung của HS-01 nên có chi phí:
  - *Thời gian:* phần khung (xác thực, phiên, nhật ký, hàng đợi, S3, migration) phải viết lại bằng Go thay vì tái dùng Spring; ước lượng sơ bộ tăng công giai đoạn khởi tạo, con số cụ thể chốt sau khi khảo sát năng lực đội (CH-12) và cập nhật kế hoạch HS-01 mục 2.7.
  - *Giá/đào tạo:* cần tối thiểu 2 người chủ chốt biết Go hoặc chi phí đào tạo/tuyển; liên kết rủi ro **RR-01** (năng lực Go) và **CH-12**.
  - *Điều kiện ước lượng lại:* nếu khảo sát năng lực Go không đạt, kích hoạt phương án dự phòng ở mục "Điều kiện trước khi phê duyệt" và ước lượng lại tiến độ, chi phí.
  - Con số chi tiết thuộc kế hoạch dự án (HS-01 mục 2.7 / PM-01), ADR chỉ nêu điều kiện và liên kết.
- Biện pháp bổ sung (ký gói, SBOM, hợp đồng) nằm ở ADR-012.

## Nguồn và điểm cần kiểm tra lại

- `../thu-nghiem/KQ-thu-nghiem-bao-ve-ma-nguon.md` (vòng 1) và `../thu-nghiem/KQ-thu-nghiem-bo-sung.md` (vòng 2, 24/12/2026): mọi số đo ở trên; môi trường, `go.mod`, `go.sum`, lệnh dựng và mã nguồn thử ở `../thu-nghiem/ma-nguon/poc-go2/`.
- endoflife.date/spring-boot: 2.7 hết hỗ trợ 30/6/2023; 3.5 hết 30/6/2026; 4.1 đến 31/7/2027; 4.2 đến 31/12/2027. docs.spring.io: Spring Boot 4.2 cần GraalVM 25 cho native.
- graalvm.org security guide (che tên nâng cao); dotnet.microsoft.com (.NET 10); README burrowers/garble (Go 1.27, `-literals`, `-tiny`, khả năng khôi phục).
- Cần kiểm tra lại: điều khoản Oracle GraalVM, giới hạn AOT của .NET, chu kỳ hỗ trợ Go.
