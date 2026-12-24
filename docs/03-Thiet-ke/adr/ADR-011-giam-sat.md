# ADR-011: Lựa chọn công cụ giám sát

- **Thành phần:** Giám sát
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** OpenTelemetry + Prometheus + Grafana + Loki trên BAK-01; chưa dùng Tempo ở đợt 1
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

Mục tiêu sẵn sàng 99,5%/tháng. HS-01 đã nêu Prometheus, Grafana, Loki trên BAK-01 (4 vCPU, 8 GB RAM), cảnh báo qua email.
HS-02 VII.11 cần màn hình tình trạng dịch vụ và kết nối trong EDMS. Nhật ký thao tác nghiệp vụ là phần riêng, lưu 10 năm trong CSDL.

## Phương án

### Phương án 1: OpenTelemetry + Prometheus + Grafana + Loki

- Đúng danh mục và HS-01, ít phải thay đổi.
- Grafana và Loki dùng giấy phép AGPLv3; phải tuân thủ khi đưa cho khách hàng.

### Phương án 2: Zabbix hoặc hệ giám sát sẵn có của T&T

- Giám sát máy chủ tốt; T&T có thể đang dùng.
- Yếu hơn ở nhật ký tập trung và truy vết ứng dụng.

### Phương án 3: OpenTelemetry + VictoriaMetrics + VictoriaLogs

- Tốn ít tài nguyên, giấy phép Apache 2.0.
- Ngoài danh mục; Grafana vẫn cần nếu muốn bảng biểu đầy đủ.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 5 | 3 | 4 | PA2 thiếu truy vết ứng dụng |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 4 | 5 | PA3 nhẹ hơn |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 4 | Đều đặt trong mạng quản trị |
| 4. Giấy phép & pháp lý (10%) | 3 | 3 | 5 | PA1 có AGPLv3 |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 5 | 4 | PA1, PA2 phổ biến |
| 6. Năng lực đội ngũ (10%) | 3 | 3 | 2 | Chưa khảo sát đội |
| 7. Chi phí sở hữu (TCO) (10%) | 4 | 4 | 4 | Không có phí bản quyền |
| 8. Vận hành on-premise & hỗ trợ (5%) | 4 | 4 | 4 | PA1 đã có trong HS-01 |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 2 | 2 | PA1 là mặc định |
| **Tổng điểm** | **4,15** | **3,60** | **3,95** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Giấy phép AGPLv3 không ràng buộc mã EDMS khi chạy nguyên bản, tách tiến trình; Pháp chế xác nhận.

## Hệ quả

- Grafana, Loki dùng bản phát hành chính thức, không sửa. Kèm giấy phép và nơi lấy mã nguồn. Không nhúng Grafana vào giao diện EDMS.
- Mỗi yêu cầu có `traceId` trong nhật ký JSON và phản hồi lỗi RFC 9457. Chưa cần Tempo vì chỉ có một ứng dụng; phần đo OpenTelemetry vẫn giữ để bật sau.
- Ứng dụng có `/health/live`, `/health/ready`, `/metrics`; chỉ mở trong mạng nội bộ.
- Cảnh báo tối thiểu:
  - máy chủ, CSDL, sao chép, kho tệp, dung lượng trên 80%;
  - hàng đợi ứ, tác vụ lỗi, đồng bộ E-LIB lỗi;
  - sao lưu thất bại, chứng chỉ sắp hết hạn;
  - số lần đăng nhập sai bất thường.
- **BAK-01 vừa sao lưu vừa giám sát:** BAK-01 dừng thì mất cả cảnh báo. Cần một kiểm tra từ bên ngoài, ví dụ hệ giám sát của T&T gọi `/health`.
- 8 GB RAM có thể thiếu khi sao lưu, giám sát **và nút etcd/bầu chọn thứ ba của Patroni** (ADR-004) chạy cùng lúc trên BAK-01; phải cộng chung cả ba (khắc phục F-11 doc). Đo trong Staging, giới hạn thời gian lưu nhật ký kỹ thuật; nếu thiếu, đặt nút bầu chọn ở máy khác. Chốt ở SD-05.
- **Bảo vệ mã nguồn:** nhật ký không ghi câu SQL đầy đủ, tên hàm nội bộ, mật khẩu, token. Dấu vết lỗi đã che được giải mã tại VNPT bằng `garble reverse`.
- Nhật ký gửi về VNPT để hỗ trợ phải được T&T đồng ý và đã bỏ dữ liệu cá nhân.
- Bỏ bộ đo Redis (cổng 9121) theo ADR-005; thêm bộ đo SeaweedFS.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.3, 1.4.5, 2.5.2, 2.6; HS-02 VII.4, VII.11; danh mục chuẩn.
- LICENSE grafana/grafana, grafana/loki (AGPLv3), prometheus/prometheus (Apache 2.0), đọc 24/12/2026.
- Giấy phép Zabbix, VictoriaLogs và nhu cầu bộ nhớ thật: cần kiểm tra lại.
