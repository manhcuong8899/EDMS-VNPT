# ADR-005: Lựa chọn cache

- **Thành phần:** Cache
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Không dùng máy chủ cache ở đợt 1; dùng bộ nhớ trong tiến trình và PostgreSQL. Valkey 8 là phương án bật khi vượt ngưỡng
- **Lý do:** 100 phiên đồng thời không cần cache phân tán; bỏ Redis giảm hai tiến trình Redis và ba tiến trình Sentinel phải vận hành
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

HS-01 dùng Redis cho bốn việc: phiên đăng nhập, cache, token và hàng đợi. Redis chạy chủ – phụ kèm ba Sentinel trên ba máy.
Hai máy ứng dụng phải dùng chung phiên và cùng nhận bình luận mới trong 5 giây. Tải thiết kế là 100 phiên đồng thời.
Hàng đợi được xét riêng ở ADR-008. Khi được duyệt, ADR này có thể chuyển sang trạng thái "Không áp dụng" theo mẫu chuẩn.

## Phương án

### Phương án 1: Không có máy chủ cache: bộ nhớ tiến trình + PostgreSQL

- Phiên lưu trong PostgreSQL. Danh mục, tham số giữ trong bộ nhớ, có thời hạn ngắn.
- `LISTEN/NOTIFY` báo cho hai máy ứng dụng xoá cache và đẩy bình luận mới.

### Phương án 2: Valkey 8 (BSD-3)

- Đúng danh mục chuẩn, nhanh, dùng tốt khi tải tăng.
- Thêm cụm chủ – phụ, Sentinel, cổng mạng, sao lưu và quy trình chuyển đổi.

### Phương án 3: Redis 7.2 (BSD), theo HS-01

- Tương tự PA2 về vận hành.
- Dòng 7.2 đã cũ; các bản 7.4 trở lên đổi giấy phép.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 4 | 4 | Đều đáp ứng phiên, vô hiệu cache, bình luận tức thời |
| 2. Hiệu năng & khả năng mở rộng (15%) | 3 | 5 | 5 | PA1 dồn tải vào PostgreSQL |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 2 | PA3 rủi ro bản cũ; PA2 cần ACL, TLS |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 4 | Giấy phép theo danh mục |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 4 | 4 | PA1 chỉ dùng PostgreSQL đã có |
| 6. Năng lực đội ngũ (10%) | 4 | 4 | 4 | Không khác biệt rõ |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 3 | 3 | PA1 không thêm máy, tiến trình |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 3 | 3 | PA1 ít điểm lỗi |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 4 | 5 | 3 | PA2 là mặc định danh mục khi cần cache |
| **Tổng điểm** | **4,20** | **4,15** | **3,65** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Điểm của PA1 và PA2 gần bằng nhau; quyết định dựa vào việc giảm số thành phần vận hành và dễ đảo ngược.

**Độ nhạy (khắc phục F-10):** khoảng cách PA1–PA2 chỉ 0,05 điểm (4,20 vs 4,15). Nếu tiêu chí 2 (Hiệu năng, 15%) của PA1 tăng từ 3 lên 4 thì PA1 lên 4,35, bỏ xa; ngược lại nếu tải đọc CSDL thực tế lớn hơn dự kiến và PA1 bị hạ tiêu chí 7 (TCO, 10%) từ 5 xuống 4, PA1 còn 4,10 — **thấp hơn PA2 (4,15), đảo thứ hạng**. Vì khoảng cách mong manh, quyết định đặt kèm **ngưỡng bật Valkey** đo được dưới đây để đảo chiều khi cần, thay vì dựa vào khoảng cách điểm.

## Kênh bình luận/cập nhật tức thời — quyết định (khắc phục F-06 doc)

**Quyết định: SSE một chiều (máy chủ → trình duyệt) qua `text/event-stream`, kết hợp PostgreSQL `LISTEN/NOTIFY`.** Mọi thao tác người dùng (gửi bình luận, đổi trạng thái) đi qua **REST**, không dùng kênh đẩy để ghi.

| Phương án kênh đẩy | Ưu | Nhược | Chọn |
|---|---|---|---|
| SSE một chiều | Trên HTTP thường, qua Nginx/RP-01 dễ, trình duyệt tự nối lại, nhẹ | Một chiều (đủ cho bài toán này) | **Chọn** |
| WebSocket | Hai chiều | Cần nâng cấp kết nối qua WAF, giữ trạng thái, phức tạp hơn nhu cầu | Không, đợt 1 |
| Hỏi định kỳ (polling) | Đơn giản nhất | Trễ hoặc tốn truy vấn; khó đạt mốc 5 giây êm | Không |

- **Số đo (vòng 2, `../thu-nghiem/KQ-thu-nghiem-bo-sung.md` mục 2):** 100 phiên SSE đồng thời, 5000 lượt nhận đủ, không mất sự kiện, p95 ≈ 1 ms, lớn nhất < 9 ms. Đạt mốc "bình luận mới trong 5 giây" của HS-01.
- **Hiện diện "ai đang xem" (HS-01 1.4.7):** máy chủ giữ danh sách phiên đang mở SSE theo tài liệu, phát sự kiện presence; không lộ người dùng ngoài phạm vi quyền.
- **Nối lại khi đổi máy/đứt mạng:** SSE tự nối lại; client gửi `Last-Event-ID`, máy chủ **đọc bù** sự kiện còn thiếu từ bảng (không dựa chỉ vào `NOTIFY` vốn không bền). Hai máy ứng dụng cùng nhận `NOTIFY`, đẩy tới phiên của mình.
- **Qua RP-01/WAF/Nginx:** tắt buffering cho tuyến SSE (`X-Accel-Buffering: no`), giữ keep-alive, đặt thời gian chờ đủ dài; kiểm tra `Origin` cho kênh (phối hợp F-07 bảo mật, ADR-009).
- `NOTIFY` chỉ gửi **mã sự kiện**, nội dung đọc lại theo quyền từng người (xem bên dưới).

**Ngưỡng bật Valkey 8:** một trong các dấu hiệu dưới đây, sau khi đã tối ưu truy vấn. Các ngưỡng là đề xuất, chốt sau kiểm thử tải.
- 95% thao tác thông thường vượt 3 giây do tải đọc CSDL.
- Bình luận mới vượt 5 giây ở 100 phiên đồng thời.
- T&T mở rộng sang công ty thành viên.

## Hệ quả

- Cache đứng sau giao diện trong lớp application, nên thêm Valkey không sửa nghiệp vụ.
- `NOTIFY` chỉ gửi mã sự kiện, không gửi nội dung bình luận; máy ứng dụng đọc lại theo quyền của từng người. Khi mất kết nối phải đọc bù từ bảng.
- `NOTIFY` không chạy qua bộ gộp kết nối ở chế độ transaction; cần một kết nối riêng cho mỗi tiến trình.
- Mọi mục cache có thời hạn. Không cache kết quả phân quyền quá vài giây, để thu hồi quyền có tác dụng ngay.
- Cập nhật thời điểm hoạt động của phiên theo nhịp (ví dụ mỗi phút), không ghi CSDL ở mọi yêu cầu.
- PostgreSQL dừng thì đăng nhập, phiên cũng dừng. Rủi ro này chấp nhận được vì nghiệp vụ cũng cần CSDL.
- Bỏ các cổng 6379, 26379, 9121 khỏi thiết kế mạng HS-01.
- **Số đo bình luận tức thời (RR-14):** đã đo vòng 2 — 100 phiên SSE, p95 ≈ 1 ms (xem mục "Kênh bình luận/cập nhật tức thời"). Vẫn phải kiểm thử lại trên cấu hình có Nginx/RP-01 và khi tắt một máy ứng dụng ở S4.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.1, 1.4.5, 2.5.2, 2.6; danh mục chuẩn (giấy phép Valkey, Redis).
- Giới hạn nội dung `NOTIFY` (khoảng 8.000 byte) và tương tác với bộ gộp kết nối: cần kiểm tra lại.
