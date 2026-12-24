# Kết quả thử nghiệm bổ sung (vòng 2) — nền tảng máy chủ và lưới dữ liệu

Mục đích: khép lại các phát hiện F-02/F-03/F-04/F-05/F-06 của xem xét vòng 1, và kiểm chứng
yêu cầu mới của khách hàng về DataGrid lọc/tra cứu ngay trên lưới. Mọi số đo dưới đây chạy
trên máy thử nghiệm 4 nhân, 16 GB RAM, đĩa SSD, không phải cấu hình sản xuất.

## 0. Môi trường (ghi để truy vết — khắc phục F-02)
- Go: `go version go1.27.5 linux/amd64`
- garble: `mvdan.cc/garble v0.18.0`
- Lệnh dựng che mã: `garble -literals build -trimpath -ldflags="-s -w" -o p2 .`
  (có `-literals`, **không** `-tiny` để giữ được stack trace khi vận hành)
- SeaweedFS: `version 30GB 4.59 … linux amd64` (máy chủ tệp thử nghiệm, cổng S3 8333)
- PostgreSQL 16 cục bộ, CSDL `poc`
- Mã nguồn thử nghiệm kèm theo: `ma-nguon/poc-go2/` (máy chủ Go), `ma-nguon/poc-luoi/` (lưới React)

## 1. Đóng dấu PDF bằng phông tiếng Việt nhúng sẵn (pdfcpu)
- Lệnh: `./p2 dau` → đóng dấu "ĐÃ PHÁT HÀNH PH-0001" màu đỏ, góc trên phải, lên PDF có sẵn.
- Kết quả: `dong dau OK 94215`; `pdftotext` đọc lại thấy đúng dấu và nội dung gốc tiếng Việt
  ("Bản vẽ gốc", "Kết cấu tầng 2").
- Khắc phục lỗi vòng 1: phải `api.EnsureDefaultConfigAt(dir)` để nạp phông người dùng nhúng
  sẵn (DejaVuSans) vào kho cấu hình trước khi tạo watermark; nếu không, pdfcpu báo
  "DejaVuSans is unsupported". Phông được nhúng trong mã nguồn bằng `//go:embed`, không phụ
  thuộc phông hệ điều hành khách hàng.

## 2. Bình luận tức thời — SSE + PostgreSQL LISTEN/NOTIFY (khắc phục F-06)
- Kịch bản: 100 phiên SSE đồng thời, máy chủ phát 50 sự kiện qua `pg_notify`.
- Lệnh: `./p2 sse` (bản che mã) → `su kien nhan 5000 p95 1.033778ms lon nhat 8.830612ms`.
- Kết luận: 100 × 50 = 5000 lượt nhận đủ, không mất sự kiện; độ trễ p95 ≈ 1 ms, lớn nhất
  < 9 ms. Kênh đẩy chọn **SSE một chiều** (máy chủ → trình duyệt) cho bình luận và trạng thái
  "đang xem"; thao tác người dùng vẫn đi qua REST. Không cần WebSocket cho đợt 1.

## 3. Tải và đọc tệp lớn 2 GB qua S3 (SeaweedFS) (khắc phục F-04/F-05)
- Lệnh: `./p2 s3` (bản che mã) và `./t s3` (bản thường).
- Kết quả bản thường: `tai len 2GB 5.862s`, `doc lai 2147483648 ma bam khop: true`,
  `doc theo khoang: true` (đọc đúng theo dải byte — phục vụ xem trước/đọc một phần).
- Luồng dữ liệu: nguồn **không tua lại được** (streaming), tải lên nhiều phần
  (PartSize 10 MB, Concurrency 4) → 2 GB không nạp hết vào RAM.
- Lưu ý kỹ thuật đã ghi nhận: khi bật đồng thời 4 phần lên SeaweedFS thử nghiệm thỉnh thoảng
  gặp `InvalidPart` ở bước hoàn tất multipart (SeaweedFS log: "part N has no entry"). Đây là
  điểm nhạy cảm đồng thời của bản SeaweedFS thử nghiệm, **không phải** giới hạn của Go/SDK:
  bản dựng thường (`./t s3`) và phép thử `s3t` với mọi cấu hình checksum (bắt buộc/khi hỗ trợ),
  mọi kích thước (30 MB…1.2 GB), nguồn tua được và không tua được đều ĐẠT. Thiết kế S2 sẽ chốt
  cấu hình (giảm Concurrency hoặc bật checksum phần) và kiểm thử tải lại ở S4.
- RTO: tốc độ nội bộ ~350 MB/s cho thấy nút cổ chai là mạng/đĩa khách hàng, không phải phần
  mềm. SD-05 phải tính RTO thực theo băng thông sao lưu khách hàng (14 TB @ 1 Gbps ≈ 35 giờ,
  không thể cam kết 8 giờ nếu chỉ phục hồi tuần tự qua 1 Gbps).

## 4. Che mã nguồn — kiểm tra chuỗi lộ (khắc phục F-03)
Tìm trong tệp nhị phân `p2` (đã che) các tên hàm nghiệp vụ và thông báo:
```
dongDau: 0    khoTep: 0    tucThoi: 0
PHÁT HÀNH: 0  dong dau OK: 0  pg_notify: 0  DejaVuSans: 1
```
- Mọi tên hàm nghiệp vụ và chuỗi thông báo tiếng Việt: 0 lần xuất hiện (đã che bằng `-literals`).
- Còn lại `DejaVuSans` (1 lần): tên phông chuẩn mà pdfcpu tra cứu lúc chạy, không phải logic
  nghiệp vụ — chấp nhận được.
- Kích thước: `p2` 72 MB (che mã), `t` 28 MB (thường).
- Ghi chú trung thực (theo rà soát bảo mật vòng 1): che mã **không** làm mất tên trường JSON
  của API và tên cột CSDL (chúng cần cho giao tiếp), và không chống được phân tích bộ nhớ tiến
  trình lúc chạy. Che mã là rào cản đọc hiểu, **không** phải mã hoá. Đã nêu đúng mức trong ADR.

## 5. Lưới dữ liệu DataGrid lọc/tra cứu ngay trên lưới (yêu cầu mới của khách hàng)
Thư viện: **AG Grid Community 37.0.0 (giấy phép MIT, miễn phí)** + React 19 + Ant Design 6.
- Dữ liệu thử: 100.000 hồ sơ, **lọc và sắp xếp phía máy chủ** (Infinite Row Model), tải theo
  khối 100 dòng.
- Kiểm chứng bằng trình duyệt thật (ảnh `ma-nguon/poc-luoi/luoi.png`), 0 lỗi/cảnh báo console:
  - Ô lọc ngay dưới tiêu đề từng cột (floating filter): văn bản, số, ngày, và **bộ lọc chọn
    nhiều giá trị** (thay cho Set Filter vốn thuộc bản Enterprise — tự dựng bằng Ant Design,
    không tốn bản quyền).
  - Gõ "ban ve ket cau" (không dấu) lọc đúng "Bản vẽ kết cấu" → **tra cứu bỏ dấu tiếng Việt**
    (máy chủ sẽ dùng cột sinh `unaccent` + chỉ mục ở CSDL).
  - Mỗi thao tác lọc/sắp xếp gửi `filterModel` + `sortModel` xuống máy chủ: tổng số 100.000 →
    20.000 (lọc tên) → 5.000 (thêm lọc trạng thái) → sắp xếp theo mã. API lọc phía máy chủ là
    hợp đồng bắt buộc trong SD-04.
- Kích thước gói: app đầy đủ 1.6 MB, **nén gzip 507 KB** — chấp nhận cho mạng nội bộ; đợt sau
  tách mã theo tuyến nếu cần.
- Kết luận giấy phép: **không cần mua bản quyền lưới**. Các tính năng khách hàng yêu cầu (lọc
  từng cột, tra cứu trong lưới, phân trang/cuộn vô hạn phía máy chủ) đều nằm trong bản MIT.
  Bản Enterprise chỉ cần cho pivot/gộp nhóm/xuất Excel từ lưới — không thuộc phạm vi đợt 1.
