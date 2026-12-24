# Tóm tắt LÕI NỀN TẢNG — để khách hàng xem (EDMS, đợt 1)

Tài liệu ngắn (dành cho người quản lý) giải thích phần "lõi nền tảng" của hệ thống. Chi tiết kỹ thuật ở
SD-02 (thiết kế chi tiết lõi) và SD-01 (kiến trúc). Bản này tóm tắt, chưa thẩm định.

## 1. Nền tảng (Platform) và module nghiệp vụ

Chúng tôi xây **một nền tảng (Platform)** để sau này phát triển nhiều module quản trị doanh nghiệp (ví dụ phân
hệ văn bản, hợp đồng…). **Quản lý hồ sơ dự án (EDMS) là module nghiệp vụ đầu tiên.**

Hệ thống tách làm **hai tầng**:
- **Lõi dùng chung** (làm một lần, dùng lại cho mọi module sau): tổ chức, tài khoản, phân quyền, quy trình, tệp,
  bình luận, thông báo, nhật ký, lưới dữ liệu.
- **Module nghiệp vụ** (EDMS và các module sau): dùng lõi, **không** làm lõi phụ thuộc ngược lại.

Nhờ vậy, làm module mới chủ yếu là **khai báo và cấu hình**, không phải viết lại phần dùng chung. Đây là lý do
chúng tôi đầu tư làm **Quản trị hệ thống và Quản trị tài khoản thật chuẩn** ngay từ đầu.

## 2. Phân quyền hai lớp + tự khai báo quyền

- **Lớp 1 — làm được gì:** mỗi chức năng (xem, thêm, sửa, nhập Excel, trình, kiểm tra, phê duyệt, phát hành, tải
  tệp…) là một "quyền". Admin bật/tắt quyền cho từng vai trò **trên giao diện**, không phải nhờ lập trình viên.
- **Lớp 2 — làm trên phạm vi dữ liệu nào:** toàn hệ thống / đơn vị (nút tổ chức, có kế thừa xuống nhánh con) /
  dự án / thư mục / bộ hồ sơ / tài liệu.
- Một thao tác chỉ được phép khi **có quyền (Lớp 1) VÀ dữ liệu nằm trong phạm vi được giao (Lớp 2)**. Cả hai
  **luôn kiểm ở máy chủ**, kể cả khi xem lưới dữ liệu, tìm kiếm hay tải tệp — người dùng không thể lách bằng
  thao tác trên trình duyệt.
- **Tự khai báo quyền:** mỗi module khi cài vào sẽ **tự báo danh sách quyền của nó**; quyền tự xuất hiện trên
  màn hình cấp quyền. Thêm module mới **không cần sửa phần lõi**.

## 3. Tài khoản, đăng nhập, OTP, phiên làm việc

- Đợt 1 dùng **tài khoản nội bộ**; **đối tác đăng nhập có mã OTP** (dùng một lần, hết hạn ≤10 phút, tối đa 5 lần
  thử). Mật khẩu lưu dạng mã hoá một chiều; OTP không lưu dạng rõ.
- **Phiên làm việc an toàn:** tự hết hạn sau 15 phút không dùng và có hạn tối đa; chống giả mạo thao tác (CSRF);
  admin có thể **buộc kết thúc phiên** của một người.
- Đăng nhập bằng Active Directory để **đợt sau**; hiện đã chừa sẵn chỗ ghép vào mà không phải sửa nghiệp vụ.

## 4. Quản trị hệ thống

Admin cấu hình **tham số hệ thống, danh mục dùng chung, cấu hình đơn vị/giao diện, cấu hình thông báo, vai trò &
quyền**. Hệ thống ghi **nhật ký không thể sửa (băm móc xích)** — mọi thao tác quan trọng đều lưu lại và có thể
**kiểm tra tính toàn vẹn**: nếu ai đó cố sửa lịch sử, hệ thống phát hiện được.

## 5. Vì sao thiết kế này dùng lại được cho module sau

- Lõi (tổ chức, phân quyền, quy trình…) **không dính nghiệp vụ hồ sơ**, nên phân hệ **văn bản** sau này dùng
  ngay cơ cấu tổ chức, phân quyền và **kế thừa cách định nghĩa luồng quy trình** — đúng yêu cầu đã nêu.
- **Mô hình tổ chức cấu hình được** cho Tập đoàn/Tổng công ty: tự định nghĩa số cấp, tên cấp, nhánh; phân quyền
  và quy trình bám theo cơ cấu thật của doanh nghiệp, **không phải lập trình lại cho từng dự án**.
- **Quy trình động:** luồng nghiệp vụ cấu hình trên giao diện; đổi nhân sự/tổ chức không phải sửa luồng; sửa
  luồng không ảnh hưởng hồ sơ đang chạy.

## 6. Các điểm chờ khách hàng chốt

- **CH-S2-08 — Đa pháp nhân:** nhiều pháp nhân trong một Tập đoàn có **dùng chung hay tách riêng** danh mục,
  vai trò, quy trình? Ảnh hưởng quy tắc nhìn chéo giữa các pháp nhân.
- **CH-S2-09 — Dự án gắn với nút tổ chức nào:** để quy trình tự tìm đúng "phòng kỹ thuật của dự án"; và làm rõ
  "nhóm người dùng" có khác "đơn vị tổ chức" không.
- **CH-S2-07 — Cơ cấu tổ chức:** đợt 1 giả định mỗi đơn vị có **một đơn vị cha**. Nếu cần mô hình ma trận (một
  đơn vị thuộc nhiều cha) thì cho biết để điều chỉnh.
