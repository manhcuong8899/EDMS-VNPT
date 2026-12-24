# SD-02 — Thiết kế chi tiết LÕI NỀN TẢNG — EDMS ĐỢT 1

- Mã tài liệu: SD-02 (bản dự thảo S2, staging). Phạm vi tài liệu này: **tầng Lõi nền tảng dùng lại**
  (tochuc, phanquyen, taikhoan, quytrinh, tep, binhluan, thongbao, nhatky, luoi/DataGrid, platform).
  Chi tiết module nghiệp vụ (hoso/tailieu/phathanh) để ở bản SD-02 nghiệp vụ.
- Chuẩn áp dụng: **IEEE 1016** (mô tả thiết kế), **ISO/IEC/IEEE 42010** (gắn SD-01), **OWASP ASVS** (xác thực/phiên/
  phân quyền), **C4** (thành phần). Gắn SD-01 (SAD), SD-03 (CSDL) + `csdl/schema.sql`.
- Căn cứ: BA-01/02/03/04 (S1 ĐẠT nội bộ), YC-bo-sung-khach-hang, ADR-001/002/004/005/006/008/009/013/014.
- Trạng thái: DỰ THẢO, chờ thẩm định. Không tự thẩm định.

> **Vì sao có tài liệu này.** EDMS là **Platform** để phát triển nhiều module quản trị doanh nghiệp; EDMS (quản
> lý hồ sơ dự án) là **module nghiệp vụ đầu tiên**. Lõi phải **thật chuẩn** vì nhiều module sau dựa vào. Trọng
> tâm chất lượng: **Quản trị hệ thống** và **Quản trị tài khoản/phân quyền** (SD-01 §5.4).

## 0. Quy ước thiết kế chung (áp cho mọi module lõi)

- **Clean Architecture 4 lớp** (ADR-001): `presentation → application → domain ← infrastructure`; `domain` không
  import framework/pgx/HTTP. Mỗi module ở `src/modules/<tên>/` với gói API công khai + `internal/`.
- **Cổng (port)** = interface Go ở gói API công khai, là cách **duy nhất** module khác gọi vào. **Repository** =
  interface ở `application`, giấu SQL (DIP). `infrastructure` hiện thực; lắp ráp bằng **DI** ở `bootstrap`.
- **Tách DTO khỏi domain** (ADR-002): kiểu nghiệp vụ không rò ra API; đọc cột theo vị trí, không thẻ `db:`.
- **Không nhúng nghiệp vụ vào CSDL** (ADR-002/004): phân giải quyền, phân giải người quy trình, băm móc xích làm
  ở Go. Trigger CSDL chỉ giữ bất biến kỹ thuật (append-only nhật ký).
- **Mọi quyết định phạm vi/ quyền suy từ danh tính phiên ở máy chủ**, không nhận từ client (BR-06/07/19).

Danh mục cổng công khai của lõi (tham chiếu nhanh):

| Module | Cổng công khai chính | Module nào gọi |
|---|---|---|
| `tochuc` | `OrgQuery`, `OrgResolver` | phanquyen, quytrinh, hoso |
| `phanquyen` | `PermissionRegistry`, `PDP`, `RoleAdmin` | mọi module (middleware) |
| `taikhoan` | `AuthService`, `SessionManager`, `UserAdmin` | platform (middleware), admin |
| `quytrinh` | `WorkflowEngine`, `WorkflowAdmin` | hoso (nghiệp vụ) |
| `tep` | `FileGateway` | tailieu, binhluan, phathanh |
| `binhluan` | `CommentService`, `ReviewService` | tailieu/hoso |
| `thongbao` | `Notifier` | mọi module |
| `nhatky` | `AuditLogger`, `AuditVerifier` | mọi module (middleware) |
| `luoi` | `GridQueryRunner`, `GridRegistry`, `ExcelPort` | mọi endpoint danh sách |
| `platform` | `ModuleRegistry`, `TaskQueue`, `EventBus`, `ParamStore` | bootstrap + mọi module |

---

## 1. Module `tochuc` (Tổ chức) — nền cho phạm vi dữ liệu và quy trình động

### 1.1. Trách nhiệm
Quản trị **mô hình tổ chức cấu hình được** cho Tập đoàn/Tổng công ty (YC mục 7): loại cấp tuỳ biến, cây đơn vị
đa cấp, chức danh, người ∈ đơn vị. Cung cấp **hai dịch vụ phân giải** mà cả `phanquyen` (phạm vi ORG) và
`quytrinh` (người thực hiện) dựa vào. Không chứa nghiệp vụ hồ sơ.

### 1.2. Mô hình miền (domain)
- `LoaiCapToChuc` (OrgUnitType): `ma`, `ten`, `thuTuCap`, `choLamGoc`.
- `DonViToChuc` (OrgUnit): `ma` (duy nhất, BR-16), `tenHienThi`, `loaiCapId`, `chaId`, `duongDan` (ltree —
  materialized path id tổ tiên), `laPhapNhan` (đa pháp nhân, CH-S2-08), `active`.
- `ChucDanh` (OrgPosition): `ma`, `ten`, `loaiViTri` ∈ {TRUONG_DON_VI, PHO_DON_VI, TRUONG_PHONG, NHAN_VIEN, KHAC}.
- `ThanhVienDonVi` (UserOrgMembership): `nguoiDungId`, `donViId`, `chucDanhId?`, `laChinh` (đúng một nút chính/
  người — BR-18), `hieuLuc`.
- **Bất biến miền:** không tự trỏ cha; không chọn cha là con cháu (chống vòng sâu — kiểm bằng so khớp tiền tố
  `duongDan`); đúng một nút chính/người; `ma` nút duy nhất.

Bảng: `loai_cap_to_chuc`, `don_vi_to_chuc`, `chuc_danh`, `nguoi_dung_don_vi` (schema.sql §1–2).

### 1.3. Cổng Go công khai
```go
// modules/tochuc/tochuc  (gói API công khai)

// OrgQuery — tra cứu cây và quan hệ. Trả về kiểu công khai (không rò domain).
type OrgQuery interface {
    LayNut(ctx context.Context, id int64) (*NutToChuc, error)
    LayCon(ctx context.Context, chaID int64) ([]NutToChuc, error)
    // DuongDan trả materialized path (ltree) để module khác dựng điều kiện tiền tố.
    DuongDan(ctx context.Context, id int64) (Ltree, error)
}

// OrgResolver — hai dịch vụ phân giải lõi, dùng cho phân quyền và quy trình.
type OrgResolver interface {
    // NhanhHieuLuc: từ tập nút gốc, mở thành union các nhánh con (kế thừa) — trả điều kiện
    // phạm vi cho PDP (BuildDataScopeFilter) dưới dạng danh sách tiền tố ltree.
    NhanhHieuLuc(ctx context.Context, nutGoc []int64, keThua bool) ([]Ltree, error)
    // NguoiTheoViTri: phân giải người theo vị trí/quan hệ cho quy trình động (UC-ORG-01).
    NguoiTheoViTri(ctx context.Context, yc YeuCauPhanGiai) ([]int64, error)
}

// YeuCauPhanGiai mô tả "ai" theo tổ chức — máy quy trình truyền vào tại runtime.
type YeuCauPhanGiai struct {
    Kieu        KieuPhanGiai // ORG_POSITION | REL_TO_SUBMITTER | PROJECT_ORG
    ChucDanhID  *int64
    DonViID     *int64       // ORG_POSITION: nút cụ thể
    NguoiTrinhID *int64      // REL_TO_SUBMITTER: đi lên cây từ nút chính của người trình
    DuAnDonViID *int64       // PROJECT_ORG: nút tổ chức gắn dự án (CH-S2-09)
}
```

### 1.4. Repository (application)
```go
type OrgRepository interface {
    TimNut(ctx, id int64) (*domain.DonViToChuc, error)
    TimCon(ctx, chaID int64) ([]domain.DonViToChuc, error)
    LuuNut(ctx, n *domain.DonViToChuc) error
    // CapNhatDuongDanNhanh: di chuyển nút → cập nhật tiền tố ltree của nút + toàn nhánh con (REQ-63), 1 giao dịch.
    CapNhatDuongDanNhanh(ctx, nutID int64, duongDanCu, duongDanMoi domain.Ltree) error
    MembershipCuaNguoi(ctx, nguoiID int64) ([]domain.ThanhVienDonVi, error)
    NguoiTaiNut(ctx, donViID int64, chucDanh *int64) ([]int64, error)
    DemThamChieu(ctx, nutID int64) (membership, ganVaiTro, buocQuyTrinh int, err error) // BR-21 (chặn xoá)
}
```

### 1.5. Luồng phân giải người theo quan hệ (REL_TO_SUBMITTER)
```mermaid
sequenceDiagram
  participant QT as quytrinh
  participant R as OrgResolver (tochuc)
  participant DB as PostgreSQL
  QT->>R: NguoiTheoViTri(REL_TO_SUBMITTER, chucDanh=TRUONG_DON_VI, nguoiTrinh=u)
  R->>DB: nút chính của u (nguoi_dung_don_vi.la_chinh)
  DB-->>R: nút N (duong_dan)
  R->>DB: đi lên tổ tiên theo duong_dan, tìm người có chức danh TRUONG_DON_VI gần nhất
  DB-->>R: {người quản lý}
  R-->>QT: danh sách người (rỗng → QT dùng nguoi_du_phong)
```

### 1.6. Điểm mở rộng
- `loai_cap_to_chuc` cho phép **mỗi khách hàng tự định nghĩa** số cấp và tên cấp → không sửa mã khi triển khai
  cho Tập đoàn/Tổng công ty khác nhau.
- Đợt 1 **đơn cha** (ltree một đường dẫn, CH-S2-07). Nếu cần ma trận (một nút nhiều cha) → thay bằng closure
  table; cổng `OrgResolver.NhanhHieuLuc` giữ nguyên chữ ký, chỉ đổi hiện thực.

### 1.7. Ánh xạ UC/REQ/PERM
UC-VI-07 (quản trị tổ chức), UC-ORG-01 (phân giải); REQ-51,59,63,64; PERM.VI.14.* (CONFIG/MANAGE). BR-16,18,20,21.

---

## 2. Module `phanquyen` (Phân quyền) — TRỌNG TÂM

Ba khối: **PermissionRegistry** (module tự khai báo quyền), **PDP** (Policy Decision Point — kiểm hai lớp +
dựng bộ lọc phạm vi), **RBAC model** (vai trò, gán theo phạm vi, nhóm, phân giải hiệu lực).

### 2.1. PermissionRegistry — module tự khai báo quyền (REQ-09; BA-04 §1.5)

Mỗi module hiện thực cổng `KhaiBaoQuyen`; lúc khởi động `bootstrap` gom lại và **đồng bộ** vào bảng `quyen`.

```go
// modules/phanquyen/phanquyen

type MoTaQuyen struct {
    Ma       string // PERM.<Phân hệ>.<Nhóm>.<THAO_TAC>, ví dụ "PERM.I.6.IMPORT_EXCEL"
    PhanHe   string // I, II, VII, VI.14…
    Nhom     string
    ThaoTac  string // VIEW/CREATE/IMPORT_EXCEL/REVIEW_ADD/APPROVE/RELEASE…
    MoTa     string
    Module   string
    LoaiDoiTuong string // loại đối tượng áp Lớp 2 (DOCSET/DOC/PROJECT…); rỗng = không ràng buộc phạm vi
}

// Cổng mỗi module hiện thực để tự khai báo quyền của mình.
type KhaiBaoQuyen interface { QuyenCuaModule() []MoTaQuyen }

// Registry — platform gọi lúc nạp; đồng bộ CSDL (thêm mới, đánh con_khai_bao=false quyền đã gỡ — UC-VII-03 E1).
type PermissionRegistry interface {
    DangKy(nguon KhaiBaoQuyen)
    DongBo(ctx context.Context) (them, goBo int, err error)
    DanhMuc() []MoTaQuyen // phục vụ màn hình cấp/thu quyền (VII.3)
}
```
- Admin cấp/thu trên giao diện (VII.3) từ `DanhMuc()`; **không sửa mã** để thêm/bớt quyền của vai trò (BR-09).
- Quyền bị gỡ đánh `con_khai_bao=false`, **không xoá** (giữ FK `vai_tro_quyen` không gãy).
- **Thêm module mới** (ví dụ văn bản): chỉ cần hiện thực `KhaiBaoQuyen` → quyền tự xuất hiện trên màn hình cấp
  quyền, không đụng lõi.

### 2.2. Mô hình RBAC (model)
- **Lớp 1 — quyền chức năng:** `VaiTro` → `VaiTroQuyen` → `Quyen`. (`vai_tro`, `vai_tro_quyen`, `quyen`).
- **Lớp 2 — phạm vi dữ liệu:** `GanVaiTro` (RoleAssignment + DataScope): `loaiChuThe` ∈ {USER,GROUP},
  `vaiTroId`, `scopeType` ∈ {SYSTEM,ORG,PROJECT,FOLDER,DOCSET,DOC}, `scopeId`, `keThua` (includeDescendants,
  BR-17), hiệu lực. (`gan_vai_tro`).
- **Nhóm người dùng:** `NhomNguoiDung`/`NhomThanhVien` — gán quyền tập thể (VII.2).
- **Phân giải hiệu lực** (REQ-61): tập quyền = union quyền từ mọi vai trò (trực tiếp + qua nhóm); tập phạm vi =
  union các nhánh (ORG/FOLDER với `keThua` mở theo tiền tố ltree). Hai lớp kết hợp **AND**; trong Lớp 2 nhiều
  nguồn phạm vi kết hợp **union** (cho phép rộng nhất đã cấp). Đợt 1 **không** mô hình "deny" cấp dòng.

### 2.3. PDP — Policy Decision Point (cổng công khai)
```go
// Quyết định phân quyền — mọi enforcement gọi qua đây. Suy phạm vi từ ctx (danh tính phiên), không từ client.
type PDP interface {
    // Lớp 1 + Lớp 2 cho một đối tượng cụ thể (API thường, tải tệp).
    Authorize(ctx context.Context, perm string, scope ScopeRef) error // nil=cho phép; *ForbiddenError=403

    // Lớp 1 đơn thuần (thao tác không gắn đối tượng, ví dụ mở màn hình tạo mới).
    Can(ctx context.Context, perm string) bool

    // Dựng ĐIỀU KIỆN LỌC PHẠM VI (Lớp 2) cho một loại đối tượng — dùng cho DataGrid/tìm kiếm.
    // Trả về mảnh WHERE đã tham số hoá, áp SAU bộ lọc người dùng. KHÔNG trả SQL ghép chuỗi.
    BuildDataScopeFilter(ctx context.Context, objectType string) (DataScopeFilter, error)
}

type ScopeRef struct { ObjectType string; ObjectID int64 } // ví dụ {"DOCSET", 123}

type DataScopeFilter struct {
    SQL  string        // ví dụ: "(bo_ho_so.du_an_id = ANY($1) OR du_an.don_vi_id <@ ANY($2::ltree[]) ...)"
    Args []any         // tham số hoá: id dự án/thư mục/docset được cấp + mảng tiền tố ltree của nhánh ORG
    AllowAll bool      // true khi có SCOPE.SYSTEM → không ràng buộc dòng
}
```

Thuật toán `Authorize` (ở Go, không ở CSDL):
1. Lấy tập quyền hiệu lực của phiên từ cache (Valkey, theo phiên) hoặc dựng lại. Thiếu `perm` → `403`.
2. Nếu `MoTaQuyen.LoaiDoiTuong` rỗng → chỉ Lớp 1, cho phép.
3. Ngược lại: lấy tập phạm vi hiệu lực cho `objectType`; nếu có SCOPE.SYSTEM → cho phép; nếu không, nạp **neo
   phạm vi** của `objectID` (dự án/thư mục/docset/nhánh ORG của nó) và kiểm thuộc **ít nhất một** phạm vi đã cấp.

### 2.4. Bốn điểm chèn enforcement ở máy chủ (BA-04 §1.4)

| Điểm chèn | Cơ chế | Chống lách |
|---|---|---|
| **(a) API thường** | Middleware gọi `PDP.Authorize(perm, scopeRef)` trước handler; handler nghiệp vụ không tự quyết | PERM map theo route; thiếu → 403 trước khi chạm dữ liệu |
| **(b) DataGrid** | `GridQueryRunner` áp bộ lọc người dùng (whitelist cột/toán tử, tham số hoá) **TRƯỚC**, rồi AND `BuildDataScopeFilter` **SAU** | client không thêm/bớt được mảnh phạm vi; cột/toán tử ngoài whitelist bị từ chối (REQ-11) |
| **(c) Tìm kiếm** | Cùng `DataScopeFilter` nối vào truy vấn tìm kiếm (ILIKE/trgm trên `*_kd`) | kết quả ngoài phạm vi không lọt ra |
| **(d) Tải tệp** | `FileGateway.CapURLTai` gọi `PDP.Authorize(PERM.*.DOWNLOAD, scope của tài liệu)` rồi mới ký URL (hạn 15') | URL ký chỉ cấp sau khi qua PDP; mọi lượt ghi nhật ký (REQ-27, BR-12) |

```mermaid
sequenceDiagram
  participant SPA as Web App
  participant GR as luoi.GridQueryRunner
  participant PDP as phanquyen.PDP
  participant ORG as tochuc.OrgResolver
  participant DB as PostgreSQL
  SPA->>GR: GET /bo-ho-so?loc=...&sap=...&trang=...
  GR->>GR: xác thực cột/toán tử theo whitelist (GridRegistry) → bộ lọc người dùng (tham số hoá)
  GR->>PDP: BuildDataScopeFilter("DOCSET")
  PDP->>ORG: NhanhHieuLuc(nút ORG được cấp, keThua)
  ORG-->>PDP: [tiền tố ltree]
  PDP-->>GR: DataScopeFilter{SQL, Args}
  GR->>DB: (bộ lọc người dùng) AND (DataScopeFilter) + phân trang
  DB-->>GR: trang dữ liệu trong phạm vi + tổng số dòng
  GR-->>SPA: 200
```

### 2.5. RoleAdmin (cổng quản trị)
```go
type RoleAdmin interface {
    TaoVaiTro / SuaVaiTro / XoaVaiTro            // vai trò he_thong=true không cho xoá
    CapQuyenChoVaiTro(vaiTroID, []permMa)        // Lớp 1 (EDIT_MATRIX)
    GanVaiTro(chuThe, vaiTroID, ScopeRef, keThua) // Lớp 2 (ASSIGN_ROLE)
    ThuVaiTro(ganID)                              // REVOKE_ROLE
}
```

### 2.6. Kiểm thử trọng yếu (ma trận PDP + registry)
- **Bảng ma trận quyền** (golden test): cho mỗi (vai trò × phạm vi × thao tác × vị trí đối tượng), khẳng định
  `Authorize` cho phép/từ chối đúng BA-04. Sinh ca từ `BA-04-quyen.csv` để không bỏ sót PERM.
- **Union phạm vi ORG:** người ở nhiều nút/nhiều gán → kết quả đúng là hợp các nhánh; kế thừa bật/tắt đúng tiền
  tố ltree.
- **Chống lách DataGrid:** cột/toán tử ngoài whitelist → từ chối; mảnh phạm vi luôn AND sau, không client nào gỡ
  được; thử injection qua tham số lọc → tham số hoá chặn.
- **Registry:** gỡ một PERM khỏi module → `con_khai_bao=false`, vai trò cũ không gãy; thêm module mới → quyền tự
  lên màn hình cấp quyền.
- **Suy phạm vi không từ client:** bỏ qua mọi tham số phạm vi do client gửi.

### 2.7. Ánh xạ UC/REQ/PERM
UC-VII-01/03, UC-SEC-01/GRID-01, UC-ORG-01; REQ-04..13,60,61; BR-06,07,09,17,19; PERM.VII.3.* (ASSIGN_ROLE,
EDIT_MATRIX, REVOKE_ROLE).

---

## 3. Quản trị tài khoản (module `taikhoan` — nằm cạnh `phanquyen`/`platform`)

### 3.1. Trách nhiệm & mô hình miền
Vòng đời tài khoản, đăng nhập nội bộ + **yếu tố thứ hai (2FA) cho nội bộ/quản trị** + OTP đối tác, phiên/CSRF.
Bảng: `nguoi_dung`, `nhom_nguoi_dung`, `nhom_thanh_vien`, `phien_lam_viec`, `ma_otp`, **`yeu_to_totp`,
`khoa_passkey`, `ma_khoi_phuc_2yt`** (2FA); cờ chính sách `vai_tro.bat_buoc_2yt`.
- `NguoiDung`: `tenDangNhap` (duy nhất), `hoTen`, `loaiTk` ∈ {NOI_BO, DOI_TAC}, `matKhauHash` (Argon2id),
  `active`, `soLanSai`, `biKhoa`, `phaiDoiMk`. Vòng đời: tạo → kích hoạt → (khoá/mở) → vô hiệu.

### 3.2. Cổng Go
```go
type AuthService interface {
    DangNhapNoiBo(ctx, tenDangNhap, matKhau string, quaInternet bool) (*KetQuaDangNhap, error) // Argon2id, làm chậm theo tk+IP; áp chính sách 2FA
    YeuCauOTP(ctx, nguoiDungID int64) error      // đối tác: sinh CSPRNG, HMAC lưu, hạn ≤10', 1 lần, ≤5 thử
    XacThucOTP(ctx, nguoiDungID int64, code string) (*KetQuaDangNhap, error)
    DoiMatKhau(ctx, nguoiDungID int64, cu, moi string) error
}
// 2FA cho tài khoản NỘI BỘ/QUẢN TRỊ (ADR-009 F-03). Bí mật TOTP lưu MÃ HOÁ bằng KEK ngoài CSDL.
type TwoFactorService interface {
    BatBuoc2YT(ctx, nguoiDungID int64, quaInternet bool) (bool, error)  // tra cứu vai_tro.bat_buoc_2yt + tham số 2yt.*
    DaGhiDanh(ctx, nguoiDungID int64) ([]PhuongThuc2YT, error)          // TOTP/PASSKEY đang hiệu lực
    GhiDanhTOTP(ctx, nguoiDungID int64, nhan string) (otpauthURI string, yeuToID int64, err error) // bí mật mã hoá, chưa kích hoạt
    GhiDanhPasskey(ctx, nguoiDungID int64, nhan string) (opts WebAuthnOptions, err error)
    XacNhanGhiDanh(ctx, yeuToID int64, bangChung any) (maKhoiPhuc []string, err error)             // kích hoạt + sinh mã khôi phục
    XacMinh(ctx, thachThuc string, pt PhuongThuc2YT, bangChung any) (*DanhTinh, error)             // bước 2 đăng nhập → mở phiên
    ThuHoi(ctx, yeuToID int64) error                                   // chặn thu hồi yếu tố cuối nếu buộc 2FA
}
type SessionManager interface {
    MoPhien(ctx, nguoiDungID int64, ua, ip string) (tokenThuong string, err error) // lưu băm SHA-256
    XacThuc(ctx, token string) (*DanhTinh, error)   // trượt hạn 15' + hạn tuyệt đối
    DongPhien(ctx, token string) error
    DongTatCaPhien(ctx, nguoiDungID int64) error    // VII.5 buộc kết thúc phiên
}
type UserAdmin interface { TaoTaiKhoan; DatLaiMatKhau; KhoaMoTaiKhoan; GanNhom }
```

### 3.3. Phiên & bảo mật (ADR-009; ASVS)
- Cookie **`__Host-`** `HttpOnly; Secure; SameSite=Lax`; mã phiên ≥128 bit, CSDL chỉ lưu **băm**; **đổi mã phiên
  khi đăng nhập**; **CSRF token cho mọi ghi**; hết hạn **15' không dùng** + **hạn tuyệt đối**; kiểm `Origin` cho
  SSE.
- **Yếu tố thứ hai (2FA) — khắc phục F-S2-01, hiện thực ADR-009 F-03:**
  - **Bắt buộc 2FA** cho (a) tài khoản có vai trò `vai_tro.bat_buoc_2yt=true` (quản trị) và (b) **mọi đăng nhập
    qua RP-01/Internet** (tham số `2yt.bat_buoc_quan_tri`, `2yt.bat_buoc_dang_nhap_internet`). `quaInternet` suy ở
    máy chủ từ RP-01 (header tin cậy `EDMS_TRUST_PROXY`), **không** nhận từ client.
  - Phương thức ưu tiên **TOTP** (bí mật lưu `yeu_to_totp.bi_mat_ma_hoa` — **mã hoá AEAD bằng KEK ngoài CSDL**,
    không lưu rõ, không HMAC khoá cứng) và/hoặc **passkey/WebAuthn** (`khoa_passkey` chỉ khoá công khai); cho phép
    **nhiều yếu tố/người dùng**; **mã khôi phục một lần** (`ma_khoi_phuc_2yt`, lưu băm).
  - **Đăng nhập hai bước:** mật khẩu đúng → nếu buộc 2FA nhưng chưa ghi danh ⇒ `GHI_DANH_2YT` (ép ghi danh trước);
    đã ghi danh ⇒ `CAN_2YT` + `thachThuc` ngắn hạn (gắn phiên) → `XacMinh` → **mới mở phiên**.
  - **Email-OTP vẫn chỉ cho đối tác** (không coi là yếu tố mạnh cho quản trị — an toàn phụ thuộc hộp thư).
- **OTP (đối tác):** CSPRNG, HMAC/băm (không lưu rõ), hạn ≤10', **dùng một lần** (`ma_otp.da_dung_luc`; xác thực
  nguyên tử `UPDATE … WHERE da_dung_luc IS NULL AND so_lan_thu < n RETURNING` → chống đua tranh), ≤5 lần thử,
  **gắn phiên/thách thức** đăng nhập qua `ma_otp.ngu_canh_phien` (F-S2-02).
- Chống khoá cứng: **làm chậm theo tài khoản + IP** thay vì khoá hẳn (tránh bị cố ý khoá hàng loạt).
- **Mục tiêu ASVS mức 2** (chọn lọc mức 3 cho phê duyệt/nhật ký/quản trị).
- **Phương án bù (nếu khách hàng hoãn 2FA):** admin **chỉ truy cập từ mạng nội bộ** (không qua RP-01), có lịch bật
  TOTP/passkey đợt 1–2; chủ dự án chấp nhận bằng văn bản. Không đạt điều kiện giữ PA1 ⇒ chuyển **Keycloak** (ADR-009).

### 3.4. Điểm mở rộng (đợt 2)
Xác thực đứng sau cổng `NhaCungCapDanhTinh`; thêm **AD/LDAPS** hoặc **OIDC/Keycloak** không sửa nghiệp vụ (ADR-009).
Đợt 1 **chỉ chừa điểm mở rộng**, không hiện thực AD.

### 3.5. Luồng đăng nhập đối tác (OTP)
```mermaid
sequenceDiagram
  participant SPA as Web App
  participant A as AuthService
  participant DB as PostgreSQL
  SPA->>A: đăng nhập (tài khoản đối tác + mật khẩu)
  A->>DB: kiểm Argon2id + làm chậm theo tk+IP
  A->>A: sinh OTP (CSPRNG), lưu HMAC + hạn 10'
  A-->>SPA: cần OTP (gửi qua kênh ngoài — đợt 1: thông báo/hiển thị theo cấu hình)
  SPA->>A: nhập OTP
  A->>DB: so khớp HMAC, ≤5 thử, chưa hết hạn, chưa dùng
  A->>A: MoPhien → cookie __Host- (đổi mã phiên)
  A-->>SPA: 200 + ghi nhat_ky_truy_cap
```

### 3.5b. Luồng đăng nhập hai bước có 2FA (nội bộ/quản trị — ADR-009 F-03)
```mermaid
sequenceDiagram
  participant SPA as Web App
  participant A as AuthService / TwoFactorService
  participant DB as PostgreSQL
  SPA->>A: POST /auth/dang-nhap (tài khoản nội bộ + mật khẩu)
  A->>DB: kiểm Argon2id; BatBuoc2YT(nguoiDung, quaInternet=RP-01)
  alt buộc 2FA & chưa ghi danh
    A-->>SPA: GHI_DANH_2YT (+ thachThuc) → /xac-thuc/2yt/ghi-danh → .../xac-nhan (kích hoạt + mã khôi phục)
  else buộc 2FA & đã ghi danh
    A-->>SPA: CAN_2YT + thachThuc (CHƯA mở phiên)
    SPA->>A: POST /xac-thuc/2yt/xac-minh (thachThuc + mã TOTP / khẳng định passkey / mã khôi phục)
    A->>DB: so TOTP (giải mã bí mật bằng KEK) | passkey sign_count | mã khôi phục dùng-một-lần
    A->>A: MoPhien → cookie __Host- (đổi mã phiên)
    A-->>SPA: 200 + ghi nhat_ky_truy_cap (LOGIN_2FA)
  else không buộc 2FA (nội bộ, mạng nội bộ)
    A->>A: MoPhien ngay
  end
```

### 3.6. Ánh xạ UC/REQ/PERM
UC-VIII-01, UC-VII-01/04; REQ-04,05,06; BR-13; VIII.1 cấp mặc định `SELF`. Endpoint 2FA (`/xac-thuc/2yt/*`) gắn
`PERM.VIII.1.SELF` (tự phục vụ của chính người dùng).

---

## 4. Quản trị hệ thống (module `platform` + màn hình QTHT)

### 4.1. Trách nhiệm
Tham số hệ thống, cấu hình đơn vị/giao diện, danh mục dùng chung (khung), cấu hình thông báo, **xem nhật ký băm
móc xích + kiểm tra toàn vẹn**, quản lý vai trò/quyền (uỷ cho `phanquyen`). Bảng: `tham_so`, `danh_muc`,
`ngay_le`, `mau_cau_truc`, `bo_dem_ma`, (+ `nhat_ky_*`, `hang_doi_tac_vu`).

### 4.2. Khung chạy & điểm mở rộng đăng ký module
```go
// platform — nơi lắp ráp Platform; mỗi module nghiệp vụ tự đăng ký 4 thứ (SD-01 §5.4c).
type ModuleRegistry interface {
    DangKyQuyen(k phanquyen.KhaiBaoQuyen)                 // 1. quyền
    DangKyLoaiDoiTuong(k KhaiBaoLoaiDoiTuong)             // 2. loại đối tượng có phạm vi dữ liệu (cho PDP)
    DangKyBuocQuyTrinh(k quytrinh.KhaiBaoBuoc)            // 3. bước/kiểu phân giải quy trình
    DangKyMenu(m []MucMenu)                               // 4. menu/định tuyến (hiển thị theo quyền)
}
type ParamStore interface { Lay(khoa string) (string, bool); Dat(khoa, giaTri string) error }
```
`KhaiBaoLoaiDoiTuong` cho phép module nghiệp vụ dạy PDP cách dựng `DataScopeFilter` cho loại đối tượng của
mình (ví dụ `hoso` khai báo DOCSET→`bo_ho_so`, ánh xạ tới dự án/thư mục/nhánh ORG). Nhờ đó **PDP ở lõi không
biết bảng nghiệp vụ** mà vẫn lọc đúng phạm vi.

### 4.3. Ánh xạ UC/REQ/PERM
UC-VII-04/05, UC-X-01; REQ-48,49,50,53,54; PERM.VII.5.*, PERM.VI.*.CONFIG.

---

## 5. Nền tảng xuyên suốt (cross-cutting)

### 5.1. `nhatky` — nhật ký băm móc xích + kiểm toàn vẹn
- `nhat_ky_thao_tac`/`nhat_ky_truy_cap` **append-only** — **CẢ HAI** bảng đều có trigger `f_chan_sua_xoa` chặn
  UPDATE/DELETE **và** TRUNCATE (khắc phục MJ-01/F-S2-03; trước đây `nhat_ky_truy_cap` thiếu chặn TRUNCATE).
- Băm móc xích tính ở Go: `bam = SHA256(canonical(nội_dung) ⊕ bam_truoc)` (ADR-002 — không đặt thuật toán trong
  CSDL). Ghi trong **cùng giao dịch** với nghiệp vụ.
- **Neo (anchor) + chữ ký TSA** lưu ở bảng **`neo_nhat_ky`** (append-only): định kỳ chốt băm gốc của khoảng bản
  ghi + token dấu thời gian TSA / bằng chứng neo ra kho ngoài. `AuditVerifier` đối chiếu chuỗi tính lại với các
  neo đã lưu/truy xuất ngoài → phát hiện giả mạo mà root CSDL có thể che khi chỉ "tính lại chuỗi" (F-S2-05).
```go
type AuditLogger interface {
    GhiThaoTac(ctx, tx, ban BanGhiThaoTac) error // nối móc xích trong tx nghiệp vụ
    GhiTruyCap(ctx, ban BanGhiTruyCap) error
}
type AuditVerifier interface {
    // Kiểm tra toàn vẹn ĐỘC LẬP: tính lại chuỗi băm, ĐỐI CHIẾU với neo_nhat_ky (anchor/TSA), trả vị trí lệch.
    KiemToanVen(ctx, tu, den time.Time) (*KetQuaKiemToan, error)
}
type AuditAnchor interface { Neo(ctx, bang string, denID int64) error } // chốt anchor + ký TSA theo lịch nhat_ky.anchor_lich_cron
```
- Màn hình QTHT: xem + **chạy kiểm tra toàn vẹn** (REQ-53, BR-10). Phát hiện sửa lịch sử = chuỗi băm gãy hoặc
  lệch anchor đã neo ngoài.

### 5.2. `thongbao` — thông báo trong ứng dụng + SSE
- Đợt 1 **in-app là kênh chính** (Web Push đợt sau). `thong_bao` theo người; đẩy tức thời qua **SSE** fan-out
  bằng **PostgreSQL LISTEN/NOTIFY** (ADR-005). Lọc **phạm vi nhìn thấy ở máy chủ trước khi đẩy**.
```go
type Notifier interface { Gui(ctx, nguoiDungID int64, tb ThongBao) error; DanhDauDoc(ctx, id int64) error }
type EventBus interface { Publish(ctx, kenh string, payload []byte) error; Subscribe(kenh string) (<-chan []byte, func()) }
```

### 5.3. `luoi` (DataGrid) — hợp đồng lọc/sắp xếp/phân trang phía máy chủ + Excel
```go
type GridRegistry interface {
    // Module khai báo bảng lưới: ánh xạ cột lưới→cột CSDL, toán tử cho phép (whitelist), objectType cho PDP.
    DangKyLuoi(ten string, def LuoiDef)
}
type GridQueryRunner interface {
    // Áp bộ lọc người dùng (whitelist, tham số hoá) TRƯỚC, AND DataScopeFilter SAU; phân trang; đếm tổng.
    ChayTruyVan(ctx, tenLuoi string, yc YeuCauLuoi) (KetQuaLuoi, error)
}
type ExcelPort interface {
    XuatExcel(ctx, tenLuoi string, yc YeuCauLuoi) (TepTam, error)     // >100k dòng → chạy nền qua TaskQueue
    NhapExcel(ctx, tenLuoi string, tep io.Reader, opt NhapOption) (KetQuaNhap, error) // validate theo LuoiDef + PERM.*.IMPORT_EXCEL
}
```
- **Nhập Excel** (REQ gắn nghiệp vụ, thao tác `IMPORT_EXCEL`): cổng dùng chung; từng module nghiệp vụ khai báo
  **sơ đồ cột + luật kiểm** và xử lý dòng hợp lệ; lõi lo đọc tệp, kiểm whitelist, báo lỗi theo dòng, kiểm
  `PERM.*.IMPORT_EXCEL` + phạm vi. **Xuất Excel** tôn trọng đúng `DataScopeFilter` như DataGrid (không rò dữ liệu
  ngoài phạm vi).

### 5.4. `platform.TaskQueue` — hàng đợi tác vụ nền (ADR-008)
- `hang_doi_tac_vu` trên bảng, `FOR UPDATE SKIP LOCKED`; tạo việc **cùng giao dịch** ghi nghiệp vụ; `tham_chieu`
  **chỉ chứa mã tham chiếu** (không OTP/URL ký/PII rõ — F-08); `giu_den` để worker gia hạn; thử lại theo tham số.
- **Kiểm lại quyền/trạng thái tại thời điểm chạy** (ví dụ hẹn giờ phát hành). Export lớn/nhập Excel chạy nền.
```go
type TaskQueue interface {
    DatViec(ctx, tx, loai string, thamChieu any, khoaChongTrung string, chayLuc time.Time) error
    // worker: LayViec/HoanTat/ThatBai — FOR UPDATE SKIP LOCKED
}
```

### 5.5. `tep` — File Storage Gateway (ADR-006)
- Tải lên theo phần tới 2 GB (`phien_tai_len`), **SHA-256 + quét mã độc trước khi ghi kho** (BR-14). Tải xuống/
  xem qua **URL ký hết hạn 15'**; mọi lượt ghi nhật ký. Rendition (`ban_chuyen_doi`) cho xem trực tuyến.
```go
type FileGateway interface {
    BatDauTaiLen(ctx, meta MetaTep) (phienID uuid.UUID, err error)
    GhiPhan(ctx, phienID uuid.UUID, soPhan int, data io.Reader) error
    HoanTat(ctx, phienID uuid.UUID) (tepID int64, err error)       // kiểm SHA-256 + xếp việc quét/chuyển đổi
    CapURLTai(ctx, tepID int64, scope phanquyen.ScopeRef) (url string, err error) // Authorize DOWNLOAD trước khi ký
}
```

### 5.6. `binhluan` — bình luận tức thời + ý kiến/thẩm định
- `binh_luan` tách khỏi tệp, gắn `phien_ban_id` (REQ-37); `pham_vi` ∈ {INTERNAL,GROUP,ALL} **kiểm ở máy chủ**
  (REQ-38); GROUP liệt kê người ở `binh_luan_nhom_nhin`. `@` qua `binh_luan_nhac`; ảnh hiện trường
  `binh_luan_dinh_kem`. Hiển thị tức thời qua SSE (§5.2) — **lọc phạm vi trước khi đẩy**.
- **Ý kiến kiểm tra / thẩm định** (`y_kien_kiem_tra`, UC-II-04): ý kiến chính thức gắn vòng trình (`the_hien_id`),
  `muc_do` ∈ {MUST_FIX,NOTE}, `ma_ket_qua` (VI.19); **chuyển từ bình luận** qua `tu_binh_luan_id` (II.6.12).
```go
type CommentService interface { Them; Sua; Xoa; TraLoi; DatPhamVi; Dong; ChuyenThanhYKien }
type ReviewService interface { ThemYKien; PhanHoi; DongMo; KetLuanKiemTra } // gắn nhiệm vụ quy trình
```
- PERM: COMMENT_* (II.6), REVIEW_* (II.4) — kiểm qua PDP; phạm vi comment là **nhìn thấy**, khác phạm vi dữ liệu
  RBAC.

### 5.7. `quytrinh` — máy quy trình động có phiên bản (ADR-014)
(Tóm tắt — chi tiết bảng ở SD-03 §5; SD-01 §7.)
```go
type WorkflowEngine interface {
    KhoiTao(ctx, tx, boHoSoID int64, quyTrinhMa string) (theHienID int64, err error) // GHIM id phiên bản ACTIVE
    XuLyNhiemVu(ctx, nhiemVuID int64, ketLuan KetLuan, ghiChu string) error          // PASS/RETURN → chuyển tiếp
    ThuHoi(ctx, theHienID int64) error
}
type WorkflowAdmin interface { TaoDinhNghia; ThemBuoc; ThemChuyenTiep; KichHoatPhienBan } // sửa luồng → phiên bản mới
```
- **Phân giải người tại runtime** từ `tochuc.OrgResolver` (ORG_POSITION/REL_TO_SUBMITTER/PROJECT_ORG); rỗng →
  `nguoi_du_phong`. Ghim phiên bản (`the_hien_quy_trinh.quy_trinh_id`) → hồ sơ đang chạy không đổi khi sửa luồng
  (REQ-62). **Độc lập nghiệp vụ** để phân hệ văn bản kế thừa định nghĩa luồng (YC).

---

## 6. ERD cụm lõi (nhất quán schema.sql)

```mermaid
erDiagram
  loai_cap_to_chuc ||--o{ don_vi_to_chuc : "loai_cap"
  don_vi_to_chuc ||--o{ don_vi_to_chuc : "cha"
  don_vi_to_chuc ||--o{ nguoi_dung_don_vi : ""
  chuc_danh ||--o{ nguoi_dung_don_vi : ""
  nguoi_dung ||--o{ nguoi_dung_don_vi : ""
  nguoi_dung ||--o{ nhom_thanh_vien : ""
  nhom_nguoi_dung ||--o{ nhom_thanh_vien : ""
  vai_tro ||--o{ vai_tro_quyen : ""
  quyen ||--o{ vai_tro_quyen : ""
  vai_tro ||--o{ gan_vai_tro : ""
  nguoi_dung ||--o{ gan_vai_tro : "USER"
  nhom_nguoi_dung ||--o{ gan_vai_tro : "GROUP"
  nguoi_dung ||--o{ phien_lam_viec : ""
  nguoi_dung ||--o{ ma_otp : ""
  nguoi_dung ||--o{ yeu_to_totp : "2FA"
  nguoi_dung ||--o{ khoa_passkey : "2FA"
  nguoi_dung ||--o{ ma_khoi_phuc_2yt : "2FA"
  dinh_nghia_quy_trinh ||--o{ buoc_quy_trinh : ""
  dinh_nghia_quy_trinh ||--o{ chuyen_tiep : ""
  chuc_danh ||--o{ buoc_quy_trinh : "phan_giai"
  don_vi_to_chuc ||--o{ buoc_quy_trinh : "phan_giai"
  nguoi_dung ||--o{ nhat_ky_thao_tac : ""
```
(ERD cụm nghiệp vụ hoso/tailieu/quy trình-thể-hiện ở SD-02 nghiệp vụ; bảng đã có trong schema.sql.)

---

## 7. Tự kiểm & bằng chứng

- **Mỗi module lõi** có **cổng công khai + repository + luồng chính**: §0 (bảng cổng), §1–5 (interface + sequence).
- **PDP phủ 4 điểm chèn**: §2.4 (API/DataGrid/tìm kiếm/tải tệp) với sơ đồ và chống lách.
- **Registry cho module tự khai báo**: §2.1 (`KhaiBaoQuyen`), §4.2 (`ModuleRegistry` 4 điểm mở rộng).
- **Kiểm thử trọng yếu**: §2.6 (ma trận PDP + union ORG + registry + chống injection), §3.3 (ASVS xác thực/phiên).
- **schema.sql** cập nhật đợt rà soát (thêm 2FA + anchor nhật ký) → chạy đạt như SD-03 §9 (**52 bảng, 6 trigger**,
  PostgreSQL 16; chạy lại trên 17 trước G theo REQ-N10). Thiết kế lõi khớp hoàn toàn bảng hiện có.

## 8. Câu hỏi mở / để lại

- **CH-S2-07** đơn cha vs ma trận tổ chức → ảnh hưởng hiện thực `OrgResolver.NhanhHieuLuc` (cổng không đổi).
- **CH-S2-08** đa pháp nhân: quy tắc dùng chung/riêng danh mục–vai trò–quy trình chéo pháp nhân **chờ chốt** mới
  ràng buộc hiển thị chéo pháp nhân trong PDP.
- **CH-S2-09** `du_an.don_vi_id` ↔ nút tổ chức cho kiểu phân giải `PROJECT_ORG`; và làm rõ `nhom_nguoi_dung` có
  trùng mục đích `don_vi_to_chuc` không.
- **Để lại SD-04 (OpenAPI):** đặc tả REST cho từng cổng (vai-tro, gan-vai-tro, quyen, to-chuc, phien, nhat-ky,
  grid, tep), **hợp đồng YeuCauLuoi/DataScopeFilter**, mã lỗi RFC 9457, whitelist cột/toán tử theo bảng lưới.
- **Để lại SD-05:** migration seed (vai trò/tham số/danh mục nền ~ V2 cũ), cấp 3 vai trò CSDL quyền tối thiểu
  (serve/worker/migration), triển khai/sao lưu, cấu hình `Makefile.local` (MIGRATE_TEST_CMD).
