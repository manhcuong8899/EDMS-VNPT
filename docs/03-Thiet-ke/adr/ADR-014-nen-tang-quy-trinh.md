# ADR-014: Lựa chọn nền tảng module quy trình (workflow / BPMN)

- **Thành phần:** Nền tảng điều khiển luồng nghiệp vụ (module quy trình, phân hệ IV)
- **Trạng thái:** Đề xuất – **Ban KHDN đã chọn hướng PA1 (tự xây trên Go) ngày 24/12/2026**; chờ Kiến trúc sư + ATTT phê duyệt G2
- **Quyết định (đề xuất):** Máy quy trình **tự xây trên Go**, cấu hình được trên giao diện, mô
  hình tương thích khái niệm BPMN; **không thêm nền tảng ngoài Go, không tốn bản quyền**
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chờ Ban KHDN

## Bối cảnh và yêu cầu (Ban KHDN 24/12/2026)
- Admin **tự cấu hình luồng nghiệp vụ riêng cho từng dự án trên giao diện, không phải lập trình lại**.
- Module quy trình **độc lập với nghiệp vụ hồ sơ**, để phân hệ **văn bản** sau này kế thừa định nghĩa luồng.
- Ràng buộc: phù hợp **Go**, **cài tại hạ tầng khách hàng**, **đóng gói không lộ mã nguồn**; cân nhắc
  **giấy phép thương mại và tình trạng hỗ trợ**; **gắn với ma trận phân quyền** (BA-04); xử lý **hồ sơ
  đang chạy dở khi luồng bị sửa**.
- Phạm vi đợt 1 (IV.1–IV.3): định nghĩa danh sách quy trình, cấu hình bước, áp quy trình cho dự án.
  Luồng vòng đời hồ sơ đợt 1 (lập → trình → kiểm tra → phê duyệt → trả lại → phát hành) về bản chất là
  **chuỗi bước duyệt theo trạng thái, có phân nhánh đơn giản**, không cần ngữ nghĩa BPMN đầy đủ.

## Phương án

### PA1 — Máy quy trình tự xây trên Go, cấu hình bằng dữ liệu (ĐỀ XUẤT)
- Mô hình lưu trong PostgreSQL: Định nghĩa quy trình (có **phiên bản**), Bước, Chuyển tiếp (điều kiện),
  mỗi bước gắn **vai trò/PERM** và **phạm vi dữ liệu** của BA-04. Admin cấu hình trên giao diện.
- Khái niệm tương thích BPMN (bước = task, chuyển tiếp = sequence flow, phân nhánh = gateway) để sau này
  **nhập/xuất BPMN 2.0 XML** và nếu cần thì gắn thêm máy chạy BPMN nhúng (xem PA2) mà không đổi dữ liệu.
- Module `quy-trinh` là gói độc lập theo ADR-001 (Interface + Repository + DI), **dùng lại cho phân hệ văn bản**.
- **Hồ sơ đang chạy dở:** mỗi thực thể luồng ghim **phiên bản định nghĩa** lúc khởi tạo; sửa luồng tạo phiên
  bản mới, chỉ áp cho hồ sơ mới; hồ sơ đang chạy giữ phiên bản cũ hoặc di trú có kiểm soát.
- Ưu: thuần Go (hợp đóng gói/che mã, không JVM), **0 bản quyền**, không nền tảng ngoài, tích hợp chặt ma
  trận quyền, vừa đủ cho đợt 1. Nhược: tự xây máy quy trình (công sức); đợt 1 chỉ cần máy trạng thái có cấu
  hình nên rủi ro vừa phải; modeler đồ hoạ đầy đủ là việc của đợt sau.

### PA2 — Nhúng thư viện BPMN viết bằng Go + modeler bpmn-js
- Máy chạy: `olive-io/bpmn` (Apache-2.0, nhúng được trong Go, phủ phần tử BPMN lõi) hoặc họ
  `lib-bpmn-engine` (MIT). Modeler đồ hoạ: **bpmn-js** (bpmn.io) cho admin vẽ luồng chuẩn BPMN.
- Ưu: ký hiệu BPMN chuẩn, cấu hình đồ hoạ; máy chạy thuần Go (không JVM); mã nguồn mở.
- Nhược: các thư viện BPMN Go còn **trẻ, cộng đồng nhỏ, phủ BPMN chưa đầy đủ** → rủi ro bảo trì cho hệ
  doanh nghiệp bảo hành 12 tháng. **bpmn-js bắt buộc hiển thị logo bpmn.io** (giấy phép kiểu MIT nhưng
  "không được gỡ/che logo") — xuất hiện một **logo bên thứ ba trên màn hình admin**. Vẫn phải tự làm phần
  lưu trữ, phiên bản, gắn quyền.

### PA3 — Nền tảng BPMN ngoài (Camunda / Flowable) — KHÔNG đề xuất
- **Camunda 7 Community: đã dừng** — bản cuối 7.24 ra 14/10/2025, kho lưu trữ sẽ bị đóng, **không còn vá
  bảo mật**. Không dùng cho sản phẩm mới.
- **Camunda 7 Enterprise (EOL 9/4/2030)**, **Camunda 8 / Zeebe**, **Flowable**: chạy trên **JVM**, có **phí
  bản quyền** (Camunda 8 nguồn-mở-hạn-chế/thương mại). Trái ràng buộc **đóng gói Go không lộ mã** và **không
  mua bản quyền trong phần phát triển**; thêm một nền tảng vận hành riêng tại khách hàng.
- Chỉ cân nhắc nếu khách hàng bắt buộc chuẩn BPMN cấp doanh nghiệp và chấp nhận chi phí + JVM.

## Đánh giá (thang 1–5, trọng số chuẩn 9 tiêu chí)

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu (20%) | 4 | 4 | 4 | Cả ba cấu hình được luồng; PA1 vừa đủ, PA3 mạnh nhất về chuẩn |
| 2. Hiệu năng & mở rộng (15%) | 4 | 4 | 4 | Quy mô nhỏ, không khác biệt lớn |
| 3. Bảo mật & tuân thủ (15%) | 5 | 4 | 3 | PA1/PA2 thuần Go; PA3 thêm JVM, nền tảng ngoài |
| 4. Giấy phép & pháp lý (10%) | 5 | 4 | 2 | PA1 không bản quyền; PA2 logo bpmn.io; PA3 phí/JVM |
| 5. Độ trưởng thành & cộng đồng (10%) | 3 | 3 | 5 | PA3 chín; thư viện BPMN Go còn trẻ; PA1 tự kiểm soát |
| 6. Năng lực đội ngũ (10%) | 4 | 3 | 2 | Go là nền chính; PA3 cần kỹ năng Camunda/JVM |
| 7. Chi phí sở hữu TCO (10%) | 4 | 4 | 2 | PA3 phí bản quyền + vận hành JVM |
| 8. Vận hành on-premise (5%) | 5 | 4 | 2 | Ít tiến trình thì dễ; PA3 thêm cụm |
| 9. Hợp danh mục/đóng gói che mã (5%) | 5 | 4 | 1 | PA3 trái ràng buộc đóng gói Go |
| **Tổng điểm** | **4,30** | **3,80** | **3,05** | |

**Kết luận đề xuất:** PA1. Đáp ứng đủ yêu cầu đợt 1, giữ thuần Go, 0 bản quyền, tích hợp chặt ma trận
quyền, dùng lại cho văn bản; vẫn mở đường lên BPMN chuẩn (PA2) khi cần nhờ mô hình tương thích và nhập/xuất
BPMN 2.0 XML. Vì yêu cầu nêu rõ "nếu ảnh hưởng bản quyền hoặc thêm nền tảng ngoài Go thì đưa người dùng
quyết định", **trình Ban KHDN chọn hướng** giữa PA1 và PA2 (PA3 không đề xuất).

## Hệ quả
- Thiết kế module `quy-trinh` ở S2 (SD-02/SD-03): mô hình dữ liệu định nghĩa/phiên bản/bước/chuyển tiếp, API
  cấu hình, ràng buộc mỗi bước với PERM + phạm vi dữ liệu (BA-04), cơ chế ghim phiên bản cho hồ sơ đang chạy.
- Màn hình admin cấu hình quy trình (BA-03) theo hướng đã chọn (biểu mẫu bước, hoặc modeler đồ hoạ nếu PA2).
- Nếu chọn PA2: ghi nhận ràng buộc logo bpmn.io và rủi ro trưởng thành thư viện; nếu PA3: chuyển thành quyết
  định có chi phí, cần Ban KHDN duyệt ngân sách và chấp nhận JVM + lộ diện nền tảng ngoài.

## Nguồn (tra cứu 24/12/2026)
- Camunda 7 Community EOL (bản cuối 7.24 14/10/2025, kho đóng): camunda.com (thông báo EOL 2025).
- olive-io/bpmn (Apache-2.0, nhúng Go, phủ BPMN lõi): pkg.go.dev/github.com/olive-io/bpmn/v2.
- bpmn-js/bpmn.io: giấy phép kiểu MIT, bắt buộc giữ hiển thị logo bpmn.io (scancode-licensedb, forum.bpmn.io).
- Camunda 8/Flowable/Temporal: nền JVM/thương mại hoặc workflow định nghĩa bằng mã (không cấu hình luồng trên
  giao diện cho từng dự án) — không phù hợp yêu cầu cấu hình bởi admin.
