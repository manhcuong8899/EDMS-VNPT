# BA-04 — Ma trận phân quyền đầy đủ (EDMS, ĐỢT 1)

- Mã tài liệu: BA-04 (bản dự thảo S1)
- Phạm vi: ĐỢT 1 theo PM-01 mục 2.4 — 50 nhóm chức năng của HS-02.
- Nguồn chức năng: `docs/01-Nghiep-vu/HS-02-Danh-sach-chuc-nang.csv` (394 dòng).
- Trạng thái: DỰ THẢO, chờ thẩm định. Tài liệu đặt ở thư mục staging `edms-dot1/` vì cổng S1 chưa mở.
- Yêu cầu nguồn: YC-bo-sung-khach-hang mục 5 (phân quyền chi tiết hai lớp), ADR-001 (mỗi module tự khai báo quyền).
- Tệp dữ liệu kèm theo: `BA-04-quyen.csv` (danh mục quyền đầy đủ, mỗi dòng truy về một dòng HS-02).

> Nguyên tắc: Admin tự cấu hình toàn bộ trên giao diện, KHÔNG viết cứng trong mã (YC mục 5). Mọi mã quyền trong tài liệu này truy vết được tới một dòng chức năng của HS-02.

## 1. Mô hình phân quyền hai lớp

EDMS áp dụng phân quyền hai lớp, kiểm tra độc lập và kết hợp theo phép AND:

- **Lớp 1 — Quyền chức năng × thao tác (RBAC chi tiết tới thao tác):** xác định người dùng ĐƯỢC LÀM GÌ (xem, thêm, sửa, xoá, nhập Excel, xuất Excel, trình, kiểm tra, phê duyệt, phát hành, bình luận, uỷ quyền, tải tệp…). Biểu diễn bằng mã quyền `PERM.<Phân hệ>.<Nhóm>.<Thao tác>`.
- **Lớp 2 — Quyền theo phạm vi dữ liệu (data scope / row-level):** xác định người dùng được làm trên PHẠM VI DỮ LIỆU NÀO (toàn hệ thống, đơn vị, dự án, thư mục, bộ hồ sơ, hồ sơ).

Một thao tác chỉ được phép khi: (người dùng có `PERM.*` tương ứng) **VÀ** (đối tượng dữ liệu nằm trong phạm vi được gán). Cả hai lớp đều kiểm tra ở máy chủ (HS-01 mục 1.4.1 "Máy chủ kiểm tra quyền chức năng và quyền dữ liệu cho mọi yêu cầu API").

### 1.1. Quy ước mã quyền (Lớp 1)

- Cú pháp: `PERM.<Phân hệ>.<Nhóm>.<THAO_TÁC>`. Ví dụ: `PERM.I.6.IMPORT_EXCEL`, `PERM.II.4.REVIEW_ADD`, `PERM.II.3.APPROVE_PASS`, `PERM.III.2.RELEASE`.
- `<Phân hệ>` dùng số La Mã của HS-02 (I, II, III, IV, VI, VII, VIII, IX, X).
- `<Nhóm>` dùng số nhóm của HS-02 (ví dụ nhóm I.6 → `I.6`).
- `<THAO_TÁC>` là mã thao tác chuẩn hoá (bảng dưới). Thao tác phủ đủ nghiệp vụ, không chỉ CRUD.

### 1.2. Bộ mã thao tác chuẩn (trích)

| Mã thao tác | Ý nghĩa | Nhóm nghiệp vụ |
|---|---|---|
| VIEW | Xem / Tra cứu | CRUD cơ bản |
| CREATE / UPDATE / DELETE | Thêm / Sửa / Xoá | CRUD cơ bản |
| TOGGLE_ACTIVE | Kích hoạt / Ngừng sử dụng | CRUD cơ bản |
| IMPORT_EXCEL / EXPORT_EXCEL | Nhập Excel / Xuất Excel | Nhập–xuất dữ liệu |
| IMPORT / EXPORT | Nhập / Xuất (phiếu, BCF, PDF) | Nhập–xuất dữ liệu |
| UPLOAD / DOWNLOAD | Tải tệp lên / Tải tệp xuống | Tệp |
| CHECKOUT / CHECKIN / FORCE_UNLOCK | Khoá sửa / Trả tệp / Buộc mở khoá | Tệp |
| COMPARE / RESTORE_VER | So sánh / Khôi phục phiên bản | Phiên bản |
| SUBMIT / RESUBMIT / WITHDRAW | Trình / Trình lại / Thu hồi | Quy trình kiểm tra–phê duyệt |
| PRECHECK_SUBMIT / PRECHECK_RELEASE | Kiểm tra điều kiện trình / phát hành | Quy trình |
| OPEN_TASK / APPROVE_PASS / APPROVE / RETURN | Mở việc / Duyệt Đạt / Phê duyệt (thẩm định) / Trả lại | Quy trình |
| REVIEW_ADD / REVIEW_EDIT / REVIEW_DELETE / REVIEW_REPLY / REVIEW_CLOSE | Ý kiến kiểm tra: thêm/sửa/xoá/phản hồi/đóng–mở | Ý kiến kiểm tra |
| COMMENT_ADD / COMMENT_EDIT / COMMENT_DELETE / COMMENT_REPLY / COMMENT_CLOSE | Bình luận: thêm/sửa/xoá/trả lời/đóng–mở | Bình luận trực tiếp |
| COMMENT_ASSIGN / COMMENT_SCOPE / COMMENT_CARRY / COMMENT_CONVERT / COMMENT_TOGGLE / COMMENT_LIVE / COMMENT_VIEW | Giao việc/đặt phạm vi/chuyển phiên bản/chuyển thành ý kiến/bật-tắt/nhận tức thời/xem–lọc bình luận | Bình luận trực tiếp |
| DELEGATE_CREATE / DELEGATE_MANAGE / REASSIGN / TRANSFER_LEAD | Uỷ quyền / Quản lý uỷ quyền / Chuyển người xử lý / Chuyển chủ trì | Điều phối công việc |
| RELEASE / SCHEDULE_RELEASE / CANCEL_SCHEDULE / REVOKE_RELEASE / RELEASE_CONFIRM | Phát hành / Hẹn giờ / Huỷ hẹn / Huỷ hiệu lực / Xác nhận đủ điều kiện | Phát hành |
| ACK_RECEIPT / REMIND | Xác nhận đã nhận / Nhắc người nhận | Phát hành |
| ASSIGN_ROLE / REVOKE_ROLE / EDIT_MATRIX / RESET_PWD / TOGGLE_ACCOUNT / INHERIT_TOGGLE | Gán/thu vai trò / Sửa ma trận / Đặt lại mật khẩu / Kích hoạt-vô hiệu tài khoản / Kế thừa quyền | Quản trị phân quyền |
| CHANGE_STATE / CREATE_PROJECT / RESTORE / PURGE / DISCARD | Chuyển trạng thái / Khởi tạo dự án / Khôi phục / Xoá vĩnh viễn / Huỷ nháp | Vòng đời đối tượng |
| CONFIG / VALIDATE / TEST / RETRY / RESET_DEFAULT / INTEGRATE / MANAGE / MEASURE / PRINT | Cấu hình / Kiểm tra hợp lệ / Chạy thử / Chạy lại / Khôi phục mặc định / Tích hợp / Quản lý con / Đo / In | Vận hành |
| SELF | Tự phục vụ (mặc định mọi người dùng đã đăng nhập) | Tiện ích người dùng |
| SYSTEM | Dịch vụ tự động của hệ thống — KHÔNG phân quyền cho người dùng cuối | Nền tảng |

> Lưu ý: nhóm VIII.1 (đăng nhập, đổi mật khẩu…) được cấp mặc định cho mọi tài khoản đã xác thực (`SELF`), không nằm trong ma trận cấp/thu của admin. Phân hệ X.1 là dịch vụ nền tảng chạy tự động (`SYSTEM`), chỉ Quản trị hệ thống theo dõi/điều khiển, không cấp cho người dùng nghiệp vụ.

### 1.3. Phạm vi dữ liệu (Lớp 2)

| Mã phạm vi | Cấp | Mô tả | Cách gán |
|---|---|---|---|
| SCOPE.SYSTEM | Toàn hệ thống | Áp mọi dữ liệu | Gán cho Quản trị hệ thống / Quản trị nghiệp vụ |
| SCOPE.ORG | Đơn vị (nút cây tổ chức) | Dữ liệu thuộc một nút tổ chức (VI.14) và — mặc định — toàn bộ nhánh con kế thừa xuống (mục 1.3.1) | Gán vai trò tại một nút tổ chức; theo đơn vị người dùng hoặc chỉ định. **Bật trong nền tảng đợt 1** (YC mục 7) |
| SCOPE.PROJECT | Dự án | Toàn bộ dữ liệu một dự án | Thành viên dự án (I.2), Quản lý dự án |
| SCOPE.FOLDER | Thư mục | Một nhánh cây thư mục và con của nó (I.3, I.4) | Phân quyền thư mục, có kế thừa |
| SCOPE.DOCSET | Bộ hồ sơ | Một bộ hồ sơ (I.5) | Phân quyền bộ hồ sơ |
| SCOPE.DOC | Hồ sơ/Tài liệu | Một tài liệu (I.6) | Chia sẻ, phát hành cho người nhận |

Nguyên tắc gán: quyền phạm vi gán cho (người dùng | nhóm | vai trò dự án) tại một nút phạm vi; mặc định **kế thừa xuống** các nút con; có thể **ngắt kế thừa** (I.4.04) để đặt quyền riêng. "Theo quyền được cấp" trong HS-02 chính là biểu hiện của Lớp 2.

### 1.3.1. SCOPE.ORG theo cây tổ chức có kế thừa (nền tảng đợt 1)

Mô hình tổ chức cấu hình được (BA-01 mục 4.5; HS-02 nhóm VI.14) là nền cho phạm vi dữ liệu theo đơn vị. Nền tảng triển khai cho Tập đoàn/Tổng công ty nên SCOPE.ORG **bật trong nền tảng đợt 1** (YC mục 7; giải quyết CH-S1-03).

**Gán vai trò theo nút tổ chức.** Admin gán `RoleAssignment` cho (người dùng | nhóm) với `DataScope` loại `ORG` trỏ tới **một nút OrgUnit**. Mặc định phạm vi gồm **nút đó và toàn bộ nhánh con** (kế thừa xuống cây, BR-17). Cờ `includeDescendants = false` giới hạn chỉ đúng nút đó (không kế thừa). Ví dụ: gán tại "Tổng công ty A" cho người kiểm soát hồ sơ toàn tổng công ty; gán tại "Phòng Kỹ thuật" (không kế thừa) cho người chỉ thấy dữ liệu một phòng.

**Kế thừa biểu diễn bằng đường dẫn nút.** Mỗi OrgUnit lưu **đường dẫn vật chất (materialized path)** gồm id tổ tiên; "thuộc nhánh của nút N" = đường dẫn bản ghi có tiền tố là đường dẫn của N. Nhờ đó máy chủ lọc theo nhánh bằng một điều kiện tiền tố, không đệ quy từng mức khi truy vấn lưới/tìm kiếm.

**Phân giải quyền hiệu lực khi người dùng ở nhiều nút.** Người dùng có thể thuộc nhiều nút (UserOrgMembership) và nhận nhiều `RoleAssignment` phạm vi ORG. Tập dữ liệu ORG hiệu lực = **hợp (union)** các nhánh của mọi phạm vi ORG được cấp (BR-19). Một bản ghi hiển thị khi: người dùng có `PERM.*` của thao tác **VÀ** đối tượng thuộc **ít nhất một** nhánh ORG được cấp (hoặc thuộc phạm vi PROJECT/FOLDER/DOCSET/DOC được cấp riêng). Hai lớp vẫn kết hợp AND; trong Lớp 2, nhiều nguồn phạm vi kết hợp theo union (nguyên tắc "cho phép rộng nhất trong phạm vi đã cấp"); đợt 1 **không** mô hình hoá "deny" cấp dòng theo nút. Mọi phân giải thực hiện **ở máy chủ**; phạm vi không nhận từ tham số client (mục 1.4, BR-06).

### 1.4. Kiểm tra ở máy chủ cho MỌI đường ra dữ liệu (YC mục 5.2, liên quan F-15)

Áp dụng cho ba đường ra: (a) lưới dữ liệu DataGrid, (b) kết quả tìm kiếm, (c) tải tệp.

1. **Thứ tự lọc:** máy chủ áp bộ lọc người dùng (lọc/sắp xếp/phân trang của DataGrid) TRƯỚC, rồi áp **bộ lọc phân quyền (Lớp 1 + Lớp 2) SAU cùng**, để client không thể bỏ qua lọc phân quyền.
2. **Danh sách trắng:** chỉ chấp nhận cột và toán tử lọc nằm trong danh sách trắng do module khai báo; mọi điều kiện lọc tham số hoá (không ghép chuỗi SQL).
3. **Không tin client:** phạm vi dữ liệu không nhận từ tham số client; máy chủ tự suy ra từ danh tính và bảng gán quyền. Với SCOPE.ORG, máy chủ dựng tập nhánh tổ chức hiệu lực (union các nút được cấp, mục 1.3.1) rồi áp vào điều kiện lọc của lưới, tìm kiếm và tải tệp.
4. **Tải tệp:** mỗi yêu cầu tải (DOWNLOAD) kiểm tra lại `PERM.*.DOWNLOAD` và phạm vi của chính tài liệu; liên kết tải có thời hạn 15 phút (HS-01 mục 1.4.3).
5. **Ghi nhật ký:** mọi lượt xem danh sách nhạy cảm, tìm kiếm, tải tệp ghi nhật ký (X.1.02).

### 1.5. Cơ chế tự khai báo quyền của module (registry)

Theo ADR-001 (Clean Architecture module hoá + Interface + DI):

- Mỗi module (phân hệ) hiện thực giao diện `KhaiBaoQuyen` (cổng ở lớp application), trả về **danh mục quyền của chính nó** (mã `PERM.*`, nhãn, nhóm thao tác, phạm vi áp dụng) khi nạp.
- Lúc khởi động (`src/bootstrap`, DI), nền tảng gom danh mục quyền từ mọi module vào **PermissionRegistry**; đồng bộ vào bảng `Permission` (thêm quyền mới, đánh dấu quyền không còn khai báo).
- Admin cấp/thu quyền trên giao diện (VII.3) dựa trên registry; **không sửa mã** để thêm/bớt quyền của vai trò.

### 1.6. Mô hình dữ liệu khái niệm

| Thực thể | Vai trò | Thuộc tính chính |
|---|---|---|
| `Permission` | Danh mục quyền do module khai báo | mã PERM, phân hệ, nhóm, thao tác, nhãn, mã HS-02 nguồn |
| `Role` | Vai trò (hệ thống hoặc dự án) | mã, tên, loại (hệ thống/dự án), trạng thái |
| `RolePermission` | Ma trận vai trò × quyền (Lớp 1) | role, permission |
| `DataScope` | Nút phạm vi dữ liệu (Lớp 2) | loại (SYSTEM/ORG/PROJECT/FOLDER/DOCSET/DOC), id đối tượng, kế thừa (`includeDescendants`) |
| `RoleAssignment` | Gán (người dùng/nhóm) × vai trò × phạm vi | subject, role, dataScope, hiệu lực |
| `UserGroup` | Nhóm người dùng (VII.2) | mã, tên, thành viên |
| `OrgUnitType` | Loại cấp tổ chức tuỳ biến (VI.14) | mã, tên (Tập đoàn/Tổng công ty/Phòng ban/Tổ…), thứ tự cấp, cho phép làm gốc |
| `OrgUnit` | Nút cây tổ chức (VI.14) | mã (duy nhất), tên, loại cấp, nút cha, đường dẫn (materialized path), thứ tự, cờ pháp nhân, trạng thái |
| `OrgPosition` | Chức danh/vị trí gắn nút (VI.14) | mã, tên (Trưởng đơn vị, Trưởng phòng…), nút/loại cấp áp dụng, loại vị trí (dùng cho quy trình động) |
| `UserOrgMembership` | Người dùng ∈ nút tổ chức (VI.14) | user, orgUnit, position (tuỳ chọn), cờ "chính" (primary), hiệu lực |

Quan hệ: người dùng → (RoleAssignment) → Role → (RolePermission) → Permission; mỗi RoleAssignment gắn một DataScope xác định Lớp 2. Với Lớp 2 theo tổ chức: `OrgUnitType` 1–n `OrgUnit` (cây tự tham chiếu qua `parentId` + đường dẫn), `OrgUnit` 1–n `OrgPosition`, `UserOrgMembership` nối người dùng với `OrgUnit` (và `OrgPosition`); `DataScope` loại ORG trỏ tới một `OrgUnit`, phạm vi hiệu lực mở theo nhánh con khi `includeDescendants = true`. Máy quy trình (ADR-014) đọc `OrgUnit`/`OrgPosition`/`UserOrgMembership` để phân giải người thực hiện theo vị trí/quan hệ tổ chức (BR-20).

## 2. Ma trận quyền phân hệ I — Quản lý hồ sơ dự án (chi tiết tới thao tác)

Phân hệ I (9 nhóm đợt 1: I.1–I.8, I.10) — 50 mã quyền. Cột "Vai trò mặc định" lấy từ cột Đối tượng sử dụng của HS-02.


**Nhóm I.1 — Dự án trên EDMS**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.1.VIEW` | I.1.01 | Tra cứu danh sách dự án | Xem / Tra cứu | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.VIEW` | I.1.02 | Xem chi tiết dự án | Xem / Tra cứu | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.CREATE_PROJECT` | I.1.03 | Khởi tạo dự án từ mẫu cấu trúc | Khởi tạo dự án | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.CREATE_PROJECT` | I.1.04 | Khởi tạo dự án bằng cách sao chép cấu trúc | Khởi tạo dự án | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.UPDATE` | I.1.04 | Khởi tạo dự án bằng cách sao chép cấu trúc | Sửa / Cập nhật / Cấu hình | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.UPDATE` | I.1.05 | Cập nhật thông tin dự án | Sửa / Cập nhật / Cấu hình | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.CHANGE_STATE` | I.1.06 | Chuyển trạng thái dự án | Chuyển trạng thái dự án | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.EXPORT_EXCEL` | I.1.07 | Export danh sách dự án | Xuất Excel / Export | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |
| `PERM.I.1.UPDATE` | I.1.08 | Cấu hình tuỳ chọn nghiệp vụ của dự án | Sửa / Cập nhật / Cấu hình | Quản lý dự án, Thành viên dự án (theo quyền được cấp), Quản lý dự án, Quản trị nghiệp vụ (người được cấp quyền Khởi tạo dự án), Mọi người dùng, Quản trị nghiệp vụ. |

**Nhóm I.2 — Thành viên dự án**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.2.VIEW` | I.2.01 | Tra cứu danh sách thành viên dự án | Xem / Tra cứu | Quản lý dự án, Thành viên dự án (theo quyền được cấp). |
| `PERM.I.2.CREATE` | I.2.02 | Thêm thành viên dự án | Thêm / Tạo mới | Quản lý dự án, Thành viên dự án (theo quyền được cấp). |
| `PERM.I.2.UPDATE` | I.2.03 | Sửa vai trò thành viên dự án | Sửa / Cập nhật / Cấu hình | Quản lý dự án, Thành viên dự án (theo quyền được cấp). |
| `PERM.I.2.DELETE` | I.2.04 | Gỡ thành viên khỏi dự án | Xoá / Gỡ | Quản lý dự án, Thành viên dự án (theo quyền được cấp). |
| `PERM.I.2.IMPORT_EXCEL` | I.2.05 | Import thành viên dự án từ Excel | Nhập Excel / Nhập dữ liệu | Quản lý dự án, Thành viên dự án (theo quyền được cấp). |
| `PERM.I.2.EXPORT_EXCEL` | I.2.06 | Export danh sách thành viên dự án | Xuất Excel / Export | Quản lý dự án, Thành viên dự án (theo quyền được cấp). |

**Nhóm I.3 — Cây thư mục dự án**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.3.VIEW` | I.3.01 | Xem cây thư mục dự án | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.3.CREATE` | I.3.02 | Thêm thư mục | Thêm / Tạo mới | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.3.UPDATE` | I.3.03 | Sửa thư mục | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.3.UPDATE` | I.3.04 | Di chuyển thư mục | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.3.DELETE` | I.3.05 | Xoá thư mục | Xoá / Gỡ | Thành viên dự án (theo quyền được cấp). |

**Nhóm I.4 — Phân quyền thư mục và bộ hồ sơ**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.4.VIEW` | I.4.01 | Xem bảng quyền | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.I.4.CREATE` | I.4.02 | Thêm quyền | Thêm / Tạo mới | Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.I.4.UPDATE` | I.4.03 | Sửa mức quyền / Thu hồi quyền | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.I.4.INHERIT_TOGGLE` | I.4.04 | Ngắt / Khôi phục kế thừa quyền | Ngắt / Khôi phục kế thừa quyền | Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.I.4.VIEW` | I.4.05 | Xem quyền hiệu lực của người dùng | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |

**Nhóm I.5 — Bộ hồ sơ**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.5.VIEW` | I.5.01 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ hồ sơ | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.CREATE` | I.5.01 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ hồ sơ | Thêm / Tạo mới | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.UPDATE` | I.5.01 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ hồ sơ | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.TOGGLE_ACTIVE` | I.5.01 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ hồ sơ | Kích hoạt / Ngừng sử dụng | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.DELETE` | I.5.01 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ hồ sơ | Xoá / Gỡ | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.EXPORT_EXCEL` | I.5.02 | Export danh sách bộ hồ sơ | Xuất Excel / Export | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.VIEW` | I.5.03 | Xem chi tiết bộ hồ sơ | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.UPDATE` | I.5.04 | Cập nhật thông tin bộ hồ sơ | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.MANAGE` | I.5.05 | Quản lý nhóm con trong bộ hồ sơ | Quản lý mục con | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.DISCARD` | I.5.06 | Huỷ bộ hồ sơ nháp | Huỷ bản nháp | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.UPDATE` | I.5.07 | Di chuyển bộ hồ sơ | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.UPDATE` | I.5.08 | Sao chép bộ hồ sơ | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.UPDATE` | I.5.09 | Mở lần sửa đổi bộ hồ sơ đã phát hành | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.5.UPDATE` | I.5.10 | Huỷ lần sửa đổi | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |

**Nhóm I.6 — Tài liệu trong bộ hồ sơ**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.6.VIEW` | I.6.01 | Tra cứu danh sách tài liệu | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.VIEW` | I.6.02 | Xem chi tiết tài liệu | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPLOAD` | I.6.03 | Tải lên tài liệu | Tải lên tệp | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPLOAD` | I.6.04 | Bổ sung tệp tham chiếu của mô hình | Tải lên tệp | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPLOAD` | I.6.05 | Tải phiên bản mới cho tài liệu | Tải lên tệp | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPDATE` | I.6.06 | Cập nhật thông tin tài liệu | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.PRINT` | I.6.06 | Cập nhật thông tin tài liệu | In | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPDATE` | I.6.07 | Cập nhật thông tin tài liệu hàng loạt | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.PRINT` | I.6.07 | Cập nhật thông tin tài liệu hàng loạt | In | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.IMPORT_EXCEL` | I.6.08 | Export / Import thông tin tài liệu bằng Excel | Nhập Excel / Nhập dữ liệu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.EXPORT_EXCEL` | I.6.08 | Export / Import thông tin tài liệu bằng Excel | Xuất Excel / Export | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.PRINT` | I.6.08 | Export / Import thông tin tài liệu bằng Excel | In | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.CHECKOUT` | I.6.09 | Khoá tài liệu để sửa (check-out) | Khoá sửa (check-out) | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPDATE` | I.6.09 | Khoá tài liệu để sửa (check-out) | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.CHECKIN` | I.6.10 | Trả tệp đã sửa (check-in) | Trả tệp (check-in) | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPDATE` | I.6.10 | Trả tệp đã sửa (check-in) | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.FORCE_UNLOCK` | I.6.11 | Huỷ khoá / Buộc mở khoá tài liệu | Buộc mở khoá | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.UPDATE` | I.6.12 | Di chuyển tài liệu | Sửa / Cập nhật / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.DELETE` | I.6.13 | Xoá tài liệu | Xoá / Gỡ | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.DOWNLOAD` | I.6.14 | Tải xuống tài liệu | Tải tệp xuống | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.DOWNLOAD` | I.6.15 | Tải xuống cả bộ hồ sơ / nhiều tài liệu | Tải tệp xuống | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.CONFIG` | I.6.16 | Khai báo mẫu khung tên của dự án | Khai báo / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.EXPORT_EXCEL` | I.6.17 | Trích xuất thông tin từ khung tên bản vẽ | Xuất Excel / Export | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |
| `PERM.I.6.CONFIG` | I.6.17 | Trích xuất thông tin từ khung tên bản vẽ | Khai báo / Cấu hình | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ, Quản lý dự án. |

**Nhóm I.7 — Phiên bản và lịch sử**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.7.VIEW` | I.7.01 | Xem danh sách phiên bản tài liệu | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.7.RESTORE_VER` | I.7.02 | Khôi phục phiên bản cũ | Khôi phục phiên bản cũ | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.7.COMPARE` | I.7.03 | So sánh hai phiên bản bản vẽ 2D | So sánh phiên bản | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.7.COMPARE` | I.7.04 | So sánh hai phiên bản mô hình 3D | So sánh phiên bản | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.7.VIEW` | I.7.05 | Xem lịch sử thao tác bộ hồ sơ | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.I.7.EXPORT_EXCEL` | I.7.06 | Export lịch sử thao tác bộ hồ sơ | Xuất Excel / Export | Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |

**Nhóm I.8 — Xem trực tuyến bản vẽ, mô hình**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.8.VIEW` | I.8.01 | Xem bản vẽ 2D và văn bản | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.8.MEASURE` | I.8.02 | Đo trên bản vẽ 2D | Đo trên bản vẽ / mô hình | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.8.PRINT` | I.8.03 | In tài liệu từ trình xem | In | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.8.VIEW` | I.8.04 | Xem mô hình 3D | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.8.VIEW` | I.8.05 | Xem thuộc tính cấu kiện, mặt cắt, đo 3D | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.8.MEASURE` | I.8.05 | Xem thuộc tính cấu kiện, mặt cắt, đo 3D | Đo trên bản vẽ / mô hình | Thành viên dự án (theo quyền được cấp). |
| `PERM.I.8.VIEW` | I.8.06 | Xem hợp nhất nhiều mô hình | Xem / Tra cứu | Thành viên dự án (theo quyền được cấp). |

**Nhóm I.10 — Thùng rác dự án**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.I.10.VIEW` | I.10.01 | Tra cứu thùng rác | Xem / Tra cứu | Quản lý dự án. |
| `PERM.I.10.RESTORE` | I.10.02 | Khôi phục mục đã xoá | Khôi phục mục đã xoá | Quản lý dự án. |
| `PERM.I.10.DELETE` | I.10.02 | Khôi phục mục đã xoá | Xoá / Gỡ | Quản lý dự án. |
| `PERM.I.10.PURGE` | I.10.03 | Xoá vĩnh viễn | Xoá vĩnh viễn | Quản lý dự án. |
| `PERM.I.10.DELETE` | I.10.03 | Xoá vĩnh viễn | Xoá / Gỡ | Quản lý dự án. |

## 3. Ma trận quyền phân hệ II — Kiểm tra – phê duyệt hồ sơ (chi tiết tới thao tác)

Phân hệ II (6 nhóm đợt 1: II.1–II.6) — 39 mã quyền. Bao gồm trình–kiểm tra–phê duyệt (thẩm định), ý kiến kiểm tra, bình luận trực tiếp, điều phối/uỷ quyền.


**Nhóm II.1 — Trình bộ hồ sơ**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.II.1.PRECHECK_SUBMIT` | II.1.01 | Kiểm tra điều kiện trình | Kiểm tra điều kiện trình | Người lập hồ sơ. |
| `PERM.II.1.SUBMIT` | II.1.02 | Trình bộ hồ sơ | Trình vào quy trình | Người lập hồ sơ. |
| `PERM.II.1.RESUBMIT` | II.1.03 | Trình lại bộ hồ sơ bị trả lại | Trình lại | Người lập hồ sơ. |
| `PERM.II.1.RETURN` | II.1.03 | Trình lại bộ hồ sơ bị trả lại | Trả lại | Người lập hồ sơ. |
| `PERM.II.1.SUBMIT` | II.1.04 | Thu hồi bộ hồ sơ đã trình | Trình vào quy trình | Người lập hồ sơ. |
| `PERM.II.1.WITHDRAW` | II.1.04 | Thu hồi bộ hồ sơ đã trình | Thu hồi | Người lập hồ sơ. |

**Nhóm II.2 — Việc của tôi**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.II.2.VIEW` | II.2.01 | Tra cứu danh sách việc cần xử lý | Xem / Tra cứu | Người lập hồ sơ, Người kiểm tra, Người phê duyệt, Đầu mối phát hành, Mọi người dùng. |
| `PERM.II.2.VIEW` | II.2.02 | Tra cứu danh sách việc đã xử lý | Xem / Tra cứu | Người lập hồ sơ, Người kiểm tra, Người phê duyệt, Đầu mối phát hành, Mọi người dùng. |
| `PERM.II.2.TRACK` | II.2.03 | Theo dõi hồ sơ tôi lập | Theo dõi | Người lập hồ sơ, Người kiểm tra, Người phê duyệt, Đầu mối phát hành, Mọi người dùng. |

**Nhóm II.3 — Xử lý bước kiểm tra – phê duyệt**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.II.3.OPEN_TASK` | II.3.01 | Mở hồ sơ cần xử lý | Mở hồ sơ cần xử lý | Người kiểm tra, Người phê duyệt. |
| `PERM.II.3.APPROVE_PASS` | II.3.02 | Duyệt Đạt hoặc Đạt kèm lưu ý và chuyển bước | Duyệt Đạt / chuyển bước | Người kiểm tra, Người phê duyệt. |
| `PERM.II.3.RETURN` | II.3.03 | Trả lại bộ hồ sơ | Trả lại | Người kiểm tra, Người phê duyệt. |

**Nhóm II.4 — Ý kiến kiểm tra**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.II.4.REVIEW_ADD` | II.4.01 | Thêm ý kiến đánh dấu trên bản vẽ 2D | Thêm ý kiến kiểm tra | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.CREATE` | II.4.01 | Thêm ý kiến đánh dấu trên bản vẽ 2D | Thêm / Tạo mới | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.REVIEW_ADD` | II.4.02 | Thêm ý kiến trên mô hình 3D | Thêm ý kiến kiểm tra | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.CREATE` | II.4.02 | Thêm ý kiến trên mô hình 3D | Thêm / Tạo mới | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.REVIEW_ADD` | II.4.03 | Thêm ý kiến chung cho bộ hồ sơ | Thêm ý kiến kiểm tra | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.CREATE` | II.4.03 | Thêm ý kiến chung cho bộ hồ sơ | Thêm / Tạo mới | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.REVIEW_EDIT` | II.4.04 | Sửa / Xoá ý kiến | Sửa ý kiến | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.REVIEW_DELETE` | II.4.04 | Sửa / Xoá ý kiến | Xoá ý kiến | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.UPDATE` | II.4.04 | Sửa / Xoá ý kiến | Sửa / Cập nhật / Cấu hình | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.VIEW` | II.4.05 | Tra cứu danh sách ý kiến | Xem / Tra cứu | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.REVIEW_REPLY` | II.4.06 | Phản hồi ý kiến | Phản hồi ý kiến | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.REVIEW_CLOSE` | II.4.07 | Đóng / Mở lại ý kiến | Đóng / Mở lại ý kiến | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |
| `PERM.II.4.EXPORT` | II.4.08 | Export phiếu ý kiến | Xuất phiếu ý kiến | Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Người lập hồ sơ. |

**Nhóm II.5 — Điều phối công việc**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.II.5.DELEGATE_CREATE` | II.5.01 | Tạo uỷ quyền xử lý | Tạo uỷ quyền | Quản lý dự án, Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.II.5.DELEGATE_MANAGE` | II.5.02 | Tra cứu / Huỷ uỷ quyền | Tra cứu / Huỷ uỷ quyền | Quản lý dự án, Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.II.5.VIEW` | II.5.02 | Tra cứu / Huỷ uỷ quyền | Xem / Tra cứu | Quản lý dự án, Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.II.5.REASSIGN` | II.5.03 | Chuyển người xử lý một công việc | Chuyển người xử lý | Quản lý dự án, Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.II.5.REASSIGN` | II.5.04 | Chuyển hàng loạt công việc của một người | Chuyển người xử lý | Quản lý dự án, Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |
| `PERM.II.5.TRANSFER_LEAD` | II.5.05 | Chuyển quyền chủ trì bộ hồ sơ | Chuyển quyền chủ trì | Quản lý dự án, Người kiểm tra, Người phê duyệt, Thành viên dự án (theo quyền được cấp), Quản trị hệ thống. |

**Nhóm II.6 — Bình luận trực tiếp trên tài liệu (bắt buộc)**

| Mã quyền | Mã HS-02 | Chức năng | Thao tác | Vai trò mặc định (HS-02) |
|---|---|---|---|---|
| `PERM.II.6.COMMENT_EDIT` | II.6.01 | Bôi chọn đoạn chữ để bình luận, tô sáng, đề nghị sửa | Sửa bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_ADD` | II.6.01 | Bôi chọn đoạn chữ để bình luận, tô sáng, đề nghị sửa | Thêm bình luận trên tài liệu | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.UPDATE` | II.6.01 | Bôi chọn đoạn chữ để bình luận, tô sáng, đề nghị sửa | Sửa / Cập nhật / Cấu hình | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_ADD` | II.6.02 | Ghim điểm, khung vùng, mũi tên, vẽ tự do trên trang | Thêm bình luận trên tài liệu | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_ADD` | II.6.03 | Bình luận theo cấu kiện, góc nhìn trên mô hình 3D | Thêm bình luận trên tài liệu | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_REPLY` | II.6.04 | Trả lời, nhắc tên bằng @, đính kèm ảnh, tệp | Trả lời / nhắc tên trong bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_ASSIGN` | II.6.05 | Giao người xử lý và hạn cho bình luận | Giao người xử lý bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_SCOPE` | II.6.06 | Chọn phạm vi nhìn thấy nội bộ, nhóm, mọi người xem | Đặt phạm vi nhìn thấy bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_EDIT` | II.6.07 | Sửa / Xoá bình luận của mình | Sửa bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_DELETE` | II.6.07 | Sửa / Xoá bình luận của mình | Xoá bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.UPDATE` | II.6.07 | Sửa / Xoá bình luận của mình | Sửa / Cập nhật / Cấu hình | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_CLOSE` | II.6.08 | Đóng / Mở lại bình luận | Đóng / Mở lại bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_VIEW` | II.6.09 | Xem, lọc danh sách bình luận và đi tới vị trí | Xem / lọc bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_LIVE` | II.6.10 | Hiển thị bình luận mới tức thời | Nhận bình luận tức thời | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_CARRY` | II.6.11 | Chuyển bình luận sang phiên bản mới, xác nhận vị trí | Chuyển bình luận sang phiên bản mới | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_CONVERT` | II.6.12 | Chuyển bình luận thành ý kiến kiểm tra hoặc yêu cầu làm rõ | Chuyển bình luận thành ý kiến/RFI | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.EXPORT` | II.6.13 | Xuất PDF kèm bình luận | Xuất PDF kèm bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.EXPORT` | II.6.14 | Export bảng tổng hợp bình luận và phản hồi | Xuất bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.EXPORT` | II.6.15 | Export / Import bình luận mô hình theo BCF | Xuất bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.IMPORT` | II.6.15 | Export / Import bình luận mô hình theo BCF | Nhập bình luận (BCF) | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |
| `PERM.II.6.COMMENT_TOGGLE` | II.6.16 | Bật / Tắt bình luận theo dự án, trạng thái hồ sơ | Bật / Tắt bình luận | Mọi người dùng được cấp quyền Bình luận, kể cả đối tác; Quản lý dự án (cấu hình). |

## 4. Ma trận quyền các phân hệ còn lại của đợt 1 (mức nhóm chức năng)

Theo YC: các phân hệ III, IV, VI, VII, VIII, IX, X của đợt 1 lập ở mức nhóm chức năng, không bỏ sót nhóm nào; chi tiết tới từng thao tác đã có đầy đủ trong `BA-04-quyen.csv` và sẽ được chốt khi đặc tả SRS (BA-02).

### 4.1. Phân hệ III — Phát hành hồ sơ & IV — Quản lý quy trình

| Nhóm HS-02 | Tên nhóm | Số mã quyền | Thao tác (mã rút gọn) | Vai trò mặc định tiêu biểu |
|---|---|---|---|---|
| III.1 | Tiếp nhận hồ sơ chờ phát hành | 4 | VIEW, PRECHECK_RELEASE, RELEASE_CONFIRM, RETURN | Đầu mối phát hành. |
| III.2 | Phát hành | 4 | RELEASE, SCHEDULE_RELEASE, CANCEL_SCHEDULE, REVOKE_RELEASE | Đầu mối phát hành. |
| III.3 | Hồ sơ được phát hành cho tôi | 2 | VIEW, ACK_RECEIPT | Người nhận phát hành. |
| III.4 | Sổ phát hành | 4 | VIEW, EXPORT_EXCEL, PRINT, REMIND | Đầu mối phát hành, Quản lý dự án. |
| IV.1 | Danh sách quy trình | 5 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE | Quản trị nghiệp vụ, Quản lý dự án, Quản lý dự án (chỉ xem). |
| IV.2 | Cấu hình bước quy trình | 6 | CREATE, UPDATE, DELETE, RESUBMIT, RETURN, VALIDATE | Quản trị nghiệp vụ. |
| IV.3 | Áp dụng quy trình cho dự án | 4 | SUBMIT, UPDATE, IMPORT_EXCEL, EXPORT_EXCEL | Quản lý dự án. |

### 4.2. Phân hệ VI — Danh mục dùng chung (18 nhóm đợt 1: VI.1–VI.17, VI.19)

| Nhóm HS-02 | Tên nhóm | Số mã quyền | Thao tác (mã rút gọn) | Vai trò mặc định tiêu biểu |
|---|---|---|---|---|
| VI.1 | Danh mục dự án | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.2 | Danh mục giai đoạn thiết kế | 6 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.3 | Danh mục hạng mục | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.4 | Danh mục bộ môn | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.5 | Danh mục loại hồ sơ | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.6 | Danh mục loại tài liệu | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.7 | Danh mục mã mục đích sử dụng và mục đích phát hành | 6 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.8 | Danh mục tham số dùng chung | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.9 | Lịch làm việc | 4 | VIEW, CREATE, UPDATE, DELETE | Quản trị nghiệp vụ, Người dùng nghiệp vụ (chỉ xem). |
| VI.10 | Mẫu cấu trúc dự án | 8 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL, MANAGE | Quản trị nghiệp vụ. |
| VI.11 | Quy tắc sinh mã hồ sơ, tài liệu | 5 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE | Quản trị nghiệp vụ. |
| VI.12 | Quy tắc đặt tên tệp | 6 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, TEST | Quản trị nghiệp vụ. |
| VI.13 | Mẫu dấu phát hành | 5 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE | Quản trị nghiệp vụ. |
| VI.14 | Cơ cấu tổ chức | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị hệ thống, Người dùng nghiệp vụ (chỉ xem). |
| VI.15 | Danh mục định dạng tệp | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.16 | Danh mục trường thông tin mô tả | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị nghiệp vụ, Thành viên dự án (theo quyền được cấp), Người dùng… |
| VI.17 | Hiển thị trạng thái hồ sơ | 2 | VIEW, UPDATE | Quản trị nghiệp vụ, Người dùng nghiệp vụ (chỉ xem). |
| VI.19 | Danh mục mã kết quả kiểm tra | 5 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE | Quản trị nghiệp vụ, Người dùng nghiệp vụ (chỉ xem). |

> **VI.14 — Cơ cấu tổ chức** là nhóm neo cho mô hình tổ chức cấu hình được (BA-01 mục 4.5): 7 mã quyền (`PERM.VI.14.VIEW/CREATE/UPDATE/TOGGLE_ACTIVE/DELETE/IMPORT_EXCEL/EXPORT_EXCEL`) phủ xem cây, thêm nút, sửa/di chuyển nút, ngừng/xoá nút, import/export cây (VI.14.01–.05). Các mã này quản lý thực thể `OrgUnitType`, `OrgUnit`, `OrgPosition`, `UserOrgMembership` (mục 1.6) và là nền để gán `RoleAssignment` phạm vi `SCOPE.ORG` (mục 1.3.1) cũng như để máy quy trình phân giải người thực hiện (ADR-014). Admin phân quyền được **đến chi tiết chức năng và dữ liệu**: Lớp 1 tới từng thao tác trên nút tổ chức, Lớp 2 giới hạn thao tác trong nhánh tổ chức được cấp.

### 4.3. Phân hệ VII — Quản trị hệ thống (6 nhóm đợt 1: VII.1–VII.5, VII.8)

| Nhóm HS-02 | Tên nhóm | Số mã quyền | Thao tác (mã rút gọn) | Vai trò mặc định tiêu biểu |
|---|---|---|---|---|
| VII.1 | Tài khoản người dùng | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACCOUNT, RESET_PWD, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị hệ thống. |
| VII.2 | Nhóm người dùng | 7 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, IMPORT_EXCEL, EXPORT_EXCEL | Quản trị hệ thống, Quản lý dự án. |
| VII.3 | Vai trò và phân quyền | 9 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE, EDIT_MATRIX, ASSIGN_ROLE, REVOKE_ROLE, EXPORT_EXCEL | Quản trị hệ thống. |
| VII.4 | Nhật ký | 3 | VIEW, EXPORT_EXCEL, RETRY | Quản trị hệ thống, Quản lý dự án. |
| VII.5 | Tham số, mẫu thông báo, phiên đăng nhập | 5 | VIEW, UPDATE, DOWNLOAD, RESET_DEFAULT, TEST | Quản trị hệ thống, Quản trị nghiệp vụ (chỉ xem). |
| VII.8 | Vai trò dự án và mức quyền thư mục | 5 | VIEW, CREATE, UPDATE, TOGGLE_ACTIVE, DELETE | Quản trị hệ thống, Quản lý dự án (chỉ xem), Quản trị nghiệp vụ (chỉ xe… |

> VII.3 (Vai trò và phân quyền) và VII.8 (Vai trò dự án và mức quyền thư mục) là nơi admin thao tác mô hình hai lớp ở mục 1: `EDIT_MATRIX`, `ASSIGN_ROLE`, `REVOKE_ROLE`, cấu hình chính sách phân quyền và mức quyền thư mục.

### 4.4. Phân hệ VIII — Tiện ích người dùng, IX — Tích hợp (IX.4), X — Dịch vụ nền tảng

| Nhóm HS-02 | Tên nhóm | Số mã quyền | Thao tác (mã rút gọn) | Vai trò mặc định tiêu biểu |
|---|---|---|---|---|
| VIII.1 | Đăng nhập và phiên làm việc | 1 | SELF | Người dùng tài khoản ngoài AD (đối tác), Mọi người dùng, Người dùng tà… |
| VIII.2 | Thông tin cá nhân và thông báo | 4 | VIEW, UPDATE, SELF, DELETE | Mọi người dùng, Thành viên dự án (theo quyền được cấp). |
| IX.4 | Tích hợp dịch vụ chuyển đổi, hiển thị mô hình | 3 | UPDATE, INTEGRATE, VIEW | Quản trị hệ thống. |
| X.1 | Dịch vụ nền tảng hệ thống | 1 | SYSTEM | Hệ thống (xử lý tự động), Quản trị hệ thống. |

## 5. Ma trận vai trò × nhóm chức năng (tổng hợp, mặc định đề xuất)

Bảng dưới tổng hợp vai trò hệ thống/dự án được cấp mặc định cho từng phân hệ đợt 1 (suy ra từ cột Đối tượng sử dụng HS-02). "C" = được cấp mặc định; để trống = không mặc định (admin có thể cấp thêm theo nhu cầu). Chi tiết tới mã quyền xem `BA-04-quyen.csv`.

| Vai trò \\ Phân hệ | I | II | III | IV | VI | VII | VIII |
|---|:--:|:--:|:--:|:--:|:--:|:--:|:--:|
| Quản lý dự án | C | C | C | C (xem/áp dụng) | C (xem) | C (nhóm, nhật ký) | C |
| Người lập hồ sơ | C | C |  |  |  |  | C |
| Người kiểm tra |  | C |  |  |  |  | C |
| Người phê duyệt | C (hồ sơ HTCT) | C |  |  |  |  | C |
| Đầu mối phát hành | C (bản đóng dấu) | C | C |  | C (ds người nhận) |  | C |
| Thành viên dự án | C (theo quyền) | C (ý kiến/bình luận) |  |  | C (theo quyền) |  | C |
| Quản trị nghiệp vụ | C (một phần) |  | C (ds người nhận) | C | C | C (xem tham số) | C |
| Quản trị hệ thống | C (phân quyền thư mục) | C (điều phối) |  |  | C (cơ cấu tổ chức) | C | C |
| Người nhận phát hành |  |  | C (mục III.3) |  |  |  | C |
| Đối tác (tư vấn, nhà thầu) |  | C (bình luận nếu được cấp) |  |  |  |  | C (đăng nhập OTP) |
| Mọi người dùng | C (tra cứu dự án) | C (Việc của tôi) |  |  |  |  | C |

> Ghi chú: ma trận này là mức phân hệ cho dễ đọc; ma trận đầy đủ vai trò × mã quyền (`PERM.*`) nằm trong `BA-04-quyen.csv` cột "Vai trò mặc định". Vai trò dự án (Người lập/Kiểm tra/Phê duyệt/Đầu mối phát hành) được gán theo từng dự án qua RoleAssignment + DataScope = SCOPE.PROJECT. Tương tự, vai trò có thể gán **theo nút tổ chức** qua RoleAssignment + DataScope = SCOPE.ORG (có kế thừa xuống nhánh, mục 1.3.1) — ví dụ cấp cho một người vai trò kiểm soát hồ sơ trong phạm vi một Tổng công ty hoặc một Phòng/Ban.

## 6. Tự kiểm phủ

- Tổng nhóm chức năng đợt 1 theo PM-01: **50**. BA-04 phủ: **50/50** (I: 9, II: 6, III: 4, IV: 3, VI: 18, VII: 6, VIII: 2, IX: 1, X: 1).
- Tổng dòng chức năng HS-02 đợt 1: **275**, tất cả đều sinh ≥ 1 mã quyền (hoặc đánh dấu SELF/SYSTEM).
- Tổng mã quyền sinh ra: **273** mã `PERM.*` + 2 loại đặc biệt (SELF, SYSTEM).
- Mỗi mã quyền trong `BA-04-quyen.csv` có cột "Mã HS-02 nguồn" → truy vết ngược được.

> Các điểm cần làm rõ (xem BA-01 mục Câu hỏi mở): CH-S1-01 "thẩm định" có tách khỏi kiểm tra–phê duyệt không; CH-S1-04 nhóm vai trò HS-02 trùng lặp cần chuẩn hoá.
