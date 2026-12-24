# Yêu cầu bổ sung của khách hàng (Ban KHDN) — ghi nhận cho S1/S2

Các yêu cầu này do Ban KHDN nêu trong quá trình phân tích công nghệ ngày 24/12/2026, sau khi
đã có bản thuyết minh HS-01. Ghi lại để S1 (đặc tả yêu cầu) và S2 (thiết kế) đưa vào chính thức.
Nguồn chức năng: `HS-02-Danh-sach-chuc-nang.csv` (394 dòng, 10 phân hệ, 76 nhóm).

## 1. Lưới dữ liệu DataGrid (đã đưa vào ADR-003)
Mọi màn hình danh sách dùng DataGrid (AG Grid Community MIT) có **tra cứu và lọc ngay trên từng
cột** trong lưới; lọc/sắp xếp/phân trang đẩy xuống máy chủ; tra cứu bỏ dấu tiếng Việt. Đã kiểm chứng.

## 2. Phong cách giao diện (đã ghi ADR-003)
Bám mẫu https://khdn-vinaphone.vn. Môi trường chưa mở được trang (máy chủ trả 502); chờ khách
hàng gửi ảnh chụp để chốt bố cục/màu ở S1/S2. Không bịa nội dung trang.

## 3. Kiến trúc bắt buộc (đã đưa vào ADR-001)
**Clean Architecture module hoá + Interface (cổng) + Repository Pattern + Dependency Injection.**
Làm nền tảng dùng lại cho các hệ thống lớn. Áp cho phân tích, thiết kế, DEV-01 và mã Go.

## 4. Cơ sở dữ liệu (đã chốt ADR-004)
**PostgreSQL** (bản 17 cho phát hành; thử nghiệm đang chạy trên 16, kiểm thử lại trên 17 trước
phát hành). Không dùng hệ CSDL khác. Thuyết minh HS-01 nếu còn ghi hệ khác thì sửa theo (đưa vào
danh sách sửa HS-01).

## 5. Quản lý tài khoản và PHÂN QUYỀN CHI TIẾT (yêu cầu bắt buộc — cần đặc tả ở S1)
Admin tự cấu hình được trên giao diện, **không viết cứng trong mã**, theo hai lớp:

### 5.1. Quyền theo chức năng và thao tác (RBAC chi tiết tới thao tác)
- Phủ **mọi thao tác nghiệp vụ** của từng phân hệ, không chỉ xem/thêm/sửa/xoá. Gồm (ví dụ từ HS-02):
  **nhập/xuất Excel** (I.2.05 import thành viên, I.6.08 export/import tài liệu, I.1.07, I.12.03…),
  **bình luận / ý kiến** (II.4.01–II.4.08: thêm/sửa/xoá/phản hồi/đóng-mở/xuất phiếu ý kiến),
  **trình – kiểm tra – phê duyệt – phát hành** (II.1–II.3), uỷ quyền/điều phối (II.5), **tải tệp**,
  đóng/mở dự án, gán thời hạn lưu trữ, v.v.
- "Thẩm định": trong EDMS là bước **kiểm tra – phê duyệt hồ sơ** (phân hệ II, các vai Người kiểm
  tra / Người phê duyệt). Nếu khách hàng cần một bước "thẩm định" riêng biệt ngoài kiểm tra/phê
  duyệt, làm rõ ở S1 (câu hỏi mở).
- **Mỗi module tự KHAI BÁO danh mục quyền của mình** (mã quyền = chức năng × thao tác) khi nạp,
  để admin cấp/thu quyền được mà không sửa mã. Khớp kiến trúc mục 3 (mỗi module là một gói độc
  lập, tự đăng ký quyền qua giao diện cổng).

### 5.2. Quyền theo phạm vi dữ liệu (row/scope-level)
- Theo **dự án, đơn vị, thư mục, bộ hồ sơ, hồ sơ**. HS-02 đã có khái niệm "theo quyền được cấp"
  cho Thành viên dự án.
- **Kiểm tra quyền ở máy chủ cho MỌI đường ra dữ liệu:** dữ liệu trả về lưới DataGrid, kết quả
  tìm kiếm, và tải tệp. Áp lọc phân quyền **sau** bộ lọc người dùng của lưới (liên quan phát hiện
  bảo mật F-15 vòng 2: danh sách trắng cột/toán tử, tham số hoá, không để client bỏ qua lọc phân
  quyền). Chi tiết ở SD-04 (API lọc) và SD-01.

## 6. Trả lời câu hỏi "nhập/xuất Excel, thẩm định có trong đợt 1 không?" (theo PM-01 phân đợt)
- **Có trong đợt 1:**
  - Kiểm tra – phê duyệt hồ sơ (II.1–II.6), gồm ý kiến/bình luận (II.4) → "thẩm định" ở nghĩa
    kiểm tra–phê duyệt nằm trong đợt 1.
  - Nhập/xuất Excel của: thành viên dự án (I.2.05/06), tài liệu trong bộ hồ sơ (I.6.08), export
    danh sách dự án/bộ hồ sơ (I.1.07, I.5.02), export lịch sử (I.7.06) → thuộc I.1–I.8 (đợt 1).
  - Quản lý tài khoản, phân quyền, danh mục cốt lõi (đợt 1, phân hệ VI/VIII).
  - Bình luận trực tiếp trên PDF/tệp văn phòng/ảnh (đợt 1).
- **Sang đợt 2:** import/export danh mục hồ sơ (I.12.03); báo cáo, dashboard, tìm toàn văn.
- **Sang đợt 3:** bình luận trên CAD/3D (chỉ nghiệm thu yêu cầu "bình luận mọi loại tài liệu" sau
  đợt 3); ký số; hồ sơ hoàn thành công trình.
- Phân quyền chi tiết (mục 5) là nền của đợt 1 vì tài khoản/phân quyền thuộc đợt 1; ma trận quyền
  đầy đủ lập từ HS-02 ở S1.

## 7. Mô hình tổ chức cấu hình được (yêu cầu bắt buộc — nền cho phân quyền & quy trình động)
Nền tảng triển khai cho **doanh nghiệp lớn (Tập đoàn, Tổng công ty)**, nên phải có **mô hình cơ cấu
tổ chức cấu hình được trên giao diện**, triển khai linh hoạt theo cơ cấu của từng doanh nghiệp:
- **Cây tổ chức đa cấp**, số cấp tuỳ biến: ví dụ Tập đoàn → Tổng công ty → Đơn vị/Công ty thành viên
  → Phòng/Ban → Tổ/Nhóm. Mỗi nút có mã, tên, loại cấp, nút cha; **chức danh/vị trí** gắn vào nút.
- **Phân quyền gắn với tổ chức (Lớp 2 mở rộng):** phạm vi dữ liệu theo **nút tổ chức** (đơn vị, phòng
  ban) có **kế thừa xuống cây**; gán vai trò theo nút tổ chức; người dùng thuộc một hay nhiều nút.
  Đây là chi tiết của SCOPE.ORG (trước để ngỏ ở CH-S1-03) — nay **bật trong nền tảng đợt 1**.
- **Quy trình động gắn với tổ chức:** bước duyệt có thể cử người theo **vị trí/quan hệ tổ chức** (ví
  dụ "trưởng đơn vị của người trình", "phòng kỹ thuật của dự án"), không gán cứng tên người; khi đổi
  nhân sự/tổ chức, luồng vẫn đúng. Module quy trình (ADR-014, tự xây Go) đọc mô hình tổ chức để phân giải người thực hiện.
- Module **tổ chức** là gói độc lập theo ADR-001 (Interface + Repository + DI), **dùng lại** cho phân
  hệ văn bản và các hệ thống khác.
- Thiết kế đa đơn vị/đa pháp nhân: dữ liệu, danh mục, quy trình có thể dùng chung hoặc riêng theo nút.
