# BA-02 — Đặc tả yêu cầu phần mềm (SRS) — EDMS, ĐỢT 1

- Mã tài liệu: BA-02 (bản dự thảo S1)
- Chuẩn áp dụng: ISO/IEC/IEEE 29148:2018 (đặc tả yêu cầu); Use Case theo Quyết định 671/QĐ-BTTTT; UML 2.5 (Use Case); ISO/IEC 25010 (chất lượng sản phẩm); ISO 19650 (vòng đời hồ sơ/CDE).
- Phạm vi: ĐỢT 1 của phần mềm Quản lý hồ sơ dự án (EDMS) — 50 nhóm chức năng HS-02 theo PM-01 mục 2.4.
- Nguồn: BA-01-BRD, BA-04 (ma trận phân quyền + `BA-04-quyen.csv`), HS-01 (Thuyết minh giải pháp), HS-02 (Danh sách chức năng, 394 dòng — 275 dòng đợt 1), YC-bo-sung-khach-hang (24/12/2026), ADR-001/003/004/005/013.
- Trạng thái: DỰ THẢO, chờ thẩm định. Đặt tại thư mục staging `edms-dot1/` vì cổng S1 chưa mở; chưa baseline. Không tự thẩm định, không tích DoD.

---

## 1. Giới thiệu

### 1.1. Mục đích

Tài liệu này đặc tả yêu cầu phần mềm (chức năng, phi chức năng, phân quyền, trải nghiệm di động) cho ĐỢT 1 của EDMS, làm cơ sở cho thiết kế (S2 — SD/ADR), phát triển (DEV), kiểm thử và nghiệm thu. Tài liệu chi tiết hoá BA-01 (BRD) thành Use Case và yêu cầu `REQ-xxx` truy vết được tới HS-02 và quy tắc nghiệp vụ (BR).

### 1.2. Phạm vi đợt 1

Theo BA-01 mục 2, đợt 1 gồm 50 nhóm chức năng: I.1–I.8 + I.10; II.1–II.6; III.1–III.4; IV.1–IV.3; VI.1–VI.17 + VI.19; VII.1–VII.5 + VII.8; VIII.1–VIII.2; IX.4; X.1.

Nằm **ngoài** đợt 1 (chỉ nêu để khoanh vùng, không đặc tả ở đây): trình xem CAD/3D (I.8.04–I.8.06, II.4.02, II.6.03, II.6.15 chỉ cấp mã quyền, không nghiệm thu chức năng đợt 1), đăng nhập AD và email thông báo (đợt 2), ký số và E-LIB đồng bộ (đợt 2/3). Đợt 1 dùng **tài khoản nội bộ** và **thông báo trong ứng dụng**.

### 1.3. Tài liệu tham chiếu

| Mã | Tên | Dùng cho |
|---|---|---|
| BA-01 | Tài liệu yêu cầu nghiệp vụ (BRD) | Bối cảnh, actor AC-01..11/AC-SYS, quy trình, BR-01..15, câu hỏi mở CH-S1-01..06 |
| BA-04 | Ma trận phân quyền đầy đủ + `BA-04-quyen.csv` | Mã quyền `PERM.*`, phạm vi dữ liệu `SCOPE.*` |
| HS-01 | Thuyết minh giải pháp | NFR (mục 1.4.3), sẵn sàng/sao lưu (1.4.5), chuyển đổi (1.4.6), bình luận (1.4.7) |
| HS-02 | Danh sách chức năng (CSV) | Nguồn chức năng 275 dòng đợt 1 |
| ADR-001 | Kiến trúc ứng dụng | Clean Architecture + Interface + Repository + DI; registry quyền |
| ADR-003 | Frontend | AG Grid, tra cứu bỏ dấu, mẫu giao diện |
| ADR-004 | CSDL | PostgreSQL |
| ADR-005 | Cache | SSE + LISTEN/NOTIFY cho bình luận tức thời |
| ADR-013 | Web App di động | PWA, trải nghiệm điện thoại |

### 1.4. Định nghĩa và từ viết tắt

| Thuật ngữ | Giải nghĩa |
|---|---|
| EDMS | Engineering Document Management System — hệ quản lý hồ sơ kỹ thuật, là CDE theo ISO 19650 |
| CDE | Common Data Environment — môi trường dữ liệu chung |
| WIP | Work In Progress — vùng hồ sơ đang soạn |
| Bộ hồ sơ (docset) | Đơn vị quản lý/trình/phát hành gồm nhiều tài liệu |
| Revision | Số lần sửa đổi của bản phát hành |
| Thẩm định | Trong EDMS đồng nghĩa bước **kiểm tra – phê duyệt** (phân hệ II); xem CH-S1-01 nếu khách hàng cần bước riêng |
| PERM | Mã quyền chức năng × thao tác (Lớp 1), BA-04 |
| SCOPE | Phạm vi dữ liệu (Lớp 2): SYSTEM/ORG/PROJECT/FOLDER/DOCSET/DOC. SCOPE.ORG gán theo nút cây tổ chức (VI.14), mặc định kế thừa xuống nhánh con (BA-04 mục 1.3.1) |
| OrgUnit / OrgPosition / UserOrgMembership | Nút cây tổ chức / chức danh–vị trí / quan hệ người dùng ∈ nút tổ chức (BA-04 mục 1.6; BA-01 mục 4.5) |
| SSE | Server-Sent Events — kênh đẩy sự kiện tức thời từ máy chủ |
| OTP | One-Time Password — mã xác thực một lần |
| RBAC | Role-Based Access Control — kiểm soát truy cập theo vai trò |
| MoSCoW | Must / Should / Could / Won't — mức ưu tiên yêu cầu |

### 1.5. Quy ước mã

- Use Case: `UC-<Phân hệ>-<số>` (ví dụ `UC-II-03`). Phân hệ dùng số La Mã của HS-02; hai UC xuyên suốt dùng tiền tố `SEC` (an ninh) và `GRID` (lưới dữ liệu).
- Yêu cầu: `REQ-<nn>` (chức năng), `REQ-N<nn>` (phi chức năng). Mỗi REQ một câu "Hệ thống phải …", kiểm chứng được, có nguồn và ưu tiên MoSCoW.
- Mỗi UC lõi có tiêu chí chấp nhận dạng Given-When-Then.

---

## 2. Danh sách Use Case đầy đủ (50 nhóm đợt 1)

Giao dịch (TX) ước lượng theo số thao tác/màn hình chính của UC (tham chiếu 671/QĐ-BTTTT). "L" = đặc tả chi tiết ở mục 3 (lõi vận hành); "T" = đặc tả tóm tắt ở mục 4.

### 2.1. Use Case xuyên suốt (nền tảng, áp cho mọi phân hệ)

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-SEC-01 | Kiểm tra quyền ở máy chủ cho mọi đường ra dữ liệu | AC-SYS (nền) | X.1.01; mọi nhóm | (kiểm tra mọi `PERM.*` + `SCOPE.*`) | 3 | L |
| UC-GRID-01 | Tra cứu/lọc/sắp xếp/phân trang trên lưới DataGrid | AC-06, AC-10 | mọi nhóm có "Tra cứu danh sách" | (các `PERM.*.VIEW`) | 4 | L |
| UC-ORG-01 | Phân giải phạm vi dữ liệu và người thực hiện theo mô hình tổ chức | AC-SYS (nền) | VI.14; X.1.01, X.1.05; IV.3 | (đọc `OrgUnit/OrgPosition/UserOrgMembership`; áp `SCOPE.ORG`) | 3 | L |

### 2.2. Phân hệ I — Quản lý hồ sơ dự án

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-I-01 | Quản lý dự án | AC-01 | I.1 | `PERM.I.1.CREATE_PROJECT`, `PERM.I.1.UPDATE`, `PERM.I.1.CHANGE_STATE`, `PERM.I.1.EXPORT_EXCEL` | 7 | L |
| UC-I-02 | Quản lý thành viên dự án (gồm nhập/xuất Excel) | AC-01 | I.2 | `PERM.I.2.CREATE/UPDATE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL` | 6 | L |
| UC-I-03 | Quản lý cây thư mục dự án | AC-06 | I.3 | `PERM.I.3.CREATE/UPDATE/DELETE` | 5 | L |
| UC-I-04 | Phân quyền thư mục và bộ hồ sơ (kế thừa/ngắt kế thừa) | AC-01, AC-09 | I.4 | `PERM.I.4.CREATE/UPDATE/INHERIT_TOGGLE` | 5 | L |
| UC-I-05 | Quản lý bộ hồ sơ | AC-02 | I.5 | `PERM.I.5.CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/MANAGE/DISCARD/EXPORT_EXCEL` | 14 | L |
| UC-I-06 | Quản lý tài liệu và tải tệp | AC-02 | I.6 (trừ .08–.11) | `PERM.I.6.UPLOAD/UPDATE/DOWNLOAD/DELETE/PRINT/CONFIG` | 12 | L |
| UC-I-07 | Nhập/Xuất Excel thông tin tài liệu | AC-02 | I.6.08, I.6.17 | `PERM.I.6.IMPORT_EXCEL`, `PERM.I.6.EXPORT_EXCEL` | 3 | L |
| UC-I-08 | Khoá sửa / Trả tệp / Buộc mở khoá tài liệu | AC-02 | I.6.09–.11 | `PERM.I.6.CHECKOUT/CHECKIN/FORCE_UNLOCK` | 3 | L |
| UC-I-09 | Quản lý phiên bản và lịch sử tài liệu | AC-02 | I.7 | `PERM.I.7.VIEW/RESTORE_VER/COMPARE/EXPORT_EXCEL` | 6 | L |
| UC-I-10 | Xem trực tuyến bản vẽ 2D / tài liệu văn phòng / ảnh | AC-06 | I.8 (.01–.03 đợt 1) | `PERM.I.8.VIEW/MEASURE/PRINT` | 3 | L |
| UC-I-11 | Quản lý thùng rác dự án | AC-01 | I.10 | `PERM.I.10.VIEW/RESTORE/PURGE/DELETE` | 3 | T |

### 2.3. Phân hệ II — Kiểm tra – phê duyệt hồ sơ

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-II-01 | Trình bộ hồ sơ vào quy trình | AC-02 | II.1 | `PERM.II.1.PRECHECK_SUBMIT/SUBMIT/RESUBMIT/WITHDRAW` | 4 | L |
| UC-II-02 | Việc của tôi (việc cần/đã xử lý, theo dõi) | AC-10 | II.2 | `PERM.II.2.VIEW/TRACK` | 3 | L |
| UC-II-03 | Xử lý bước kiểm tra – phê duyệt (Đạt/Trả lại) | AC-03, AC-04 | II.3 | `PERM.II.3.OPEN_TASK/APPROVE_PASS/RETURN` | 3 | L |
| UC-II-04 | Ý kiến kiểm tra trên tài liệu | AC-03 | II.4 (.01,.03–.08) | `PERM.II.4.REVIEW_ADD/REVIEW_EDIT/REVIEW_REPLY/REVIEW_CLOSE/EXPORT` | 8 | L |
| UC-II-05 | Điều phối / uỷ quyền công việc | AC-01 | II.5 | `PERM.II.5.DELEGATE_CREATE/DELEGATE_MANAGE/REASSIGN/TRANSFER_LEAD` | 5 | T |
| UC-II-06 | Bình luận trực tiếp trên tài liệu (tức thời) | AC-06, AC-11 | II.6 (.01,.02,.04–.14,.16) | `PERM.II.6.COMMENT_ADD/REPLY/SCOPE/CLOSE/LIVE/CARRY/CONVERT/EXPORT` | 16 | L |

### 2.4. Phân hệ III — Phát hành hồ sơ

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-III-01 | Tiếp nhận và kiểm tra điều kiện phát hành | AC-05 | III.1 | `PERM.III.1.VIEW/PRECHECK_RELEASE/RELEASE_CONFIRM/RETURN` | 4 | L |
| UC-III-02 | Phát hành hồ sơ (ngay / hẹn giờ / huỷ hiệu lực) | AC-05 | III.2 | `PERM.III.2.RELEASE/SCHEDULE_RELEASE/CANCEL_SCHEDULE/REVOKE_RELEASE` | 5 | L |
| UC-III-03 | Hồ sơ được phát hành cho tôi (xác nhận đã nhận) | AC-07 | III.3 | `PERM.III.3.VIEW/ACK_RECEIPT` | 3 | T |
| UC-III-04 | Sổ phát hành (tra cứu, in, nhắc) | AC-05 | III.4 | `PERM.III.4.VIEW/EXPORT_EXCEL/PRINT/REMIND` | 4 | T |

### 2.5. Phân hệ IV — Quản lý quy trình

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-IV-01 | Quản lý danh sách quy trình | AC-08 | IV.1 | `PERM.IV.1.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE` | 6 | T |
| UC-IV-02 | Cấu hình bước quy trình | AC-08 | IV.2 | `PERM.IV.2.CREATE/UPDATE/DELETE/RESUBMIT/RETURN/VALIDATE` | 4 | L |
| UC-IV-03 | Áp dụng quy trình cho dự án (ma trận người phụ trách) | AC-01 | IV.3 | `PERM.IV.3.SUBMIT/UPDATE/IMPORT_EXCEL/EXPORT_EXCEL` | 3 | T |

### 2.6. Phân hệ VI — Danh mục dùng chung

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-VI-01 | Quản lý danh mục dùng chung cốt lõi (CRUD + nhập/xuất Excel) | AC-08 | VI.1–VI.8 | `PERM.VI.{1..8}.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL` | 7 | T |
| UC-VI-02 | Quản lý lịch làm việc (ngày nghỉ, giờ chuẩn) | AC-08 | VI.9 | `PERM.VI.9.VIEW/CREATE/UPDATE/DELETE` | 4 | T |
| UC-VI-03 | Quản lý mẫu cấu trúc dự án | AC-08 | VI.10 | `PERM.VI.10.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL/MANAGE` | 9 | T |
| UC-VI-04 | Quản lý quy tắc mã định danh | AC-08 | VI.11 | `PERM.VI.11.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE` | 3 | T |
| UC-VI-05 | Quản lý quy tắc tên tệp (thử với tên mẫu) | AC-08 | VI.12 | `PERM.VI.12.VIEW/CREATE/UPDATE/DELETE/TEST` | 3 | T |
| UC-VI-06 | Quản lý mẫu dấu phát hành | AC-08 | VI.13 | `PERM.VI.13.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE` | 4 | T |
| UC-VI-07 | Quản lý mô hình tổ chức (cây đơn vị, loại cấp, chức danh, membership) | AC-09 | VI.14 | `PERM.VI.14.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL` | 7 | L |
| UC-VI-08 | Quản lý định dạng tệp | AC-08 | VI.15 | `PERM.VI.15.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL` | 2 | T |
| UC-VI-09 | Quản lý trường thông tin mô tả | AC-08 | VI.16 | `PERM.VI.16.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL` | 3 | T |
| UC-VI-10 | Quản lý trạng thái hồ sơ | AC-08 | VI.17 | `PERM.VI.17.VIEW/UPDATE` | 2 | T |
| UC-VI-11 | Quản lý mã kết quả kiểm tra | AC-08 | VI.19 | `PERM.VI.19.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE` | 3 | T |

### 2.7. Phân hệ VII — Quản trị hệ thống

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-VII-01 | Quản lý tài khoản người dùng | AC-09 | VII.1 | `PERM.VII.1.VIEW/CREATE/UPDATE/TOGGLE_ACCOUNT/RESET_PWD/IMPORT_EXCEL/EXPORT_EXCEL` | 8 | L |
| UC-VII-02 | Quản lý nhóm người dùng | AC-09 | VII.2 | `PERM.VII.2.VIEW/CREATE/UPDATE/DELETE/TOGGLE_ACTIVE/IMPORT_EXCEL/EXPORT_EXCEL` | 5 | T |
| UC-VII-03 | Cấu hình vai trò và phân quyền (gán PERM + phạm vi dữ liệu) | AC-09 | VII.3 | `PERM.VII.3.CREATE/UPDATE/EDIT_MATRIX/ASSIGN_ROLE/REVOKE_ROLE/EXPORT_EXCEL` | 6 | L |
| UC-VII-04 | Tra cứu và xuất nhật ký | AC-09 | VII.4 | `PERM.VII.4.VIEW/EXPORT_EXCEL/RETRY` | 6 | T |
| UC-VII-05 | Cấu hình tham số hệ thống, mẫu thông báo, phiên | AC-09 | VII.5 | `PERM.VII.5.VIEW/UPDATE/RESET_DEFAULT/TEST/DOWNLOAD` | 20 | T |
| UC-VII-06 | Quản lý vai trò dự án và mức quyền thư mục | AC-09 | VII.8 | `PERM.VII.8.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE` | 8 | T |

### 2.8. Phân hệ VIII — Tiện ích người dùng

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-VIII-01 | Đăng nhập và quản lý phiên (tài khoản nội bộ) | AC-10, AC-11 | VIII.1 | `PERM.VIII.1.SELF` | 6 | L |
| UC-VIII-02 | Thông tin cá nhân, thông báo, theo dõi | AC-10 | VIII.2 | `PERM.VIII.2.VIEW/UPDATE/DELETE/SELF` | 10 | T |

### 2.9. Phân hệ IX & X — Tích hợp và nền tảng

| UC | Tên | Actor chính | Nhóm HS-02 | Mã PERM tiêu biểu | TX | Mức |
|---|---|---|---|---|---|---|
| UC-IX-01 | Tích hợp dịch vụ chuyển đổi tệp | AC-09 | IX.4 | `PERM.IX.4.UPDATE/INTEGRATE/VIEW` | 3 | T |
| UC-X-01 | Dịch vụ nền tảng (chạy tự động) | AC-SYS | X.1 | `PERM.X.1.SYSTEM` | 12 | T |

**Tổng: 48 Use Case** phủ 50/50 nhóm chức năng đợt 1 (các nhóm VI.1–VI.8 gộp vào UC-VI-01; ba UC xuyên suốt SEC/GRID/ORG áp cho mọi nhóm có đường ra dữ liệu hoặc phân giải theo tổ chức). Chi tiết ánh xạ từng dòng HS-02 → UC trong `traceability.md`.

---

## 3. Đặc tả chi tiết Use Case lõi vận hành đợt 1

> Mỗi UC lõi gồm: mô tả, actor, tiền điều kiện, luồng chính, luồng thay thế, ngoại lệ, hậu điều kiện, quy tắc nghiệp vụ, số giao dịch, tiêu chí chấp nhận (Given-When-Then).

### UC-VIII-01 — Đăng nhập và quản lý phiên (tài khoản nội bộ)

- **Mô tả:** Người dùng nội bộ hoặc đối tác đăng nhập EDMS bằng tài khoản ngoài AD; đối tác bắt buộc OTP. Quản lý thời hạn phiên, đổi/quên mật khẩu.
- **Actor chính:** AC-10 Mọi người dùng; AC-11 Tài khoản đối tác. **Actor phụ:** AC-SYS (dịch vụ xác thực, X.1.01).
- **Tiền điều kiện:** Tài khoản tồn tại, trạng thái "Kích hoạt", chưa bị khoá.
- **Luồng chính (nội bộ):**
  1. Người dùng mở trang đăng nhập, nhập tên đăng nhập + mật khẩu.
  2. Hệ thống kiểm tra chính sách mật khẩu và số lần sai hiện tại.
  3. Hệ thống xác thực đúng → tạo phiên, ghi nhật ký truy cập (X.1.02), chuyển tới Trang làm việc.
- **Luồng thay thế:**
  - A1 (đối tác AC-11): sau bước 2, hệ thống gửi OTP qua email; người dùng nhập OTP đúng → tạo phiên (BR-13).
  - A2 (đổi mật khẩu — VIII.1.05): người dùng đã đăng nhập đổi mật khẩu; hệ thống kiểm tra chính sách ≥ 8 ký tự 4 loại.
  - A3 (quên mật khẩu — VIII.1.06): người dùng yêu cầu đặt lại; hệ thống gửi liên kết đặt lại có thời hạn.
- **Ngoại lệ:**
  - E1: Sai mật khẩu → tăng đếm; đạt 5 lần sai → khoá tài khoản (BR-13), yêu cầu Quản trị mở khoá.
  - E2: OTP sai/hết hạn → từ chối, cho nhập lại trong giới hạn lần.
  - E3: Tài khoản bị vô hiệu → từ chối, báo liên hệ quản trị.
  - E4: Phiên quá 15 phút không thao tác → tự đăng xuất; bình luận đang soạn được giữ nháp (HS-01 1.4.3).
- **Hậu điều kiện:** Phiên hợp lệ được thiết lập; mọi yêu cầu tiếp theo mang danh tính phiên để UC-SEC-01 kiểm tra quyền.
- **Quy tắc:** BR-13 (OTP đối tác, mật khẩu ≥ 8/4 loại, khoá 5 lần, tự đăng xuất 15 phút — giá trị cấu hình tham số VII.5).
- **Số giao dịch:** 6.
- **Tiêu chí chấp nhận:**
  - Given tài khoản đối tác hợp lệ, When nhập đúng mật khẩu và OTP, Then phiên được tạo và chuyển tới Trang làm việc.
  - Given đã nhập sai mật khẩu 4 lần, When nhập sai lần thứ 5, Then tài khoản bị khoá và mọi lần nhập tiếp theo bị từ chối.
  - Given phiên không thao tác, When quá 15 phút, Then hệ thống tự đăng xuất và yêu cầu đăng nhập lại.

### UC-VII-01 — Quản lý tài khoản người dùng

- **Mô tả:** Quản trị hệ thống tạo, sửa, vô hiệu, đặt lại mật khẩu, nhập/xuất tài khoản nội bộ.
- **Actor chính:** AC-09 Quản trị hệ thống.
- **Tiền điều kiện:** Có `PERM.VII.1.*` và `SCOPE.SYSTEM`; chỉ Quản trị hệ thống xem danh sách tài khoản đầy đủ (BR-15).
- **Luồng chính:**
  1. Admin mở màn hình Tài khoản; lưới hiển thị theo UC-GRID-01 đã lọc phân quyền.
  2. Admin thêm tài khoản nội bộ (VII.1.03): nhập thông tin, đặt mật khẩu ban đầu theo chính sách.
  3. Hệ thống kiểm tra trùng tên đăng nhập/email, lưu, ghi nhật ký giá trị trước/sau (BR-10).
- **Luồng thay thế:**
  - A1: Cập nhật tài khoản (VII.1.05).
  - A2: Kích hoạt/Vô hiệu (VII.1.06) — hỏi xác nhận (BR-11).
  - A3: Đặt lại mật khẩu / Mở khoá (VII.1.07).
  - A4: Import/Export Excel tài khoản (VII.1.08) theo UC nhập/xuất chuẩn (xác thực mẫu, báo cáo dòng lỗi).
- **Ngoại lệ:**
  - E1: Trùng tên đăng nhập/email → từ chối, chỉ rõ trường trùng.
  - E2: Import có dòng sai định dạng → nhận các dòng hợp lệ, xuất báo cáo dòng lỗi, không ghi dòng lỗi.
- **Hậu điều kiện:** Tài khoản được tạo/cập nhật; thay đổi ghi nhật ký.
- **Quy tắc:** BR-10, BR-11, BR-13, BR-15.
- **Số giao dịch:** 8.
- **Tiêu chí chấp nhận:**
  - Given admin tạo tài khoản mới, When email trùng tài khoản đã có, Then hệ thống từ chối và báo email trùng.
  - Given vai trò không phải Quản trị hệ thống, When mở màn hình Tài khoản, Then hệ thống từ chối truy cập danh sách đầy đủ (BR-15).
  - Given tệp Excel 100 dòng có 3 dòng sai, When import, Then 97 dòng được tạo và báo cáo chỉ ra 3 dòng lỗi.

### UC-VII-03 — Cấu hình vai trò và phân quyền (gán PERM + phạm vi dữ liệu)

- **Mô tả:** Quản trị hệ thống tạo/sửa vai trò, chọn mã quyền `PERM.*` (Lớp 1) cho vai trò, gán vai trò cho người dùng/nhóm kèm phạm vi dữ liệu `SCOPE.*` (Lớp 2); mọi cấu hình trên giao diện, không sửa mã (BR-09). Admin phân quyền **đến chi tiết chức năng và dữ liệu**.
- **Actor chính:** AC-09 Quản trị hệ thống.
- **Tiền điều kiện:** PermissionRegistry đã nạp danh mục quyền do từng module tự khai báo (ADR-001).
- **Luồng chính:**
  1. Admin mở màn hình Vai trò – phân quyền (VII.3); hệ thống hiển thị danh mục `PERM.*` theo phân hệ/nhóm từ registry.
  2. Admin tạo vai trò mới hoặc chọn vai trò; mở ma trận quyền (VII.3.02).
  3. Admin tích/bỏ tích từng mã quyền chức năng × thao tác cho vai trò; lưu.
  4. Admin gán vai trò cho người dùng/nhóm (VII.3.04) và chọn phạm vi dữ liệu (SYSTEM/ORG/PROJECT/FOLDER/DOCSET/DOC).
  5. Hệ thống lưu `RolePermission` và `RoleAssignment` kèm `DataScope`, ghi nhật ký trước/sau.
- **Luồng thay thế:**
  - A1: Thu hồi vai trò/phạm vi (VII.3.05).
  - A2: Nhân bản vai trò (VII.3.03) để tạo vai trò tương tự.
  - A3: Xem quyền hiệu lực và Export ma trận (VII.3.06).
  - A4: Vai trò dự án và mức quyền thư mục cấu hình ở UC-VII-06 (VII.8), kế thừa theo UC-I-04.
- **Ngoại lệ:**
  - E1: Gán mã quyền không còn trong registry (module đã gỡ) → hệ thống đánh dấu quyền "không còn khai báo", không áp dụng.
  - E2: Thu hồi vai trò của chính admin cuối cùng có `SCOPE.SYSTEM` → cảnh báo, yêu cầu còn ≥ 1 quản trị hệ thống.
- **Hậu điều kiện:** Quyền hiệu lực của người dùng cập nhật ngay cho các yêu cầu sau (UC-SEC-01 dùng kết quả này).
- **Quy tắc:** BR-06 (kiểm tra hai lớp ở máy chủ), BR-08 (kế thừa phạm vi), BR-09 (không viết cứng quyền).
- **Số giao dịch:** 6.
- **Tiêu chí chấp nhận:**
  - Given một vai trò chưa có `PERM.III.2.RELEASE`, When admin tích quyền này và lưu, Then người dùng mang vai trò đó phát hành được trong phạm vi được gán, và không ở ngoài phạm vi.
  - Given admin gán vai trò với `SCOPE.PROJECT = P1`, When người dùng truy vấn dữ liệu dự án P2, Then hệ thống không trả dữ liệu P2.
  - Given một module mới khai báo quyền mới khi khởi động, When admin mở màn hình phân quyền, Then quyền mới xuất hiện để cấp mà không cần sửa mã.

### UC-SEC-01 — Kiểm tra quyền ở máy chủ cho mọi đường ra dữ liệu

- **Mô tả:** Mọi yêu cầu API kiểm tra quyền chức năng (Lớp 1) và quyền dữ liệu (Lớp 2) ở máy chủ, cho ba đường ra: lưới DataGrid, kết quả tìm kiếm, tải tệp.
- **Actor chính:** AC-SYS (thành phần kiểm soát truy cập, X.1.01). **Kích hoạt bởi:** mọi UC khác.
- **Tiền điều kiện:** Phiên hợp lệ (UC-VIII-01); quyền hiệu lực đã cấu hình (UC-VII-03).
- **Luồng chính:**
  1. API nhận yêu cầu kèm danh tính phiên và tham số (bộ lọc, trang, id đối tượng).
  2. Hệ thống xác định `PERM.*` yêu cầu của thao tác; nếu người dùng thiếu quyền → từ chối (403).
  3. Hệ thống áp **bộ lọc người dùng trước** (lọc/sắp xếp/phân trang), rồi áp **bộ lọc phân quyền (Lớp 1 + Lớp 2) sau cùng** để client không bỏ qua được (BR-07).
  4. Hệ thống suy ra phạm vi dữ liệu từ danh tính + bảng gán quyền (không nhận phạm vi từ client).
  5. Trả về chỉ dữ liệu trong phạm vi; ghi nhật ký với thao tác nhạy cảm.
- **Luồng thay thế:**
  - A1 (tải tệp): kiểm tra lại `PERM.*.DOWNLOAD` và phạm vi của chính tài liệu; phát hành liên kết tải hết hạn 15 phút (BR-12).
- **Ngoại lệ:**
  - E1: Cột/toán tử lọc không nằm trong danh sách trắng do module khai báo → từ chối yêu cầu.
  - E2: Client gửi tham số phạm vi → bị bỏ qua, máy chủ tự suy ra.
  - E3: Liên kết tải quá 15 phút → từ chối, yêu cầu tạo lại.
- **Hậu điều kiện:** Chỉ dữ liệu được phép rời máy chủ; nhật ký đầy đủ.
- **Quy tắc:** BR-06, BR-07, BR-12; liên quan phát hiện bảo mật F-15.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given người dùng chỉ có phạm vi dự án P1, When gọi API lưới không truyền bộ lọc dự án, Then kết quả chỉ chứa bản ghi thuộc P1.
  - Given client thêm cột lọc ngoài danh sách trắng, When gửi yêu cầu, Then hệ thống từ chối.
  - Given liên kết tải tạo 16 phút trước, When tải tệp, Then hệ thống từ chối và yêu cầu tạo liên kết mới.

### UC-GRID-01 — Tra cứu/lọc/sắp xếp/phân trang trên lưới DataGrid

- **Mô tả:** Mọi màn hình danh sách dùng DataGrid (AG Grid) có tra cứu và lọc ngay trên từng cột; lọc/sắp xếp/phân trang đẩy xuống máy chủ; tra cứu bỏ dấu tiếng Việt.
- **Actor chính:** AC-06 Thành viên dự án, AC-10 Mọi người dùng.
- **Tiền điều kiện:** Có `PERM.*.VIEW` tương ứng và phạm vi dữ liệu phù hợp.
- **Luồng chính:**
  1. Người dùng mở màn hình danh sách; lưới gửi yêu cầu kèm trang, kích thước trang, điều kiện lọc/sắp xếp từng cột.
  2. Máy chủ kiểm tra cột/toán tử theo danh sách trắng, tham số hoá điều kiện (không ghép chuỗi SQL).
  3. Máy chủ áp lọc người dùng, rồi áp lọc phân quyền (UC-SEC-01), trả về trang dữ liệu + tổng số dòng.
  4. Lưới hiển thị, cho phép tra cứu bỏ dấu, sắp xếp, chuyển trang.
- **Luồng thay thế:**
  - A1: Xuất Excel kết quả hiện tại (nếu có `PERM.*.EXPORT_EXCEL`); với > 100.000 dòng → chạy nền và thông báo khi xong (REQ-N06).
- **Ngoại lệ:**
  - E1: Cột/toán tử ngoài danh sách trắng → từ chối (như UC-SEC-01 E1).
  - E2: Trang vượt tổng số dòng → trả trang rỗng.
- **Hậu điều kiện:** Người dùng thấy đúng tập dữ liệu được phép, phân trang nhất quán.
- **Quy tắc:** BR-07, RB-03 (ADR-003).
- **Số giao dịch:** 4.
- **Tiêu chí chấp nhận:**
  - Given lưới 100.000 dòng, When lọc theo cột "Tên dự án" bỏ dấu, Then máy chủ trả đúng trang dữ liệu khớp và tổng số dòng.
  - Given người dùng sắp xếp theo cột không trong danh sách trắng, When gửi yêu cầu, Then hệ thống từ chối.
  - Given dữ liệu ngoài phạm vi người dùng, When lọc cố tình bao gồm dữ liệu đó, Then kết quả vẫn không chứa dữ liệu ngoài phạm vi.

### UC-ORG-01 — Phân giải phạm vi dữ liệu và người thực hiện theo mô hình tổ chức

- **Mô tả:** UC xuyên suốt (nền tảng) dùng mô hình tổ chức (UC-VI-07) cho hai việc: (1) suy ra tập dữ liệu hiệu lực theo `SCOPE.ORG` cho mọi đường ra dữ liệu, có kế thừa xuống nhánh và hợp nhiều nút; (2) phân giải người thực hiện bước quy trình khi bước cử người theo vị trí/quan hệ tổ chức (không gán cứng tên người).
- **Actor chính:** AC-SYS (thành phần kiểm soát truy cập X.1.01 và bộ máy quy trình X.1.05). **Kích hoạt bởi:** UC-SEC-01, UC-GRID-01 (lọc dữ liệu theo ORG); UC-II-01/UC-II-03/UC-IV-03 (cử người xử lý).
- **Tiền điều kiện:** Mô hình tổ chức đã cấu hình (UC-VI-07): cây `OrgUnit` có đường dẫn, `UserOrgMembership`, `OrgPosition`; có `RoleAssignment` phạm vi `SCOPE.ORG` (UC-VII-03).
- **Luồng chính (phân giải phạm vi dữ liệu ORG):**
  1. Máy chủ lấy mọi `RoleAssignment` của người dùng có `DataScope` loại ORG.
  2. Với mỗi phạm vi: nếu `includeDescendants` → mở thành nhánh (nút + con cháu) qua tiền tố đường dẫn; nếu không → chỉ nút đó.
  3. Máy chủ hợp (union) các nhánh thành tập nút hiệu lực; truyền vào bộ lọc của lưới/tìm kiếm/tải tệp **sau** bộ lọc người dùng (BR-07, BR-19).
- **Luồng thay thế (phân giải người thực hiện cho quy trình động):**
  - A1: Bước quy trình cấu hình người xử lý theo **vị trí trong một nút cụ thể** (ví dụ "Trưởng phòng Kỹ thuật của đơn vị X") → tra `UserOrgMembership` khớp `OrgPosition` tại nút → ra danh sách người xử lý.
  - A2: Bước cấu hình theo **quan hệ với người trình** (ví dụ "trưởng đơn vị của người trình") → lấy nút chính của người trình, đi lên cây tới nút/vị trí quản lý tương ứng → ra người xử lý.
  - A3: Bước cấu hình theo **đơn vị gắn với dự án** (ví dụ "phòng kỹ thuật của dự án") → lấy nút tổ chức liên kết dự án → tra vị trí tương ứng (phụ thuộc CH-S1-09).
- **Ngoại lệ:**
  - E1: Không phân giải được người thực hiện (vị trí trống, không ai giữ chức danh) → chuyển người xử lý dự phòng theo cấu hình hoặc báo Quản lý dự án điều phối (UC-II-05); không để bước treo vô định.
  - E2: Người dùng không có phạm vi ORG nào mà thao tác yêu cầu ORG → trả tập rỗng (không lộ dữ liệu ngoài phạm vi).
  - E3: Nút tổ chức bị ngừng/di chuyển giữa chừng → luồng đang chạy giữ tham chiếu đã phân giải; luồng mới phân giải lại theo cây hiện hành (BR-20, BR-21).
- **Hậu điều kiện:** Tập dữ liệu ORG hoặc danh sách người thực hiện được xác định ở máy chủ; thao tác ghi nhật ký khi nhạy cảm.
- **Quy tắc:** BR-06, BR-07, BR-17, BR-19, BR-20; ADR-014.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given người dùng được gán `SCOPE.ORG` tại "Tổng công ty A" có kế thừa, When mở lưới hồ sơ, Then kết quả gồm dữ liệu thuộc A và mọi đơn vị con của A, không gồm đơn vị ngoài A.
  - Given hai phạm vi ORG tại hai nhánh khác nhau, When truy vấn, Then kết quả là hợp của hai nhánh.
  - Given bước duyệt cấu hình "trưởng đơn vị của người trình", When một người trình hồ sơ, Then hệ thống tạo việc cho đúng người đang giữ vị trí trưởng đơn vị của người đó tại thời điểm trình.
  - Given người giữ vị trí thay đổi, When hồ sơ mới đi vào bước đó, Then việc được giao cho người mới mà không phải sửa cấu hình luồng.

### UC-VI-07 — Quản lý mô hình tổ chức (cây đơn vị, loại cấp, chức danh, membership)

- **Mô tả:** Quản trị hệ thống cấu hình cây cơ cấu tổ chức đa cấp, số cấp tuỳ biến (loại cấp do admin định nghĩa), gắn chức danh/vị trí vào nút và gán người dùng vào một hay nhiều nút; import/export cây. Là nền cho `SCOPE.ORG` (UC-SEC-01/UC-ORG-01) và quy trình động (UC-ORG-01, ADR-014).
- **Actor chính:** AC-09 Quản trị hệ thống. **Actor phụ:** Người dùng nghiệp vụ (chỉ xem cây).
- **Tiền điều kiện:** Có `PERM.VI.14.*`; để sửa/di chuyển/ngừng-xoá cần `SCOPE.SYSTEM` hoặc phạm vi tổ chức được cấp.
- **Luồng chính:**
  1. Admin định nghĩa **loại cấp (OrgUnitType)** tuỳ biến (ví dụ Tập đoàn, Tổng công ty, Đơn vị, Phòng/Ban, Tổ/Nhóm) và thứ tự cấp.
  2. Admin xem cây tổ chức (VI.14.01) và **thêm nút** (VI.14.02): nhập mã (duy nhất), tên, chọn loại cấp, chọn nút cha; hệ thống dựng đường dẫn và kiểm tra mã trùng (BR-16).
  3. Admin gắn **chức danh/vị trí (OrgPosition)** vào nút; gán **người dùng vào nút (UserOrgMembership)** kèm chức danh, đánh dấu một nút chính (BR-18).
  4. Lưu, ghi nhật ký trước/sau (BR-10).
- **Luồng thay thế:**
  - A1: Sửa/di chuyển nút (VI.14.03): đổi nút cha; hệ thống cập nhật đường dẫn của nhánh con, kiểm tra không tạo vòng (BR-16).
  - A2: Ngừng sử dụng/xoá nút (VI.14.04): hệ thống cảnh báo/chặn nếu nút còn người dùng, còn `RoleAssignment` phạm vi ORG, hoặc còn quy trình tham chiếu (BR-21).
  - A3: Import/Export cây tổ chức bằng Excel (VI.14.05): kiểm tra mã cha tồn tại, báo cáo dòng lỗi, không ghi dòng lỗi.
- **Ngoại lệ:**
  - E1: Mã nút trùng → từ chối, chỉ rõ mã trùng.
  - E2: Di chuyển tạo vòng (chọn nút cha là con cháu của chính nó) → từ chối.
  - E3: Xoá nút còn người dùng/phạm vi/quy trình tham chiếu → chặn, liệt kê ràng buộc (BR-21).
- **Hậu điều kiện:** Cây tổ chức, chức danh và membership cập nhật; dùng ngay bởi UC-ORG-01 cho phạm vi dữ liệu và phân giải người thực hiện.
- **Quy tắc:** BR-16, BR-17, BR-18, BR-20, BR-21; BR-10.
- **Số giao dịch:** 7.
- **Tiêu chí chấp nhận:**
  - Given admin định nghĩa loại cấp mới "Chi nhánh", When thêm nút loại "Chi nhánh" dưới một Tổng công ty, Then nút xuất hiện đúng cấp trong cây mà không phải sửa mã.
  - Given một nút có nhánh con, When di chuyển nút sang nút cha khác, Then đường dẫn của mọi nút con cập nhật theo và phạm vi kế thừa áp đúng nhánh mới.
  - Given cố di chuyển một nút vào chính nhánh con của nó, When lưu, Then hệ thống từ chối vì tạo vòng.
  - Given một nút còn người dùng đang thuộc, When xoá nút, Then hệ thống chặn và liệt kê ràng buộc.
  - Given tệp Excel cây tổ chức có 2 dòng mã cha không tồn tại, When import, Then các dòng hợp lệ được tạo và 2 dòng lỗi được báo cáo.

### UC-I-01 — Quản lý dự án

- **Mô tả:** Quản lý dự án khởi tạo dự án từ mẫu cấu trúc hoặc sao chép, cập nhật, chuyển trạng thái, cấu hình tuỳ chọn nghiệp vụ, export danh sách.
- **Actor chính:** AC-01 Quản lý dự án. **Actor phụ:** AC-08 (người được cấp quyền Khởi tạo dự án).
- **Tiền điều kiện:** Có `PERM.I.1.*`; đã có mẫu cấu trúc (VI.10).
- **Luồng chính:**
  1. Người dùng mở danh sách dự án (UC-GRID-01).
  2. Khởi tạo dự án từ mẫu cấu trúc (I.1.03): chọn mẫu, nhập thông tin, hệ thống dựng cây thư mục, quyền và quy trình mặc định từ mẫu.
  3. Hệ thống sinh mã dự án, lưu, ghi nhật ký.
- **Luồng thay thế:**
  - A1: Khởi tạo bằng sao chép cấu trúc dự án khác (I.1.04).
  - A2: Cập nhật thông tin / cấu hình tuỳ chọn nghiệp vụ (I.1.05, I.1.08).
  - A3: Chuyển trạng thái dự án (I.1.06) — hỏi xác nhận.
  - A4: Export danh sách dự án (I.1.07).
- **Ngoại lệ:**
  - E1: Thiếu quyền Khởi tạo dự án → ẩn/không cho thao tác.
  - E2: Mẫu cấu trúc đã ngừng sử dụng → không cho chọn.
- **Hậu điều kiện:** Dự án tồn tại với cây thư mục, quyền và quy trình mặc định.
- **Quy tắc:** BR-01 (mã định danh), BR-08 (quyền kế thừa), BR-10 (nhật ký).
- **Số giao dịch:** 7.
- **Tiêu chí chấp nhận:**
  - Given một mẫu cấu trúc đang hiệu lực, When khởi tạo dự án từ mẫu, Then dự án mới có cây thư mục và quyền mặc định theo mẫu.
  - Given người dùng không có `PERM.I.1.CREATE_PROJECT`, When mở màn hình dự án, Then nút khởi tạo không khả dụng.

### UC-I-02 — Quản lý thành viên dự án (gồm nhập/xuất Excel)

- **Mô tả:** Thêm/sửa/gỡ thành viên dự án và vai trò dự án của họ; import danh sách thành viên từ Excel, export danh sách.
- **Actor chính:** AC-01 Quản lý dự án.
- **Tiền điều kiện:** Dự án tồn tại; có `PERM.I.2.*` trên dự án.
- **Luồng chính:**
  1. Mở danh sách thành viên (UC-GRID-01).
  2. Thêm thành viên (I.2.02): chọn tài khoản, gán vai trò dự án (liên kết UC-VII-06) và phạm vi thư mục.
  3. Lưu, ghi nhật ký.
- **Luồng thay thế:**
  - A1: Sửa vai trò thành viên (I.2.03); Gỡ thành viên (I.2.04) — hỏi xác nhận.
  - A2: Import thành viên từ Excel (I.2.05): tải mẫu, kiểm tra, nhận dòng hợp lệ, báo cáo dòng lỗi.
  - A3: Export danh sách thành viên (I.2.06).
- **Ngoại lệ:**
  - E1: Tài khoản không tồn tại trong import → đánh dấu dòng lỗi.
  - E2: Gỡ thành viên đang là người xử lý công việc mở → cảnh báo, yêu cầu chuyển việc (UC-II-05).
- **Hậu điều kiện:** Danh sách thành viên và phạm vi quyền dự án cập nhật.
- **Quy tắc:** BR-08, BR-10.
- **Số giao dịch:** 6.
- **Tiêu chí chấp nhận:**
  - Given tệp Excel thành viên hợp lệ, When import, Then các thành viên được thêm với đúng vai trò dự án.
  - Given một thành viên còn công việc đang mở, When gỡ thành viên, Then hệ thống cảnh báo và chặn tới khi chuyển việc.

### UC-I-03 — Quản lý cây thư mục dự án

- **Mô tả:** Xem, thêm, sửa, di chuyển, xoá thư mục trong cây thư mục dự án.
- **Actor chính:** AC-06 Thành viên dự án (theo quyền được cấp).
- **Tiền điều kiện:** Có `PERM.I.3.*` trên nhánh thư mục.
- **Luồng chính:**
  1. Người dùng xem cây thư mục (I.3.01).
  2. Thêm thư mục con (I.3.02): nhập tên, hệ thống áp quyền kế thừa từ thư mục cha (BR-08).
  3. Lưu, ghi nhật ký.
- **Luồng thay thế:** A1 Sửa thư mục (I.3.03); A2 Di chuyển thư mục (I.3.04); A3 Xoá thư mục (I.3.05) → vào thùng rác (UC-I-11).
- **Ngoại lệ:**
  - E1: Di chuyển tạo vòng lặp cây → từ chối.
  - E2: Xoá thư mục chứa bộ hồ sơ đang trong quy trình → cảnh báo, chặn.
- **Hậu điều kiện:** Cấu trúc cây thư mục cập nhật, quyền kế thừa nhất quán.
- **Quy tắc:** BR-08, BR-11.
- **Số giao dịch:** 5.
- **Tiêu chí chấp nhận:**
  - Given thư mục cha có quyền P, When tạo thư mục con, Then thư mục con kế thừa quyền P trừ khi ngắt kế thừa (UC-I-04).
  - Given thư mục chứa bộ hồ sơ đang xử lý, When xoá, Then hệ thống chặn và cảnh báo.

### UC-I-04 — Phân quyền thư mục và bộ hồ sơ

- **Mô tả:** Xem/thêm/sửa/thu hồi quyền trên thư mục, bộ hồ sơ; ngắt hoặc khôi phục kế thừa quyền; xem quyền hiệu lực.
- **Actor chính:** AC-01 Quản lý dự án, AC-09 Quản trị hệ thống.
- **Tiền điều kiện:** Có `PERM.I.4.*` trên nút phạm vi.
- **Luồng chính:**
  1. Mở bảng quyền của thư mục/bộ hồ sơ (I.4.01).
  2. Thêm quyền cho (người dùng | nhóm | vai trò dự án) với mức quyền thư mục (I.4.02).
  3. Lưu; quyền kế thừa xuống nút con theo mặc định.
- **Luồng thay thế:** A1 Sửa/thu hồi quyền (I.4.03); A2 Ngắt/khôi phục kế thừa (I.4.04); A3 Xem quyền hiệu lực của người dùng (I.4.05).
- **Ngoại lệ:** E1 Ngắt kế thừa làm mất quyền của chính người đang thao tác → cảnh báo.
- **Hậu điều kiện:** Quyền phạm vi (Lớp 2) cập nhật, dùng bởi UC-SEC-01.
- **Quy tắc:** BR-08.
- **Số giao dịch:** 5.
- **Tiêu chí chấp nhận:**
  - Given một thư mục kế thừa quyền từ cha, When ngắt kế thừa và đặt quyền riêng, Then nút con chỉ áp quyền riêng.
  - Given người dùng được cấp quyền ở nút cha, When xem quyền hiệu lực ở nút con kế thừa, Then hiển thị đúng nguồn quyền kế thừa.

### UC-I-05 — Quản lý bộ hồ sơ

- **Mô tả:** Tạo, cập nhật, ngừng sử dụng/kích hoạt, xoá, huỷ nháp, di chuyển, sao chép bộ hồ sơ; mở/huỷ lần sửa đổi của bộ đã phát hành; quản lý nhóm con; export danh sách.
- **Actor chính:** AC-02 Người lập hồ sơ.
- **Tiền điều kiện:** Có `PERM.I.5.*`; thuộc dự án/thư mục được cấp.
- **Luồng chính:**
  1. Mở danh sách bộ hồ sơ (UC-GRID-01).
  2. Tạo bộ hồ sơ (I.5.01): nhập thông tin, hệ thống sinh mã bộ hồ sơ theo quy tắc mã (BR-01).
  3. Lưu ở trạng thái Đang soạn (WIP); chỉ nhóm soạn thảo và Quản lý dự án thấy (BR-03).
- **Luồng thay thế:** A1 Cập nhật (I.5.04); A2 Ngừng sử dụng/kích hoạt (I.5.01); A3 Huỷ nháp (I.5.06); A4 Di chuyển/Sao chép (I.5.07/.08); A5 Mở lần sửa đổi bộ đã phát hành (I.5.09); A6 Huỷ lần sửa đổi (I.5.10); A7 Quản lý nhóm con (I.5.05); A8 Export danh sách (I.5.02).
- **Ngoại lệ:**
  - E1: Xoá bộ hồ sơ đã trình/đã phát hành → chặn (BR-04).
  - E2: Mã bộ hồ sơ trùng → hệ thống sinh lại/từ chối.
- **Hậu điều kiện:** Bộ hồ sơ tồn tại với mã định danh và trạng thái vòng đời.
- **Quy tắc:** BR-01, BR-03, BR-04, BR-11.
- **Số giao dịch:** 14.
- **Tiêu chí chấp nhận:**
  - Given bộ hồ sơ mới tạo ở trạng thái Đang soạn, When người ngoài nhóm soạn thảo tra cứu, Then không thấy bộ hồ sơ (BR-03).
  - Given bộ hồ sơ đã phát hành, When mở lần sửa đổi mới, Then hệ thống tạo Revision mới giữ lịch sử bản cũ.

### UC-I-06 — Quản lý tài liệu và tải tệp

- **Mô tả:** Tải lên (kéo thả nhiều tệp, tiếp tục khi mất kết nối), cập nhật thông tin (đơn lẻ/hàng loạt), di chuyển, xoá, tải xuống, in, khai báo mẫu khung tên.
- **Actor chính:** AC-02 Người lập hồ sơ. **Actor phụ:** AC-SYS (quét mã độc, sinh mã).
- **Tiền điều kiện:** Bộ hồ sơ tồn tại; có `PERM.I.6.*`.
- **Luồng chính:**
  1. Người dùng kéo thả tệp vào bộ hồ sơ (I.6.03); tệp tới 2 GB tải theo từng phần, tiếp tục khi mất kết nối.
  2. Hệ thống kiểm tra định dạng, dung lượng, tên tệp theo quy tắc (BR-01); tính mã băm SHA-256 và quét mã độc trước khi ghi kho (BR-14).
  3. Hệ thống sinh mã định danh tài liệu, đưa tệp vào hàng đợi chuyển đổi (UC-IX-01), lưu phiên bản đầu.
- **Luồng thay thế:** A1 Tải phiên bản mới (I.6.05); A2 Cập nhật thông tin đơn/hàng loạt (I.6.06/.07); A3 Di chuyển (I.6.12); A4 Xoá (I.6.13) → thùng rác; A5 Tải xuống đơn/nhiều (I.6.14/.15); A6 In (I.6.06–.08); A7 Khai báo mẫu khung tên và trích xuất (I.6.16/.17).
- **Ngoại lệ:**
  - E1: Tên tệp sai quy tắc → từ chối nhận, chỉ rõ lỗi.
  - E2: Quét mã độc phát hiện nhiễm → từ chối ghi kho, cảnh báo, ghi nhật ký.
  - E3: Tải xuống thiếu `PERM.I.6.DOWNLOAD` hoặc ngoài phạm vi → từ chối (UC-SEC-01).
- **Hậu điều kiện:** Tài liệu có phiên bản, mã băm, trạng thái chuyển đổi; mọi lượt tải ghi nhật ký (BR-12).
- **Quy tắc:** BR-01, BR-12, BR-14.
- **Số giao dịch:** 12.
- **Tiêu chí chấp nhận:**
  - Given tệp 2 GB và mất kết nối giữa chừng, When nối lại, Then quá trình tải tiếp tục không phải tải lại từ đầu.
  - Given tệp có tên sai quy tắc, When tải lên, Then hệ thống từ chối và nêu quy tắc.
  - Given tệp nhiễm mã độc, When tải lên, Then hệ thống không ghi kho và ghi nhật ký cảnh báo.

### UC-I-07 — Nhập/Xuất Excel thông tin tài liệu

- **Mô tả:** Export thông tin tài liệu của bộ hồ sơ ra Excel và import cập nhật hàng loạt (I.6.08); trích xuất thông tin khung tên (I.6.17).
- **Actor chính:** AC-02 Người lập hồ sơ.
- **Tiền điều kiện:** Có `PERM.I.6.IMPORT_EXCEL` / `EXPORT_EXCEL`.
- **Luồng chính:**
  1. Export danh sách tài liệu kèm trường thông tin ra Excel theo mẫu.
  2. Người dùng chỉnh ngoài tệp rồi import lại.
  3. Hệ thống đối chiếu theo mã tài liệu, kiểm tra kiểu dữ liệu từng trường, cập nhật dòng hợp lệ, xuất báo cáo dòng lỗi.
- **Luồng thay thế:** A1 Trích xuất thông tin khung tên bản vẽ ra Excel (I.6.17).
- **Ngoại lệ:** E1 Cột không khớp mẫu → từ chối tệp; E2 Dòng sai kiểu dữ liệu → đánh dấu lỗi, không ghi.
- **Hậu điều kiện:** Thông tin tài liệu cập nhật theo tệp; nhật ký trước/sau.
- **Quy tắc:** BR-10.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given tệp import đúng mẫu với 1 dòng sai kiểu ngày, When import, Then các dòng còn lại cập nhật và dòng sai được báo lỗi.
  - Given export danh sách tài liệu, When mở tệp, Then có đủ cột trường thông tin mô tả đang cấu hình.

### UC-I-08 — Khoá sửa / Trả tệp / Buộc mở khoá tài liệu

- **Mô tả:** Khoá tài liệu để sửa (check-out), trả tệp đã sửa (check-in), buộc mở khoá khi cần.
- **Actor chính:** AC-02 Người lập hồ sơ.
- **Tiền điều kiện:** Tài liệu tồn tại; có `PERM.I.6.CHECKOUT/CHECKIN/FORCE_UNLOCK`.
- **Luồng chính:**
  1. Người dùng check-out tài liệu (I.6.09); hệ thống khoá, chỉ người khoá sửa được.
  2. Người dùng tải tệp sửa, check-in (I.6.10); hệ thống tạo phiên bản mới, mở khoá.
- **Luồng thay thế:** A1 Quản lý dự án buộc mở khoá (I.6.11) khi người khoá vắng mặt.
- **Ngoại lệ:** E1 Người khác cố sửa khi đang khoá → từ chối; E2 Check-in tệp sai quy tắc tên → từ chối (BR-01).
- **Hậu điều kiện:** Tài liệu ở trạng thái khoá hoặc đã có phiên bản mới.
- **Quy tắc:** BR-01.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given tài liệu đang check-out bởi A, When B cố sửa, Then hệ thống từ chối.
  - Given người khoá vắng mặt, When Quản lý dự án buộc mở khoá, Then tài liệu mở khoá và ghi nhật ký.

### UC-I-09 — Quản lý phiên bản và lịch sử tài liệu

- **Mô tả:** Xem danh sách phiên bản, khôi phục phiên bản cũ, so sánh hai phiên bản 2D, xem và export lịch sử thao tác bộ hồ sơ.
- **Actor chính:** AC-02 Người lập hồ sơ.
- **Tiền điều kiện:** Có `PERM.I.7.*`.
- **Luồng chính:**
  1. Xem danh sách phiên bản tài liệu (I.7.01).
  2. So sánh hai phiên bản bản vẽ 2D (I.7.03).
  3. Khôi phục phiên bản cũ (I.7.02) → tạo phiên bản mới từ bản cũ, giữ lịch sử.
- **Luồng thay thế:** A1 Xem lịch sử thao tác bộ hồ sơ (I.7.05); A2 Export lịch sử (I.7.06). (So sánh 3D I.7.04 thuộc đợt 3.)
- **Ngoại lệ:** E1 Phiên bản cũ đã bị xoá vĩnh viễn → không khôi phục được.
- **Hậu điều kiện:** Phiên bản/lịch sử hiển thị đầy đủ; thao tác ghi nhật ký (BR-10).
- **Quy tắc:** BR-10.
- **Số giao dịch:** 6.
- **Tiêu chí chấp nhận:**
  - Given tài liệu có 3 phiên bản, When khôi phục phiên bản 1, Then hệ thống tạo phiên bản 4 có nội dung bản 1 và giữ nguyên bản 2, 3.
  - Given hai phiên bản bản vẽ 2D, When so sánh, Then hệ thống hiển thị khác biệt.

### UC-I-10 — Xem trực tuyến bản vẽ 2D / tài liệu văn phòng / ảnh

- **Mô tả:** Xem bản vẽ 2D, tệp văn phòng, ảnh trên trình duyệt (không cài phần mềm thiết kế); đo trên 2D; in từ trình xem. (Xem 3D/CAD thuộc đợt 3.)
- **Actor chính:** AC-06 Thành viên dự án.
- **Tiền điều kiện:** Tài liệu đã chuyển đổi xong (UC-IX-01); có `PERM.I.8.VIEW`.
- **Luồng chính:**
  1. Người dùng mở tài liệu; trình xem tải bản đã chuyển đổi.
  2. Hiển thị trong ≤ 5 giây (REQ-N03).
  3. Người dùng cuộn, phóng, đo (I.8.02), in (I.8.03).
- **Luồng thay thế:** A1 Mở trong trình xem để bình luận (chuyển UC-II-06).
- **Ngoại lệ:** E1 Tệp chưa chuyển đổi xong → hiển thị trạng thái đang xử lý, cho tải tệp gốc; E2 Định dạng CAD/3D → đợt 3, hiển thị thông báo chưa hỗ trợ.
- **Hậu điều kiện:** Lượt xem ghi nhật ký (BR-12).
- **Quy tắc:** BR-12.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given bản vẽ 2D đã chuyển đổi, When mở trình xem, Then bản vẽ hiển thị trong ≤ 5 giây.
  - Given tệp chưa chuyển đổi xong, When mở, Then hệ thống báo đang xử lý và cho tải tệp gốc.

### UC-II-01 — Trình bộ hồ sơ vào quy trình

- **Mô tả:** Kiểm tra điều kiện trình, trình bộ hồ sơ, trình lại bộ bị trả lại, thu hồi bộ đã trình.
- **Actor chính:** AC-02 Người lập hồ sơ.
- **Tiền điều kiện:** Bộ hồ sơ ở Đang soạn; đã gán quy trình (UC-IV-03); có `PERM.II.1.*`.
- **Luồng chính:**
  1. Người dùng gọi kiểm tra điều kiện trình (II.1.01); hệ thống kiểm tra đủ tài liệu/thông tin bắt buộc.
  2. Đủ điều kiện → trình bộ hồ sơ (II.1.02); hệ thống chuyển bộ vào bước đầu quy trình, tạo công việc cho người xử lý, chuyển trạng thái sang Đang xử lý.
- **Luồng thay thế:** A1 Trình lại bộ bị trả lại (II.1.03); A2 Thu hồi bộ đã trình khi chưa ai xử lý (II.1.04).
- **Ngoại lệ:** E1 Chưa đủ điều kiện trình → chặn, liệt kê thiếu sót (BR-04); E2 Thu hồi khi đã có người xử lý → từ chối.
- **Hậu điều kiện:** Bộ hồ sơ vào quy trình; công việc xuất hiện ở "Việc của tôi" của người xử lý.
- **Quy tắc:** BR-04, BR-05.
- **Số giao dịch:** 4.
- **Tiêu chí chấp nhận:**
  - Given bộ hồ sơ thiếu tài liệu bắt buộc, When trình, Then hệ thống chặn và liệt kê thiếu sót.
  - Given bộ hồ sơ bị trả lại, When trình lại, Then bộ quay vào quy trình từ bước cấu hình (UC-IV-02).

### UC-II-02 — Việc của tôi

- **Mô tả:** Tra cứu việc cần xử lý, việc đã xử lý, theo dõi hồ sơ do tôi lập; là điểm tập trung mọi công việc.
- **Actor chính:** AC-10 Mọi người dùng.
- **Tiền điều kiện:** Phiên hợp lệ.
- **Luồng chính:**
  1. Người dùng mở "Việc của tôi"; hệ thống liệt kê việc cần xử lý theo hạn (UC-GRID-01).
  2. Người dùng chọn một việc → mở UC xử lý tương ứng (UC-II-03 hoặc UC-III-01).
- **Luồng thay thế:** A1 Xem việc đã xử lý (II.2.02); A2 Theo dõi hồ sơ tôi lập (II.2.03).
- **Ngoại lệ:** E1 Việc đã được người khác xử lý/uỷ quyền → cập nhật trạng thái, gỡ khỏi danh sách.
- **Hậu điều kiện:** Người dùng thấy đúng danh sách việc trong phạm vi.
- **Quy tắc:** BR-06.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given có công việc gán cho tôi, When mở "Việc của tôi", Then công việc xuất hiện kèm hạn xử lý.
  - Given việc đã được uỷ quyền cho người khác, When tôi mở danh sách, Then việc không còn ở danh sách của tôi.

### UC-II-03 — Xử lý bước kiểm tra – phê duyệt (Đạt / Trả lại)

- **Mô tả:** Người kiểm tra/phê duyệt mở hồ sơ cần xử lý, kết luận Đạt (hoặc Đạt kèm lưu ý) và chuyển bước, hoặc Trả lại về người lập. Đây là bước "thẩm định" theo nghĩa EDMS.
- **Actor chính:** AC-03 Người kiểm tra, AC-04 Người phê duyệt.
- **Tiền điều kiện:** Có công việc tại bước; có `PERM.II.3.*`.
- **Luồng chính:**
  1. Mở hồ sơ cần xử lý (II.3.01); xem tài liệu (UC-I-10), ý kiến (UC-II-04), bình luận (UC-II-06).
  2. Kết luận Đạt/Đạt kèm lưu ý và chuyển bước (II.3.02); hệ thống chuyển bộ sang bước kế hoặc hoàn tất quy trình → chuyển sang chờ phát hành (UC-III-01).
- **Luồng thay thế:** A1 Trả lại bộ hồ sơ (II.3.03) → bộ quay về người lập để trình lại (BR-05); A2 ghi mã kết quả kiểm tra (VI.19).
- **Ngoại lệ:** E1 Không phải người xử lý được phân → từ chối (UC-SEC-01); E2 Bộ đã bị thu hồi → không cho kết luận.
- **Hậu điều kiện:** Bộ hồ sơ chuyển bước hoặc trả lại; lịch sử xử lý ghi nhật ký.
- **Quy tắc:** BR-05 (chỉ Đạt hoặc Trả lại), BR-10.
- **Số giao dịch:** 3.
- **Tiêu chí chấp nhận:**
  - Given công việc ở bước kiểm tra, When kết luận Đạt, Then bộ chuyển sang bước tiếp theo đúng cấu hình quy trình.
  - Given công việc ở bước phê duyệt, When Trả lại, Then bộ quay về người lập ở trạng thái cho trình lại.
  - Given người dùng không phải người xử lý, When cố kết luận, Then hệ thống từ chối.

### UC-II-04 — Ý kiến kiểm tra trên tài liệu

- **Mô tả:** Thêm ý kiến đánh dấu trên bản vẽ 2D và ý kiến chung cho bộ hồ sơ; sửa/xoá, tra cứu, phản hồi, đóng/mở lại, export phiếu ý kiến. (Ý kiến trên 3D — II.4.02 — thuộc đợt 3.)
- **Actor chính:** AC-03 Người kiểm tra. **Actor phụ:** AC-04, AC-02.
- **Tiền điều kiện:** Bộ hồ sơ trong quy trình; có `PERM.II.4.*`.
- **Luồng chính:**
  1. Mở tài liệu trong trình xem; thêm ý kiến đánh dấu trên bản vẽ 2D (II.4.01) hoặc ý kiến chung (II.4.03), gắn mã kết quả kiểm tra (VI.19).
  2. Hệ thống lưu ý kiến gắn với phiên bản tài liệu, thông báo người liên quan.
- **Luồng thay thế:** A1 Sửa/Xoá ý kiến (II.4.04); A2 Tra cứu (II.4.05); A3 Phản hồi (II.4.06); A4 Đóng/Mở lại (II.4.07); A5 Export phiếu ý kiến (II.4.08).
- **Ngoại lệ:** E1 Sửa/xoá ý kiến của người khác khi không đủ quyền → từ chối.
- **Hậu điều kiện:** Ý kiến lưu theo phiên bản, dùng cho kết luận (UC-II-03).
- **Quy tắc:** BR-10.
- **Số giao dịch:** 8.
- **Tiêu chí chấp nhận:**
  - Given bản vẽ 2D, When thêm ý kiến đánh dấu, Then ý kiến gắn đúng vị trí và phiên bản.
  - Given một ý kiến đã đóng, When mở lại, Then trạng thái chuyển về mở và ghi nhật ký.

### UC-II-06 — Bình luận trực tiếp trên tài liệu (tức thời)

- **Mô tả:** Mọi người dùng được cấp quyền (kể cả đối tác AC-11) bình luận trực tiếp trên PDF/tệp văn phòng/ảnh ngay trong trình xem: bôi chọn, ghim điểm/vùng, trả lời và nhắc tên bằng @, giao người xử lý, đặt phạm vi nhìn thấy, chuyển phiên bản, chuyển thành ý kiến/RFI, xuất; **hiển thị tức thời** cho người đang xem cùng tài liệu.
- **Actor chính:** AC-06 Thành viên dự án, AC-11 Đối tác (nếu được cấp quyền Bình luận). **Actor phụ:** AC-SYS (kênh SSE).
- **Tiền điều kiện:** Có `PERM.II.6.*`; bình luận được bật cho dự án/trạng thái hồ sơ (II.6.16).
- **Luồng chính:**
  1. Người dùng mở tài liệu trong trình xem (UC-I-10).
  2. Chọn đoạn chữ/ghim điểm/khung vùng (II.6.01/.02), viết bình luận; đặt phạm vi nhìn thấy (II.6.06).
  3. Hệ thống lưu bình luận **tách khỏi tệp gốc, gắn với phiên bản tài liệu** (ADR-001); phát sự kiện qua SSE + LISTEN/NOTIFY (ADR-005).
  4. Người đang xem cùng tài liệu thấy bình luận mới tức thời (II.6.10) mà không tải lại trang.
- **Luồng thay thế:** A1 Trả lời/nhắc tên @ (II.6.04); A2 Giao người xử lý và hạn (II.6.05); A3 Sửa/Xoá bình luận của mình (II.6.07); A4 Đóng/Mở lại (II.6.08); A5 Xem/lọc và đi tới vị trí (II.6.09); A6 Chuyển bình luận sang phiên bản mới (II.6.11); A7 Chuyển thành ý kiến/RFI (II.6.12); A8 Xuất PDF kèm bình luận / bảng tổng hợp (II.6.13/.14). (Bình luận 3D II.6.03 và BCF II.6.15 — đợt 3.)
- **Ngoại lệ:** E1 Mất kết nối SSE → trình xem tự kết nối lại và đồng bộ bình luận còn thiếu; E2 Đối tác không có quyền Bình luận → chỉ xem; E3 Bình luận đang soạn khi phiên hết hạn → giữ nháp (HS-01 1.4.3).
- **Hậu điều kiện:** Bình luận lưu theo phiên bản, hiển thị cho người có quyền theo phạm vi nhìn thấy.
- **Quy tắc:** BR-06 (phạm vi nhìn thấy kiểm ở máy chủ), ADR-001, ADR-005.
- **Số giao dịch:** 16.
- **Tiêu chí chấp nhận:**
  - Given hai người cùng mở một PDF, When một người thêm bình luận, Then người kia thấy bình luận trong ≤5 giây mà không tải lại trang (HS-01 1.4.7).
  - Given 100 phiên đồng thời cùng mở một tài liệu, When một người thêm bình luận, Then hệ thống phát sự kiện qua SSE và p95 độ trễ hiển thị tới các phiên còn lại ≤5 giây (phù hợp số đo thử nghiệm SSE p95≈1ms, biên an toàn; NFR ở mục 5, số đo REQ-N* ở mục 6.2).
  - Given bình luận đặt phạm vi "nội bộ", When đối tác xem tài liệu, Then đối tác không thấy bình luận nội bộ.
  - Given tài liệu lên phiên bản mới, When chuyển bình luận sang phiên bản mới, Then bình luận giữ liên kết và yêu cầu xác nhận vị trí.

### UC-III-01 — Tiếp nhận và kiểm tra điều kiện phát hành

- **Mô tả:** Đầu mối phát hành tra cứu bộ hồ sơ chờ phát hành, kiểm tra điều kiện, xác nhận đủ điều kiện hoặc trả lại.
- **Actor chính:** AC-05 Đầu mối phát hành.
- **Tiền điều kiện:** Bộ hồ sơ đã qua kiểm tra–phê duyệt; có `PERM.III.1.*`.
- **Luồng chính:**
  1. Tra cứu danh sách chờ phát hành (III.1.01).
  2. Kiểm tra điều kiện phát hành (III.1.02): đủ dấu, mã mục đích, Revision, không còn ý kiến mở bắt buộc.
  3. Xác nhận đủ điều kiện (III.1.03) → chuyển sang UC-III-02.
- **Luồng thay thế:** A1 Trả lại tại bước phát hành (III.1.04) về người lập/ bước trước.
- **Ngoại lệ:** E1 Thiếu điều kiện → chặn xác nhận, liệt kê thiếu sót (BR-04).
- **Hậu điều kiện:** Bộ hồ sơ sẵn sàng phát hành hoặc bị trả lại.
- **Quy tắc:** BR-04.
- **Số giao dịch:** 4.
- **Tiêu chí chấp nhận:**
  - Given bộ hồ sơ thiếu mã mục đích sử dụng, When kiểm tra điều kiện phát hành, Then hệ thống chặn và nêu thiếu sót.
  - Given bộ hồ sơ đủ điều kiện, When xác nhận, Then chuyển sang màn hình phát hành.

### UC-III-02 — Phát hành hồ sơ

- **Mô tả:** Phát hành ngay hoặc hẹn giờ; đóng dấu điện tử; gán mã mục đích sử dụng và Revision; bản cũ chuyển "Bị thay thế"; phát hành bổ sung người nhận; huỷ hiệu lực.
- **Actor chính:** AC-05 Đầu mối phát hành. **Actor phụ:** AC-SYS (đóng dấu PDF X.1.09, thông báo X.1.07).
- **Tiền điều kiện:** Bộ hồ sơ đủ điều kiện (UC-III-01); có `PERM.III.2.*`.
- **Luồng chính:**
  1. Chọn phát hành ngay (III.2.01): gán mã mục đích sử dụng, Revision; chọn người nhận.
  2. Hệ thống đóng dấu điện tử lên PDF (X.1.09), tạo phiếu phát hành, chuyển bản cũ sang "Bị thay thế" (BR-02).
  3. Hệ thống gửi thông báo trong ứng dụng cho người nhận (X.1.07), ghi sổ phát hành (UC-III-04).
- **Luồng thay thế:** A1 Hẹn giờ phát hành (III.2.02) và Huỷ hẹn (III.2.03); A2 Phát hành bổ sung người nhận (III.2.04); A3 Huỷ hiệu lực hồ sơ đã phát hành (III.2.05) — hỏi xác nhận (BR-11).
- **Ngoại lệ:** E1 Đóng dấu PDF lỗi → đưa vào hàng đợi thử lại, không phát hành dở dang; E2 Huỷ hiệu lực khi đã bàn giao → cảnh báo.
- **Hậu điều kiện:** Bộ hồ sơ ở trạng thái Đã phát hành với Revision + mã mục đích; bản cũ Bị thay thế.
- **Quy tắc:** BR-02, BR-11.
- **Số giao dịch:** 5.
- **Tiêu chí chấp nhận:**
  - Given một Revision mới được phát hành, When hoàn tất, Then bản phát hành trước tự chuyển trạng thái "Bị thay thế".
  - Given phát hành ngay, When hoàn tất, Then PDF có dấu điện tử và người nhận nhận được thông báo trong ứng dụng.
  - Given hẹn giờ phát hành, When tới thời điểm hẹn, Then hệ thống tự phát hành (tác vụ nền X.1.08).

### UC-IV-02 — Cấu hình bước quy trình

- **Mô tả:** Quản trị nghiệp vụ thêm/sửa/xoá/sắp xếp bước quy trình, cấu hình trả lại và trình lại, kiểm tra hợp lệ quy trình.
- **Actor chính:** AC-08 Quản trị nghiệp vụ.
- **Tiền điều kiện:** Quy trình tồn tại (UC-IV-01); có `PERM.IV.2.*`.
- **Luồng chính:**
  1. Thêm bước (IV.2.01): đặt tên bước, loại bước (kiểm tra/phê duyệt), người/vai trò xử lý, hạn.
  2. Sắp xếp thứ tự bước (IV.2.02).
  3. Cấu hình hành vi trả lại/trình lại (IV.2.03).
  4. Kiểm tra hợp lệ quy trình (IV.2.04) trước khi áp dụng.
- **Luồng thay thế:** A1 Sửa/Xoá bước (IV.2.02).
- **Ngoại lệ:** E1 Quy trình không hợp lệ (không có bước phê duyệt, vòng lặp) → báo lỗi, chặn kích hoạt.
- **Hậu điều kiện:** Quy trình hợp lệ sẵn sàng áp dụng cho dự án (UC-IV-03).
- **Quy tắc:** BR-05.
- **Số giao dịch:** 4.
- **Tiêu chí chấp nhận:**
  - Given quy trình thiếu bước phê duyệt, When kiểm tra hợp lệ, Then hệ thống báo lỗi và chặn kích hoạt.
  - Given quy trình hợp lệ, When áp dụng cho dự án, Then bộ hồ sơ trình đi theo đúng các bước.

---

## 4. Đặc tả tóm tắt các Use Case đợt 1 còn lại

> Mỗi UC: mục tiêu, actor, luồng chính ngắn. Các UC này sẽ được chi tiết hoá khi vào phát triển module tương ứng; mọi thao tác và mã quyền đã liệt kê đầy đủ trong BA-04 + `BA-04-quyen.csv`.

- **UC-I-11 Quản lý thùng rác dự án (I.10):** Mục tiêu: khôi phục/xoá vĩnh viễn mục đã xoá. Actor: AC-01. Luồng: tra cứu thùng rác → khôi phục (I.10.02) hoặc xoá vĩnh viễn (I.10.03, hỏi xác nhận); mục nằm thùng rác 30 ngày rồi tự xoá (BR-11).
- **UC-II-05 Điều phối/uỷ quyền (II.5):** Mục tiêu: không gián đoạn xử lý khi người vắng. Actor: AC-01. Luồng: tạo uỷ quyền (II.5.01), tra cứu/huỷ (II.5.02), chuyển người xử lý một/hàng loạt việc (II.5.03/.04), chuyển quyền chủ trì bộ hồ sơ (II.5.05).
- **UC-III-03 Hồ sơ phát hành cho tôi (III.3):** Mục tiêu: người nhận xem và xác nhận đã nhận. Actor: AC-07. Luồng: tra cứu hồ sơ phát hành cho tôi (III.3.01) → xem (III.3.02) → xác nhận đã nhận (III.3.03).
- **UC-III-04 Sổ phát hành (III.4):** Mục tiêu: tra cứu lịch sử phát hành, nhắc người nhận. Actor: AC-05, AC-01. Luồng: tra cứu sổ (III.4.01), xem chi tiết phiếu (III.4.02), in/export (III.4.03), nhắc người chưa xác nhận (III.4.04).
- **UC-IV-01 Danh sách quy trình (IV.1):** Mục tiêu: quản lý vòng đời quy trình. Actor: AC-08. Luồng: CRUD, kích hoạt/ngừng, nhân bản quy trình (IV.1.01–.06).
- **UC-IV-03 Áp dụng quy trình cho dự án (IV.3):** Mục tiêu: gán quy trình mặc định và người phụ trách. Actor: AC-01. Luồng: gán quy trình cho thư mục/loại hồ sơ (IV.3.01), cấu hình ma trận người phụ trách (IV.3.02), import/export ma trận (IV.3.03).
- **UC-VI-01 Danh mục dùng chung cốt lõi (VI.1–VI.8):** Mục tiêu: quản lý các danh mục dự án, giai đoạn, hạng mục, bộ môn, loại hồ sơ, loại tài liệu, mã mục đích, tham số dùng chung. Actor: AC-08. Luồng: CRUD + kích hoạt/ngừng + import/export Excel cho từng danh mục.
- **UC-VI-02 Lịch làm việc (VI.9):** Mục tiêu: xác định ngày nghỉ/giờ chuẩn để tính hạn. Actor: AC-08. Luồng: xem lịch, thêm/sửa/xoá ngày nghỉ–làm bù, cấu hình giờ chuẩn, sao chép lịch năm trước.
- **UC-VI-03 Mẫu cấu trúc dự án (VI.10):** Mục tiêu: dựng sẵn cây thư mục, thuộc tính, quy trình và quyền mặc định để khởi tạo dự án. Actor: AC-08. Luồng: CRUD mẫu, dựng cây mẫu, gán thuộc tính/quy trình/quyền mặc định, xem trước, nhân bản, import/export.
- **UC-VI-04 Quy tắc mã định danh (VI.11):** Mục tiêu: cấu hình quy tắc sinh mã. Actor: AC-08. Luồng: CRUD quy tắc mã, gán cho loại hồ sơ/dự án (BR-01).
- **UC-VI-05 Quy tắc tên tệp (VI.12):** Mục tiêu: kiểm tra tên tệp khi nhận. Actor: AC-08. Luồng: CRUD quy tắc, thử với tên tệp mẫu, gán quy tắc (BR-01).
- **UC-VI-06 Mẫu dấu phát hành (VI.13):** Mục tiêu: mẫu dấu điện tử. Actor: AC-08. Luồng: CRUD mẫu dấu, xem thử, gán/ngừng/xoá.
- **UC-VI-07 Mô hình tổ chức (VI.14):** đã nâng lên đặc tả chi tiết ở mục 3 (cây đơn vị đa cấp, loại cấp tuỳ biến, chức danh/vị trí, membership, import/export) — nền cho `SCOPE.ORG` và quy trình động (UC-ORG-01).
- **UC-VI-08 Định dạng tệp (VI.15):** Mục tiêu: danh mục định dạng cho tải lên và chuyển đổi. Actor: AC-08. Luồng: CRUD, import/export.
- **UC-VI-09 Trường thông tin mô tả (VI.16):** Mục tiêu: trường metadata động cho hồ sơ. Actor: AC-08. Luồng: CRUD trường, đổi kiểu dữ liệu trường đã có dữ liệu, import/export.
- **UC-VI-10 Trạng thái hồ sơ (VI.17):** Mục tiêu: tuỳ biến hiển thị trạng thái. Actor: AC-08. Luồng: tra cứu, sửa tên hiển thị và màu.
- **UC-VI-11 Mã kết quả kiểm tra (VI.19):** Mục tiêu: danh mục kết quả cho ý kiến kiểm tra. Actor: AC-08. Luồng: CRUD mã kết quả.
- **UC-VII-02 Nhóm người dùng (VII.2):** Mục tiêu: nhóm để gán quyền tập thể. Actor: AC-09 (ranh giới QLDA xem CH-S1-06). Luồng: CRUD nhóm, thêm/gỡ thành viên, import/export.
- **UC-VII-04 Nhật ký (VII.4):** Mục tiêu: tra cứu nhật ký thao tác/truy cập/hệ thống. Actor: AC-09. Luồng: tra cứu/xem chi tiết/export nhật ký (append-only, BR-10), chạy lại tác vụ nền lỗi (VII.4.06).
- **UC-VII-05 Tham số hệ thống, mẫu thông báo, phiên (VII.5):** Mục tiêu: cấu hình tham số không sửa mã (AD-02). Actor: AC-09. Luồng: xem/sửa 13 nhóm tham số (đăng nhập, OTP, mật khẩu, tệp, hiển thị, quy trình, phát hành, thông báo, tích hợp, chia sẻ, tìm kiếm, lưu trữ), khôi phục mặc định, mẫu email, buộc kết thúc phiên (VII.5.19).
- **UC-VII-06 Vai trò dự án và mức quyền thư mục (VII.8):** Mục tiêu: định nghĩa vai trò dự án và mức quyền thư mục dùng trong UC-I-04/UC-VII-03. Actor: AC-09. Luồng: tra cứu danh mục quyền chức năng, CRUD vai trò dự án, cấu hình quyền của vai trò dự án, cấu hình hành động mức quyền thư mục, chính sách phân quyền.
- **UC-VIII-02 Thông tin cá nhân, thông báo, theo dõi (VIII.2):** Mục tiêu: tự phục vụ. Actor: AC-10. Luồng: xem/sửa thông tin cá nhân, chọn ngôn ngữ, cấu hình kênh nhận thông báo, xem/đọc/xoá thông báo, theo dõi/huỷ theo dõi dự án–thư mục–bộ hồ sơ, yêu thích/truy cập gần đây, hướng dẫn, gửi yêu cầu hỗ trợ.
- **UC-IX-01 Tích hợp dịch vụ chuyển đổi (IX.4):** Mục tiêu: chuyển tệp sang định dạng xem trực tuyến. Actor: AC-09 (cấu hình), AC-SYS (gửi/nhận). Luồng: cấu hình kết nối dịch vụ chuyển đổi (IX.4.01), gửi tệp và nhận kết quả (IX.4.02), tra cứu tệp lỗi và chuyển đổi lại (IX.4.03). Đợt 1 dùng bộ chuyển tệp mở (LibreOffice, Poppler); CAD/3D đợt 3.
- **UC-X-01 Dịch vụ nền tảng (X.1):** Mục tiêu: 12 dịch vụ chạy tự động (`PERM.X.1.SYSTEM`), không cấp cho người dùng nghiệp vụ. Actor: AC-SYS. Gồm: kiểm soát truy cập (X.1.01), ghi nhật ký (X.1.02), lưu tệp + quét mã độc (X.1.03), sinh mã (X.1.04), bộ máy quy trình (X.1.05), tính/nhắc hạn (X.1.06), thông báo (X.1.07), tác vụ nền (X.1.08), đóng dấu PDF (X.1.09), đánh chỉ mục (X.1.10), sao lưu/khôi phục (X.1.11), đa ngôn ngữ/thiết bị (X.1.12). Quản trị hệ thống theo dõi, không trực tiếp phân quyền cho người dùng.

---

## 5. Yêu cầu phi chức năng (NFR) theo ISO/IEC 25010

Bám HS-01 mục 1.4.3, 1.4.5; dẫn các ADR liên quan. Mỗi NFR có số đo kiểm chứng được (xem REQ-N* mục 6.2).

| Đặc tính 25010 | Yêu cầu định lượng | Nguồn |
|---|---|---|
| Hiệu năng (Performance efficiency) | 100 phiên đồng thời; 95% thao tác thông thường ≤ 3 giây; mở bản vẽ đã chuyển đổi ≤ 5 giây; tìm kiếm ≤ 5 giây | HS-01 1.4.3; RB-04 |
| Hiệu năng — khối lượng lớn | Tải tệp tới 2 GB/tệp theo từng phần, tiếp tục khi mất kết nối; export > 100.000 dòng / gói > 1 GB chạy nền + thông báo | HS-01 1.4.3 |
| Tính tương thích (Compatibility) | CSDL PostgreSQL 17 (thử nghiệm trên 16, kiểm thử lại trên 17 trước phát hành); không dùng hệ CSDL khác | ADR-004; RB-02 |
| Khả dụng/Dễ dùng (Usability) | Web App responsive + PWA; giao diện VI/EN; hướng dẫn từng bước trên màn hình; Lighthouse di động ≥ 80, LCP ≤ 2,5 giây | HS-01 1.4.2; ADR-013; RB-05 |
| Độ tin cậy (Reliability) | Sẵn sàng 99,5%/tháng; RPO gần 0 (lỗi máy chủ CSDL), ≤ 15 phút (khôi phục CSDL từ sao lưu), ≤ 24 giờ (tệp); RTO ≤ 15 phút (app/CSDL), ≤ 8 giờ (lưu trữ tệp) | HS-01 1.4.3, 1.4.5 |
| Độ tin cậy dữ liệu | Mỗi tệp có mã băm SHA-256; nhật ký ghi giá trị trước/sau; tác vụ tích hợp có mã chống trùng, thử lại theo tham số | HS-01 1.4.3; BR-10, BR-14 |
| Bảo mật (Security) | Phân quyền hai lớp kiểm ở máy chủ cho mọi đường ra; TLS 1.2+; mã hoá khi lưu; OTP đối tác; mật khẩu ≥ 8/4 loại; khoá 5 lần sai; tự đăng xuất 15 phút; liên kết tải hết hạn 15 phút | HS-01 1.4.3; BR-06, BR-07, BR-12, BR-13; ADR-003 |
| Bảo trì (Maintainability) | Kiến trúc Modular Clean Architecture + Interface + Repository + DI; mỗi module tự khai báo quyền (registry); tham số/danh mục/quy trình cấu hình trên giao diện, không sửa mã | ADR-001; AD-02; BR-09 |
| Tính khả chuyển (Portability) | Lớp lưu trữ dùng giao thức S3 chuẩn, đổi kho tương thích S3 không sửa mã; chạy on-premise bằng container | HS-01 1.4.5, 1.4.6 |
| Tính riêng tư | Dữ liệu cá nhân chỉ dùng cho đăng nhập/giao việc/thông báo; chỉ Quản trị hệ thống xem danh sách tài khoản đầy đủ; dữ liệu kiểm thử là giả lập | HS-01 1.4.3; BR-15; AD-03 |

---

## 6. Yêu cầu truy vết (REQ)

Mỗi yêu cầu: một câu "Hệ thống phải …", đơn nhất, kiểm chứng được, có nguồn (BR/HS-02/ADR) và ưu tiên MoSCoW; ánh xạ UC.

### 6.1. Yêu cầu chức năng

| REQ | Phát biểu "Hệ thống phải…" | Nguồn | UC | MoSCoW |
|---|---|---|---|---|
| REQ-01 | Hệ thống phải cho người dùng đăng nhập bằng tài khoản nội bộ và bắt buộc OTP với tài khoản đối tác. | BR-13; VIII.1.02 | UC-VIII-01 | Must |
| REQ-02 | Hệ thống phải tự đăng xuất phiên sau 15 phút không thao tác (giá trị cấu hình tham số). | BR-13; VIII.1.04 | UC-VIII-01 | Must |
| REQ-03 | Hệ thống phải bắt buộc mật khẩu tối thiểu 8 ký tự gồm 4 loại và khoá tài khoản sau 5 lần sai liên tiếp. | BR-13 | UC-VIII-01 | Must |
| REQ-04 | Hệ thống phải cho Quản trị hệ thống tạo, sửa, vô hiệu, đặt lại mật khẩu, mở khoá tài khoản nội bộ. | VII.1.03–.07 | UC-VII-01 | Must |
| REQ-05 | Hệ thống phải cho nhập/xuất tài khoản bằng Excel và báo cáo các dòng lỗi mà không ghi dòng lỗi. | VII.1.08 | UC-VII-01 | Should |
| REQ-06 | Hệ thống phải chỉ cho Quản trị hệ thống xem danh sách tài khoản đầy đủ. | BR-15 | UC-VII-01 | Must |
| REQ-07 | Hệ thống phải cho admin cấu hình vai trò và gán/thu mã quyền chức năng cho vai trò trên giao diện, không sửa mã. | BR-09; VII.3.02 | UC-VII-03 | Must |
| REQ-08 | Hệ thống phải cho admin gán vai trò cho người dùng/nhóm kèm phạm vi dữ liệu (SYSTEM/ORG/PROJECT/FOLDER/DOCSET/DOC). | VII.3.04; BR-08 | UC-VII-03 | Must |
| REQ-09 | Hệ thống phải để mỗi module tự khai báo danh mục quyền của mình vào registry khi khởi động, để admin cấp/thu mà không sửa mã. | BR-09; ADR-001 | UC-VII-03 | Must |
| REQ-10 | Hệ thống phải kiểm tra quyền chức năng (Lớp 1) và quyền dữ liệu (Lớp 2) ở máy chủ cho mọi yêu cầu API. | BR-06 | UC-SEC-01 | Must |
| REQ-11 | Hệ thống phải áp bộ lọc phân quyền SAU bộ lọc người dùng của lưới và chỉ chấp nhận cột/toán tử trong danh sách trắng, tham số hoá. | BR-07 | UC-SEC-01, UC-GRID-01 | Must |
| REQ-12 | Hệ thống phải suy ra phạm vi dữ liệu từ danh tính người dùng, không nhận phạm vi từ tham số client. | BR-06 | UC-SEC-01 | Must |
| REQ-13 | Hệ thống phải cho phân quyền tới từng thư mục và bộ hồ sơ, mặc định kế thừa xuống, cho phép ngắt kế thừa. | BR-08; I.4.04 | UC-I-04 | Must |
| REQ-14 | Hệ thống phải thực hiện lọc/sắp xếp/phân trang phía máy chủ trên mọi lưới danh sách và cho tra cứu/lọc từng cột. | RB-03; YC mục 1 | UC-GRID-01 | Must |
| REQ-15 | Hệ thống phải tra cứu không phân biệt dấu tiếng Việt trên lưới. | RB-03 | UC-GRID-01 | Should |
| REQ-16 | Hệ thống phải cho khởi tạo dự án từ mẫu cấu trúc hoặc sao chép cấu trúc dự án khác. | I.1.03–.04 | UC-I-01 | Must |
| REQ-17 | Hệ thống phải cho quản lý thành viên dự án và nhập thành viên từ Excel. | I.2.02–.05 | UC-I-02 | Must |
| REQ-18 | Hệ thống phải cho thêm/sửa/di chuyển/xoá thư mục với quyền kế thừa từ thư mục cha. | I.3.02–.05; BR-08 | UC-I-03 | Must |
| REQ-19 | Hệ thống phải cho tạo, cập nhật, ngừng/kích hoạt, xoá, huỷ nháp, di chuyển, sao chép bộ hồ sơ và mở lần sửa đổi của bộ đã phát hành. | I.5.01–.10 | UC-I-05 | Must |
| REQ-20 | Hệ thống phải chỉ cho nhóm soạn thảo và Quản lý dự án thấy bộ hồ sơ đang soạn (WIP). | BR-03 | UC-I-05 | Must |
| REQ-21 | Hệ thống phải cho tải lên nhiều tệp bằng kéo thả, hỗ trợ tệp tới 2 GB theo từng phần và tiếp tục khi mất kết nối. | HS-01 1.4.3; I.6.03 | UC-I-06 | Must |
| REQ-22 | Hệ thống phải sinh mã định danh tài liệu tự động và kiểm tra tên tệp theo quy tắc trước khi nhận. | BR-01; VI.11, VI.12 | UC-I-06, UC-VI-04, UC-VI-05 | Must |
| REQ-23 | Hệ thống phải tính mã băm SHA-256 và quét mã độc mỗi tệp trước khi ghi kho. | BR-14 | UC-I-06 | Must |
| REQ-24 | Hệ thống phải cho khoá sửa (check-out), trả tệp (check-in) và buộc mở khoá tài liệu. | I.6.09–.11 | UC-I-08 | Must |
| REQ-25 | Hệ thống phải quản lý phiên bản tài liệu, cho khôi phục phiên bản cũ, so sánh hai phiên bản 2D và xem/export lịch sử thao tác. | I.7.01–.06 | UC-I-09 | Must |
| REQ-26 | Hệ thống phải cho export và import thông tin tài liệu bằng Excel, cập nhật theo mã tài liệu và báo cáo dòng lỗi. | I.6.08 | UC-I-07 | Must |
| REQ-27 | Hệ thống phải phát hành liên kết tải xuống hết hạn sau 15 phút và ghi nhật ký mọi lượt xem/tải. | BR-12 | UC-SEC-01, UC-I-06 | Must |
| REQ-28 | Hệ thống phải hiển thị bản vẽ 2D, tệp văn phòng và ảnh trên trình xem web, cho đo trên 2D và in. | I.8.01–.03 | UC-I-10 | Must |
| REQ-29 | Hệ thống phải giữ mục bị xoá trong thùng rác 30 ngày (tham số) và cho khôi phục hoặc xoá vĩnh viễn. | BR-11; I.10 | UC-I-11 | Must |
| REQ-30 | Hệ thống phải kiểm tra điều kiện trình và chỉ cho trình bộ hồ sơ khi đủ điều kiện. | BR-04; II.1.01–.02 | UC-II-01 | Must |
| REQ-31 | Hệ thống phải cho trình lại bộ bị trả lại và thu hồi bộ đã trình khi chưa có người xử lý. | II.1.03–.04 | UC-II-01 | Must |
| REQ-32 | Hệ thống phải tập trung việc cần xử lý, việc đã xử lý và hồ sơ theo dõi tại màn hình "Việc của tôi". | II.2.01–.03 | UC-II-02 | Must |
| REQ-33 | Hệ thống phải tại mỗi bước quy trình chỉ cho người xử lý kết luận Đạt hoặc Trả lại, và trả lại quay về người lập để trình lại. | BR-05 | UC-II-03 | Must |
| REQ-34 | Hệ thống phải cho thêm/sửa/xoá/phản hồi/đóng-mở ý kiến kiểm tra gắn với phiên bản tài liệu và export phiếu ý kiến. | II.4.01,.03–.08 | UC-II-04 | Must |
| REQ-35 | Hệ thống phải cho người dùng được cấp quyền (kể cả đối tác) bình luận trực tiếp trên PDF/tệp văn phòng/ảnh ngay trong trình xem. | II.6.01–.02; HS-01 1.4.7 | UC-II-06 | Must |
| REQ-36 | Hệ thống phải hiển thị bình luận mới cho người đang mở cùng tài liệu trong ≤5 giây ở tải 100 phiên đồng thời, qua SSE, không cần tải lại trang. | II.6.10; HS-01 1.4.7; ADR-005 | UC-II-06 | Must |
| REQ-37 | Hệ thống phải lưu bình luận tách khỏi tệp gốc, gắn với phiên bản tài liệu, và cho chuyển bình luận sang phiên bản mới. | ADR-001; II.6.11 | UC-II-06 | Must |
| REQ-38 | Hệ thống phải cho đặt phạm vi nhìn thấy bình luận (nội bộ/nhóm/mọi người) và kiểm tra phạm vi ở máy chủ. | II.6.06; BR-06 | UC-II-06 | Should |
| REQ-39 | Hệ thống phải cho uỷ quyền xử lý, chuyển người xử lý một/hàng loạt công việc và chuyển quyền chủ trì bộ hồ sơ. | II.5.01–.05 | UC-II-05 | Should |
| REQ-40 | Hệ thống phải kiểm tra điều kiện phát hành và chỉ cho phát hành khi đủ điều kiện. | BR-04; III.1.02 | UC-III-01 | Must |
| REQ-41 | Hệ thống phải cho phát hành ngay hoặc hẹn giờ, đóng dấu điện tử lên PDF và gán mã mục đích sử dụng cùng Revision. | III.2.01–.02; X.1.09 | UC-III-02 | Must |
| REQ-42 | Hệ thống phải tự chuyển bản phát hành cũ sang trạng thái "Bị thay thế" khi phát hành Revision mới. | BR-02 | UC-III-02 | Must |
| REQ-43 | Hệ thống phải cho huỷ hiệu lực hồ sơ đã phát hành sau khi hỏi xác nhận. | BR-11; III.2.05 | UC-III-02 | Must |
| REQ-44 | Hệ thống phải ghi sổ phát hành, cho in/export phiếu phát hành và nhắc người nhận chưa xác nhận. | III.4.01–.04 | UC-III-04 | Should |
| REQ-45 | Hệ thống phải cho người nhận xem và xác nhận đã nhận hồ sơ phát hành cho mình. | III.3.01–.03 | UC-III-03 | Should |
| REQ-46 | Hệ thống phải cho cấu hình quy trình gồm thêm/sửa/xoá/sắp xếp bước, cấu hình trả lại/trình lại và kiểm tra hợp lệ trước khi áp dụng. | IV.2.01–.04 | UC-IV-02 | Must |
| REQ-47 | Hệ thống phải cho gán quy trình mặc định cho dự án và cấu hình/nhập-xuất ma trận người phụ trách. | IV.3.01–.03 | UC-IV-03 | Must |
| REQ-48 | Hệ thống phải cho quản lý các danh mục dùng chung (CRUD, kích hoạt/ngừng, nhập/xuất Excel) cho mọi nhóm danh mục đợt 1. | VI.1–VI.19 | UC-VI-01..11 | Must |
| REQ-49 | Hệ thống phải cho quản lý mẫu cấu trúc dự án gồm cây thư mục, thuộc tính, quy trình và quyền mặc định. | VI.10.01–.09 | UC-VI-03 | Should |
| REQ-50 | Hệ thống phải cho cấu hình quy tắc mã định danh và quy tắc tên tệp, kèm thử với tên tệp mẫu. | VI.11, VI.12; BR-01 | UC-VI-04, UC-VI-05 | Must |
| REQ-51 | Hệ thống phải cho admin cấu hình cây cơ cấu tổ chức đa cấp với loại cấp (OrgUnitType) tuỳ biến trên giao diện, mỗi nút có mã duy nhất và một nút cha, làm nền cho phân quyền và quy trình động. | VI.14; BR-16; YC mục 7 | UC-VI-07 | Must |
| REQ-52 | Hệ thống phải cho cấu hình trường thông tin mô tả động và cảnh báo khi đổi kiểu dữ liệu trường đã có dữ liệu. | VI.16 | UC-VI-09 | Should |
| REQ-53 | Hệ thống phải ghi nhật ký thao tác chỉ thêm (append-only), lưu giá trị trước/sau, không cho sửa/xoá. | BR-10 | UC-VII-04 | Must |
| REQ-54 | Hệ thống phải cho cấu hình tham số hệ thống, mẫu thông báo và quản lý phiên trên giao diện, không sửa mã. | AD-02; VII.5 | UC-VII-05 | Must |
| REQ-55 | Hệ thống phải cho người dùng quản lý thông tin cá nhân, thông báo trong ứng dụng, theo dõi dự án/thư mục/bộ hồ sơ và chọn ngôn ngữ. | VIII.2.01–.10 | UC-VIII-02 | Should |
| REQ-56 | Hệ thống phải cho cấu hình kết nối dịch vụ chuyển đổi, gửi tệp nhận kết quả và chuyển đổi lại tệp lỗi. | IX.4.01–.03 | UC-IX-01 | Could |
| REQ-57 | Hệ thống phải cung cấp các dịch vụ nền tảng tự động (sinh mã, bộ máy quy trình, tính hạn, thông báo, đóng dấu PDF, chỉ mục, sao lưu) chạy dưới quyền hệ thống. | X.1.01–.12 | UC-X-01 | Must |
| REQ-58 | Hệ thống phải hỏi xác nhận trước thao tác xoá, huỷ hiệu lực và phát hành. | BR-11 | nhiều UC | Must |
| REQ-59 | Hệ thống phải cho gắn chức danh/vị trí (OrgPosition) vào nút tổ chức và gán người dùng vào một hay nhiều nút (UserOrgMembership) với một nút đánh dấu chính, không gắn cứng tên người vào cấu hình. | VI.14; BR-18 | UC-VI-07 | Must |
| REQ-60 | Hệ thống phải cho gán vai trò kèm phạm vi `SCOPE.ORG` tại một nút tổ chức, mặc định kế thừa xuống toàn bộ nhánh con và cho tuỳ chọn giới hạn chỉ nút đó (không kế thừa). | BR-17; VII.3.04 | UC-VII-03, UC-ORG-01 | Must |
| REQ-61 | Hệ thống phải phân giải phạm vi dữ liệu ORG hiệu lực là hợp (union) các nhánh được cấp khi người dùng thuộc nhiều nút, kết hợp AND với quyền chức năng và kiểm ở máy chủ cho lưới, tìm kiếm và tải tệp. | BR-19; BR-06 | UC-ORG-01, UC-SEC-01 | Must |
| REQ-62 | Hệ thống phải cho máy quy trình cử người thực hiện bước theo vị trí/quan hệ tổ chức (ví dụ trưởng đơn vị của người trình) và phân giải người thực hiện từ mô hình tổ chức tại thời điểm chạy. | BR-20; ADR-014; IV.3 | UC-ORG-01, UC-IV-03 | Must |
| REQ-63 | Hệ thống phải cho di chuyển nút tổ chức mà không tạo vòng và tự cập nhật đường dẫn kế thừa của nhánh con; cảnh báo hoặc chặn ngừng/xoá nút còn người dùng, phạm vi hoặc quy trình tham chiếu. | BR-16; BR-21 | UC-VI-07 | Must |
| REQ-64 | Hệ thống phải cho import/export cây cơ cấu tổ chức bằng Excel, kiểm tra mã cha tồn tại và báo cáo các dòng lỗi mà không ghi dòng lỗi. | VI.14.05 | UC-VI-07 | Should |

### 6.2. Yêu cầu phi chức năng

| REQ | Phát biểu "Hệ thống phải…" | Nguồn | MoSCoW |
|---|---|---|---|
| REQ-N01 | Hệ thống phải phục vụ 100 phiên làm việc đồng thời đạt các chỉ tiêu hiệu năng. | HS-01 1.4.3; RB-04 | Must |
| REQ-N02 | Hệ thống phải phản hồi 95% thao tác thông thường (mở danh sách, xem chi tiết, lưu) trong 3 giây. | HS-01 1.4.3 | Must |
| REQ-N03 | Hệ thống phải mở bản vẽ đã chuyển đổi trên trình xem trong 5 giây. | HS-01 1.4.3 | Must |
| REQ-N04 | Hệ thống phải trả kết quả tìm kiếm trong 5 giây. | HS-01 1.4.3 | Should |
| REQ-N05 | Hệ thống phải cho tải lên tệp tới 2 GB theo từng phần và tiếp tục khi mất kết nối. | HS-01 1.4.3 | Must |
| REQ-N06 | Hệ thống phải xử lý export > 100.000 dòng và gói tải xuống > 1 GB bằng tác vụ nền và thông báo khi xong. | HS-01 1.4.3 | Should |
| REQ-N07 | Hệ thống phải đạt sẵn sàng 99,5%/tháng (không tính bảo trì có thông báo). | HS-01 1.4.3 | Should |
| REQ-N08 | Hệ thống phải đạt RPO ≤ 15 phút cho CSDL (gần 0 khi lỗi máy chủ), ≤ 24 giờ cho tệp; RTO ≤ 15 phút cho app/CSDL, ≤ 8 giờ cho lưu trữ tệp. | HS-01 1.4.5 | Must |
| REQ-N09 | Hệ thống phải truyền dữ liệu qua TLS 1.2 trở lên và mã hoá dữ liệu khi lưu. | HS-01 1.4.3 | Must |
| REQ-N10 | Hệ thống phải dùng CSDL PostgreSQL và không dùng hệ CSDL khác. | ADR-004; RB-02 | Must |
| REQ-N11 | Hệ thống phải xây theo Modular Clean Architecture kết hợp Interface, Repository Pattern và Dependency Injection. | ADR-001; RB-01 | Must |
| REQ-N12 | Hệ thống phải cung cấp giao diện tiếng Việt và tiếng Anh. | RB-05; HS-01 1.4.2 | Should |
| REQ-N13 | Hệ thống phải là Web App responsive kèm PWA, dùng trên điện thoại không cần cài từ kho ứng dụng. | ADR-013; HS-01 1.4.2 | Should |
| REQ-N14 | Hệ thống phải đạt Lighthouse di động ≥ 80 điểm và LCP ≤ 2,5 giây trên trang chính. | ADR-013 | Should |
| REQ-N15 | Hệ thống phải hiển thị thông báo chế độ bảo trì cho người dùng trước 10 phút. | HS-01 1.4.3 | Could |

---

## 7. Ma trận phân quyền vai trò × chức năng (tóm tắt)

Ma trận đầy đủ (vai trò × mã quyền × phạm vi) ở BA-04 và `BA-04-quyen.csv`. Bảng dưới tóm tắt khả năng theo nhóm chức năng chính của đợt 1 (✔ = có quyền mặc định theo HS-02; ○ = theo quyền được cấp/cấu hình).

| Chức năng chính | AC-01 QLDA | AC-02 Lập HS | AC-03 Kiểm tra | AC-04 Phê duyệt | AC-05 Phát hành | AC-06 TV dự án | AC-08 QT nghiệp vụ | AC-09 QTHT | AC-11 Đối tác |
|---|---|---|---|---|---|---|---|---|---|
| Quản lý dự án (I.1) | ✔ | | | | | ○ | ○ | | |
| Thành viên/thư mục/phân quyền (I.2–I.4) | ✔ | | | | | ○ | | ✔ | |
| Bộ hồ sơ/tài liệu/phiên bản (I.5–I.7) | ○ | ✔ | | | | ○ | | | |
| Xem trực tuyến (I.8) | ○ | ○ | ○ | ○ | ○ | ✔ | | | ○ |
| Trình (II.1) | | ✔ | | | | ○ | | | |
| Kiểm tra–phê duyệt (II.3) | | | ✔ | ✔ | | | | | |
| Ý kiến kiểm tra (II.4) | | ○ | ✔ | ✔ | | ○ | | | |
| Bình luận trực tiếp (II.6) | ○ | ○ | ○ | ○ | ○ | ○ | | | ○ |
| Phát hành (III) | ○ | | | | ✔ | | | | |
| Quản lý quy trình (IV) | ✔ | | | | | | ✔ | | |
| Danh mục dùng chung (VI) | ○ | | | | | ○ | ✔ | ○ | |
| Tài khoản/phân quyền/nhật ký (VII) | ○ | | | | | | | ✔ | |
| Tiện ích người dùng (VIII) | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ |

> Bảng tóm tắt chỉ liệt kê các actor có quyền nghiệp vụ đặc trưng. Hai actor còn lại xem BA-04: **AC-07 Người nhận phát hành** (quyền `PERM.III.3.VIEW/ACK_RECEIPT` ở nhóm III.3, và Tiện ích người dùng VIII) và **AC-10 Mọi người dùng** (Việc của tôi II.2, Tra cứu các nhóm có VIEW, và Tiện ích người dùng VIII). Ma trận đầy đủ vai trò × mã quyền × phạm vi ở BA-04 và `BA-04-quyen.csv`.

---

## 8. Yêu cầu trải nghiệm di động (bám ADR-013)

- **Thiết bị mục tiêu:** điện thoại iOS và Android, trình duyệt hiện đại; Web App responsive + PWA, không cài từ kho ứng dụng (REQ-N13). Kiểm thử trên 4 khung Playwright, một iPhone và một máy Android thật.
- **Tình huống dùng trên điện thoại (hiện trường):** tra cứu dự án/bộ hồ sơ, xem bản vẽ/tài liệu, bình luận kèm ảnh chụp, kết luận Đạt/Trả lại tại bước xử lý, xác nhận đã nhận hồ sơ phát hành, nhận thông báo công việc.
- **Chức năng ưu tiên trên di động:** Trang làm việc, Việc của tôi (UC-II-02), Tra cứu (UC-GRID-01), Thông báo (UC-VIII-02), trình xem + bình luận (UC-I-10, UC-II-06). Thanh tab dưới 5 mục: Trang làm việc, Việc của tôi, Tra cứu, Thông báo, Thêm; danh sách hiển thị dạng thẻ.
- **Ngoại tuyến (đợt 1):** **không** cho xem hồ sơ ngoại tuyến (rủi ro lộ bản vẽ, dùng nhầm bản bị thay thế — chốt cùng CH-17). Chỉ lưu sẵn khung ứng dụng, tệp tĩnh và danh mục không nhạy cảm; API nghiệp vụ, bản vẽ, bình luận, quyền đặt `no-store`. Bình luận đang soạn giữ nháp ở máy chủ, khi mất mạng giữ tạm trên thiết bị, xoá khi đăng xuất/gửi xong.
- **Khả năng thiết bị:** camera (đính kèm ảnh vào bình luận/ý kiến); vị trí và chia sẻ hệ thống **chưa dùng ở đợt 1** (không có yêu cầu HS-02; ghi câu hỏi mở nếu cần). Trình xem cảm ứng: hai ngón để phóng, chạm để ghim, có nút thay cho mọi cử chỉ; vùng chạm tối thiểu 44×44 px.
- **Thông báo đẩy:** Web Push **chưa làm** ở đợt 1 (cần máy chủ gọi dịch vụ Google/Apple qua proxy T&T; iOS chỉ hỗ trợ khi đã thêm vào màn hình chính). **Thông báo trong ứng dụng là kênh chính** (UC-VIII-02, X.1.07). PWA có manifest, biểu tượng, cài lên màn hình chính, trang báo mất mạng, thông báo có phiên bản mới; không tự tải lại khi đang nhập; đăng xuất xoá cache và bản nháp trên thiết bị.
- **Bảo mật di động:** PWA cần HTTPS và chứng chỉ được thiết bị tin cậy (chứng chỉ tự ký gây lỗi trên điện thoại đối tác); CSP không cho script nội tuyến; tắt chạy script trong PDF đối tác qua pdf.js và luôn vá pdf.js (F-09).

---

## 9. Câu hỏi mở phát sinh ở S1 (SRS)

Kế thừa CH-S1-01..06 của BA-01. Bổ sung ở BA-02 (mức Cao/Trung bình/Thấp). Không tự suy diễn yêu cầu.

| Mã | Câu hỏi | Mức | Ghi chú |
|---|---|---|---|
| CH-S2-01 | Điều kiện "đủ điều kiện trình" (II.1.01) và "đủ điều kiện phát hành" (III.1.02) gồm chính xác những kiểm tra nào (tài liệu bắt buộc, trường bắt buộc, ý kiến mở, dấu)? | Cao | Ảnh hưởng REQ-30, REQ-40 và luồng UC-II-01/UC-III-01. |
| CH-S2-02 | "Đạt kèm lưu ý" (II.3.02) khác "Đạt" ở hậu quả quy trình thế nào (có tạo việc theo dõi lưu ý không)? | Trung bình | Ảnh hưởng UC-II-03. |
| CH-S2-03 | Ngưỡng dòng/dung lượng để chuyển export và đóng gói tải xuống sang chạy nền (REQ-N06) lấy mặc định bao nhiêu ngoài mốc 100.000 dòng / 1 GB? | Trung bình | Cấu hình tham số VII.5. |
| CH-S2-04 | Hạn mức SSE đồng thời cho bình luận tức thời khi 100 phiên cùng mở tài liệu — cần số đo mục tiêu (độ trễ, số kết nối/APP). | Trung bình | Liên quan REQ-36, ADR-005; cần đo khi kiểm thử tải. |
| CH-S2-05 | Camera trên di động cho bình luận: giới hạn kích thước/định dạng ảnh đính kèm và có nén phía thiết bị không? | Thấp | Trải nghiệm di động mục 8. |
| CH-S2-06 | ~~Phạm vi dữ liệu "đơn vị" (`SCOPE.ORG`) có kích hoạt ở đợt 1 không?~~ **ĐÃ CHỐT: bật đợt 1** trên mô hình tổ chức đa cấp (YC mục 7; BA-01 mục 4.5). | — (đã giải quyết) | Đặc tả ở UC-VI-07, UC-ORG-01, REQ-51/59–64; BA-04 mục 1.3.1. |
| CH-S2-07 | Số cấp tối đa của cây tổ chức và có cho một nút nhiều cha (ma trận) không — ảnh hưởng mô hình đường dẫn kế thừa và hiệu năng lọc. | Trung bình | Nối CH-S1-07. Đợt 1 mô hình đơn cha. |
| CH-S2-08 | Đa pháp nhân: danh mục/quy trình/vai trò dùng chung toàn Tập đoàn hay riêng theo pháp nhân; dữ liệu có hiển thị chéo pháp nhân không — ảnh hưởng REQ-60/61 và UC-ORG-01. | Cao | Nối CH-S1-08. |
| CH-S2-09 | Dự án gắn với nút tổ chức nào để phân giải "phòng kỹ thuật của dự án" (UC-ORG-01 A3); quan hệ OrgUnit ↔ Nhóm người dùng (VII.2) có trùng mục đích không. | Trung bình | Nối CH-S1-09. Ảnh hưởng REQ-62, UC-IV-03. |

---

## 10. Bằng chứng tự kiểm

- Phủ 50/50 nhóm chức năng đợt 1 bằng 48 Use Case (gồm 3 UC xuyên suốt SEC/GRID/ORG); mỗi nhóm có ≥ 1 UC — đối chiếu cột Use Case trong `traceability.md`.
- 25 UC đặc tả chi tiết (mức "L", mục 3: tiền/hậu điều kiện, luồng chính/thay thế/ngoại lệ, quy tắc, số giao dịch, Given-When-Then) — gồm UC-ORG-01 và UC-VI-07 mới nâng chi tiết; 23 UC còn lại đặc tả tóm tắt (mức "T", mục 4).
- Mọi UC lõi có mã PERM tương ứng trong BA-04 (đối chiếu cột PERM mục 2 với BA-04/`BA-04-quyen.csv`).
- 64 REQ chức năng + 15 REQ phi chức năng, mỗi REQ có nguồn và MoSCoW, ánh xạ UC. REQ-51 refine + REQ-59..64 bổ sung cho mô hình tổ chức cấu hình được (YC mục 7).
- Nhất quán mô hình tổ chức: VI.14 có UC (UC-VI-07) + PERM (`PERM.VI.14.*`) + màn hình (BA-03 MH-30); SCOPE.ORG định nghĩa thống nhất BA-04 mục 1.3.1 ↔ BA-02 UC-ORG-01/REQ-60/61; thực thể OrgUnit/OrgPosition/UserOrgMembership khai báo ở BA-04 mục 1.6.
- Không dùng dữ liệu thật/PII (AD-03); không tự thẩm định; không tích DoD thay người thẩm định.
- Nhất quán với BA-01/BA-04 và ADR đã chốt (Go/ADR-002, PostgreSQL/ADR-004, Clean Arch+Repository+DI/ADR-001, AG Grid/ADR-003, SSE/ADR-005, PWA/ADR-013).
</content>
</invoke>
