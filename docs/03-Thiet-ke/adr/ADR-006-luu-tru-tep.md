# ADR-006: Lựa chọn kho lưu trữ tệp

- **Thành phần:** Lưu trữ tệp
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** SeaweedFS (Apache 2.0) sau File Storage Gateway, giao tiếp S3; 6 ổ đĩa đặt trong RAID6 hoặc ZFS RAIDZ2
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

Quy hoạch 15 TB trong 3 năm, tệp tới 2 GB, mã hoá khi lưu, một máy chủ OBJ-01 có 6 ổ 4 TB, chịu lỗi 2 ổ (HS-01 mục 1.4.5, 2.6).
HS-01 chọn MinIO AIStor Free. Danh mục chuẩn chỉ cho dùng AIStor khi có bản quyền thương mại, và không dùng bản MinIO cộng đồng.

## Phương án

### Phương án 1: SeaweedFS, một máy chủ

- Có S3 multipart, phiên bản, Object Lock, mã hoá phía máy chủ; chạy được một máy chủ.
- Siêu dữ liệu lưu trong PostgreSQL (CSDL riêng), nên dùng chung cơ chế dự phòng và sao lưu.

### Phương án 2: MinIO AIStor Free (theo HS-01)

- Mã hoá sửa sai (erasure coding) và quản trị đầy đủ cho một máy chủ.
- Vi phạm danh mục chuẩn vì không có bản quyền thương mại; không được phân phối lại; T&T phải tự đăng ký; chính sách của hãng đã đổi nhiều lần.

### Phương án 3: MinIO AIStor Enterprise

- Có hỗ trợ của hãng, mở rộng cụm tốt.
- Thuê bao có phí; chưa có báo giá.

### Phương án 4: Ceph RGW

- Bền vững ở quy mô lớn, có trong danh mục.
- Cần nhiều máy chủ và kỹ năng riêng, vượt nhu cầu một máy chủ 15 TB.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | PA4 | Căn cứ chính |
|---|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 4 | 5 | 4 | PA1 cần RAID ở dưới để chịu lỗi 2 ổ |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 3 | 5 | 5 | PA2 giới hạn một máy chủ |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 5 | 4 | PA3 được hãng vá lỗi theo hợp đồng |
| 4. Giấy phép & pháp lý (10%) | 5 | 1 | 3 | 4 | PA2 không hợp danh mục |
| 5. Độ trưởng thành & cộng đồng (10%) | 3 | 4 | 4 | 5 | PA1 phụ thuộc nhóm phát triển chính nhỏ |
| 6. Năng lực đội ngũ (10%) | 3 | 3 | 3 | 2 | Chưa khảo sát đội |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 4 | 1 | 2 | PA3 thuê bao; PA4 thêm máy chủ |
| 8. Vận hành on-premise & hỗ trợ (5%) | 4 | 4 | 4 | 1 | PA4 vận hành phức tạp |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 1 | 4 | 5 | PA1, PA4 có trong danh mục |
| **Tổng điểm** | **4,05** | **3,30** | **4,00** | **3,75** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. PA2 bị loại do danh mục chuẩn.
PA3 có điểm gần PA1 (4,00 vs 4,05, cách 0,05).

**Độ nhạy (khắc phục F-10):** khoảng cách PA1–PA3 chỉ 0,05 điểm; chênh lệch nằm ở tiêu chí 4 (Giấy phép, PA1=5 vs PA3=3) và 7 (TCO, PA1=5 vs PA3=1) bù lại tiêu chí 1,2,3,5 (PA3 cao hơn). Nếu T&T chấp nhận chi phí thuê bao (nâng tiêu chí 7 của PA3) thì PA3 vượt PA1. Vì cả hai đều dùng S3, **đảo chiều không ảnh hưởng mã nguồn**: nếu T&T cần hãng hỗ trợ và chấp nhận chi phí, PA3 là lựa chọn hợp lệ.

## Hệ quả

- **Không chuyển nguyên câu "erasure coding chịu lỗi 2 ổ" của HS-01 sang SeaweedFS.** Cơ chế của SeaweedFS khác: chia khối dữ liệu cũ thành 10+4 mảnh, thường rải trên nhiều máy. Với 6 ổ trên một máy, hai ổ hỏng có thể mất quá 4 mảnh.
- Vì vậy khả năng chịu lỗi 2 ổ do RAID6 hoặc RAIDZ2 đảm nhận, dung lượng dùng được khoảng 16 TB. Ưu tiên RAIDZ2 vì phát hiện được dữ liệu hỏng âm thầm. SD-05 chốt sau khi biết ổ đĩa ảo hay ổ gắn trực tiếp.
- Dung lượng 14 TB vượt mức cảnh báo 80% của 16 TB; phải lên lịch thêm ổ trước cuối năm thứ ba.
- Ứng dụng quản lý phiên bản. Mỗi phiên bản là một đối tượng tên UUID, không ghi đè; bật Object Lock cho bản đã phát hành sau khi thử.
- Mọi tệp đi qua Gateway: kiểm tra loại tệp theo nội dung, giới hạn kích thước, quét ClamAV, mã băm SHA-256, URL ký hết hạn sau 15 phút. **URL ký chỉ dùng trong mạng nội bộ** cho CONV-01/worker; tải/đọc của người dùng luôn đi qua Gateway để kiểm tra quyền và ghi nhật ký.

### Bảo vệ kho tệp SeaweedFS (QUYẾT ĐỊNH — khắc phục F-04 bảo mật)

ADR này **quyết định** (không để trống) các biện pháp sau; `security.toml` mặc định của SeaweedFS (khoá JWT trống, `CORS *`, bật liệt kê thư mục filer, REST master chưa bảo vệ) **không** được dùng:
1. **Phân vùng mạng:** chỉ mở cổng **S3 có TLS** cho APP-01/02 và CONV-01. `master`, `volume`, `filer` chỉ nghe địa chỉ nội bộ, chặn bằng tường lửa; không phơi ra mạng người dùng.
2. **Xác thực giữa các thành phần:** đặt đủ **khoá JWT**, bật **mTLS** nội bộ, cấp **danh tính S3 riêng cho từng dịch vụ** (APP, CONV, worker) theo quyền tối thiểu. `CORS` theo tên miền cụ thể, không `*`. Tắt liệt kê thư mục filer.
3. **Mã hoá khi lưu:** chọn **SSE-KMS với OpenBao** (ưu tiên), hoặc SSE-S3 với **KEK tách khỏi CSDL và bản sao lưu**. Không để khoá nằm chung với siêu dữ liệu trong cùng một bản sao lưu.
4. **Sao lưu:** mã hoá bản sao lưu bằng **khoá khác** với khoá dữ liệu; có quy trình khôi phục khoá. Tránh `-encryptVolumeData` đặt khoá trong siêu dữ liệu PostgreSQL rồi sao lưu cả hai sang BAK-01 (khoá đi cùng dữ liệu).
5. **Kiểm thử:** thử **truy cập không xác thực vào mọi cổng** (master, volume, filer, S3) phải bị từ chối.
6. Object Lock chặn sửa/xoá qua S3 nhưng **không** chặn người có root trên OBJ-01; tính bất biến pháp lý dựa vào chuỗi băm + anchor + ký số ở ADR-004/012.

### Cô lập bộ đọc/chuyển tệp (QUYẾT ĐỊNH — khắc phục F-06 bảo mật)

Tệp do đối tác gửi được LibreOffice, Poppler, Tesseract, ClamAV, bộ chuyển đổi CAD phân tích — đều là bề mặt tấn công. Quyết định:
1. **Container xử lý tệp cô lập:** không mạng, không chạy root, hệ tệp chỉ đọc, bỏ hết capability, bật seccomp, giới hạn CPU/RAM/thời gian; **không chứa bí mật CSDL**.
2. **ClamAV:** mặc định không quét tệp > 100 MB (`MaxFileSize`, `MaxScanSize`) và không quét được tệp gần/trên 2 GB. Đặt giới hạn phù hợp, **bật `AlertExceedsMax`**; thêm trạng thái **"chưa quét được"** — tệp vượt giới hạn **không** được coi là sạch.
3. **Khu cách ly:** giữ tệp ở khu cách ly tới khi có kết quả quét; chỉ phát hành khi "sạch".
4. **Chống cạn tài nguyên:** giới hạn tỉ lệ giải nén (chống nén bom), số trang, kích thước mô hình.
5. **Kiểm thử:** EICAR đặt trong tệp > 100 MB và gần 2 GB; xác nhận rơi vào trạng thái "chưa quét được" đúng cách. (Khắc phục F-14 doc về giới hạn kích thước ClamAV.)

- Sao lưu phải khớp thời điểm giữa CSDL ứng dụng, CSDL siêu dữ liệu và tệp. Mất siêu dữ liệu là mất cách tìm tệp.
- RPO tệp hiện là 24 giờ. Đề nghị sao lưu nhiều lần trong ngày (CH-10).
- **RTO — tách hai kịch bản (khắc phục F-04 doc):** HS-01 ghi "RTO 8 giờ" là **không khả thi khi mất toàn bộ kho**. Cần tách:
  - *Máy hỏng, đĩa còn (hoặc hỏng ≤ 2 ổ):* RAID6/RAIDZ2 phục hồi tại chỗ, RTO ngắn — mục tiêu 8 giờ hợp lý.
  - *Mất toàn bộ dữ liệu (phải chép lại từ sao lưu):* mạng nội bộ 1 Gbps (HS-01 mục 1.4.2) chép 14 TB **≈ 35 giờ** (đo nội bộ ~350 MB/s cho thấy nút cổ chai là mạng/đĩa, không phải phần mềm — `KQ-thu-nghiem-bo-sung` mục 3); trong 8 giờ chỉ được ~3,2 TB.
  - *Giải pháp (chọn 1):* kho dự phòng nóng, hoặc mạng/đường sao lưu 10 Gbps, hoặc **đổi cam kết RTO** cho kịch bản mất toàn kho. Đưa vào **danh sách sửa thuyết minh** (HS-01 mục 1.4.5) và chốt RTO thực theo băng thông khách hàng ở **SD-05**.
- **Phải thử trước khi duyệt:** tải tiếp tệp 2 GB (**đã đạt** bản thường vòng 2; lưu ý `InvalidPart` khi multipart đồng thời 4 phần trên bản SeaweedFS thử nghiệm là điểm nhạy cảm cấu hình — chốt Concurrency/checksum phần ở S2 và kiểm thử tải lại ở S4), rút 2 ổ đĩa, khôi phục toàn bộ kho, mã hoá khi lưu.

## Nguồn và điểm cần kiểm tra lại

- README seaweedfs/seaweedfs, đọc 24/12/2026: Apache 2.0, SSE, phiên bản, Object Lock, kho siêu dữ liệu PostgreSQL, chạy một nút, cổng S3 8333.
- MinIO bản cộng đồng đã archived năm 2026 (dev.to/rosgluk; danh mục chuẩn). HS-01 mục 2.5.5: điều kiện AIStor Free.
- Cần kiểm tra lại: cách rải mảnh của SeaweedFS trên một máy nhiều ổ, tính năng chỉ có ở bản Enterprise, giá AIStor.
