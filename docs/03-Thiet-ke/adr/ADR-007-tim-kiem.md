# ADR-007: Lựa chọn công cụ tìm kiếm

- **Thành phần:** Tìm kiếm
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** PostgreSQL Full Text Search kết hợp `unaccent` và `pg_trgm`
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-02 nhóm V.1 cần tìm nhanh, tìm nâng cao và tìm toàn văn. HS-01 yêu cầu trả kết quả trong 5 giây.
Kết quả phải lọc theo quyền từng thư mục, bộ hồ sơ; tài liệu đang soạn không được lộ qua tìm kiếm.
Đa số dung lượng là CAD, BIM, không có nhiều chữ. HS-01 đã đặt chỉ mục toàn văn trong PostgreSQL.

## Phương án

### Phương án 1: PostgreSQL Full Text Search

- Lọc quyền ngay trong câu truy vấn, cùng giao dịch với dữ liệu, không lệch chỉ mục.
- Không có tách từ tiếng Việt; kết quả tìm từ ghép kém hơn. Bù bằng tìm cụm từ và bỏ dấu.

### Phương án 2: OpenSearch (Apache 2.0)

- Xếp hạng, gợi ý, tô sáng và mở rộng tốt hơn.
- Thêm cụm máy chủ, phải đồng bộ dữ liệu và quyền; thu hồi quyền có độ trễ.

### Phương án 3: Elasticsearch

- Tương tự OpenSearch, hệ sinh thái rộng.
- Phải rà giấy phép từng bản và tính năng trả phí.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 5 | 5 | PA2, PA3 tìm tiếng Việt và xếp hạng tốt hơn |
| 2. Hiệu năng & khả năng mở rộng (15%) | 3 | 5 | 5 | PA2, PA3 mở rộng ngang |
| 3. Bảo mật & tuân thủ (15%) | 5 | 3 | 3 | PA1 áp quyền tại nguồn dữ liệu |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 3 | PA3 có nhiều loại giấy phép |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 4 | 5 | Đều phổ biến |
| 6. Năng lực đội ngũ (10%) | 4 | 3 | 3 | PA2, PA3 cần kỹ năng riêng |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 2 | 2 | PA2, PA3 thêm máy chủ |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 2 | 2 | PA1 không thêm dịch vụ |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 4 | 5 | 3 | PA1 cho quy mô nhỏ, PA2 trong danh mục |
| **Tổng điểm** | **4,35** | **3,95** | **3,75** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Phù hợp quy mô và an toàn hơn về phân quyền.

**Ngưỡng chuyển sang OpenSearch** (đề xuất, chốt sau kiểm thử):
- tìm kiếm vượt 5 giây trên dữ liệu mô phỏng năm thứ ba;
- người dùng thí điểm đánh giá kết quả tiếng Việt không đạt;
- mở rộng sang các công ty thành viên.

## Hệ quả

- Lưu chữ theo **từng trang** tài liệu. Cách này tránh giới hạn kích thước của `tsvector` và mở đúng trang có kết quả.
- Trường mã hồ sơ, tên tệp, số bản vẽ tìm gần đúng bằng `pg_trgm`.
- Lưu cả bản có dấu và không dấu; xếp kết quả đúng dấu lên trước.
- Tác vụ nền trích chữ: pdftotext cho PDF có chữ, LibreOffice cho tệp văn phòng, Tesseract cho bản quét. Các công cụ này bù phần Go còn yếu. **Đây là việc của EDMS** (do EDMS giao qua hàng đợi nội bộ, không đặt ở CONV-01 — F-12 doc) và **chạy trong container cô lập** theo quyết định ở ADR-006 (không mạng, không root, chỉ đọc, giới hạn tài nguyên, trạng thái "chưa quét được" cho tệp vượt giới hạn — F-06 bảo mật).
- pdftotext (Poppler) dùng giấy phép GPL: chạy như chương trình riêng, kèm thông báo và mã nguồn theo giấy phép; Pháp chế xác nhận.
- Chữ trong DWG, RVT chỉ có khi bộ chuyển đổi xuất ra; module tích hợp phải có trường kết quả này.
- Tìm kiếm đứng sau giao diện `TimKiem` để thay được công cụ.
- Kiểm thử bắt buộc: đối tác không thấy tên, đoạn trích và **số lượng** kết quả của tài liệu không có quyền.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.1, 1.4.3; HS-02 nhóm V.1; danh mục chuẩn (`lua-chon-cong-nghe.md`).
- Giới hạn kích thước `tsvector`, giấy phép Poppler và Elasticsearch: cần kiểm tra lại.
- Chưa có số đo tốc độ tìm toàn văn.
