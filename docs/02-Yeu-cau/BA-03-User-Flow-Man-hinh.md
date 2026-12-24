# BA-03 — User Flow và Danh sách màn hình — EDMS, ĐỢT 1

- Mã tài liệu: BA-03 (bản dự thảo S1)
- Phạm vi: ĐỢT 1 theo PM-01 mục 2.4 — 50 nhóm chức năng của HS-02 (xem BA-01 mục 2).
- Nguồn: BA-01 (BRD), BA-04 (ma trận phân quyền) + `BA-04-quyen.csv`, HS-01 (mục 1.4.2 di động, 1.4.3 phân quyền, 1.4.7 bình luận, 1.4.8 hỗ trợ người dùng), HS-02 (394 dòng chức năng), YC-bo-sung-khach-hang (DataGrid, giao diện mẫu, phân quyền), ADR-003 (frontend/UI), ADR-013 (Web App di động/PWA).
- Trạng thái: DỰ THẢO, chờ thẩm định. Đặt tại thư mục staging `edms-dot1/` vì cổng S1 chưa mở; chưa baseline.
- Chuẩn: WCAG 2.1 AA; mobile-first / adaptive / PWA theo `skills/thiet-ke/references/web-app-di-dong.md`; ngôn ngữ vi-VN (và en-US).

> Lưu ý sở hữu: tài liệu này KHÔNG sửa `traceability.md` (tác tử khác sở hữu). Ánh xạ màn hình → nhóm HS-02 ở đây để tham chiếu, không ghi đè traceability.

---

## 1. Nguyên tắc giao diện

### 1.1. Web App đa thiết bị (mobile-first, adaptive, PWA) — ADR-013

- **Một mã nguồn React, thích ứng theo lớp thiết bị**, KHÔNG chỉ co giãn (responsive) mà **adaptive**: bố cục, điều hướng và thành phần đổi theo lớp thiết bị, có khác biệt **có chủ đích** (mục 6).
- **PWA** (vite-plugin-pwa/Workbox): manifest, biểu tượng, thêm vào màn hình chính, trang báo mất mạng, thông báo có bản mới; không tự tải lại khi người dùng đang nhập. Đợt 1 **không xem hồ sơ ngoại tuyến** (rủi ro lộ bản vẽ, dùng nhầm bản bị thay thế — ADR-013). Đăng xuất xoá cache và bản nháp trên thiết bị.
- Dùng chung dịch vụ nghiệp vụ, dữ liệu và **cơ chế phân quyền** với bản máy tính (HS-01 1.4.2).

### 1.2. Bố cục bám mẫu khdn-vinaphone.vn — CHỜ ẢNH CHỤP

> **Chưa xem được trang mẫu:** tại thời điểm soạn, `https://khdn-vinaphone.vn` trả **502** (ADR-003, YC mục 2). **Không bịa màu/bố cục cụ thể.** Tài liệu này chỉ nêu **khung bố cục trung tính**; màu chủ đạo, kiểu thẻ, kích thước, khoảng cách sẽ chốt ở S2 khi khách hàng gửi ảnh chụp (câu hỏi mở Q-UI-01).

Khung bố cục (lớp máy tính), trung tính, chờ chốt:
- **Thanh trên (top bar):** logo/tên hệ thống, chọn dự án đang làm việc, ô tìm nhanh, chuông thông báo, ngôn ngữ (vi/en), tài khoản.
- **Menu trái theo phân hệ:** nhóm theo phân hệ HS-02 (Hồ sơ dự án, Kiểm tra–phê duyệt, Phát hành, Quy trình, Danh mục, Quản trị); chỉ hiện mục người dùng có quyền.
- **Vùng nội dung:** tiêu đề + đường dẫn (breadcrumb) + vùng lưới/biểu mẫu/trình xem.
- **Lưới dữ liệu:** DataGrid (mục 5) dùng chung cho mọi màn hình danh sách.

### 1.3. Hiển thị theo quyền — nhưng kiểm tra quyền thật ở máy chủ

- Giao diện **ẩn/khoá** thao tác người dùng không có quyền (HS-01 1.4.8: "chức năng không có quyền được ẩn"); menu, nút, cột thao tác render theo danh sách quyền máy chủ trả về.
- **Nhấn mạnh:** ẩn trên giao diện KHÔNG phải là biện pháp bảo mật. Mọi yêu cầu API kiểm tra lại **Lớp 1 (chức năng×thao tác)** và **Lớp 2 (phạm vi dữ liệu)** ở máy chủ cho mọi đường ra dữ liệu — lưới, tìm kiếm, tải tệp (BA-04 mục 1.4; BR-06, BR-07). Mã giao diện luôn tải về trình duyệt nên không đặt quy tắc nghiệp vụ/điều kiện duyệt ở client (ADR-003 Hệ quả).

### 1.4. WCAG 2.1 AA và vi-VN

- Tương phản văn bản ≥ **4.5:1** (≥ 3:1 cho chữ lớn và thành phần đồ hoạ/viền ô nhập); điều hướng bàn phím đầy đủ; mọi trường có nhãn; thông báo lỗi rõ nguyên nhân + cách xử lý (HS-01 1.4.8). Chi tiết mục 7.
- Trạng thái thể hiện bằng **cả màu và chữ/biểu tượng** (không chỉ màu) — áp cho trạng thái hồ sơ, kết quả kiểm tra.
- Ngôn ngữ mặc định vi-VN (AntD gói `vi_VN`, AG Grid bản dịch tuỳ biến), chuyển en-US tại thanh trên.

---

## 2. Danh sách màn hình đợt 1 (MH-xx)

Quy ước mã: `MH-<nn>`. Mỗi màn hình ánh xạ → nhóm chức năng HS-02 → actor chính (BA-01 mục 3) → mã quyền `PERM.*` chính (BA-04). "Có lưới" = dùng DataGrid chung (mục 5). Cột "Di động" tóm tắt cách thích ứng (chi tiết mục 6). **Mọi màn hình đều có cả khung di động và khung máy tính** (mục 6.5 đối soát).

> `AS` = Khung ứng dụng (App Shell): thanh trên + menu trái (máy tính) / thanh tab dưới (di động), chuông thông báo, chọn dự án. Không phải một MH nghiệp vụ nhưng là nền của mọi màn hình.

### 2.1. Đăng nhập, trang chủ, tiện ích người dùng

| MH | Tên màn hình | Nhóm HS-02 | Actor chính | PERM chính | Có lưới | Di động |
|---|---|---|---|---|---|---|
| MH-01 | Đăng nhập & phiên (mật khẩu nội bộ; OTP cho đối tác) | VIII.1 | AC-10, AC-11 | `SELF` (BR-13: OTP, khoá sau 5 lần sai, hết phiên 15') | — | Một cột, trường lớn, nút ≥44px |
| MH-02 | Trang làm việc (tổng quan việc, tắt theo vai trò) | VIII.2, II.2 | AC-10 | `PERM.II.2.VIEW`, `SELF` | Thẻ số liệu | Lưới thẻ 1 cột; tab "Trang làm việc" |
| MH-03 | Việc của tôi (cần xử lý / đã xử lý / hồ sơ tôi lập) | II.2 | AC-02..AC-05, AC-10 | `PERM.II.2.VIEW`, `PERM.II.2.TRACK` | Có lưới | Danh sách thẻ; tab "Việc của tôi" |
| MH-04 | Thông tin cá nhân, đổi mật khẩu, tuỳ chọn thông báo | VIII.2 | AC-10 | `SELF` | — | Biểu mẫu một cột |
| MH-05 | Thông báo trong ứng dụng (danh sách + chi tiết) | VIII.2 | AC-10 | `SELF` | Danh sách | Tab "Thông báo" |

### 2.2. Quản trị tài khoản và phân quyền

| MH | Tên màn hình | Nhóm HS-02 | Actor chính | PERM chính | Có lưới | Di động |
|---|---|---|---|---|---|---|
| MH-33 | Tài khoản người dùng (danh sách, tạo, đặt lại MK, khoá, import/export) | VII.1 | AC-09 | `PERM.VII.1.*` (VIEW/CREATE/RESET_PWD/TOGGLE_ACCOUNT/IMPORT_EXCEL/EXPORT_EXCEL) | Có lưới | Thẻ + bottom sheet thao tác (ít dùng trên di động) |
| MH-34 | Nhóm người dùng (danh sách, thành viên, import/export) | VII.2 | AC-09, AC-01 | `PERM.VII.2.*` | Có lưới | Thẻ |
| MH-35 | Vai trò & ma trận quyền (vai trò × quyền — Lớp 1) | VII.3 | AC-09 | `PERM.VII.3.EDIT_MATRIX`, `VIEW` | Ma trận (cố định hàng/cột) | Chỉ xem/khó thao tác; cảnh báo nên dùng máy tính |
| MH-36 | Gán vai trò & **phạm vi dữ liệu** (RoleAssignment — Lớp 2: hệ thống/đơn vị/dự án/thư mục/bộ hồ sơ/hồ sơ) | VII.3 | AC-09, AC-01 | `PERM.VII.3.ASSIGN_ROLE`, `REVOKE_ROLE` | Có lưới + cây phạm vi | Thẻ + chọn phạm vi theo bước |
| MH-37 | Nhật ký thao tác (append-only, giá trị trước/sau) | VII.4 | AC-09 | `PERM.VII.4.VIEW`, `EXPORT_EXCEL` | Có lưới | Thẻ (lọc thời gian/đối tượng) |
| MH-38 | Tham số hệ thống, mẫu thông báo, cấu hình phiên | VII.5 | AC-09 | `PERM.VII.5.*` (CONFIG) | Danh sách tham số | Biểu mẫu một cột |
| MH-39 | Vai trò dự án & mức quyền thư mục (danh mục mức quyền) | VII.8 | AC-09, AC-08 | `PERM.VII.8.*` | Có lưới | Thẻ |

### 2.3. Cây dự án / thư mục / bộ hồ sơ / tài liệu

| MH | Tên màn hình | Nhóm HS-02 | Actor chính | PERM chính | Có lưới | Di động |
|---|---|---|---|---|---|---|
| MH-06 | Danh sách dự án (tra cứu, tạo từ mẫu/sao chép, export) | I.1 | AC-01, AC-06 | `PERM.I.1.VIEW/CREATE_PROJECT/EXPORT_EXCEL` | Có lưới | Thẻ; FAB "Tạo dự án" theo quyền |
| MH-07 | Chi tiết & cấu hình dự án (thông tin, trạng thái, tuỳ chọn nghiệp vụ) | I.1 | AC-01 | `PERM.I.1.UPDATE/CHANGE_STATE` | — | Biểu mẫu một cột chia bước |
| MH-08 | Thành viên dự án (danh sách, vai trò, import/export Excel) | I.2 | AC-01, AC-06 | `PERM.I.2.*` (VIEW/CREATE/UPDATE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL) | Có lưới | Thẻ + bottom sheet thêm/sửa |
| MH-09 | Cây thư mục dự án (xem, thêm/sửa/di chuyển/xoá) | I.3 | AC-06 | `PERM.I.3.*` | Cây (kéo thả, tải dần) | Cây gập; điều hướng theo tầng, nút thay kéo thả |
| MH-10 | Phân quyền thư mục & bộ hồ sơ (bảng quyền, kế thừa, quyền hiệu lực) | I.4 | AC-06, AC-09 | `PERM.I.4.*` (VIEW/CREATE/UPDATE/INHERIT_TOGGLE) | Ma trận | Chỉ xem; thao tác khuyến nghị máy tính |
| MH-11 | Danh sách bộ hồ sơ (tra cứu, tạo, trạng thái, export) | I.5 | AC-02, AC-06 | `PERM.I.5.*` (VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/EXPORT_EXCEL) | Có lưới | Thẻ |
| MH-12 | Chi tiết bộ hồ sơ (thông tin, nhóm con, di chuyển/sao chép, lần sửa đổi) | I.5 | AC-02 | `PERM.I.5.MANAGE/DISCARD/UPDATE` | — | Biểu mẫu + danh sách thẻ |
| MH-13 | Danh sách tài liệu trong bộ hồ sơ (tải lên, check-out/in, cập nhật hàng loạt, **import/export Excel**) | I.6 | AC-02, AC-06 | `PERM.I.6.*` (VIEW/UPLOAD/CHECKOUT/CHECKIN/IMPORT_EXCEL/EXPORT_EXCEL/DOWNLOAD) | Có lưới | Thẻ; tải lên = chụp/chọn tệp; chọn nhiều qua chế độ chọn |
| MH-14 | Chi tiết tài liệu + phiên bản & lịch sử (so sánh, khôi phục, export lịch sử) | I.6, I.7 | AC-02, AC-06 | `PERM.I.6.VIEW`, `PERM.I.7.*` (VIEW/COMPARE/RESTORE_VER/EXPORT_EXCEL) | Danh sách phiên bản | Thẻ phiên bản; so sánh 2D khuyến nghị máy tính |
| MH-15 | **Trình xem tài liệu + bình luận + ý kiến kiểm tra** (PDF/văn phòng/ảnh, đo, in) | I.8, II.4, II.6 | AC-03, AC-04, AC-06, AC-11 | `PERM.I.8.VIEW/MEASURE/PRINT`, `PERM.II.4.*`, `PERM.II.6.*` | Lớp phủ toạ độ | Trình xem toàn màn hình; 2 ngón phóng, chạm ghim, nút thay cử chỉ; bình luận kèm ảnh hiện trường |
| MH-16 | Thùng rác dự án (khôi phục, xoá vĩnh viễn — 30 ngày) | I.10 | AC-01 | `PERM.I.10.*` (VIEW/RESTORE/PURGE) | Có lưới | Thẻ; xác nhận trước xoá (BR-11) |

### 2.4. Trình – kiểm tra – phê duyệt – phát hành

| MH | Tên màn hình | Nhóm HS-02 | Actor chính | PERM chính | Có lưới | Di động |
|---|---|---|---|---|---|---|
| MH-17 | Trình bộ hồ sơ (kiểm tra điều kiện trình, trình, trình lại, thu hồi) | II.1 | AC-02 | `PERM.II.1.PRECHECK_SUBMIT/SUBMIT/RESUBMIT/WITHDRAW` | Bảng điều kiện | Danh sách điều kiện Đạt/Chưa; nút trình đáy |
| MH-18 | Xử lý bước kiểm tra–phê duyệt (mở việc, Đạt/chuyển bước, Trả lại) | II.3 | AC-03, AC-04 | `PERM.II.3.OPEN_TASK/APPROVE_PASS/RETURN` | — | Mở từ "Việc của tôi"/trình xem; nút Đạt/Trả lại ở thanh tác vụ đáy |
| MH-19 | Ý kiến kiểm tra — danh sách & phiếu (thêm/sửa/xoá/phản hồi/đóng/xuất phiếu) | II.4 | AC-03, AC-04, AC-06 | `PERM.II.4.*` (REVIEW_ADD/EDIT/DELETE/REPLY/CLOSE/EXPORT) | Có lưới | Danh sách thẻ ý kiến; mở vị trí trên trình xem |
| MH-20 | Điều phối & uỷ quyền (tạo/huỷ uỷ quyền, chuyển người xử lý, chuyển chủ trì) | II.5 | AC-01, AC-03, AC-04 | `PERM.II.5.*` (DELEGATE_*/REASSIGN/TRANSFER_LEAD) | Có lưới | Thẻ |
| MH-21 | Tiếp nhận hồ sơ chờ phát hành (kiểm tra điều kiện, xác nhận đủ ĐK, trả lại) | III.1 | AC-05 | `PERM.III.1.VIEW/PRECHECK_RELEASE/RELEASE_CONFIRM/RETURN` | Có lưới | Thẻ |
| MH-22 | Phát hành (ngay/hẹn giờ, huỷ hẹn, huỷ hiệu lực, đóng dấu) | III.2 | AC-05 | `PERM.III.2.RELEASE/SCHEDULE_RELEASE/CANCEL_SCHEDULE/REVOKE_RELEASE` | — | Biểu mẫu một cột; xác nhận trước phát hành (BR-11) |
| MH-23 | Hồ sơ được phát hành cho tôi (xem, **xác nhận đã nhận**) | III.3 | AC-07 | `PERM.III.3.VIEW/ACK_RECEIPT` | Có lưới | Thẻ; nút "Đã nhận" đáy — luồng dùng nhiều ở công trường |
| MH-24 | Sổ phát hành (tra cứu, export, in, nhắc người nhận) | III.4 | AC-05, AC-01 | `PERM.III.4.VIEW/EXPORT_EXCEL/PRINT/REMIND` | Có lưới | Thẻ |

### 2.5. Quản lý quy trình (IV)

| MH | Tên màn hình | Nhóm HS-02 | Actor chính | PERM chính | Có lưới | Di động |
|---|---|---|---|---|---|---|
| MH-25 | Danh sách quy trình (tra cứu, tạo, sửa, bật/tắt, xoá) | IV.1 | AC-08, AC-01 | `PERM.IV.1.*` | Có lưới | Thẻ |
| MH-26 | Cấu hình bước quy trình (thiết kế bước, kiểm tra hợp lệ) | IV.2 | AC-08 | `PERM.IV.2.*` (CREATE/UPDATE/DELETE/VALIDATE) | Danh sách bước | Khuyến nghị máy tính; di động chỉ xem |
| MH-27 | Áp dụng quy trình cho dự án & ma trận người phụ trách (import/export) | IV.3 | AC-01 | `PERM.IV.3.SUBMIT/UPDATE/IMPORT_EXCEL/EXPORT_EXCEL` | Ma trận | Chỉ xem; cấu hình trên máy tính |

### 2.6. Danh mục dùng chung (VI) và tích hợp (IX)

| MH | Tên màn hình | Nhóm HS-02 | Actor chính | PERM chính | Có lưới | Di động |
|---|---|---|---|---|---|---|
| MH-28 | Danh mục dùng chung — khung chung (mỗi danh mục một mục: dự án, giai đoạn, hạng mục, bộ môn, loại hồ sơ/tài liệu, định dạng tệp, trường thông tin mô tả, mã mục đích, mã kết quả kiểm tra, trạng thái, tham số chung, lịch) | VI.1–VI.9, VI.15, VI.16, VI.17, VI.19 | AC-08 | `PERM.VI.*.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL` | Có lưới | Thẻ; danh mục ít sửa trên di động (VI.18 Mẫu biểu in/xuất thuộc đợt 2, chưa đưa vào MH-28) |
| MH-29 | Mẫu cấu trúc dự án (cây mẫu thư mục/bộ hồ sơ) | VI.10 | AC-08 | `PERM.VI.10.*` | Cây | Chỉ xem; dựng mẫu trên máy tính |
| MH-30 | Mô hình tổ chức: cây đơn vị đa cấp (loại cấp tuỳ biến), chức danh/vị trí trên nút, gán người dùng vào nút (membership) — nền gán SCOPE.ORG và quy trình động | VI.14 | AC-09, AC-08 | `PERM.VI.14.*` (có IMPORT/EXPORT_EXCEL) | Cây + bảng chức danh/membership | Chỉ xem cây; thêm/sửa/di chuyển nút trên máy tính |
| MH-31 | Quy tắc sinh mã hồ sơ & quy tắc đặt tên tệp (bộ dựng quy tắc, chạy thử) | VI.11, VI.12 | AC-08 | `PERM.VI.11.*`, `PERM.VI.12.*` (CONFIG/VALIDATE/TEST) | — | Khuyến nghị máy tính |
| MH-32 | Mẫu dấu phát hành (thiết kế mẫu dấu đóng PDF) | VI.13 | AC-08 | `PERM.VI.13.*` | Danh sách mẫu | Chỉ xem |
| MH-40 | Tích hợp bộ chuyển đổi: cấu hình, gửi tệp, nhận/chuyển đổi lại, tệp lỗi | IX.4 | AC-09 | `PERM.IX.4.*` (CONFIG/RETRY/INTEGRATE) | Có lưới (tệp lỗi) | Thẻ; vận hành trên máy tính |

> **Phân hệ X.1 (dịch vụ nền tảng)** chạy tự động (`SYSTEM`), không có màn hình nghiệp vụ riêng (HS-01: "không có màn hình riêng"); Quản trị hệ thống chỉ theo dõi qua Nhật ký (MH-37) và cấu hình tham số (MH-38). Không phát sinh MH.

**Tổng: 40 màn hình nghiệp vụ (MH-01…MH-40) + 1 khung ứng dụng (AS).** Phủ đủ các khối yêu cầu: đăng nhập (MH-01), trang chủ/việc của tôi (MH-02, MH-03), quản trị tài khoản & phân quyền gồm gán vai trò/ma trận quyền/phạm vi dữ liệu (MH-33…MH-39), cây dự án/thư mục/bộ hồ sơ (MH-06…MH-12), danh sách tài liệu DataGrid lọc từng cột (MH-13), xem tài liệu + bình luận/ý kiến (MH-15), trình–kiểm tra–phê duyệt–phát hành (MH-17…MH-24), nhập/xuất Excel (gắn trong MH-08, MH-13, MH-24, MH-28, MH-30, MH-33, MH-34, MH-37).

---

## 3. Luồng người dùng chính

### 3.1. Lập → trình → kiểm tra → phê duyệt → phát hành hồ sơ (vòng đời ISO 19650)

```mermaid
flowchart TD
    A([Người lập - AC-02]) --> B[MH-11/12: Tạo bộ hồ sơ]
    B --> C[MH-13: Tải tài liệu, check-out/in, mã tự sinh, kiểm tra tên tệp]
    C --> D[MH-17: Kiểm tra điều kiện trình]
    D -->|Chưa đủ ĐK| C
    D -->|Đủ ĐK| E[MH-17: Trình bộ hồ sơ vào quy trình]
    E --> F[[Thông báo tới người kiểm tra]]
    F --> G[MH-03 Việc của tôi -> MH-18: Người kiểm tra AC-03 mở việc]
    G --> H{Kết luận}
    H -->|Trả lại| I[MH-18: Trả lại -> về MH-13 người lập, trình lại]
    I --> C
    H -->|Đạt / Đạt kèm lưu ý| J[MH-18: Người phê duyệt AC-04 mở việc]
    J --> K{Phê duyệt}
    K -->|Trả lại| I
    K -->|Phê duyệt| L[MH-21: Đầu mối phát hành AC-05 tiếp nhận, kiểm tra ĐK phát hành]
    L -->|Chưa đủ| I
    L -->|Đủ ĐK| M[MH-22: Phát hành ngay/hẹn giờ, đóng dấu điện tử]
    M --> N[Bản cũ chuyển 'Bị thay thế' - BR-02]
    M --> O[MH-23: Người nhận AC-07 xác nhận đã nhận]
    M --> P[MH-24: Ghi sổ phát hành]
```

- Tại mỗi bước chỉ kết luận **Đạt** hoặc **Trả lại** (BR-05); trả lại quay về người lập để trình lại (II.1.03).
- Ý kiến kiểm tra (MH-19) và bình luận (MH-15) có thể thêm xuyên suốt bước kiểm tra–phê duyệt.
- Thao tác ngắn (HS-01 1.4.8): từ thông báo (MH-05) mở thẳng việc/hồ sơ, kết luận ngay trên trình xem.

### 3.2. Thêm ý kiến / bình luận và phản hồi (cập nhật tức thời)

```mermaid
flowchart LR
    A([Người dùng có quyền bình luận - gồm AC-11 đối tác]) --> B[MH-15: Mở trình xem tài liệu]
    B --> C[Thêm bình luận: tô sáng/ghim/khung vùng, đính ảnh hiện trường, @nhắc tên]
    C --> D[Đặt phạm vi nhìn thấy: nội bộ/nhóm/mọi người]
    D --> E[[SSE + LISTEN/NOTIFY: hiện tức thời cho người đang xem]]
    E --> F[Người khác trả lời / đóng-mở / giao người xử lý]
    F --> G{Cần xử lý chính thức?}
    G -->|Có| H[Chuyển bình luận thành ý kiến kiểm tra / RFI -> MH-19]
    G -->|Không| I[Đóng bình luận khi xong]
    C --> J[Chuyển bình luận sang phiên bản mới khi có bản mới]
```

- Bình luận lưu toạ độ theo trang, tách khỏi tệp gốc, gắn phiên bản tài liệu (ADR-001, ADR-003).
- Bình luận **nội bộ không hiển thị với tài khoản đối tác** (HS-01 1.4.7) — phạm vi nhìn thấy kiểm tra ở máy chủ.

### 3.3. Admin cấu hình quyền (hai lớp)

```mermaid
flowchart TD
    A([Quản trị hệ thống - AC-09]) --> B[MH-33: Tạo/khoá tài khoản, đặt lại mật khẩu]
    A --> C[MH-34: Lập nhóm người dùng]
    A --> D[MH-35: Ma trận vai trò x quyền - Lớp 1 từ PermissionRegistry do module tự khai báo]
    D --> E[MH-36: Gán vai trò cho người/nhóm TẠI nút phạm vi dữ liệu - Lớp 2]
    E --> F{Phạm vi}
    F --> G[SYSTEM / ORG / PROJECT / FOLDER / DOCSET / DOC]
    E --> H[Kế thừa xuống nút con; có thể ngắt kế thừa - I.4.04]
    D --> I[[Không sửa mã: quyền do module khai báo, admin cấp/thu trên giao diện - BR-09]]
    B --> J[[Mọi API kiểm tra Lớp 1 AND Lớp 2 ở máy chủ - BR-06]]
```

### 3.4. Tra cứu – lọc trên lưới (DataGrid)

```mermaid
flowchart LR
    A([Người dùng]) --> B[Mở màn hình danh sách bất kỳ - vd MH-13]
    B --> C[Gõ lọc ngay dưới tiêu đề cột: văn bản/số/ngày/chọn nhiều]
    C --> D[Tra cứu bỏ dấu tiếng Việt]
    C --> E[Sắp xếp, phân trang]
    D --> F[[Máy chủ: áp bộ lọc người dùng TRƯỚC]]
    E --> F
    F --> G[[Máy chủ: áp bộ lọc phân quyền Lớp 1+2 SAU CÙNG - BR-07]]
    G --> H[Trả khối 100 dòng - Infinite Row Model]
    H --> I{Có dữ liệu?}
    I -->|Có| J[Hiện lưới + cột thao tác theo quyền]
    I -->|Không| K[Trạng thái rỗng: thông điệp + gợi ý xoá lọc]
```

**4 luồng** chính; các luồng phụ (uỷ quyền, import Excel, xác nhận đã nhận) mô tả trong đặc tả màn hình ở SD-02.

---

## 4. Đặc tả lưới DataGrid dùng chung

Dùng **AG Grid Community 37.0 (MIT)** theo ADR-003, thống nhất cho **mọi màn hình danh sách** (các MH ghi "Có lưới"). Hợp đồng API lọc phía máy chủ chốt ở SD-04.

### 4.1. Cấu trúc và hành vi

| Hạng mục | Quy định |
|---|---|
| Cột | Mỗi màn hình khai báo tập cột riêng; có cột cố định đầu (chọn/mã) và cột thao tác cuối. |
| Lọc từng cột (floating filter) | Ngay dưới tiêu đề: **văn bản** (chứa/bằng/bắt đầu), **số** (=, ≠, >, <, khoảng), **ngày** (ngày/khoảng), **chọn nhiều giá trị** (multi-select tự dựng bằng Ant Design — không dùng Set Filter Enterprise). |
| Tra cứu bỏ dấu | Gõ không dấu khớp có dấu ("ban ve ket cau" → "Bản vẽ kết cấu"); máy chủ dùng cột sinh `unaccent` + chỉ mục (ADR-007). |
| Sắp xếp | Theo cột; đẩy `sortModel` xuống máy chủ. |
| Phân trang | **Server-side**, Infinite Row Model, tải khối 100 dòng; `filterModel` + `sortModel` gửi xuống. |
| Danh sách trắng | Chỉ cột/toán tử trong danh sách trắng do module khai báo; điều kiện tham số hoá, không ghép chuỗi SQL (BR-07). |
| Cột thao tác | Nút theo quyền Lớp 1 + Lớp 2 của **từng dòng**; thao tác không có quyền bị ẩn/khoá (kiểm tra lại ở máy chủ khi gọi). |
| Phân quyền hàng | Máy chủ áp lọc phân quyền **sau** bộ lọc người dùng (BR-07); không nhận phạm vi từ client. |
| Xuất dữ liệu | Export Excel chạy **tác vụ nền** nếu > 100.000 dòng (ADR-003); liên kết tải hết hạn 15' (BR-12). |

### 4.2. Trạng thái lưới

| Trạng thái | Hiển thị |
|---|---|
| Đang tải | Khung xương (skeleton)/thanh tiến trình; không chặn thao tác lọc kế tiếp. |
| Có dữ liệu | Lưới + tổng số dòng (ước lượng theo khối). |
| Rỗng (không có dữ liệu) | Biểu tượng + câu "Không có dữ liệu phù hợp"; nếu đang có bộ lọc → thêm nút "Xoá bộ lọc". |
| Rỗng do thiếu quyền | Không tiết lộ tồn tại bản ghi; cùng thông điệp rỗng trung tính (tránh rò rỉ). |
| Lỗi tải | Thông điệp lỗi + nút "Thử lại"; không mất bộ lọc đang đặt. |

### 4.3. Thích ứng di động của lưới

- **Thay lưới rộng bằng danh sách thẻ (CardList)** tự viết (ADR-003): mỗi dòng → một thẻ, hiện 3–5 trường chính + nút thao tác chính; thao tác phụ trong **bottom sheet**.
- Bộ lọc gom vào **bottom sheet "Lọc"** (không đặt floating filter từng cột trên màn nhỏ); tra cứu bỏ dấu giữ nguyên ở ô tìm trên cùng.
- Phân trang theo cuộn vô hạn (tải thêm khi kéo đến cuối).

---

## 5. Thiết kế mobile-first và khác biệt theo lớp thiết bị

Thứ tự thiết kế: **di động (360–430 px) trước**, rồi máy tính bảng (≈768 px), rồi máy tính (≥1024 px). Khác biệt dưới đây là **có chủ đích** (BA-01 RB-05; ADR-013).

### 5.1. Điều hướng

| Lớp | Điều hướng chính |
|---|---|
| Điện thoại (360–430px) | **Thanh tab dưới 5 mục**: Trang làm việc, Việc của tôi, Tra cứu, Thông báo, Thêm (ADR-013). Menu phân hệ đầy đủ nằm trong "Thêm". |
| Máy tính bảng | Menu trái thu gọn (icon) + có thể bung; nội dung rộng hơn. |
| Máy tính | Thanh trên + **menu trái theo phân hệ** đầy đủ (mục 1.2). |

### 5.2. Thành phần theo lớp

| Yếu tố | Điện thoại | Máy tính |
|---|---|---|
| Danh sách | **Danh sách thẻ (CardList)** | DataGrid bảng rộng, lọc từng cột |
| Hộp thoại | **Bottom sheet** (trượt từ đáy) | Modal/drawer |
| Hành động chính | **Thanh tác vụ đáy** (sticky) + FAB | Nút trong thanh công cụ trên lưới/biểu mẫu |
| Biểu mẫu | **Một cột, chia bước (wizard)** | Nhiều cột/một cột, có thể trên một trang |
| Lọc lưới | Bottom sheet "Lọc" | Floating filter từng cột |
| Cây (thư mục/tổ chức/mẫu) | Điều hướng theo tầng (drill-down), nút thay kéo thả | Cây đầy đủ, kéo thả |
| Trình xem tài liệu | Toàn màn hình; 2 ngón phóng, chạm ghim, **nút thay mọi cử chỉ** | Trình xem + bảng bình luận/ý kiến bên cạnh |
| Vùng chạm | **≥ 44×44 px** mọi phần tử tương tác (ADR-013) | Theo con trỏ, vẫn giữ mục tiêu đủ lớn |

### 5.3. Màn hình "nặng cấu hình" trên di động

Các màn ma trận/cây/dựng quy tắc (MH-10, MH-26, MH-27, MH-29, MH-31, MH-32, MH-35) ở di động chủ yếu **chỉ xem**; khi cần thao tác phức tạp, hiện gợi ý "Nên dùng trên máy tính". Đây là khác biệt có chủ đích, không phải thiếu màn hình — **mọi MH vẫn có khung di động** (xem 5.5).

### 5.4. Luồng dùng nhiều ở công trường (ưu tiên tối ưu di động)

Theo HS-01 1.4.2 + ADR-003: (1) tra cứu hồ sơ (MH-06/11/13), (2) xem bản vẽ (MH-15), (3) bình luận kèm ảnh hiện trường (MH-15), (4) kết luận Đạt/Trả lại (MH-18), (5) xác nhận đã nhận hồ sơ (MH-23). Năm luồng này được tinh chỉnh trước cho khung 360–430 px.

### 5.5. Đối soát phủ thiết bị (100% UC có giao diện)

- **40/40 màn hình** có cả khung **di động** và **máy tính** (cột "Di động" ở mục 2 không để trống).
- Mọi nhóm chức năng HS-02 có giao diện trong đợt 1 đều ánh xạ tới ≥ 1 MH (mục 2); nhóm `SYSTEM`/`SELF` không phát sinh màn hình nghiệp vụ mới ngoài MH-01/04/05/37/38.
- Đối soát định lượng số UC↔SCR thuộc BA-02/SRS; ở BA-03 bảo đảm **không nhóm chức năng giao diện nào thiếu màn hình** ở cả hai khung (xem mục 8).

---

## 6. Khả năng tiếp cận (WCAG 2.1 AA) — điểm chính cần đạt

| Tiêu chí | Yêu cầu | Áp dụng |
|---|---|---|
| Tương phản (1.4.3) | Văn bản ≥ **4.5:1**; chữ lớn/đồ hoạ/viền ô ≥ 3:1 | Chốt bảng màu ở S2 theo ảnh mẫu; kiểm bằng công cụ (axe/Lighthouse) |
| Không chỉ dùng màu (1.4.1) | Trạng thái = **màu + chữ/biểu tượng** | Trạng thái hồ sơ, kết quả kiểm tra Đạt/Trả lại |
| Bàn phím (2.1.1) | Mọi thao tác thao tác được bằng bàn phím; thứ tự tab hợp lý; không bẫy tiêu điểm | Lưới, biểu mẫu, bottom sheet/modal, trình xem |
| Tiêu điểm thấy rõ (2.4.7) | Viền tiêu điểm tương phản ≥ 3:1 | Mọi phần tử tương tác |
| Nhãn trường (3.3.2, 4.1.2) | Mọi trường có `<label>`/aria-label; thông báo trạng thái qua ARIA live | Biểu mẫu, ô lọc lưới |
| Thông báo lỗi (3.3.1, 3.3.3) | Nêu **nguyên nhân + cách xử lý**; ví dụ: tên tệp sai ở thành phần nào kèm gợi ý đúng (HS-01 1.4.8) | Tải tệp, biểu mẫu, import Excel |
| Cỡ chữ/tương phản điều chỉnh | Cho chỉnh cỡ chữ, phím tắt (HS-01 1.4.8) | Toàn hệ |
| Vùng chạm | ≥ 44×44 px trên di động (2.5.5 mở rộng) | Mọi nút/liên kết di động |
| Ngôn ngữ (3.1.1) | `lang="vi"` mặc định, chuyển `en` | Thanh trên |

**Kết quả rà soát sơ bộ (S1):** tiêu chí trên đưa vào checklist; **mức đạt WCAG của từng thành phần AntD 6 / AG Grid 37 cần kiểm lại ở S2** (ADR-003) — đây là điểm mở, chưa khẳng định đạt.

---

## 7. Đối chiếu phủ nhóm chức năng (đợt 1)

| Khối yêu cầu | Nhóm HS-02 | Màn hình | Khung di động? | Khung máy tính? |
|---|---|---|---|---|
| Đăng nhập/phiên | VIII.1 | MH-01 | ✔ | ✔ |
| Trang chủ/Việc của tôi | VIII.2, II.2 | MH-02, MH-03, MH-04, MH-05 | ✔ | ✔ |
| Quản trị tài khoản & phân quyền | VII.1–VII.5, VII.8 | MH-33…MH-39 | ✔ | ✔ |
| Cây dự án/thư mục/bộ hồ sơ | I.1–I.5, I.10 | MH-06…MH-12, MH-16 | ✔ | ✔ |
| Danh sách tài liệu (DataGrid lọc cột) | I.6, I.7 | MH-13, MH-14 | ✔ | ✔ |
| Xem tài liệu + bình luận/ý kiến | I.8, II.4, II.6 | MH-15, MH-19 | ✔ | ✔ |
| Trình–kiểm tra–phê duyệt | II.1, II.3, II.5 | MH-17, MH-18, MH-20 | ✔ | ✔ |
| Phát hành | III.1–III.4 | MH-21…MH-24 | ✔ | ✔ |
| Quản lý quy trình | IV.1–IV.3 | MH-25…MH-27 | ✔ | ✔ |
| Danh mục dùng chung | VI.1–VI.17, VI.19 | MH-28…MH-32, MH-30 | ✔ | ✔ |
| Nhập/xuất Excel | I.2.05/06, I.6.08, I.1.07, I.5.02, I.7.06, VI.*, VII.1/2, IV.3 | gắn trong MH-08/13/24/28/30/33/34/37 | ✔ | ✔ |
| Tích hợp bộ chuyển đổi | IX.4 | MH-40 | ✔ | ✔ |

→ **Mọi khối giao diện đợt 1 đều có màn hình ở cả hai khung.**

---

## 8. Câu hỏi mở (nhất là giao diện mẫu)

| Mã | Câu hỏi | Mức | Ghi chú |
|---|---|---|---|
| Q-UI-01 | **Ảnh chụp khdn-vinaphone.vn** để chốt bố cục/màu/kiểu thẻ (trang trả 502, chưa xem được) | Cao | Chặn chốt bảng màu, tương phản WCAG, phong cách thẻ (ADR-003, CH-S1-05). |
| Q-UI-02 | "Thẩm định" có cần bước & màn hình riêng ngoài kiểm tra–phê duyệt (II)? | Cao | Nếu có, bổ sung MH xử lý bước thẩm định (liên BA-01 CH-S1-01). |
| Q-UI-03 | Mức thao tác tối thiểu trên di động cho màn ma trận/cây (MH-10/26/27/29/31/35): chỉ xem hay cho sửa cơ bản? | TB | Hiện thiết kế "chỉ xem + gợi ý dùng máy tính". |
| Q-UI-04 | ~~Phạm vi SCOPE.ORG (đơn vị) áp ngay đợt 1?~~ **ĐÃ CHỐT: bật đợt 1** trên mô hình tổ chức đa cấp (YC mục 7). MH-30 mở rộng (cây đa cấp + chức danh + membership); MH-36 cho chọn phạm vi theo nút tổ chức có kế thừa. | — (đã giải quyết) | Liên BA-01 mục 4.5/CH-S1-03; BA-02 UC-ORG-01/UC-VI-07. |
| Q-UI-05 | Quyền bình luận của đối tác (AC-11) giới hạn tới đâu trên MH-15 (chỉ PDF/ảnh)? | TB | Liên BA-01 CH-S1-04; CAD/3D sang đợt 3. |
| Q-UI-06 | Mức đạt WCAG 2.1 AA thực tế của AntD 6 / AG Grid 37 từng thành phần | TB | Kiểm lại ở S2 (ADR-003). |
| Q-UI-07 | Ngoại tuyến (offline) ở di động — đợt 1 chốt không cho xem hồ sơ ngoại tuyến (ADR-013 CH-17); xác nhận với khách hàng | Thấp | Ảnh hưởng PWA. |

---

## 9. Bằng chứng tự kiểm

- **40 màn hình** (MH-01…MH-40) + 1 khung ứng dụng; **4 luồng** người dùng chính (mục 3) bằng Mermaid.
- Phủ đủ các khối đợt 1 trong đề bài: đăng nhập, trang chủ/việc của tôi, quản trị tài khoản & phân quyền (gán vai trò, ma trận quyền, phạm vi dữ liệu), cây dự án/thư mục/bộ hồ sơ, danh sách tài liệu DataGrid lọc từng cột, xem tài liệu + bình luận/ý kiến, trình–kiểm tra–phê duyệt–phát hành, nhập/xuất Excel (mục 7).
- **100% nhóm chức năng có giao diện đợt 1 có ≥ 1 MH ở cả khung di động và máy tính** (mục 5.5, mục 7).
- Nhất quán BA-01 (phạm vi, actor, BR), BA-04 (mã PERM Lớp 1 + phạm vi Lớp 2), ADR-003 (React/AntD/AG Grid, DataGrid lọc máy chủ, tra cứu bỏ dấu), ADR-013 (adaptive, tab dưới, CardList, bottom sheet, PWA, vùng chạm 44px).
- Không bịa nội dung trang mẫu (ghi rõ 502, chờ ảnh — Q-UI-01). Không dùng dữ liệu thật/PII trong mô tả. Kiểm tra quyền thật ở máy chủ được nhấn mạnh (mục 1.3, mục 4). Không tự thẩm định sản phẩm của mình.
- Không sửa `traceability.md` (tác tử khác sở hữu).
</content>
</invoke>
