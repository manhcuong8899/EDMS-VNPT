# ADR-013: Lựa chọn Web App di động

- **Thành phần:** Web App di động
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Một Web App React thích ứng theo thiết bị + PWA bằng vite-plugin-pwa/Workbox (MIT)
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-01 mục 1.4.2 nêu Web App theo Responsive Web Design, không cài ứng dụng. Người dùng ở công trường cần tra cứu, xem bản vẽ, bình luận kèm ảnh, kết luận Đạt/Trả lại, xác nhận đã nhận.
Chuẩn của đơn vị yêu cầu thêm giao diện riêng cho điện thoại và PWA. Phạm vi ngoại tuyến chưa chốt (CH-17).

## Phương án

### Phương án 1: vite-plugin-pwa/Workbox

- Khớp React + Vite; tự sinh danh sách tài nguyên và manifest.
- Phải cấu hình cẩn thận để không lưu dữ liệu nhạy cảm.

### Phương án 2: Tự viết service worker

- Kiểm soát hoàn toàn, ít phụ thuộc.
- Dễ lỗi khi cập nhật phiên bản và xoá cache; tốn công kiểm thử.

### Phương án 3: Ứng dụng cài từ kho (React Native hoặc Capacitor)

- Dùng sâu tính năng thiết bị, thông báo đẩy ổn định hơn.
- Ngoài phạm vi PM-01 mục 2.3; thêm gói phát hành, quy trình kho ứng dụng và nguy cơ lộ mã ở thiết bị.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 5 | 4 | 3 | PA3 ngoài phạm vi và phải cài từ kho |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 4 | 4 | Không khác biệt lớn |
| 3. Bảo mật & tuân thủ (15%) | 4 | 3 | 4 | PA2 dễ sai cache dữ liệu nhạy cảm |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 4 | PA3 thêm điều khoản kho ứng dụng |
| 5. Độ trưởng thành & cộng đồng (10%) | 4 | 3 | 4 | PA1 dùng Workbox |
| 6. Năng lực đội ngũ (10%) | 4 | 2 | 2 | Cần kỹ năng web, đã có React |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 2 | 2 | PA2, PA3 tốn bảo trì |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 4 | 2 | PA1 cập nhật từ máy chủ |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 2 | 1 | PA1 là mặc định cho React + Vite |
| **Tổng điểm** | **4,50** | **3,35** | **3,15** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1.

### Chiến lược lưu tạm trên thiết bị

| Dữ liệu | Cách xử lý |
|---|---|
| Khung ứng dụng, tệp tĩnh | Lưu sẵn |
| Danh mục không nhạy cảm | Dùng bản lưu, cập nhật ngầm |
| API nghiệp vụ, bản vẽ, bình luận, quyền | Không lưu (`no-store`) |
| Bình luận đang soạn | Lưu nháp ở máy chủ; khi mất mạng giữ tạm trên thiết bị, xoá khi đăng xuất hoặc gửi xong |

## Hệ quả

- **Thích ứng, không chỉ co giãn.** Điện thoại có thanh tab dưới 5 mục: Trang làm việc, Việc của tôi, Tra cứu, Thông báo, Thêm. Danh sách hiển thị dạng thẻ.
- Trình xem trên điện thoại: hai ngón để phóng, chạm để ghim, có nút thay cho mọi cử chỉ. Vùng chạm tối thiểu 44×44 px.
- Trình xem 3D trên điện thoại phụ thuộc kích thước mô hình; cần giới hạn dung lượng và bản nhẹ do bộ chuyển đổi tạo.
- Đợt 1 có: manifest, biểu tượng, cài lên màn hình chính, trang báo mất mạng, thông báo có phiên bản mới. Không tự tải lại khi đang nhập.
- Không cho xem hồ sơ ngoại tuyến ở đợt 1: rủi ro lộ bản vẽ trên máy cá nhân và dùng nhầm bản đã bị thay thế. Chốt cùng CH-17.
- Web Push chưa làm: cần máy chủ gọi ra dịch vụ của Google, Apple qua proxy T&T; iOS chỉ hỗ trợ khi đã cài lên màn hình chính. Thông báo trong ứng dụng là kênh chính.
- Đăng xuất phải xoá cache và bản nháp trên thiết bị.
- PWA cần HTTPS và chứng chỉ được thiết bị tin cậy. Chứng chỉ nội bộ tự ký sẽ gây lỗi trên điện thoại đối tác.
- Mã giao diện nằm trên thiết bị người dùng: áp dụng các biện pháp ở ADR-003, gồm **CSP không cho script nội tuyến, tắt chạy script trong PDF đối tác qua pdf.js, luôn vá pdf.js** (F-09 bảo mật). Bản nháp trên thiết bị có hạn và xoá khi phiên hết hoặc đăng xuất.
- Kiểm thử trên 4 khung Playwright, một iPhone và một máy Android thật; Lighthouse di động từ 80 điểm, LCP không quá 2,5 giây.
- HS-01 phải sửa câu "không cài ứng dụng" thành "không cần cài từ kho; có thể thêm vào màn hình chính".

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.2; PM-01 mục 2.3, CH-17; chuẩn `web-app-di-dong.md`.
- LICENSE vite-pwa/vite-plugin-pwa: MIT, đọc 24/12/2026.
- Hành vi PWA trên phiên bản iOS mới nhất: cần kiểm tra lại trên máy thật.
