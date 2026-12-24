# ADR-012: Lựa chọn cách đóng gói và giao phần mềm

- **Thành phần:** Đóng gói
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Docker image tối giản chỉ chứa tệp chạy đã che + Docker Compose; gói cài ngoại tuyến có chữ ký và SBOM
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-01 dùng Docker trên Ubuntu 24.04, hai máy ứng dụng, cài thủ công. Khách hàng có quyền quản trị máy chủ, nên mở được mọi lớp của image.
Đóng gói vì thế là nơi kiểm soát cuối cùng để mã nguồn không ra ngoài. Docker không phải biện pháp che mã.

## Phương án

### Phương án 1: Docker image + Docker Compose

- Khớp HS-01, dễ cài và quay lui trên hai máy chủ.
- Chuyển đổi dự phòng dựa vào keepalived, không tự điều phối lại.

### Phương án 2: Kubernetes + Helm chart

- Tự phục hồi, cập nhật cuốn chiếu.
- Cần cụm và kỹ năng riêng, vượt quy mô hai máy chủ; T&T chưa yêu cầu.

### Phương án 3: Gói .deb + systemd

- Nhẹ, phù hợp một tệp chạy Go.
- Phải quản lý riêng LibreOffice, Tesseract, ClamAV và phụ thuộc trên từng máy.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 5 | 4 | 3 | PA1 khớp HS-01, chạy cả công cụ ngoài |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 5 | 3 | PA2 điều phối tốt hơn |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 4 | Mức lộ mã như nhau, do tệp chạy quyết định |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 5 | Không khác biệt |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 5 | 5 | Đều trưởng thành |
| 6. Năng lực đội ngũ (10%) | 4 | 2 | 3 | PA2 cần kỹ năng Kubernetes |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 2 | 3 | PA2 thêm cụm điều khiển |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 2 | 4 | PA1 dễ bàn giao |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 4 | 2 | PA1 là mặc định |
| **Tổng điểm** | **4,60** | **3,85** | **3,55** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1.

### Biện pháp bảo vệ mã nguồn khi giao

| Lớp | Biện pháp | Kiểm tra trước khi giao |
|---|---|---|
| Tệp chạy | Go + garble, bỏ ký hiệu gỡ lỗi | Quét chuỗi nghiệp vụ mẫu; ATTT thử dịch ngược mỗi bản lớn |
| Image | Dựng nhiều bước; image cuối không có mã nguồn, Go, lịch sử lệnh nhạy cảm | Mở từng lớp image, tìm `.go`, `.git`, `.map` |
| Giao diện | Rút gọn, không source map; nghiệp vụ và phân quyền ở máy chủ | Tìm `.map`, khoá, địa chỉ nội bộ |
| CSDL | Không đặt quy tắc nghiệp vụ trong hàm, trigger | Rà migration |
| Gói cài | Ký số; mã băm SHA-256; khoá ký giữ ngoại tuyến tại VNPT | Kiểm tra chữ ký trên máy sạch |
| Hợp đồng | Cấm dịch ngược, sao chép, giao bên thứ ba; quy định sở hữu trí tuệ, chế tài; **thêm (F-11 bảo mật, chuyển Pháp chế):** quyền kiểm thử bảo mật của khách hàng, thời hạn vá lỗi, trách nhiệm quản trị root, phương án gửi mã cho bên thứ ba giữ hộ, danh mục tài liệu bàn giao, ràng buộc cả nhà thầu vận hành của khách hàng; đối chiếu **Luật Giao dịch điện tử 20/2023/QH15** | Pháp chế soạn trước khi ký |

Ký gói chứng minh gói không bị sửa; ký gói **không** ngăn sao chép hay dịch ngược.

## Hệ quả

- Hướng dẫn cài gồm kiểm tra chữ ký, sao lưu, migration, kiểm tra nhanh, quay lui. Cài lần lượt từng máy ứng dụng.
- **SBOM, quét lỗ hổng và cổng chặn (QUYẾT ĐỊNH — khắc phục F-05 bảo mật):** vì `go version -m` trên tệp đã che trả về `unknown` (garble xoá danh sách thư viện), công cụ đọc SBOM từ tệp chạy **sẽ thiếu thư viện Go** và cổng "không còn HIGH/CRITICAL" có thể **đạt giả**. Do đó:
  - Tạo **SBOM từ `go.mod`/`go.sum`** (ví dụ `syft` chế độ nguồn, hoặc `cyclonedx-gomod`) **và** từ tệp khoá npm của frontend, gộp với SBOM của image. Không tạo SBOM Go chỉ từ tệp chạy đã che.
  - Chạy **`govulncheck` ở chế độ mã nguồn** trên đúng commit phát hành.
  - **Ký bản kê** gắn mã băm tệp chạy ↔ commit ↔ SBOM ↔ kết quả quét.
  - **Cổng phát hành báo lỗi (fail)** nếu SBOM có **0 thư viện Go** (dấu hiệu SBOM sinh sai từ tệp đã che).
  - Theo dõi lỗ hổng mới (OSV) cho bản đã giao.
  - Mỗi bản có SBOM CycloneDX hoặc SPDX và tệp thông báo bản quyền của mọi thư viện. Che mã không miễn nghĩa vụ giấy phép. Không liên kết thư viện GPL, AGPL vào tệp chạy EDMS.
- Công cụ GPL, AGPL (Poppler, ClamAV, Grafana, Loki) chạy riêng, giữ nguyên bản, kèm giấy phép và cách lấy mã nguồn của chính công cụ đó.
- Khách hàng có thể yêu cầu mã nguồn để kiểm tra ATTT. Đề xuất xem tại VNPT hoặc gửi bên thứ ba giữ hộ; Ban KHDN quyết định.
- Tài liệu bàn giao cần tách: giao kiến trúc, API, vận hành; giữ lại thiết kế chi tiết nội bộ. HS-01 mục 2.8 hiện ghi giao "tài liệu thiết kế", cần nói rõ mức chi tiết.
- Bản dựng chạy trên máy dựng riêng, khoá phiên bản Go, garble, thư viện; lưu seed và mã theo bản phát hành.
- Tiến trình chạy không dùng quyền root, hệ tệp chỉ đọc. Bí mật để ngoài image.
- **Quản lý bí mật và khoá khi khách hàng có quyền root (khắc phục F-10 bảo mật):** Docker secret và tệp phân quyền **không** chống được root. Vì vậy:
  - **Sinh bí mật riêng tại từng nơi cài**, thuộc khách hàng; **không** đưa bí mật dùng chung của VNPT vào gói; có quy trình đổi khoá.
  - **Khoá ký gói, seed, mã nguồn từng bản** là tài sản nhạy cảm nhất: giữ trong **thiết bị phần cứng (HSM)**, quy trình **hai người duyệt**, giao khoá công khai qua kênh khác, giới hạn người đọc kho seed.
  - **Chặn cài lùi (rollback)** về bản có lỗ hổng đã biết.
- Không tải tự động từ Internet khi cài; T&T có thể không mở kết nối.
- Quét lỗ hổng image trước mỗi lần giao; không giao khi còn mức HIGH, CRITICAL (PM-01, NT-05).

## Nguồn và điểm cần kiểm tra lại

- Bản thử `../thu-nghiem/KQ-thu-nghiem-bao-ve-ma-nguon.md`; HS-01 mục 1.4.2, 2.6, 2.8; PM-01 mục 8.
- README burrowers/garble: `-literals`, `reverse`, seed.
- Công cụ ký (dự kiến cosign) và tạo SBOM (dự kiến syft): giấy phép, cách ký ngoại tuyến cần kiểm tra lại.
- Diễn giải nghĩa vụ GPL, AGPL cần Pháp chế xác nhận.
