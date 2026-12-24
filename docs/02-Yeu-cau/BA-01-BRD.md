# BA-01 — Tài liệu yêu cầu nghiệp vụ (BRD) — EDMS, ĐỢT 1

- Mã tài liệu: BA-01 (bản dự thảo S1)
- Chuẩn áp dụng: ISO/IEC/IEEE 29148:2018 (tài liệu yêu cầu nghiệp vụ), ISO 19650 (vòng đời hồ sơ/CDE), Quyết định 671/QĐ-BTTTT.
- Phạm vi tài liệu: ĐỢT 1 của phần mềm Quản lý hồ sơ dự án (EDMS) cho Tập đoàn T&T.
- Nguồn: HS-01 (Thuyết minh giải pháp), HS-02 (Danh sách chức năng, 394 dòng), PM-01 (Kế hoạch dự án), YC-bo-sung-khach-hang (24/12/2026), ADR-001/003/004.
- Trạng thái: DỰ THẢO, chờ thẩm định. Đặt tại thư mục staging `edms-dot1/` vì cổng S1 chưa mở; chưa baseline.

## 1. Bối cảnh và mục tiêu nghiệp vụ

### 1.1. Bối cảnh

EDMS (Engineering Document Management System) là môi trường dữ liệu chung (CDE) theo ISO 19650 cho toàn bộ hồ sơ thiết kế, hồ sơ kỹ thuật của các dự án đầu tư xây dựng của Tập đoàn T&T: từ khi lập hồ sơ → kiểm tra → phê duyệt → phát hành → lưu trữ. Hồ sơ được quản lý tập trung, có mã định danh thống nhất, có phiên bản, lịch sử thay đổi và truy cập theo phân quyền (HS-01 mục 1.1).

Phạm vi sử dụng hiện tại: các phòng ban dự án của công ty mẹ (khoảng 100 người dùng), cùng tư vấn và nhà thầu được mời. Hạ tầng định cỡ 300 tài khoản, 100 phiên đồng thời, 15 TB hồ sơ trong 3 năm (HS-01 mục 1.4.1).

### 1.2. Mục tiêu nghiệp vụ (đo được)

- MT-01: Quản lý tập trung hồ sơ dự án theo vòng đời ISO 19650, mỗi lần phát hành gắn mã mục đích sử dụng và số lần sửa đổi (Revision); bản cũ tự chuyển trạng thái "Bị thay thế".
- MT-02: Số hoá quy trình kiểm tra – phê duyệt (thẩm định) trên nền bộ máy quy trình, có ý kiến kiểm tra và bình luận trực tiếp trên tài liệu.
- MT-03: Phân quyền chi tiết tới thao tác và tới phạm vi dữ liệu, admin tự cấu hình trên giao diện, không viết cứng trong mã (YC mục 5).
- MT-04: Phục vụ 100 phiên đồng thời; 95% thao tác thông thường phản hồi trong 3 giây (HS-01 mục 1.4.3).

## 2. Phạm vi đợt 1

Theo PM-01 mục 2.4, đợt 1 gồm **50 nhóm chức năng** của HS-02:

**Trong đợt 1:**
- I QUẢN LÝ HỒ SƠ DỰ ÁN: I.1–I.8, I.10 (dự án, thành viên, cây thư mục, phân quyền thư mục/bộ hồ sơ, bộ hồ sơ, tài liệu và phiên bản, xem trực tuyến 2D/văn phòng/ảnh, thùng rác).
- II KIỂM TRA – PHÊ DUYỆT HỒ SƠ: II.1–II.6 (trình, việc của tôi, xử lý bước kiểm tra–phê duyệt, ý kiến kiểm tra, điều phối/uỷ quyền, bình luận trực tiếp).
- III PHÁT HÀNH HỒ SƠ: III.1–III.4 (tiếp nhận chờ phát hành, phát hành, hồ sơ phát hành cho tôi, sổ phát hành).
- IV QUẢN LÝ QUY TRÌNH: IV.1–IV.3 (danh sách quy trình, cấu hình bước, áp dụng cho dự án).
- VI DANH MỤC DÙNG CHUNG: VI.1–VI.17, VI.19 (các danh mục cốt lõi, mẫu cấu trúc, quy tắc mã/tên tệp, mẫu dấu, cơ cấu tổ chức, trường thông tin, trạng thái, mã kết quả kiểm tra).
- VII QUẢN TRỊ HỆ THỐNG: VII.1–VII.5, VII.8 (tài khoản, nhóm, vai trò–phân quyền, nhật ký, tham số/mẫu thông báo/phiên, vai trò dự án và mức quyền thư mục).
- VIII TIỆN ÍCH NGƯỜI DÙNG: VIII.1, VIII.2 (đăng nhập/phiên, thông tin cá nhân và thông báo).
- IX TÍCH HỢP HỆ THỐNG: IX.4 (module tích hợp bộ chuyển đổi: cấu hình, gửi tệp, nhận kết quả, chuyển đổi lại).
- X DỊCH VỤ NỀN TẢNG: X.1 (kiểm soát truy cập, nhật ký, lưu tệp/quét mã độc, sinh mã, bộ máy quy trình, tính hạn, thông báo, tác vụ nền, đóng dấu PDF, chỉ mục, sao lưu, đa ngôn ngữ/thiết bị).

**Ngoài đợt 1 (nêu để khoanh vùng, không đặc tả ở S1 đợt 1):**
- Đợt 2: I.9, I.11, I.12; II.7, II.8; III.5, III.6; IV.4; V.1–V.3; VI.18; VIII.3; IX.1, IX.2 (kế hoạch danh mục, đối tác nộp hồ sơ, RFI/thay đổi thiết kế, báo cáo, dashboard, tìm toàn văn, đăng nhập AD, Exchange).
- Đợt 3: I.13, I.14; II.9; VII.6, VII.7, VII.9–VII.12; IX.3, IX.5 (E-LIB, xem 3D/CAD, ký số, hồ sơ hoàn thành công trình, đóng dự án, quản trị nâng cao).

**Lưu ý phạm vi (PM-01 mục 2.4):** đợt 1 chỉ xem và bình luận trên PDF, tệp văn phòng, ảnh; xem 2D/văn phòng. Trình xem CAD và 3D (I.8.04–I.8.06, II.4.02, II.6.03, II.6.15) hoàn thành ở đợt 3 — yêu cầu "bình luận trên mọi loại tài liệu" chỉ nghiệm thu sau đợt 3. Đăng nhập AD và email thông báo hoàn thành ở đợt 2; đợt 1 dùng tài khoản nội bộ và thông báo trong ứng dụng.

## 3. Danh sách Actor / vai trò

Phân loại theo Quyết định 671/QĐ-BTTTT (đơn giản/trung bình/phức tạp theo mức độ tương tác và số giao dịch). Nguồn: cột "Đối tượng sử dụng" của HS-02.

| Mã | Actor / vai trò | Loại (671) | Mô tả | Nguồn HS-02 |
|---|---|---|---|---|
| AC-01 | Quản lý dự án | Phức tạp | Khởi tạo/cấu hình dự án, quản lý thành viên, phân quyền, đóng/mở, điều phối công việc | I.1, I.2, I.10, I.14, II.5 |
| AC-02 | Người lập hồ sơ | Phức tạp | Lập bộ hồ sơ, tải tài liệu, khoá/trả tệp, trình vào quy trình, nhập/xuất Excel | I.5, I.6, II.1 |
| AC-03 | Người kiểm tra | Trung bình | Xử lý bước kiểm tra, ý kiến kiểm tra, duyệt Đạt/Trả lại | II.3, II.4 |
| AC-04 | Người phê duyệt | Trung bình | Phê duyệt (thẩm định) tại bước duyệt, trả lại | II.3, II.4 |
| AC-05 | Đầu mối phát hành | Phức tạp | Kiểm tra điều kiện, phát hành, sổ phát hành, bản đóng dấu | III.1–III.4, I.9 |
| AC-06 | Thành viên dự án | Trung bình | Thao tác theo quyền được cấp (Lớp 2) trên dự án/thư mục/bộ hồ sơ | nhiều nhóm "theo quyền được cấp" |
| AC-07 | Người nhận phát hành | Đơn giản | Xem và xác nhận đã nhận hồ sơ phát hành cho mình | III.3 |
| AC-08 | Quản trị nghiệp vụ | Phức tạp | Quản lý danh mục dùng chung, quy trình, mẫu cấu trúc, quy tắc mã | VI.*, IV.1–IV.2 |
| AC-09 | Quản trị hệ thống | Phức tạp | Tài khoản, nhóm, vai trò–phân quyền, nhật ký, tham số, cơ cấu tổ chức | VII.* |
| AC-10 | Mọi người dùng (đã đăng nhập) | Đơn giản | Đăng nhập, Việc của tôi, thông tin cá nhân, thông báo, tra cứu dự án theo quyền | VIII.*, II.2 |
| AC-11 | Tài khoản đối tác (tư vấn, nhà thầu) | Trung bình | Đăng nhập OTP; bình luận nếu được cấp quyền; (nộp hồ sơ, chia sẻ ngoài thuộc đợt 2) | VIII.1, II.6 |
| AC-SYS | Hệ thống (xử lý tự động) | — | Dịch vụ nền tảng X.1 chạy tự động, không phải người dùng | X.1 |

> Ghi chú: cột "Đối tượng sử dụng" của HS-02 có một số dòng ghép/lặp vai trò (ví dụ "Quản lý dự án" xuất hiện hai lần ở I.1). Cần chuẩn hoá danh mục vai trò khi đặc tả SRS (xem CH-S1-04).

## 4. Các quy trình nghiệp vụ chính đợt 1

### 4.1. Vòng đời hồ sơ theo ISO 19650 (CDE)

Hồ sơ đi qua các vùng trạng thái: **Đang soạn (WIP) → Đang xử lý/Shared → Đã phát hành (Published) → Lưu trữ (Archive)** (HS-01 mục 1.1). Luồng chính đợt 1:

1. **Lập (AC-02):** tạo bộ hồ sơ (I.5), tải tài liệu, mã tự sinh, kiểm tra tên tệp, khoá sửa (I.6), quản lý phiên bản (I.7). Hồ sơ đang soạn chỉ nhóm soạn thảo và Quản lý dự án thấy (HS-01 mục 1.4.3).
2. **Trình (AC-02):** kiểm tra điều kiện trình → trình bộ hồ sơ vào quy trình (II.1).
3. **Kiểm tra (AC-03):** mở hồ sơ, thêm ý kiến kiểm tra/đánh dấu (II.4), duyệt Đạt hoặc Trả lại (II.3).
4. **Phê duyệt / thẩm định (AC-04):** phê duyệt tại bước duyệt, hoặc trả lại (II.3). (Xem CH-S1-01 về định nghĩa "thẩm định".)
5. **Phát hành (AC-05):** kiểm tra điều kiện phát hành (III.1), phát hành ngay/hẹn giờ, đóng dấu điện tử, sổ phát hành (III.2, III.4); người nhận xác nhận đã nhận (III.3). Bản cũ chuyển "Bị thay thế".
6. **Lưu trữ:** đợt 1 lưu trong EDMS; đồng bộ E-LIB là đợt 3 (IX.3).

Hỗ trợ xuyên suốt: bộ máy quy trình, tính hạn, nhắc hạn (X.1.05, X.1.06); điều phối/uỷ quyền (II.5); trả lại và trình lại (II.1.03).

### 4.2. Bình luận và ý kiến kiểm tra

- **Ý kiến kiểm tra (II.4):** gắn với bước kiểm tra–phê duyệt, có kết quả kiểm tra, đánh dấu trên bản vẽ 2D, phản hồi, đóng/mở, xuất phiếu.
- **Bình luận trực tiếp (II.6):** mọi người dùng được cấp quyền (kể cả đối tác) bình luận trên PDF/tệp văn phòng/ảnh ngay trong trình xem; thêm/sửa/xoá/trả lời, đặt phạm vi nhìn thấy, chuyển bình luận thành ý kiến/RFI, hiển thị tức thời (SSE + LISTEN/NOTIFY theo ADR-005). Bình luận lưu tách khỏi tệp gốc, gắn với phiên bản tài liệu (ADR-001).

### 4.3. Nhập / xuất Excel

Đợt 1 có: import thành viên dự án (I.2.05), export/import thông tin tài liệu (I.6.08), export danh sách dự án/bộ hồ sơ (I.1.07, I.5.02), export lịch sử (I.7.06), import/export các danh mục dùng chung (VI.*), import/export tài khoản và thành viên nhóm (VII.1.08, VII.2.05), import/export ma trận người phụ trách (IV.3.03). Mỗi thao tác nhập/xuất là một mã quyền riêng trong BA-04.

### 4.4. Phân quyền (trọng tâm — xem BA-04)

Admin cấu hình hai lớp trên giao diện: Lớp 1 quyền chức năng × thao tác (RBAC chi tiết), Lớp 2 quyền theo phạm vi dữ liệu (dự án/đơn vị/thư mục/bộ hồ sơ/hồ sơ). Mỗi module tự khai báo danh mục quyền khi nạp (registry, ADR-001). Kiểm tra ở máy chủ cho mọi đường ra dữ liệu (lưới, tìm kiếm, tải tệp). Phạm vi "đơn vị" (SCOPE.ORG) dựa trên **mô hình tổ chức** ở mục 4.5 và **bật trong nền tảng đợt 1** (xem BA-04 mục 1.3).

### 4.5. Mô hình tổ chức cấu hình được (nền cho phân quyền và quy trình động)

Nền tảng triển khai cho doanh nghiệp lớn (Tập đoàn, Tổng công ty), nên mô hình cơ cấu tổ chức phải **cấu hình trên giao diện, đa cấp tuỳ biến**, không viết cứng trong mã (YC mục 7; HS-02 nhóm VI.14). Mô hình này là **nền chung** cho phân quyền theo đơn vị (Lớp 2) và cho quy trình động, đồng thời **dùng lại** cho phân hệ văn bản và các hệ thống khác (module tổ chức là gói độc lập theo ADR-001: Interface + Repository + DI).

**(a) Cây tổ chức đa cấp, số cấp tuỳ biến.** Ví dụ Tập đoàn → Tổng công ty → Đơn vị/Công ty thành viên → Phòng/Ban → Tổ/Nhóm. Mỗi **nút tổ chức (OrgUnit)** có mã duy nhất, tên, **loại cấp (OrgUnitType)** do admin tự định nghĩa, một nút cha (trừ gốc) và thứ tự. Số cấp và tên loại cấp không cố định trong mã, cho phép mỗi doanh nghiệp khai báo theo cơ cấu của mình (BR-16). Nút có thể đánh dấu **pháp nhân** để phục vụ triển khai đa pháp nhân.

**(b) Chức danh/vị trí (OrgPosition).** Mỗi nút gắn các **chức danh/vị trí** (ví dụ Trưởng đơn vị, Phó, Trưởng phòng kỹ thuật). Vị trí là khái niệm **không gắn cứng tên người**, dùng cho cả phân quyền theo vai trò và cử người trong quy trình động.

**(c) Người dùng thuộc một hay nhiều nút (UserOrgMembership).** Một người dùng có thể thuộc một hoặc nhiều nút tổ chức, mỗi lần gắn kèm chức danh (tuỳ chọn) và đánh dấu một nút là **chính (primary)**; membership có hiệu lực theo thời gian (BR-18). Khi đổi nhân sự chỉ cần cập nhật membership, không phải sửa cấu hình quyền hay luồng.

**(d) Phân quyền gắn với tổ chức (Lớp 2 mở rộng — SCOPE.ORG).** Phạm vi dữ liệu có thể gán theo **nút tổ chức**; mặc định **kế thừa xuống toàn bộ nhánh con** của nút, có thể giới hạn chỉ nút đó (không kế thừa) (BR-17). Vai trò được gán cho (người dùng | nhóm) **tại một nút tổ chức**. Khi người dùng có nhiều nút/nhiều phạm vi, phạm vi dữ liệu hiệu lực là **hợp (union)** các nhánh được cấp, vẫn kết hợp AND với quyền chức năng Lớp 1 và **kiểm ở máy chủ** cho mọi đường ra dữ liệu (lưới, tìm kiếm, tải tệp) (BR-19; chi tiết BA-04 mục 1.3).

**(e) Quy trình động gắn với tổ chức.** Bước duyệt có thể **cử người xử lý theo vị trí/quan hệ tổ chức** thay vì gán cứng tên người — ví dụ "trưởng đơn vị của người trình", "phòng kỹ thuật của dự án". Máy quy trình (ADR-014, tự xây trên Go) **đọc mô hình tổ chức để phân giải người thực hiện tại thời điểm chạy**; khi đổi nhân sự/tổ chức, luồng vẫn đúng mà không phải cấu hình lại (BR-20). Đây là nền để phân hệ văn bản sau này kế thừa định nghĩa luồng.

## 5. Quy tắc nghiệp vụ (BR)

| Mã | Quy tắc nghiệp vụ | Nguồn |
|---|---|---|
| BR-01 | Mỗi tài liệu có mã định danh thống nhất, tự sinh theo quy tắc mã; kiểm tra tên tệp theo quy tắc trước khi nhận | HS-01 1.1; VI.11, VI.12 |
| BR-02 | Mỗi lần phát hành gắn mã mục đích sử dụng và số lần sửa đổi (Revision); bản cũ tự chuyển "Bị thay thế" | HS-01 1.1 |
| BR-03 | Hồ sơ đang soạn chỉ nhóm soạn thảo và Quản lý dự án thấy | HS-01 1.4.3 |
| BR-04 | Bộ hồ sơ chỉ được trình khi đủ điều kiện trình; chỉ phát hành khi đủ điều kiện phát hành | II.1.01, III.1.02 |
| BR-05 | Tại mỗi bước quy trình, người xử lý chỉ kết luận Đạt hoặc Trả lại; trả lại quay về người lập để trình lại | II.3, II.1.03 |
| BR-06 | Mọi yêu cầu API kiểm tra quyền chức năng (Lớp 1) và quyền dữ liệu (Lớp 2) ở máy chủ | HS-01 1.4.1; YC 5.2 |
| BR-07 | Lọc phân quyền áp SAU bộ lọc người dùng của lưới; chỉ cho phép cột/toán tử trong danh sách trắng, tham số hoá | YC 5.2 (F-15) |
| BR-08 | Quyền phân đến từng thư mục, bộ hồ sơ; mặc định kế thừa xuống, có thể ngắt kế thừa | HS-01 1.4.3; I.4 |
| BR-09 | Mã quyền không viết cứng; mỗi module tự khai báo, admin cấp/thu trên giao diện | YC 5.1; ADR-001 |
| BR-10 | Nhật ký thao tác chỉ ghi thêm (append-only), không sửa/xoá; ghi giá trị trước/sau | HS-01 1.4.1, 1.4.3 |
| BR-11 | Hỏi xác nhận trước thao tác xoá, huỷ hiệu lực, phát hành; mục bị xoá nằm thùng rác 30 ngày (tham số) | HS-01 1.4.3; I.10 |
| BR-12 | Liên kết tải xuống hết hạn sau 15 phút; mọi lượt xem/tải ghi nhật ký | HS-01 1.4.3 |
| BR-13 | Tài khoản đối tác bắt buộc OTP; mật khẩu ≥ 8 ký tự 4 loại, khoá sau 5 lần sai, tự đăng xuất sau 15 phút (tham số) | HS-01 1.4.3 |
| BR-14 | Mỗi tệp tính mã băm SHA-256 và quét mã độc trước khi ghi kho | HS-01 1.4.1 |
| BR-15 | Chỉ Quản trị hệ thống xem được danh sách tài khoản đầy đủ | HS-01 1.4.3 |
| BR-16 | Cây tổ chức đa cấp, loại cấp (OrgUnitType) tuỳ biến trên giao diện; mỗi nút có mã duy nhất và một nút cha (trừ gốc); không tạo vòng khi di chuyển | YC 7; VI.14 |
| BR-17 | Phạm vi SCOPE.ORG gán tại một nút tổ chức; mặc định kế thừa xuống toàn bộ nhánh con; cho phép giới hạn chỉ nút đó (không kế thừa) | YC 7; BA-04 1.3 |
| BR-18 | Người dùng thuộc một hoặc nhiều nút tổ chức, mỗi membership có chức danh (tuỳ chọn) và một nút đánh dấu "chính"; membership có hiệu lực theo thời gian | YC 7; VI.14 |
| BR-19 | Khi người dùng có nhiều phạm vi ORG, phạm vi dữ liệu hiệu lực là hợp (union) các nhánh được cấp; vẫn AND với quyền chức năng Lớp 1; kiểm ở máy chủ cho lưới/tìm kiếm/tải tệp | YC 7; BR-06 |
| BR-20 | Bước quy trình có thể cử người xử lý theo vị trí/quan hệ tổ chức (không gán cứng tên người); máy quy trình phân giải người thực hiện từ mô hình tổ chức tại thời điểm chạy | YC 7; ADR-014; IV.3 |
| BR-21 | Ngừng/di chuyển nút tổ chức không xoá lịch sử; nút còn người dùng hoặc còn phạm vi/quy trình tham chiếu phải cảnh báo hoặc chặn trước khi ngừng/xoá | YC 7; VI.14 |

## 6. Giả định, ràng buộc, phụ thuộc

### 6.1. Giả định (AD)
- AD-01: Đợt 1 dùng tài khoản nội bộ (ngoài AD) và thông báo trong ứng dụng; đăng nhập AD và email thông báo sang đợt 2.
- AD-02: Danh mục vai trò, quy trình, trường thông tin và tham số được cấu hình trên giao diện quản trị, không sửa mã (HS-01 1.4.1).
- AD-03: Dữ liệu dùng trong phân tích/kiểm thử là dữ liệu giả lập, không dùng PII thật.

### 6.2. Ràng buộc (RB)
- RB-01: Kiến trúc Modular Monolith theo Clean Architecture + Interface + Repository + DI (ADR-001); mỗi module tự khai báo quyền.
- RB-02: CSDL PostgreSQL (ADR-004); không dùng hệ CSDL khác.
- RB-03: Lưới danh sách dùng DataGrid, lọc/sắp xếp/phân trang đẩy xuống máy chủ, tra cứu bỏ dấu tiếng Việt (ADR-003).
- RB-04: Phục vụ 100 phiên đồng thời; 95% thao tác thông thường ≤ 3 giây (HS-01 1.4.3).
- RB-05: Giao diện tiếng Việt và tiếng Anh; Web App responsive cho di động, không cài ứng dụng (HS-01 1.4.2).

### 6.3. Phụ thuộc (DEP)
- DEP-01: MS Active Directory (đăng nhập, đồng bộ người dùng) — tích hợp hoàn thiện ở đợt 2 (IX.1).
- DEP-02: MS Exchange (gửi thông báo email) — đợt 2 (IX.2).
- DEP-03: E-LIB (SharePoint) đồng bộ lưu trữ — đợt 3 (IX.3).
- DEP-04: Bộ chuyển đổi CAD/BIM độc quyền (CONV-01, ODA SDK) — trình xem CAD/3D hoàn thiện đợt 3; đợt 1 chỉ dựng module tích hợp (IX.4) và chuyển tệp mở (LibreOffice, Poppler, Tesseract) trong tác vụ nền.
- DEP-05: Dịch vụ ký số — đợt 3 (IX.5, II.9).

## 7. Câu hỏi mở

| Mã | Câu hỏi | Mức | Ghi chú |
|---|---|---|---|
| CH-S1-01 | "Thẩm định" có phải là một bước RIÊNG ngoài kiểm tra–phê duyệt (phân hệ II) không? HS-02 không có nhóm "thẩm định" tách biệt. | Cao | YC mục 5 coi thẩm định ≡ kiểm tra–phê duyệt. Nếu khách hàng cần bước riêng, bổ sung quy trình và mã quyền. |
| CH-S1-02 | Danh mục vai trò chuẩn cuối cùng (số lượng, tên) để chốt ma trận vai trò × quyền? HS-02 có vai trò ghép/lặp. | Cao | Ảnh hưởng RolePermission trong BA-04. |
| CH-S1-03 | ~~Phạm vi dữ liệu "đơn vị" (SCOPE.ORG) áp dụng ngay đợt 1 hay chờ mở rộng đa đơn vị?~~ **ĐÃ CHỐT (YC mục 7, 24/12/2026): bật trong nền tảng đợt 1** trên mô hình tổ chức mục 4.5. | — (đã giải quyết) | Mô hình tổ chức đa cấp là nền cho phân quyền và quy trình động. Chi tiết BA-04 1.3, UC-VI-07/UC-ORG-01 (BA-02). |
| CH-S1-07 | Số cấp tối đa của cây tổ chức (giới hạn kỹ thuật) và có cho một nút thuộc nhiều nút cha (ma trận) hay chỉ cây đơn cha? | Trung bình | Hiện mô hình đơn cha (BR-16). Doanh nghiệp lớn có thể cần ma trận; cần khách hàng xác nhận. |
| CH-S1-08 | Đa pháp nhân: các danh mục dùng chung (loại hồ sơ, quy trình, vai trò, mẫu cấu trúc) dùng chung toàn Tập đoàn hay tách riêng theo pháp nhân; dữ liệu có hiển thị chéo pháp nhân không? | Cao | Ảnh hưởng mô hình danh mục (VI.*), SCOPE.ORG và cách phân giải quy trình. |
| CH-S1-09 | Dự án gắn với nút tổ chức nào (một đơn vị chủ quản?) để quy trình động phân giải "phòng kỹ thuật của dự án"; quan hệ OrgUnit ↔ Nhóm người dùng (VII.2) có trùng mục đích không? | Trung bình | Ảnh hưởng UC-ORG-01, UC-IV-03 (ma trận người phụ trách), I.2 (thành viên dự án). |
| CH-S1-04 | Quyền bình luận của đối tác (AC-11) ở đợt 1 giới hạn tới mức nào (chỉ PDF/ảnh)? | Trung bình | CAD/3D sang đợt 3. |
| CH-S1-05 | Mẫu bố cục/màu giao diện theo khdn-vinaphone.vn — chờ ảnh chụp từ khách hàng (ADR-003). | Thấp | Không bịa nội dung trang. |
| CH-S1-06 | Nhóm người dùng (VII.2) do Quản lý dự án quản lý được tới đâu (HS-02 cho phép QLDA ở VII.2)? | Thấp | Làm rõ ranh giới quản trị. |

## 8. Bằng chứng tự kiểm

- Phủ 50/50 nhóm chức năng đợt 1 (xem BA-04 mục 6 và traceability.md).
- 275/275 dòng chức năng HS-02 đợt 1 có ≥ 1 mã quyền; 273 mã `PERM.*` + 2 loại đặc biệt (SELF, SYSTEM).
- Không dùng dữ liệu thật/PII; không tự thẩm định; không tích DoD.
