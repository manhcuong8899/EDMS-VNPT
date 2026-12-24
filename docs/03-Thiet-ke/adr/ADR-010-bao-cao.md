# ADR-010: Lựa chọn công cụ báo cáo

- **Thành phần:** Báo cáo
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Báo cáo dựng sẵn trong EDMS: excelize (BSD-3) cho Excel, mẫu DOCX/XLSX chuyển PDF bằng LibreOffice, pdfcpu (Apache 2.0) đóng dấu; biểu đồ ECharts
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-02 có 8 báo cáo (IV.4, V.3), 2 dashboard và 35 dòng chức năng nhập, xuất tệp.
Người quản trị tự tải lên và sửa mẫu biểu (VI.18). Báo cáo trên 100.000 dòng phải chạy nền. Không có yêu cầu phân tích kéo thả.

## Phương án

### Phương án 1: Thư viện Go + mẫu DOCX/XLSX + LibreOffice

- Cùng ngôn ngữ backend, cùng phân quyền; mẫu biểu sửa bằng Word, Excel.
- Thư viện điền DOCX của Go còn yếu, có thể phải tự viết phần thay biến và lặp dòng.

### Phương án 2: JasperReports

- Mạnh về in ấn, có trong danh mục.
- Cần dịch vụ Java riêng và công cụ thiết kế riêng; người dùng nghiệp vụ khó tự sửa mẫu.

### Phương án 3: Apache Superset

- Tốt cho phân tích tự do.
- Không in được phiếu, biên bản theo mẫu; phải đồng bộ phân quyền; thêm máy chủ Python.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 4 | 2 | PA2 in ấn tốt nhưng khó sửa mẫu; PA3 không in phiếu |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 3 | 4 | Đều chạy nền được |
| 3. Bảo mật & tuân thủ (15%) | 4 | 3 | 3 | PA1 dùng chung phân quyền |
| 4. Giấy phép & pháp lý (10%) | 5 | 4 | 5 | PA2 LGPL, cần xem kỹ khi phân phối |
| 5. Độ trưởng thành & cộng đồng (10%) | 4 | 5 | 4 | PA2 lâu đời |
| 6. Năng lực đội ngũ (10%) | 3 | 3 | 2 | Chưa khảo sát đội |
| 7. Chi phí sở hữu (TCO) (10%) | 4 | 2 | 2 | PA2, PA3 thêm dịch vụ |
| 8. Vận hành on-premise & hỗ trợ (5%) | 4 | 2 | 2 | PA1 không thêm dịch vụ báo cáo |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 3 | 5 | 5 | PA1 thuộc nhóm thư viện xuất Excel/PDF |
| **Tổng điểm** | **3,95** | **3,45** | **3,10** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Bản thử vòng 1 tạo PDF tiếng Việt, tạo và đọc lại Excel. **Đính chính F-02 doc:** vòng 1 đóng dấu bằng `gopdf` chứ không phải `pdfcpu` như quyết định; **vòng 2 đã thử đúng `pdfcpu`** (`KQ-thu-nghiem-bo-sung` mục 1): đóng dấu "ĐÃ PHÁT HÀNH PH-0001" màu đỏ lên PDF có sẵn, `pdftotext` đọc lại đúng dấu và nội dung gốc tiếng Việt; phông DejaVuSans nhúng bằng `//go:embed` qua `api.EnsureDefaultConfigAt`, không phụ thuộc phông hệ điều hành khách hàng. Mẫu DOCX vẫn **chưa thử** — phải thử trước G2.

## Hệ quả

- Mọi báo cáo truy vấn qua lớp application, áp phạm vi dữ liệu giống màn hình tra cứu. Tệp xuất có nhật ký người xuất.
- Xuất lớn ghi theo luồng để không giữ toàn bộ dòng trong bộ nhớ; kết quả vào kho tệp, có hạn tải.
- Chặn chèn công thức khi xuất Excel: ô bắt đầu bằng `=`, `+`, `-`, `@` ghi dưới dạng chữ.
- LibreOffice chạy trong container riêng, không có mạng ngoài, tắt macro, có giới hạn thời gian và bộ nhớ. Tệp mẫu coi là dữ liệu không tin cậy.
- Mẫu biểu chỉ hỗ trợ biến và lặp dòng, không cho chạy mã.
- Nhúng phông có đủ tiếng Việt và quyền phân phối. Kiểm tra chữ bằng `pdftotext` và so ảnh.
- **Bình luận:** bản PDF kèm bình luận và bảng tổng hợp phải lọc bình luận nội bộ ở máy chủ trước khi tạo tệp.
- Đóng dấu tạo tệp mới, không đụng tệp gốc. Đóng dấu sau khi ký số làm hỏng chữ ký: phải đóng dấu trước, ký sau, chốt ở SD-02.
- Phải thử trước khi duyệt: đóng dấu lên PDF khổ A0, PDF xoay trang, PDF đã ký, mẫu DOCX có bảng lặp.
- Nếu không đạt, đặt một công cụ đóng dấu mã nguồn mở (ví dụ Apache PDFBox) trong container riêng. Công cụ này không chứa nghiệp vụ nên không làm lộ mã EDMS.

## Nguồn và điểm cần kiểm tra lại

- `../thu-nghiem/KQ-thu-nghiem-bao-ve-ma-nguon.md` (vòng 1) và `../thu-nghiem/KQ-thu-nghiem-bo-sung.md` mục 1 (vòng 2, pdfcpu); HS-02 IV.4, V.2, V.3, VI.13, VI.18.
- LICENSE qax-os/excelize (BSD-3), pdfcpu (Apache 2.0) trên GitHub, đọc 24/12/2026.
- Giấy phép JasperReports: cần kiểm tra lại. Năng lực đóng dấu tiếng Việt của pdfcpu: **đã kiểm chứng vòng 2**.
