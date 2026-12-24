# SD-03 — Thiết kế cơ sở dữ liệu — EDMS ĐỢT 1

- Mã tài liệu: SD-03 (bản dự thảo S2, staging)
- Chuẩn áp dụng: IEEE 1016 (mô tả thiết kế); ISO/IEC/IEEE 42010 (gắn với SD-01).
- Nền tảng: **PostgreSQL 17** (phát hành); thử nghiệm chạy trên 16, kiểm thử lại trên 17 trước G (ADR-004, REQ-N10).
- Script khởi tạo: [`csdl/schema.sql`](./csdl/schema.sql) — đã chạy đạt trên PostgreSQL (52 bảng, 6 trigger; kiểm chứng ở mục 9).
- Phạm vi: đợt 1 (50 nhóm chức năng). Kế thừa cấu trúc từ `backend/.../V1__khoi_tao.sql` + `V2__du_lieu_nen.sql`
  (bản Java cũ), bỏ phần riêng Java, đổi tên tiếng Việt không dấu, **bổ sung**: mô hình tổ chức, RBAC động
  (registry quyền + gán vai trò theo phạm vi), máy quy trình có phiên bản, bình luận/ý kiến, nhật ký băm móc
  xích, hàng đợi tác vụ.
- Trạng thái: DỰ THẢO, chờ thẩm định. Không tự thẩm định.

---

## 1. Nguyên tắc thiết kế

1. **Đặt tên:** bảng/cột tiếng Việt không dấu, `snake_case`; khoá chính `bigint generated always as identity`
   (trừ bảng phiên/khoá dùng `uuid`/`char(64)`). Thời điểm dùng `timestamptz`. Nhất quán phong cách V1/V2 cũ
   (hàm tiếng Việt như `f_chan_sua_xoa`).
2. **Tra cứu bỏ dấu DataGrid (REQ-15):** mỗi cột tên hiển thị quan trọng có cột sinh `*_kd`
   (`generated always as (f_khong_dau(ten)) stored`) + chỉ mục `gin_trgm_ops` để lọc/tra cứu không dấu, phía
   máy chủ (UC-GRID-01). Hàm `f_khong_dau` được đánh dấu `IMMUTABLE` nhờ gọi `unaccent('public.unaccent', …)`
   (dạng 2 tham số, chỉ rõ từ điển) nên dùng được trong cột sinh và chỉ mục biểu thức.
3. **Kế thừa theo cây bằng materialized path (`ltree`):** `don_vi_to_chuc.duong_dan` và `thu_muc.duong_dan`
   lưu đường dẫn tổ tiên; "thuộc nhánh của N" = đường dẫn có **tiền tố** là đường dẫn của N → lọc SCOPE.ORG /
   SCOPE.FOLDER bằng một điều kiện tiền tố, không đệ quy (BA-04 mục 1.3.1; UC-ORG-01). Chỉ mục GiST trên cột
   `ltree`.
4. **Không nhúng nghiệp vụ vào CSDL (ADR-002):** quy tắc phân giải quyền hai lớp, phân giải người thực hiện
   quy trình, tính băm móc xích — làm ở **tầng ứng dụng** (Go), không đặt trong hàm/trigger để tránh lộ mã khi
   khách hàng đọc được định nghĩa hàm. Trigger CSDL chỉ dùng cho bất biến kỹ thuật (append-only nhật ký).
5. **Tách tài khoản CSDL theo quyền tối thiểu (ADR-008 F-08):** `serve`, `worker`, `migration` dùng ba vai
   trò CSDL khác nhau; cấp ở bước triển khai (SD-05), không trong script lược đồ.
6. **Khoá ngoài hướng toàn vẹn, không xoá vật lý dữ liệu nghiệp vụ:** hồ sơ/thư mục/tài liệu dùng `deleted_at`
   (xoá mềm → thùng rác, REQ-29); nhật ký append-only tuyệt đối.

---

## 2. Bản đồ module ↔ bảng (truy vết SD-01)

| Module (SD-01) | Bảng chính | REQ / UC tiêu biểu |
|---|---|---|
| `tochuc` (org) | `loai_cap_to_chuc`, `don_vi_to_chuc`, `chuc_danh`, `nguoi_dung_don_vi` | REQ-51,59,63,64; UC-VI-07, UC-ORG-01 |
| `phanquyen` (RBAC) | `nguoi_dung`, `nhom_nguoi_dung`, `nhom_thanh_vien`, `quyen`, `vai_tro`, `vai_tro_quyen`, `gan_vai_tro`, `phien_lam_viec`, `ma_otp`, `yeu_to_totp`, `khoa_passkey`, `ma_khoi_phuc_2yt` (2FA) | REQ-04..13,60,61; UC-VII-01/03, UC-SEC-01, UC-VIII-01; ADR-009 F-03 |
| `danhmuc`/`platform` | `tham_so`, `danh_muc`, `ngay_le`, `mau_cau_truc`, `bo_dem_ma` | REQ-48,49,50,54; UC-VI-01..11, UC-VII-05 |
| `hoso`/`tailieu` | `du_an`, `vai_tro_du_an`, `thanh_vien_du_an`, `thu_muc`, `thu_muc_quyen`, `bo_ho_so`, `tep_luu_tru`, `phien_tai_len`, `tai_lieu`, `phien_ban_tai_lieu`, `ban_chuyen_doi` | REQ-13,16..29; UC-I-01..11 |
| `quytrinh` (workflow) | `dinh_nghia_quy_trinh`, `buoc_quy_trinh`, `chuyen_tiep`, `the_hien_quy_trinh`, `the_hien_tai_lieu`, `nhiem_vu`, `uy_quyen` | REQ-33,46,47,62; UC-II-01..03, UC-IV; ADR-014 |
| `binhluan` | `binh_luan`, `binh_luan_nhom_nhin`, `binh_luan_nhac`, `binh_luan_dinh_kem`, `y_kien_kiem_tra` | REQ-34..38; UC-II-04, UC-II-06 |
| `hoso` (phát hành) | `phat_hanh`, `phat_hanh_tai_lieu`, `phat_hanh_nguoi_nhan` | REQ-40..45; UC-III |
| `platform` (nền) | `thong_bao`, `nhat_ky_thao_tac`, `nhat_ky_truy_cap`, `neo_nhat_ky` (anchor/TSA), `hang_doi_tac_vu` | REQ-53,57,N06; UC-VII-04, UC-X-01; ADR-004 F-02 |

**52 bảng** tổng cộng. Mỗi module nền bắt buộc (tổ chức, phân quyền, quy trình) đều có bảng + điểm kiến trúc
tương ứng ở SD-01.

---

## 3. Mô hình tổ chức (nền cho SCOPE.ORG và quy trình động)

- `loai_cap_to_chuc` (OrgUnitType): loại cấp **tuỳ biến** (Tập đoàn/Tổng công ty/Phòng…), `thu_tu_cap`,
  `cho_lam_goc`. Admin định nghĩa, không sửa mã (REQ-51).
- `don_vi_to_chuc` (OrgUnit): `ma` duy nhất (BR-16), `cha_id`, `duong_dan ltree`, `la_phap_nhan` (đa pháp nhân —
  CH-S2-08). Ràng buộc `cha_id <> id` chống tự trỏ; **chống vòng sâu** (chọn cha là con cháu) kiểm ở tầng ứng
  dụng bằng so khớp tiền tố `duong_dan` (BR-16, UC-VI-07 A1/E2).
- `chuc_danh` (OrgPosition): danh mục chức danh + `loai_vi_tri` (TRUONG_DON_VI/TRUONG_PHONG/…) dùng cho quy trình
  động phân giải người theo vị trí.
- `nguoi_dung_don_vi` (UserOrgMembership): người dùng thuộc **một hay nhiều nút**, mỗi nút kèm chức danh; cột
  `la_chinh` + chỉ mục một phần `ux_ndv_chinh` bảo đảm **đúng một nút chính** mỗi người (BR-18, REQ-59).

**Di chuyển nút (REQ-63):** đổi `cha_id` → tầng ứng dụng cập nhật lại `duong_dan` của nút và **toàn bộ nhánh
con** (cập nhật tiền tố `ltree`) trong một giao dịch. **Ngừng/xoá nút:** chặn nếu còn `nguoi_dung_don_vi`, còn
`gan_vai_tro` scope ORG trỏ tới nút, hoặc còn bước quy trình `buoc_quy_trinh.don_vi_id` tham chiếu (BR-21).

---

## 4. RBAC động hai lớp (kiểm ở máy chủ)

- **Registry quyền (`quyen`, REQ-09):** mỗi module tự khai báo danh mục quyền (`ma` = `PERM.<phân hệ>.<thao
  tác>`, `module`, `mo_ta`) khi khởi động; quyền bị gỡ đánh `con_khai_bao=false` (UC-VII-03 E1), không xoá để
  giữ vai trò cũ không gãy FK.
- **Lớp 1 — quyền chức năng:** `vai_tro` → `vai_tro_quyen` → `quyen`. Admin tích/bỏ mã quyền trên giao diện
  (REQ-07), không sửa mã (BR-09).
- **Lớp 2 — phạm vi dữ liệu:** `gan_vai_tro` (RoleAssignment + DataScope). Một bản gán có `scope_type`
  (SYSTEM/ORG/PROJECT/FOLDER/DOCSET/DOC), `scope_id`, cờ `ke_thua` (includeDescendants, BR-17). Ràng buộc CHECK
  bảo đảm: SYSTEM không có `scope_id`, loại khác bắt buộc có; chủ thể là USER **hoặc** GROUP (REQ-08, REQ-60).
- **Phân giải hiệu lực (REQ-61, UC-SEC-01/UC-ORG-01):** máy chủ lấy mọi `gan_vai_tro` của người dùng (trực
  tiếp + qua nhóm), với scope ORG/FOLDER có `ke_thua` thì mở thành nhánh qua tiền tố `duong_dan`; tập hiệu lực =
  **union** các nhánh; điều kiện lọc áp **sau** bộ lọc người dùng của lưới (Lớp 1 AND Lớp 2). Phạm vi **không**
  nhận từ client (BR-06, BR-07, BR-19). Đợt 1 không mô hình hoá "deny" cấp dòng.

> Hiệu năng: chỉ mục `ix_gvt_nguoi`/`ix_gvt_nhom`/`ix_gvt_scope` và GiST trên `duong_dan` cho phép dựng tập nhánh
> ORG hiệu lực mà không đệ quy. Với 300 tài khoản/100 phiên đồng thời (REQ-N01), chi phí thấp; có thể cache tập
> nhánh hiệu lực theo phiên (Valkey — ADR-005) nếu đo thấy cần.

- **Yếu tố thứ hai (2FA — ADR-009 F-03, F-S2-01):** cờ chính sách `vai_tro.bat_buoc_2yt` (vai trò quản trị) +
  tham số `2yt.bat_buoc_*` (đăng nhập Internet). Bí mật TOTP lưu `yeu_to_totp.bi_mat_ma_hoa` dạng **mã hoá bằng
  KEK ngoài CSDL** (không lưu rõ); passkey `khoa_passkey` chỉ khoá công khai; mã khôi phục `ma_khoi_phuc_2yt`
  dùng-một-lần (`da_dung_luc`). Cho phép nhiều yếu tố/người dùng. OTP đối tác `ma_otp` bổ sung `da_dung_luc`
  (một lần) + `ngu_canh_phien` (gắn thách thức đăng nhập) — F-S2-02.

---

## 5. Máy quy trình tự xây có phiên bản (ADR-014)

- `dinh_nghia_quy_trinh` mang `(ma, phien_ban)` **duy nhất**; chỉ một phiên bản `ACTIVE` mỗi mã (chỉ mục một
  phần `ux_qt_active`). **Sửa luồng → tạo phiên bản mới**, chỉ áp cho hồ sơ mới.
- `buoc_quy_trinh`: gắn `quyen_ma` (PERM yêu cầu để xử lý) và **quy tắc phân giải người** `kieu_phan_giai`:
  - `ROLE` → `vai_tro_du_an_id`; `USER` → `nguoi_dung_id` (gán cứng, hạn chế);
  - `ORG_POSITION` → `chuc_danh_id` + `don_vi_id` (ví dụ "Trưởng phòng Kỹ thuật của đơn vị X");
  - `REL_TO_SUBMITTER` → `chuc_danh_id` (ví dụ "trưởng đơn vị của người trình" — đi lên cây từ nút chính của
    người trình);
  - `PROJECT_ORG` → `chuc_danh_id` tại nút tổ chức gắn dự án (`du_an.don_vi_id`, phụ thuộc CH-S2-09).
  - `nguoi_du_phong_id`: người dự phòng khi phân giải rỗng (UC-ORG-01 E1) — không để bước treo.
- `chuyen_tiep`: `(tu_buoc, den_buoc, ket_qua ∈ PASS/RETURN, dieu_kien jsonb)` — PASS đi tiếp, RETURN về người
  lập (BR-05).
- **Hồ sơ đang chạy khi sửa luồng (ADR-014, REQ-62):** `the_hien_quy_trinh.quy_trinh_id` **ghim đúng id phiên
  bản** lúc khởi tạo. Hồ sơ đang chạy tiếp tục theo phiên bản ghim; hồ sơ trình mới dùng phiên bản `ACTIVE` hiện
  hành. Người thực hiện phân giải tại **runtime** từ mô hình tổ chức → đổi nhân sự/tổ chức không phải sửa luồng.
- `nhiem_vu` (Việc của tôi): `nguoi_xu_ly_id` (sau uỷ quyền) + `nguoi_goc_id`; chỉ mục `ix_nv_nguoi` cho UC-II-02.

---

## 6. Bình luận và ý kiến (tách khỏi tệp, gắn phiên bản)

- `binh_luan` (UC-II-06): tách khỏi tệp gốc, gắn `phien_ban_id` (REQ-37); `pham_vi` (INTERNAL/GROUP/ALL) kiểm ở
  máy chủ (REQ-38); phạm vi GROUP liệt kê người ở `binh_luan_nhom_nhin`. SSE + LISTEN/NOTIFY cho hiển thị tức
  thời (ADR-005) — là cơ chế đẩy, không phải bảng. `binh_luan_nhac` (@), `binh_luan_dinh_kem` (ảnh hiện trường).
- `y_kien_kiem_tra` (UC-II-04, "thẩm định"): ý kiến chính thức gắn vòng trình (`the_hien_id`), `muc_do`
  (MUST_FIX/NOTE), `ma_ket_qua` (VI.19); có thể **chuyển từ bình luận** qua `tu_binh_luan_id` (II.6.12, REQ-34).

---

## 7. Nhật ký băm móc xích và hàng đợi

- **Nhật ký (ADR-004 F-02, REQ-53, BR-10):** `nhat_ky_thao_tac`/`nhat_ky_truy_cap` append-only — **CẢ HAI** bảng
  có trigger `f_chan_sua_xoa` chặn **UPDATE/DELETE và TRUNCATE** (bổ sung chặn TRUNCATE cho `nhat_ky_truy_cap`,
  khắc phục MJ-01/F-S2-03). Mỗi bản ghi có `gia_tri_truoc`/`gia_tri_sau` (jsonb) và cột **móc xích**:
  `bam = hash(nội dung ⊕ bam_truoc)`. Giá trị băm **do tầng ứng dụng tính** rồi ghi (ADR-002 — không đặt thuật
  toán băm nghiệp vụ trong CSDL). Phát hiện sửa lịch sử bằng cách tính lại chuỗi băm.
- **Neo/anchor (F-S2-05):** `neo_nhat_ky` (cũng append-only, 2 trigger) lưu băm gốc của khoảng bản ghi + token
  dấu thời gian TSA / bằng chứng neo ra kho ngoài, để `AuditVerifier` đối chiếu **độc lập với quản trị viên
  khách hàng** (root CSDL tính lại được chuỗi nội bộ nhưng không tạo lại được anchor/chữ ký ngoài).
- **Hàng đợi (ADR-008, REQ-57/N06):** `hang_doi_tac_vu` lấy việc bằng `FOR UPDATE SKIP LOCKED`; `khoa_chong_trung`
  unique chống tạo trùng; `tham_chieu` jsonb **chỉ chứa mã tham chiếu** (không OTP/URL ký/PII rõ — F-08);
  `giu_den` để worker gia hạn, máy chết thì việc tự trả hàng đợi; `so_lan_thu`/`chay_luc` cho thử lại theo tham
  số. Chỉ mục một phần `ix_hdtv_lay_viec` theo `(loai, trang_thai, chay_luc)`.

---

## 8. Chỉ mục phục vụ DataGrid (UC-GRID-01)

- **Lọc/sắp xếp phía máy chủ:** chỉ mục trên khoá ngoài + cột trạng thái (`ix_bhs_duan(du_an_id, trang_thai)`,
  `ix_nv_nguoi(nguoi_xu_ly_id, trang_thai)`, `ix_tb_nguoi`…).
- **Tra cứu bỏ dấu:** GIN `gin_trgm_ops` trên các cột `*_kd` (`du_an`, `bo_ho_so`, `tai_lieu`, `don_vi_to_chuc`,
  `nguoi_dung.ho_ten_kd`, `danh_muc`).
- **Danh sách trắng cột/toán tử:** ánh xạ cột lưới → cột CSDL + toán tử cho phép khai báo ở tầng ứng dụng (DEV-01
  §lọc DataGrid), không phải trong lược đồ. Lọc tham số hoá, không ghép chuỗi SQL (UC-SEC-01 E1, REQ-11).

---

## 9. Bằng chứng tự kiểm

- `schema.sql` **chạy đạt** trên PostgreSQL (initdb → createdb → `psql -v ON_ERROR_STOP=1 -f schema.sql`):
  **52 bảng**, **6 trigger**; extension `ltree`/`unaccent`/`pg_trgm` tạo được; cột sinh `*_kd` + chỉ mục GIN hợp
  lệ. **6 trigger** = 2 bảng nhật ký (`nhat_ky_thao_tac`, `nhat_ky_truy_cap`) × (UPDATE/DELETE + TRUNCATE) + bảng
  anchor `neo_nhat_ky` × (UPDATE/DELETE + TRUNCATE). Thử `TRUNCATE` **cả hai** bảng nhật ký **và** `neo_nhat_ky`
  → đều bị chặn ("Ban ghi chi duoc ghi them…"); thử `INSERT` rồi `UPDATE`/`DELETE` → bị chặn. (Môi trường kiểm:
  PostgreSQL 16; **chạy lại trên 17 trước G** theo REQ-N10.)
- Mọi module nền (tổ chức/phân quyền/quy trình) có bảng (mục 2) và điểm kiến trúc (SD-01).
- Truy vết REQ chính ghi trong chú thích từng khối của `schema.sql` và cột REQ ở mục 2.

## 10. Câu hỏi mở / giả định

- **CH-S2-07** (nối CH-S1-07): đợt 1 mô hình **đơn cha** cho cây tổ chức (`ltree` một đường dẫn). Nếu cần một
  nút nhiều cha (ma trận) → đổi sang bảng cạnh (closure table), ảnh hưởng lọc kế thừa.
- **CH-S2-08** (đa pháp nhân): cột `la_phap_nhan` đã có; quy tắc dùng chung/riêng danh mục–quy trình–vai trò
  **chờ chốt** mới ràng buộc được hiển thị chéo pháp nhân.
- **CH-S2-09**: quan hệ `du_an.don_vi_id` ↔ nút tổ chức để phân giải "phòng kỹ thuật của dự án" (kieu
  `PROJECT_ORG`) **chờ chốt**; cũng cần làm rõ `nhom_nguoi_dung` (VII.2) có trùng mục đích `don_vi_to_chuc`
  không.
- **Giả định:** mức quyền thư mục (`thu_muc_quyen.muc_quyen`) dùng thang NONE/VIEW/COMMENT/EDIT/MANAGE theo V1
  cũ; danh mục vai trò dự án (`vai_tro_du_an`) do VII.8 cấu hình (UC-VII-06), không gán cứng trong lược đồ.
- **Để lại cho SD-02/04/05:** dữ liệu nền (seed vai trò/tham số/danh mục — tương đương V2 cũ) đặt ở migration
  `V2` khi lập SD-05; chi tiết API lọc và ánh xạ cột ở SD-04; sơ đồ ERD chi tiết từng cụm ở SD-02.
