# SD-02 — Thiết kế chi tiết MODULE NGHIỆP VỤ — EDMS ĐỢT 1

- Mã tài liệu: SD-02 (bản dự thảo S2, staging). Phạm vi tài liệu này: **tầng module nghiệp vụ** của EDMS
  (hoso, quytrinh-nghiepvu, phathanh, binhluan, tichhop-chuyendoi). Bản này **bổ sung** cho
  `SD-02-Thiet-ke-chi-tiet-loi.md` (tầng Lõi nền tảng dùng lại) — **không lặp lại** chi tiết lõi, chỉ mô tả cách
  module nghiệp vụ **DÙNG** lõi.
- Chuẩn áp dụng: **IEEE 1016** (mô tả thiết kế), **ISO/IEC/IEEE 42010** (gắn SD-01), **C4** (thành phần),
  **OWASP ASVS** (phân quyền/phiên). Gắn SD-01 (SAD), SD-03 (CSDL) + `csdl/schema.sql`.
- Căn cứ: BA-01 (BR-01..15), BA-02 (SRS: UC-I/II/III/IV/IX, REQ-13..57), BA-03 (User-Flow), BA-04 + `BA-04-quyen.csv`
  (ma trận quyền), ADR-001/002/004/006/008/014.
- Trạng thái: **DỰ THẢO, chờ thẩm định. Không tự thẩm định.**

> **Nguyên tắc phụ thuộc (ADR-001).** Module nghiệp vụ **phụ thuộc lõi; lõi KHÔNG phụ thuộc ngược.** Mọi cuộc
> gọi vào lõi đi qua **cổng công khai** của lõi (`PDP`, `OrgResolver`, `PermissionRegistry`, `FileGateway`,
> `GridQueryRunner/ExcelPort`, `WorkflowEngine`, `Notifier`, `AuditLogger`, `TaskQueue`, `EventBus`). Module
> nghiệp vụ **dạy lõi** về dữ liệu riêng của mình qua 4 điểm đăng ký ở `ModuleRegistry` (SD-02 lõi §4.2):
> quyền (`KhaiBaoQuyen`), loại đối tượng có phạm vi (`KhaiBaoLoaiDoiTuong`), bước/kiểu phân giải quy trình
> (`KhaiBaoBuoc`), lưới (`GridRegistry.DangKyLuoi`). Nhờ đó **PDP ở lõi không biết bảng nghiệp vụ** mà vẫn lọc
> đúng phạm vi.

## 0. Bản đồ module nghiệp vụ → lõi (tham chiếu nhanh)

| Module nghiệp vụ | Cổng Go công khai | Bảng chính (schema.sql) | Lõi được dùng |
|---|---|---|---|
| `hoso` | `ProjectService`, `FolderService`, `DossierService`, `DocumentService`, `FolderACL` | `du_an`, `thu_muc`, `thu_muc_quyen`, `bo_ho_so`, `tai_lieu`, `phien_ban_tai_lieu`, `vai_tro_du_an`, `thanh_vien_du_an` | PDP, OrgResolver, FileGateway, ExcelPort/GridRunner, TaskQueue, AuditLogger, Notifier |
| `quytrinh-nghiepvu` | `SubmissionService`, `TaskInboxService`, `DelegationService` | dùng `the_hien_quy_trinh`, `nhiem_vu`, `uy_quyen`, `the_hien_tai_lieu` (lõi `quytrinh` sở hữu máy chạy) | WorkflowEngine (lõi), OrgResolver, PDP, Notifier, TaskQueue |
| `phathanh` | `ReleaseService`, `ReleaseLedger` | `phat_hanh`, `phat_hanh_tai_lieu`, `phat_hanh_nguoi_nhan` | PDP, FileGateway, TaskQueue (STAMP_PDF/SCHEDULE_RELEASE), Notifier, AuditLogger |
| `binhluan` | *(dùng cổng lõi)* `CommentService`, `ReviewService` | `binh_luan`, `binh_luan_nhom_nhin`, `binh_luan_nhac`, `binh_luan_dinh_kem`, `y_kien_kiem_tra` | **binhluan là module LÕI** (SD-02 lõi §5.6); phần này mô tả **ràng buộc nghiệp vụ** khi gắn vào hoso/quytrinh: PDP, EventBus/SSE, FileGateway, Notifier |
| `tichhop-chuyendoi` | `ConversionGateway` | `ban_chuyen_doi`, `hang_doi_tac_vu` (CONVERT) | FileGateway (URL ký), TaskQueue, ParamStore |

> Ghi chú ranh giới: `binhluan` đã là **module lõi** (dùng lại cho nhiều nghiệp vụ). Tài liệu này không định
> nghĩa lại cổng của nó mà làm rõ **luồng nghiệp vụ** (ghim phiên bản, phạm vi nhìn thấy, chuyển ý kiến/RFI,
> thẩm định). `quytrinh` (máy chạy) cũng là lõi; `quytrinh-nghiepvu` là lớp **điều phối nghiệp vụ hồ sơ** mỏng
> ở trên, không hiện thực máy trạng thái lần hai.

---

## 1. Module `hoso` — Dự án / Thư mục / Bộ hồ sơ / Tài liệu / Phiên bản

### 1.1. Trách nhiệm
Quản lý **vòng đời** dự án → cây thư mục → bộ hồ sơ → tài liệu → phiên bản; sinh mã định danh (BR-01); phân
quyền thư mục (Lớp phạm vi cục bộ, UC-I-04); nhập/xuất Excel tài liệu (I.6.08) và thành viên (I.2.05);
check-out/in và khoá (UC-I-08); đưa tệp vào chuyển đổi/quét (gọi `tep`, `tichhop-chuyendoi`). **Không** chứa
máy quy trình, không đóng dấu PDF (uỷ cho `quytrinh`/`phathanh`).

### 1.2. Mô hình miền (domain) — bám schema.sql §4
- `DuAn` (du_an): `ma` (duy nhất BR-01), `trangThai` ∈ {PREPARING, ACTIVE, PAUSED, CLOSED}, `donViId` (nút tổ
  chức — cho SCOPE.ORG + phân giải `PROJECT_ORG`, CH-S2-09), `quyTrinhMacDinhId`, `choBinhLuan`, `batXacNhan`.
- `ThuMuc` (thu_muc): cây **ltree** `duong_dan` theo dự án; `keThuaQuyen` (ngắt/khôi phục kế thừa quyền thư mục);
  `deletedAt` (thùng rác 30 ngày, BR-11).
- `BoHoSo` (bo_ho_so): `ma` (duy nhất), `trangThai` ∈ {DRAFT, IN_REVIEW, RETURNED, WAIT_ISSUE, ISSUED, REVOKED},
  `revision`, `daTungPhatHanh`, `quyTrinhId` (ghim quy trình áp dụng). Vòng đời ở §1.4.
- `TaiLieu` (tai_lieu): `ma`, `khoaBoi`/`khoaLuc` (check-out), `phienBanHienTaiId`.
- `PhienBanTaiLieu` (phien_ban_tai_lieu): `soPhienBan`, `revision`, `tepId` (→ `tep_luu_tru`), `ghiChu`.
- `VaiTroDuAn`/`ThanhVienDuAn`: vai trò cấp dự án (VII.8) dùng làm chủ thể trong `thu_muc_quyen`.
- `ThuMucQuyen` (thu_muc_quyen): `loaiChuThe` ∈ {USER, GROUP, ROLE}, `chuThe`, `mucQuyen` ∈
  **{NONE, VIEW, COMMENT, EDIT, MANAGE}** (phân quyền thư mục, UC-I-04).

**Bất biến miền:** mã bộ hồ sơ/tài liệu duy nhất; di chuyển thư mục không tạo vòng (so khớp tiền tố `duong_dan`,
UC-I-03 E1); không xoá bộ hồ sơ đã trình/đã phát hành (BR-04); DRAFT chỉ nhóm soạn thảo + Quản lý dự án thấy
(BR-03); check-in chỉ bởi người đang giữ khoá.

### 1.3. Cổng Go công khai
```go
// modules/hoso/hoso  (gói API công khai)

type ProjectService interface {
    Tao(ctx, in TaoDuAn) (duAnID int64, err error)          // từ mẫu cấu trúc (mau_cau_truc): dựng cây + quyền + quy trình mặc định
    CapNhat(ctx, id int64, in SuaDuAn) error
    DoiTrangThai(ctx, id int64, tt string) error            // PREPARING/ACTIVE/PAUSED/CLOSED (I.1.06)
}

type FolderService interface {
    Tao(ctx, duAnID int64, chaID *int64, ten string) (int64, error)  // kế thừa quyền cha (BR-08)
    DiChuyen(ctx, id, chaMoiID int64) error                 // cập nhật ltree cả nhánh, chống vòng
    XoaMem(ctx, id int64) error                             // → thùng rác (deleted_at)
}

type DossierService interface {
    Tao(ctx, in TaoBoHoSo) (int64, error)                   // sinh mã BR-01 (bo_dem_ma)
    CapNhat / NgungKichHoat / HuyNhap / DiChuyen / SaoChep  // UC-I-05
    MoLanSuaDoi(ctx, id int64) (revisionMoi int, err error) // I.5.09: bộ đã phát hành → Revision mới
}

type DocumentService interface {
    TaoTuTepDaTaiLen(ctx, boHoSoID int64, tepID int64, meta MetaTaiLieu) (taiLieuID int64, err error)
    TaiPhienBanMoi(ctx, taiLieuID int64, tepID int64, ghiChu string) (phienBanID int64, err error)
    CheckOut(ctx, taiLieuID int64) error                    // khoa_boi = người gọi (I.6.09)
    CheckIn(ctx, taiLieuID int64, tepID int64, ghiChu string) (phienBanID int64, err error) // mở khoá + phiên bản mới
    BuocMoKhoa(ctx, taiLieuID int64) error                  // I.6.11 (PERM.I.6.FORCE_UNLOCK)
    KhoiPhucPhienBan(ctx, phienBanCuID int64) (phienBanMoiID int64, err error) // I.7.02
}

// FolderACL — phân quyền thư mục cục bộ (UC-I-04); áp CHỒNG LÊN RBAC Lớp 2 của lõi.
type FolderACL interface {
    DatQuyen(ctx, thuMucID int64, chuThe ChuThe, muc string) error   // NONE/VIEW/COMMENT/EDIT/MANAGE
    NgatKeThua(ctx, thuMucID int64, ngat bool) error                  // I.4.04
    QuyenHieuLuc(ctx, thuMucID int64, nguoiDungID int64) (muc string, nguon string, err error) // I.4.05
}
```

### 1.4. Vòng đời bộ hồ sơ (máy trạng thái) — nhất quán cột `bo_ho_so.trang_thai`
```mermaid
stateDiagram-v2
  [*] --> DRAFT: Tạo bộ hồ sơ (I.5.01)
  DRAFT --> IN_REVIEW: Trình (II.1.02) — WorkflowEngine.KhoiTao
  IN_REVIEW --> DRAFT: Thu hồi khi chưa ai xử lý (II.1.04)
  IN_REVIEW --> RETURNED: Trả lại (II.3.03 / III.1.04)
  RETURNED --> IN_REVIEW: Trình lại (II.1.03)
  IN_REVIEW --> WAIT_ISSUE: Phê duyệt hoàn tất (II.3.02)
  WAIT_ISSUE --> IN_REVIEW: Trả lại tại bước phát hành (III.1.04)
  WAIT_ISSUE --> ISSUED: Phát hành (III.2.01) — module phathanh
  ISSUED --> IN_REVIEW: Mở lần sửa đổi (I.5.09) → Revision+1
  ISSUED --> REVOKED: Huỷ hiệu lực (III.2.05)
```
> `hoso` **không** tự quyết chuyển trạng thái quy trình; nó nhận **sự kiện** từ `quytrinh` (qua `EventBus`
> hoặc callback đồng bộ trong cùng giao dịch) và cập nhật `trang_thai`. Ranh giới: trạng thái DRAFT↔RETURNED do
> hoso quản; IN_REVIEW/WAIT_ISSUE do quytrinh điều khiển; ISSUED/REVOKED do phathanh.

### 1.5. Dùng lõi — phạm vi dữ liệu và loại đối tượng
`hoso` **đăng ký loại đối tượng có phạm vi** để PDP dựng `DataScopeFilter` mà không cần biết bảng:
```go
// hoso khai báo với ModuleRegistry (lúc bootstrap)
reg.DangKyLoaiDoiTuong(KhaiBaoLoaiDoiTuong{
  ObjectType: "DOCSET",                 // bo_ho_so
  BangGoc:    "bo_ho_so",
  // ánh xạ neo phạm vi của một DOCSET: dự án, thư mục (ltree), nhánh ORG của dự án
  NeoPhamVi: func(b PhamViBuilder) {
     b.Cot("du_an_id").MapTo("PROJECT")
     b.CotLtree("thu_muc.duong_dan").MapTo("FOLDER")   // join bo_ho_so→thu_muc
     b.CotLtree("du_an.don_vi_id→duong_dan").MapTo("ORG")
  },
})
// tương tự DOC→tai_lieu, PROJECT→du_an, FOLDER→thu_muc
```
- **Mọi màn hình danh sách** (dự án, bộ hồ sơ, tài liệu, thành viên) đi qua `luoi.GridQueryRunner`: bộ lọc
  người dùng (whitelist cột/toán tử theo `GridRegistry.DangKyLuoi`) **TRƯỚC**, `AND PDP.BuildDataScopeFilter`
  **SAU** (SD-02 lõi §2.4b). **BR-03** (DRAFT chỉ nhóm soạn thảo/Quản lý dự án) hiện thực như một **mảnh WHERE
  bổ sung** do `hoso` cung cấp cho LuoiDef, không phải quyền RBAC.
- **Tải/ tải xuống tệp:** luôn qua `tep.FileGateway.CapURLTai(tepID, ScopeRef{"DOC", id})` → PDP.Authorize
  `PERM.I.6.DOWNLOAD` rồi mới ký URL 15' (SD-02 lõi §5.5; BR-12).
- **Tải lên — kiểm loại tệp bằng magic bytes (F-S2-06):** khi `FileGateway.HoanTat`, Gateway nhận diện loại tệp
  **từ chữ ký đầu nội dung (magic bytes)** và đối chiếu **danh sách trắng VI.15** (`danh_muc` loai=`FILE_FORMAT`),
  **KHÔNG tin `content_type` client**; loại ngoài danh sách trắng → từ chối (415), không ghi kho; tham số
  `tep.bat_buoc_kiem_dinh_dang`. Sau đó mới tính SHA-256 + xếp việc quét mã độc (BR-14).
- **Mọi thao tác ghi** gọi `AuditLogger.GhiThaoTac(tx, …)` trong **cùng giao dịch** (BR-10); nhành động trên
  người xử lý (xoá thành viên còn việc mở) cảnh báo qua `Notifier`.

### 1.6. Nhập/Xuất Excel qua `luoi.ExcelPort` (I.6.08 tài liệu, I.2.05 thành viên)
`hoso` **không tự đọc Excel**. Nó khai báo **sơ đồ cột + luật kiểm + hàm áp dụng dòng** cho `ExcelPort` của lõi;
lõi lo đọc tệp, kiểm whitelist cột, kiểm `PERM.*.IMPORT_EXCEL` + phạm vi, báo lỗi theo dòng (SD-02 lõi §5.3).

```mermaid
sequenceDiagram
  participant SPA as Web App
  participant XP as luoi.ExcelPort (lõi)
  participant PDP as phanquyen.PDP
  participant H as hoso (NhapTaiLieuAdapter)
  participant DB as PostgreSQL
  SPA->>XP: POST /bo-ho-so/{id}/tai-lieu/import  (tệp .xlsx)
  XP->>PDP: Authorize(PERM.I.6.IMPORT_EXCEL, {DOCSET,id})
  PDP-->>XP: OK (hoặc 403)
  XP->>XP: đọc tệp; kiểm cột khớp mẫu (E1 → từ chối cả tệp)
  loop mỗi dòng
    XP->>H: KiemDong(row) → đối chiếu theo "ma" tài liệu, kiểm kiểu từng trường
    alt dòng hợp lệ
      H->>DB: UPDATE tai_lieu ... (cùng tx) + AuditLogger (trước/sau)
    else dòng lỗi
      XP->>XP: ghi vào báo cáo dòng lỗi (không ghi DB)
    end
  end
  XP-->>SPA: 200 {soDongCapNhat, danhSachDongLoi}
```
- **Xuất Excel** (I.6.08/I.2.06): `ExcelPort.XuatExcel(tenLuoi, yc)` tái dùng **đúng** `DataScopeFilter` của
  DataGrid → không rò dữ liệu ngoài phạm vi. >100k dòng → chạy nền qua `TaskQueue` (loai EXPORT).
- **Thành viên (I.2.05):** adapter `NhapThanhVienAdapter` đối chiếu `ten_dang_nhap`, gán `vai_tro_du_an`; E1
  tài khoản không tồn tại → đánh dấu dòng lỗi (SRS UC-I-02 E1). `PERM.I.2.IMPORT_EXCEL`.

### 1.7. Phân quyền thư mục (NONE/VIEW/COMMENT/EDIT/MANAGE) — UC-I-04
- `thu_muc_quyen` là **lớp phạm vi cục bộ của dự án**, bổ trợ RBAC Lớp 2 của lõi. Thứ tự áp khi quyết định
  "người này làm gì trên nút này":
  1. RBAC Lớp 1 (có PERM chức năng?) — PDP.Can.
  2. RBAC Lớp 2 (nút thuộc phạm vi đã cấp?) — PDP.Authorize với neo phạm vi FOLDER/DOCSET.
  3. **Mức quyền thư mục** `thu_muc_quyen` (nếu dự án dùng ACL thư mục): ánh xạ mức → tập thao tác cho phép
     (VIEW⊂COMMENT⊂EDIT⊂MANAGE). Kết hợp **giao** (phải đủ cả ba); mức NONE = chặn tường minh trên nhánh.
- **Kế thừa:** mặc định nút con kế thừa ACL cha theo ltree; `keThuaQuyen=false` ngắt kế thừa → nút chỉ áp ACL
  riêng (UC-I-04 A2). `hoso` cung cấp cho PDP một **hook** `LocThuMucTheoACL` để DataGrid lọc nút không VIEW.
- Cảnh báo tự khoá quyền mình (UC-I-04 E1) kiểm ở `FolderACL.NgatKeThua` trước khi lưu.

### 1.8. Ánh xạ UC/REQ/PERM
UC-I-01..11; REQ-13,16..29; PERM.I.1..I.10.* (CREATE_PROJECT, UPDATE, CHANGE_STATE, CRUD thư mục/bộ hồ sơ/tài
liệu, CHECKOUT/CHECKIN/FORCE_UNLOCK, IMPORT_EXCEL/EXPORT_EXCEL, DOWNLOAD, RESTORE_VER, INHERIT_TOGGLE, thùng
rác RESTORE/PURGE). BR-01,03,04,08,10,11,12,14.

---

## 2. Module `quytrinh-nghiepvu` — Áp dụng quy trình cho hồ sơ

### 2.1. Trách nhiệm
Lớp **điều phối nghiệp vụ** giữa `hoso` và máy quy trình lõi `quytrinh` (ADR-014). Hiện thực luồng
**trình → kiểm tra → phê duyệt (Đạt / Đạt kèm lưu ý / Trả lại) → chờ phát hành**; "Việc của tôi"; uỷ quyền/điều
phối. **Không** xây lại máy trạng thái — mọi chuyển bước do `WorkflowEngine` của lõi quyết; module này lo điều
kiện trình (BR-04), cử người qua `OrgResolver`, và ánh xạ kết quả vào trạng thái `bo_ho_so`.

### 2.2. Cổng Go công khai
```go
// modules/quytrinhnghiepvu

type SubmissionService interface {
    KiemTraDieuKienTrinh(ctx, boHoSoID int64) (DanhSachThieu, error)   // II.1.01 (BR-04)
    Trinh(ctx, boHoSoID int64, mucDich string, phienBanTaiLieu []int64) (theHienID int64, err error) // II.1.02
    TrinhLai(ctx, boHoSoID int64) (theHienID int64, err error)        // II.1.03 (từ RETURNED)
    ThuHoi(ctx, theHienID int64) error                                // II.1.04 (chỉ khi chưa ai xử lý)
}

type TaskInboxService interface {
    ViecCuaToi(ctx, yc YeuCauLuoi) (KetQuaLuoi, error)                // II.2.01 (qua GridRunner)
    MoNhiemVu(ctx, nhiemVuID int64) (ChiTietNhiemVu, error)           // II.3.01 (PERM.II.3.OPEN_TASK)
    KetLuan(ctx, nhiemVuID int64, kl KetLuan, maKetQua, ghiChu string) error // II.3.02 / II.3.03
}

type DelegationService interface {
    TaoUyQuyen(ctx, tuNguoi, denNguoi int64, tu, den time.Time, lyDo string) error // II.5.01
    ChuyenNguoiXuLy(ctx, nhiemVuID, nguoiMoi int64) error             // II.5.03
    ChuyenChuTri(ctx, boHoSoID, nguoiMoi int64) error                 // II.5.05
}
```
`KetLuan` ∈ {PASS, PASS_NOTE, RETURN} — bám `nhiem_vu.ket_luan` (schema.sql §5.5). **PASS_NOTE = "Đạt kèm lưu
ý"** (vẫn chuyển bước tiếp, nhưng ghi lưu ý bắt buộc xử lý trước phát hành).
- **Hợp đồng API (MN-02):** `Trinh`→`POST /bo-ho-so/{id}/trinh` (`PERM.II.1.SUBMIT`); `TrinhLai`→**`POST
  /bo-ho-so/{id}/trinh-lai`** (`PERM.II.1.RESUBMIT`, chỉ từ trạng thái RETURNED, mở vòng mới theo
  `dinh_nghia_quy_trinh.trinh_lai_tu`). Tách endpoint để thực thi đúng quyền RESUBMIT vs SUBMIT.

### 2.3. Máy trạng thái phê duyệt (xử lý một nhiệm vụ) — trọng tâm kiểm thử
```mermaid
stateDiagram-v2
  [*] --> OPEN: Trình/Chuyển bước tạo nhiệm vụ (phân giải người qua OrgResolver)
  OPEN --> DONE_PASS: Kết luận PASS (che_do ANY: 1 người; ALL: đủ mọi người)
  OPEN --> DONE_PASS_NOTE: Kết luận PASS_NOTE (ghi y_kien MUST_FIX/NOTE)
  OPEN --> DONE_RETURN: Kết luận RETURN
  DONE_PASS --> buocKe: còn bước sau → tạo nhiệm vụ bước kế
  DONE_PASS_NOTE --> buocKe: còn bước sau
  DONE_PASS --> WAIT_ISSUE: hết bước → the_hien APPROVED, bo_ho_so=WAIT_ISSUE
  DONE_PASS_NOTE --> WAIT_ISSUE: hết bước
  DONE_RETURN --> RETURNED: the_hien RETURNED, bo_ho_so=RETURNED, mở nhiệm vụ còn lại = CANCELLED
  OPEN --> CANCELLED: Thu hồi/điều phối chuyển người
```
**Quy tắc bất biến (BR-05, REQ-33):**
- Tại một bước, người xử lý **chỉ** kết luận PASS / PASS_NOTE / RETURN; không có kết luận khác.
- RETURN luôn đưa bộ về người lập để trình lại; theo `dinh_nghia_quy_trinh.trinh_lai_tu` quay về
  `RETURNED_STEP` (bước bị trả) hoặc `START`.
- Bước `che_do=ALL`: chỉ chuyển tiếp khi **mọi** người xử lý PASS; một RETURN bất kỳ → trả lại ngay, huỷ các
  nhiệm vụ OPEN còn lại của bước.
- Chỉ **đúng người xử lý** (hoặc người được uỷ quyền còn hiệu lực) mới kết luận (UC-II-03 E1 → PDP + kiểm
  `nhiem_vu.nguoi_xu_ly_id`).
- Bộ đã WITHDRAWN/CANCELLED → không cho kết luận (E2).

### 2.4. Dùng lõi — phân giải người và ghim phiên bản
```mermaid
sequenceDiagram
  participant SPA as Web App
  participant S as SubmissionService
  participant WF as quytrinh.WorkflowEngine (lõi)
  participant ORG as tochuc.OrgResolver (lõi)
  participant N as thongbao.Notifier (lõi)
  participant DB as PostgreSQL
  SPA->>S: Trình(boHoSoID) + PERM.II.1.SUBMIT
  S->>S: KiemTraDieuKienTrinh → đủ (BR-04)
  S->>WF: KhoiTao(tx, boHoSoID, quyTrinhMa)
  WF->>DB: GHIM dinh_nghia ACTIVE → the_hien_quy_trinh.quy_trinh_id (REQ-62)
  WF->>ORG: NguoiTheoViTri(kieu_phan_giai của bước 1, nguoiTrinh)
  ORG-->>WF: [người xử lý]  (rỗng → nguoi_du_phong, E1)
  WF->>DB: tạo nhiem_vu (OPEN) cho từng người
  WF-->>S: theHienID
  S->>DB: bo_ho_so.trang_thai = IN_REVIEW (cùng tx)
  S->>N: Gui(người xử lý, "Có việc mới")
  S-->>SPA: 201
```
- **Ghim phiên bản định nghĩa:** hồ sơ đang chạy giữ `the_hien_quy_trinh.quy_trinh_id` cố định; sửa luồng tạo
  phiên bản mới chỉ áp cho hồ sơ mới (ADR-014; REQ-62). Đây là cơ sở để **phân hệ văn bản kế thừa định nghĩa
  luồng** mà không ảnh hưởng hồ sơ đang chạy.
- **"Việc của tôi"** qua `GridQueryRunner` trên `nhiem_vu` lọc `nguoi_xu_ly_id = phiên hiện tại` + union người
  được uỷ quyền còn hiệu lực (`uy_quyen`); không nhận id người từ client (BR-06).
- **Uỷ quyền (II.5):** `ChuyenNguoiXuLy` cập nhật `nhiem_vu.nguoi_xu_ly_id` (giữ `nguoi_goc_id`); nhiệm vụ rời
  danh sách người cũ, hiện ở người mới (UC-II-02 E1).

### 2.5. Ánh xạ UC/REQ/PERM
UC-II-01/02/03/05, UC-IV-02/03; REQ-30,33,46,47,62; PERM.II.1.* (PRECHECK_SUBMIT, SUBMIT, RESUBMIT, WITHDRAW,
RETURN), PERM.II.2.* (VIEW, TRACK), PERM.II.3.* (OPEN_TASK, APPROVE_PASS, RETURN), PERM.II.5.* (DELEGATE_*,
REASSIGN, TRANSFER_LEAD). BR-04,05,06,10.

---

## 3. Module `phathanh` — Phát hành

### 3.1. Trách nhiệm
Kiểm tra điều kiện phát hành (III.1.02), phát hành ngay/hẹn giờ, **đóng dấu PDF (pdfcpu)**, gán Revision + mã
mục đích, chuyển bản cũ "Bị thay thế" (SUPERSEDED, BR-02), sổ phát hành, người nhận & xác nhận (III.3/III.4),
huỷ hiệu lực (III.2.05).

### 3.2. Cổng Go công khai
```go
type ReleaseService interface {
    KiemTraDieuKien(ctx, boHoSoID int64) (DanhSachThieu, error)       // III.1.02: đủ dấu? mã mục đích? Revision? không còn ý kiến MUST_FIX mở?
    XacNhanDuDieuKien(ctx, boHoSoID int64) error                     // III.1.03 (PERM.III.1.RELEASE_CONFIRM)
    PhatHanhNgay(ctx, in YeuCauPhatHanh) (phatHanhID int64, err error) // III.2.01
    HenGio(ctx, in YeuCauPhatHanh, henLuc time.Time) (phatHanhID int64, err error) // III.2.02 → TaskQueue
    HuyHen(ctx, phatHanhID int64) error                              // III.2.03
    BoSungNguoiNhan(ctx, phatHanhID int64, nguoi []int64) error      // III.2.04
    HuyHieuLuc(ctx, phatHanhID int64, lyDo string) error             // III.2.05 (hỏi xác nhận, BR-11)
}
type ReleaseLedger interface {
    Tra(ctx, yc YeuCauLuoi) (KetQuaLuoi, error)                      // III.4.01 sổ phát hành
    NhacNguoiChuaXacNhan(ctx, phatHanhID int64) error                // III.4.04
    XacNhanDaNhan(ctx, phatHanhID int64) error                       // III.3.03 (PERM.III.3.ACK_RECEIPT)
}
```

### 3.3. Luồng phát hành + đóng dấu (BR-02) — máy trạng thái `phat_hanh.trang_thai`
```mermaid
stateDiagram-v2
  [*] --> SCHEDULED: Hẹn giờ (III.2.02)
  [*] --> PROCESSING: Phát hành ngay (III.2.01)
  SCHEDULED --> PROCESSING: Tới hạn (TaskQueue SCHEDULE_RELEASE)
  SCHEDULED --> CANCELLED: Huỷ hẹn (III.2.03)
  PROCESSING --> PROCESSING: Đóng dấu PDF lỗi → thử lại (TaskQueue STAMP_PDF, E1 không phát hành dở dang)
  PROCESSING --> EFFECTIVE: Đóng dấu xong, tạo phiếu, chuyển bản cũ SUPERSEDED
  EFFECTIVE --> SUPERSEDED: Revision mới phát hành (BR-02)
  EFFECTIVE --> REVOKED: Huỷ hiệu lực (III.2.05)
```
```mermaid
sequenceDiagram
  participant S as ReleaseService
  participant TQ as platform.TaskQueue (lõi)
  participant W as worker (STAMP_PDF)
  participant FG as tep.FileGateway (lõi)
  participant DB as PostgreSQL
  S->>S: KiemTraDieuKien (đủ dấu/mã mục đích/Revision/không còn MUST_FIX mở)
  S->>DB: phat_hanh = PROCESSING + phat_hanh_tai_lieu (cùng tx)
  S->>TQ: DatViec(tx, "STAMP_PDF", {phatHanhID}, khoaChongTrung)
  W->>FG: lấy PDF nguồn (URL ký)
  W->>W: pdfcpu đóng dấu (mẫu dấu VI.13) → storage_key_dong_dau
  W->>DB: phat_hanh = EFFECTIVE; bản EFFECTIVE cũ của bộ → SUPERSEDED; bo_ho_so.revision++, trang_thai=ISSUED
  W->>DB: tạo phat_hanh_nguoi_nhan; Notifier.Gui(người nhận)  (X.1.07)
```
- **pdfcpu** (đã thử nghiệm đạt — SD-01/thu-nghiem) chạy **trong worker** (chế độ `worker`), không chặn request.
  Lỗi đóng dấu → giữ `PROCESSING` + thử lại theo `hang_doi_tac_vu.so_lan_toi_da`, **không** để trạng thái dở
  dang (UC-III-02 E1).
- **Kiểm lại quyền/điều kiện tại thời điểm chạy** (hẹn giờ): worker gọi lại `KiemTraDieuKien` trước khi phát
  hành thật (SD-02 lõi §5.4).
- `ux_ph_effective` (unique EFFECTIVE/bộ) ở schema đảm bảo **chỉ một bản hiệu lực**; chuyển SUPERSEDED và tạo
  EFFECTIVE mới trong **cùng giao dịch**.

### 3.4. Ánh xạ UC/REQ/PERM
UC-III-01/02/03/04; REQ-40..45; PERM.III.1.* (PRECHECK_RELEASE, RELEASE_CONFIRM, RETURN), PERM.III.2.*
(RELEASE, SCHEDULE_RELEASE, CANCEL_SCHEDULE, REVOKE_RELEASE), PERM.III.3.* (VIEW, ACK_RECEIPT), PERM.III.4.*
(VIEW, PRINT, EXPORT_EXCEL, REMIND). BR-02,11,12.

---

## 4. Module `binhluan` / ý kiến — ràng buộc nghiệp vụ (cổng ở lõi)

> `binhluan` là **module lõi** (SD-02 lõi §5.6: cổng `CommentService`, `ReviewService`). Mục này mô tả **luồng
> và ràng buộc nghiệp vụ** khi gắn vào hoso/quytrinh, **không** định nghĩa lại cổng.

### 4.1. Đặc trưng nghiệp vụ
- **Bình luận trực tiếp trên PDF/ảnh**, **tách khỏi tệp gốc**, gắn `phien_ban_id` (REQ-37) + **toạ độ** trong
  cột `neo` (jsonb: loại TEXT/PIN/AREA + toạ độ/trang). Chuyển bình luận sang phiên bản mới (II.6.11) giữ liên
  kết, yêu cầu xác nhận lại vị trí.
- **Phạm vi nhìn thấy** `pham_vi` ∈ {INTERNAL, GROUP, ALL} **kiểm ở máy chủ** (REQ-38, BR-06). GROUP liệt kê
  người ở `binh_luan_nhom_nhin`. Đây là **phạm vi nhìn thấy**, khác phạm vi dữ liệu RBAC — đối tác (AC-11) chỉ
  thấy ALL (và GROUP nếu được liệt kê), **không bao giờ** thấy INTERNAL.
- **Cập nhật tức thời** qua **SSE + PostgreSQL LISTEN/NOTIFY** (ADR-005; ≤5s/100 phiên — đạt theo đo
  p95≈1ms). `@` qua `binh_luan_nhac`; ảnh hiện trường `binh_luan_dinh_kem` (qua FileGateway).
- **Chuyển bình luận ↔ ý kiến/RFI** (II.6.12): tạo `y_kien_kiem_tra` với `tu_binh_luan_id` (unique). Đóng/mở
  (II.6.08/II.4.07).
- **Thẩm định = `y_kien_kiem_tra`** (UC-II-04): ý kiến chính thức gắn vòng trình `the_hien_id`, `muc_do` ∈
  {MUST_FIX, NOTE}, `ma_ket_qua` (VI.19). Ý kiến MUST_FIX còn mở **chặn phát hành** (liên kết §3.3).

### 4.2. Lọc phạm vi nhìn thấy TẠI MÁY CHỦ TRƯỚC KHI ĐẨY — trọng tâm kiểm thử
```mermaid
sequenceDiagram
  participant A as Người thêm BL
  participant CS as binhluan.CommentService (lõi)
  participant EB as platform.EventBus (LISTEN/NOTIFY)
  participant SV as serve (SSE fan-out)
  participant B as Phiên đang xem cùng tài liệu
  A->>CS: Them(phienBanID, neo, pham_vi=INTERNAL) + PERM.II.6.COMMENT_ADD
  CS->>CS: lưu binh_luan (tách tệp, gắn phiên bản)
  CS->>EB: Publish("doc:{taiLieuID}", {binhLuanID})
  EB-->>SV: NOTIFY
  SV->>CS: với MỖI phiên đang nghe: binh_luan nhìn thấy được không? (pham_vi + nhom_nhin + loại tk)
  alt phiên B có quyền thấy
    SV-->>B: SSE event (chỉ id + metadata; nội dung tải qua API đã qua PDP)
  else không
    SV--xB: BỎ, không đẩy
  end
```
- **Quy tắc lọc ở máy chủ** (không tin client): `ALL` → mọi người có PERM.II.6.COMMENT_VIEW trên tài liệu;
  `INTERNAL` → chỉ tài khoản NOI_BO có quyền; `GROUP` → chỉ người ∈ `binh_luan_nhom_nhin`. Fan-out SSE **chỉ
  gửi tới phiên đủ điều kiện**; nội dung đầy đủ vẫn tải qua API có PDP (chống rò qua payload sự kiện).
- Kiểm `Origin` cho kết nối SSE (SD-02 lõi §3.3); mất kết nối → client reconnect + đồng bộ bình luận thiếu
  (UC-II-06 E1).

### 4.3. Ánh xạ UC/REQ/PERM
UC-II-04, UC-II-06; REQ-34..38; PERM.II.4.* (REVIEW_ADD/EDIT/DELETE/REPLY/CLOSE, EXPORT), PERM.II.6.*
(COMMENT_ADD/EDIT/DELETE/REPLY/ASSIGN/SCOPE/CLOSE/TOGGLE/CARRY/CONVERT/LIVE/VIEW, IMPORT/EXPORT). BR-06.

---

## 5. Module `tichhop-chuyendoi` — Tích hợp bộ chuyển đổi (IX.4)

### 5.1. Trách nhiệm
Đưa tệp vào **rendition để xem trực tuyến** và tra cứu/chuyển đổi lại tệp lỗi (IX.4.01–03). Đợt 1 dùng **bộ
chuyển tệp mở** (LibreOffice/Poppler) chạy trong worker. **Bộ chuyển đổi CAD/BIM độc quyền (CONV-01)** là
**dịch vụ ngoài** (đợt 2/3), mua bản quyền **ngoài phạm vi phát triển**; module chỉ **gọi qua API + URL ký**,
**không** giữ mật khẩu CSDL của CONV-01.

### 5.2. Cổng Go công khai
```go
type ConversionGateway interface {
    XepViecChuyenDoi(ctx, tx, tepID int64) error                     // UC-I-06: sau khi tải lên xong
    TraCuuLoi(ctx, yc YeuCauLuoi) (KetQuaLuoi, error)                // IX.4.03 danh sách tệp lỗi
    ChuyenDoiLai(ctx, tepID int64) error                            // IX.4.03 (PERM.IX.4.UPDATE)
}
```
- `ban_chuyen_doi.trang_thai` ∈ {PENDING, RUNNING, SUBMITTED, READY, FAILED, UNSUPPORTED} (schema §4). Trạng
  thái `SUBMITTED` = đã giao CONV-01 ngoài, **chờ callback** (đợt 2/3). `bo_chuyen` ghi engine (LIBRE/POPPLER/
  CONV-01).

### 5.3. Luồng gọi CONV-01 qua API + URL ký (không giữ mật khẩu CSDL)
```mermaid
sequenceDiagram
  participant W as worker (CONVERT)
  participant FG as tep.FileGateway (lõi)
  participant PS as platform.ParamStore (endpoint + token CONV-01)
  participant CV as CONV-01 (dịch vụ ngoài, đợt 2/3)
  participant DB as PostgreSQL
  W->>FG: CapURLTai(tepID, scope hệ thống) → URL ký 15'
  W->>PS: Lay("conv01.endpoint"), Lay("conv01.token")
  W->>CV: POST /convert {urlNguon: URL ký, urlCallback: URL ký ghi kết quả}
  CV-->>W: 202 (nhận việc)  → ban_chuyen_doi = SUBMITTED
  CV->>FG: (sau khi xong) PUT rendition qua URL ký callback
  CV->>W: callback /conversion-done {tepID, storageKeyRendition, soTrang}
  W->>DB: ban_chuyen_doi = READY (storage_key, so_trang) hoặc FAILED (+ chay_lai_luc để thử lại)
```
- CONV-01 **chỉ nhận URL ký** (đọc nguồn, ghi rendition) → **không** cần, không được cấp thông tin CSDL
  (F-08). Token tích hợp ở `ParamStore` (cấu hình VII.5 nhóm tích hợp), không nhúng mã.
- Lỗi/UNSUPPORTED (CAD/3D đợt 3) → trình xem báo "đang xử lý/chưa hỗ trợ", cho tải tệp gốc (UC-I-10 E1/E2).

### 5.4. Ánh xạ UC/REQ/PERM
UC-IX-01, UC-I-10; REQ-56,57; PERM.IX.4.* (VIEW, UPDATE, INTEGRATE). BR-14 (tệp đã quét trước khi vào kho —
rendition chỉ chạy trên tệp sạch).

---

## 6. ERD cụm nghiệp vụ (nhất quán schema.sql §4–7)

```mermaid
erDiagram
  du_an ||--o{ thu_muc : ""
  du_an ||--o{ bo_ho_so : ""
  du_an ||--o{ thanh_vien_du_an : ""
  vai_tro_du_an ||--o{ thanh_vien_du_an : ""
  thu_muc ||--o{ thu_muc : "cha"
  thu_muc ||--o{ thu_muc_quyen : ""
  thu_muc ||--o{ bo_ho_so : ""
  bo_ho_so ||--o{ tai_lieu : ""
  tai_lieu ||--o{ phien_ban_tai_lieu : ""
  tep_luu_tru ||--o{ phien_ban_tai_lieu : ""
  tep_luu_tru ||--o| ban_chuyen_doi : "rendition"
  bo_ho_so ||--o{ the_hien_quy_trinh : ""
  dinh_nghia_quy_trinh ||--o{ the_hien_quy_trinh : "GHIM phiên bản"
  the_hien_quy_trinh ||--o{ nhiem_vu : ""
  the_hien_quy_trinh ||--o{ the_hien_tai_lieu : ""
  phien_ban_tai_lieu ||--o{ the_hien_tai_lieu : ""
  bo_ho_so ||--o{ phat_hanh : ""
  the_hien_quy_trinh ||--o{ phat_hanh : ""
  phat_hanh ||--o{ phat_hanh_tai_lieu : ""
  phat_hanh ||--o{ phat_hanh_nguoi_nhan : ""
  tai_lieu ||--o{ binh_luan : ""
  phien_ban_tai_lieu ||--o{ binh_luan : "gắn phiên bản"
  binh_luan ||--o{ binh_luan_nhom_nhin : ""
  binh_luan ||--o| y_kien_kiem_tra : "chuyển (tu_binh_luan_id)"
  bo_ho_so ||--o{ y_kien_kiem_tra : ""
  the_hien_quy_trinh ||--o{ y_kien_kiem_tra : ""
```

---

## 7. Kiểm thử trọng yếu

### 7.1. Máy trạng thái phê duyệt (§2.3) — golden/table test
- Mỗi tổ hợp (loại bước CHECK/APPROVE × che_do ANY/ALL × kết luận PASS/PASS_NOTE/RETURN × có/không bước sau)
  → khẳng định trạng thái `nhiem_vu`, `the_hien_quy_trinh`, `bo_ho_so` đúng §2.3; RETURN huỷ nhiệm vụ OPEN
  còn lại.
- **Chỉ đúng người xử lý** kết luận được (E1 từ chối); bộ WITHDRAWN/CANCELLED không cho kết luận (E2).
- **Ghim phiên bản:** sửa `dinh_nghia_quy_trinh` sau khi trình → hồ sơ đang chạy vẫn đi theo phiên bản cũ
  (REQ-62); hồ sơ mới đi theo phiên bản mới.
- **Trình lại:** `trinh_lai_tu` = RETURNED_STEP vs START quay về đúng bước.
- **che_do=ALL:** một RETURN bất kỳ → trả lại ngay dù người khác đã PASS.

### 7.2. Phạm vi nhìn thấy bình luận (§4.2) — kiểm ở máy chủ
- INTERNAL không bao giờ lọt tới tài khoản DOI_TAC (dù client cố yêu cầu); GROUP chỉ tới người ∈
  `binh_luan_nhom_nhin`; ALL tới mọi người có COMMENT_VIEW trên tài liệu.
- Fan-out SSE **bỏ** phiên không đủ điều kiện; payload sự kiện không chứa nội dung nhạy cảm (chỉ id/metadata).
- Reconnect sau mất kết nối đồng bộ đúng tập bình luận còn thiếu, vẫn lọc phạm vi.

### 7.3. Phát hành
- `ux_ph_effective`: không thể có 2 bản EFFECTIVE/bộ; phát hành Revision mới chuyển bản cũ SUPERSEDED trong
  cùng giao dịch.
- Đóng dấu lỗi → giữ PROCESSING, thử lại, không EFFECTIVE dở dang; hẹn giờ kiểm lại điều kiện lúc chạy.
- Ý kiến MUST_FIX còn mở → `KiemTraDieuKien` chặn phát hành.

### 7.4. Excel & phạm vi
- Xuất Excel tôn trọng `DataScopeFilter` y hệt DataGrid (không rò ngoài phạm vi); import kiểm
  `PERM.*.IMPORT_EXCEL` + phạm vi, cột lệch mẫu → từ chối cả tệp, dòng sai kiểu → báo lỗi không ghi.

---

## 8. Câu hỏi mở / để lại

- **CH-S2-09** (kế thừa từ lõi): `du_an.don_vi_id` ↔ nút tổ chức cho `PROJECT_ORG` — cần chốt để phân giải
  người theo tổ chức dự án hoạt động đúng.
- **CH-S2-10 (mới):** "Đạt kèm lưu ý" (PASS_NOTE) có **bắt buộc** đóng mọi ý kiến MUST_FIX trước phát hành
  không, hay chỉ cảnh báo? Hiện thiết kế chặn phát hành khi còn MUST_FIX mở (§3.3) — chờ xác nhận BA.
- **CH-S2-11 (mới):** Quan hệ **mức quyền thư mục** (`thu_muc_quyen` NONE..MANAGE, §1.7) với **RBAC Lớp 2**:
  kết hợp **giao** (phải đủ cả hai) đúng mong muốn nghiệp vụ? Hay ACL thư mục được phép **mở rộng** quyền
  ngoài RBAC? Ảnh hưởng trực tiếp UC-SEC-01.
- **CH-S2-12 (mới):** CONV-01 callback (đợt 2/3) — cơ chế xác thực callback (chữ ký HMAC trên URL ký) và hạn
  URL cho tệp lớn/chuyển đổi lâu > 15' cần tham số riêng; chờ thiết kế đợt 2.
- `the_hien_tai_lieu` ghim **tập phiên bản tài liệu** đưa vào vòng trình — cần BA xác nhận: khi lên phiên bản
  mới giữa vòng trình thì vòng đang chạy dùng bản đã ghim hay bản mới?

## 9. Điểm cần OpenAPI (SD-04) / SD-05 bổ sung

- **OpenAPI (SD-04):** REST cho từng cổng nghiệp vụ — `/du-an`, `/thu-muc`, `/bo-ho-so`, `/tai-lieu`,
  `/tai-lieu/{id}/checkout|checkin`, `/bo-ho-so/{id}/import|export` (ExcelPort), `/bo-ho-so/{id}/trinh`,
  `/nhiem-vu/{id}/ket-luan`, `/viec-cua-toi`, `/phat-hanh`, `/phat-hanh/{id}/xac-nhan`, `/binh-luan`,
  `/binh-luan/stream` (SSE), `/y-kien`, `/chuyen-doi`. Hợp đồng `YeuCauLuoi`/`DataScopeFilter` dùng chung lõi;
  mã lỗi RFC 9457; whitelist cột/toán tử theo từng `LuoiDef` (bo_ho_so, tai_lieu, nhiem_vu, phat_hanh, binh_luan).
- **SD-05 (triển khai/migration):** seed `vai_tro_du_an`, `danh_muc` (STAGE/DISCIPLINE/DOSSIER_TYPE/PURPOSE/
  REVIEW_RESULT), mẫu dấu (VI.13), mẫu cấu trúc (`mau_cau_truc`), tham số nhóm tích hợp (CONV-01 endpoint/
  token) và phát hành; worker loại STAMP_PDF/CONVERT/SCHEDULE_RELEASE/EXPORT; `MIGRATE_TEST_CMD` trong
  `Makefile.local`.

## 10. Tự kiểm & bằng chứng

- **Mỗi module nghiệp vụ dùng lõi đúng cách:** §0 (bản đồ module→lõi); hoso §1.5–1.6 (PDP/DataScopeFilter/
  ExcelPort/FileGateway); quytrinh-nghiepvu §2.4 (WorkflowEngine + OrgResolver, ghim phiên bản); phathanh §3.3
  (TaskQueue + FileGateway); binhluan §4.2 (EventBus/SSE + PDP); tichhop §5.3 (URL ký + ParamStore).
- **Phụ thuộc một chiều:** mọi cuộc gọi vào lõi qua cổng công khai; lõi không import module nghiệp vụ (kiểm
  bằng architecture test như DEV-01 — import-linter/go list).
- **Máy trạng thái phê duyệt đầy đủ:** §2.3 (sơ đồ + bất biến BR-05), kiểm thử §7.1.
- **Bình luận lọc phạm vi ở máy chủ:** §4.2 (fan-out lọc trước khi đẩy), kiểm thử §7.2.
- **Nhất quán schema.sql:** mọi bảng/cột/trạng thái tham chiếu đúng `csdl/schema.sql` §4–7 (không sửa schema).
</content>
