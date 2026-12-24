# ADR-008: Lựa chọn hàng đợi tác vụ

- **Thành phần:** Hàng đợi
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** Bảng tác vụ trên PostgreSQL, lấy việc bằng `FOR UPDATE SKIP LOCKED`
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

Tác vụ nền gồm: chuyển đổi tệp, OCR, quét mã độc, đóng dấu PDF, đồng bộ E-LIB, email, xuất báo cáo, hẹn giờ phát hành, nhắc hạn.
HS-01 dùng hàng đợi Redis. HS-02 yêu cầu xem, tạm dừng, tiếp tục hàng đợi (VII.11.03) và chạy lại tác vụ lỗi (VII.4.06).
Số lượng thấp, nhưng mỗi việc có thể chạy lâu, tới 30 phút với chuyển đổi tệp.

## Phương án

### Phương án 1: Bảng tác vụ trên PostgreSQL

- Ghi nghiệp vụ và tạo tác vụ trong **cùng một giao dịch**: phát hành thành công thì chắc chắn có việc đồng bộ E-LIB.
- Không thêm máy chủ; màn hình quản trị chỉ cần đọc bảng.

### Phương án 2: RabbitMQ

- Hàng đợi chuyên dụng, có trong danh mục, mở rộng tốt.
- Vẫn cần bảng trung gian (outbox) để không mất việc khi ghi CSDL xong mà gửi tin lỗi. Muốn sẵn sàng cao phải có cụm.

### Phương án 3: Redis (theo HS-01)

- Nhanh, đơn giản.
- Chuyển đổi chủ – phụ có thể mất tin chưa sao chép; cần thêm Sentinel, vốn đã bỏ ở ADR-005.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 5 | 4 | 3 | PA1 cùng giao dịch, đủ màn hình quản trị |
| 2. Hiệu năng & khả năng mở rộng (15%) | 3 | 5 | 4 | PA2 cho lưu lượng lớn; EDMS không cần |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 3 | PA3 có nguy cơ mất tin |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 4 | PA3 tuỳ phiên bản Redis |
| 5. Độ trưởng thành & cộng đồng (10%) | 4 | 5 | 4 | PA2 chuyên dụng |
| 6. Năng lực đội ngũ (10%) | 4 | 3 | 4 | PostgreSQL đã có sẵn |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 3 | 3 | PA2 thêm cụm máy chủ |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 3 | 3 | PA1 không thêm dịch vụ |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 3 | 5 | 3 | PA1 chưa có trong danh mục hàng đợi |
| **Tổng điểm** | **4,25** | **4,15** | **3,45** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Khoảng cách với RabbitMQ nhỏ (0,10 điểm); quyết định dựa vào tính nhất quán giao dịch và số thành phần.
PA1 không có trong danh mục hàng đợi tham chiếu (RabbitMQ, Kafka, NATS), nên cần ý kiến Kiến trúc sư, ATTT như một **ngoại lệ** (ghi trong TOM-TAT §3 cùng Go và LDAPS).

**Độ nhạy (khắc phục F-10):** khác biệt PA1–PA2 (0,10) chủ yếu ở tiêu chí 2 (Hiệu năng) và 9 (danh mục), bù bằng tiêu chí 7, 8. Nếu ATTT coi "ngoài danh mục" là trừ nặng và hạ tiêu chí 9 (5%) của PA1 từ 3 xuống 2, PA1 còn 4,20 — vẫn nhỉnh hơn PA2 (4,15), chưa đổi thứ hạng. Quyết định giữ PA1 vững nhờ tính nhất quán giao dịch; chuyển RabbitMQ khi có hệ thống khác cần nhận sự kiện.

## Hệ quả

- Mỗi tác vụ có: loại, khoá chống trùng, số lần thử, thời điểm chạy lại, hạn giữ việc, lỗi gần nhất.
- Thử lại theo tham số; E-LIB mặc định 5 lần, cách 1, 5, 15, 30, 60 phút (HS-01).
- **Không giữ khoá CSDL trong lúc chạy việc lâu.** `worker` nhận việc, ghi hạn giữ việc rồi kết thúc giao dịch; gia hạn định kỳ. Máy chết thì việc tự trả lại hàng đợi.
- Một việc có thể chạy hai lần, nên mọi xử lý phải chịu được chạy lặp.
- Tách hàng đợi theo loại để OCR hoặc chuyển đổi không chặn email và phát hành.
- CONV-01 lấy việc qua API nội bộ của EDMS, không kết nối trực tiếp hàng đợi. Bộ chuyển đổi của bên thứ ba thay được mà không cần quyền CSDL.
- Dọn tác vụ cũ theo lịch để bảng không phình.
- **An toàn nội dung tác vụ (khắc phục F-08 bảo mật):** bảng tác vụ **chỉ chứa mã tham chiếu**, không đặt OTP, URL ký hay dữ liệu cá nhân ở dạng rõ (màn hình quản trị VII.11.03 đọc bảng này). **Tách tài khoản CSDL** riêng cho `serve`, `worker` và migration theo quyền tối thiểu. Khi chạy/chạy lại, **kiểm tra lại quyền và trạng thái phê duyệt** tại thời điểm chạy (tác vụ hẹn giờ có thể chạy sau khi quyền/phê duyệt đã bị thu hồi). Ghi nhật ký khi chạy lại hoặc tạm dừng.
- Thư viện: thử River (MPL-2.0) với bản garble; không chạy ổn định thì tự viết phần tối thiểu. Chốt ở SD-02.
- Chuyển sang RabbitMQ khi có hệ thống khác cần nhận sự kiện, hoặc hàng đợi làm chậm CSDL nghiệp vụ.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.4, 1.4.5, 1.4.6; HS-02 VII.4, VII.11, X.1.
- Tệp LICENSE của riverqueue/river trên GitHub (MPL-2.0), đọc 24/12/2026.
- Chưa có số đo hàng đợi; khả năng River chạy với garble chưa thử.
