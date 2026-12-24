# S2 — Biên bản xem xét độc lập bộ THIẾT KẾ HỆ THỐNG (dự thảo, đợt 1)

- **Đối tượng:** S2 — SD-01 (SAD), SD-02 (lõi + nghiệp vụ), SD-03 (CSDL) + `csdl/schema.sql` + `csdl/V2__du_lieu_nen.sql`,
  SD-04 (tích hợp) + `api/openapi.yaml`, SD-05 (hạ tầng/vận hành), DEV-01, ADR-001..014, `Makefile.local`.
- **Chuẩn đối chiếu:** C4/arc42, ISO/IEC/IEEE 42010, IEEE 1016, OpenAPI 3.1, RFC 9457, ISO/IEC/IEEE 29148 (truy vết), ISO/IEC 25010, OWASP ASVS.
- **Đầu vào:** S1 (BA-01..04, `BA-04-quyen.csv`, `traceability.md`) đã ĐẠT; `YC-bo-sung-khach-hang.md`; định hướng Ban KHDN (quy trình **tự xây trên Go**, PostgreSQL, mô hình tổ chức cấu hình được).
- **Phương pháp:** đọc toàn văn; kiểm tự động cú pháp/độ phủ (xem Bằng chứng); đối chiếu chéo SD-01↔SD-02↔SD-03(schema)↔SD-04(openapi)↔SD-05 và với BA-04/traceability.
- **Người xem xét:** doc-reviewer. **Trạng thái:** độc lập, không tham gia soạn.

> **Lưu ý công cụ:** môi trường **không có** CLI `./sdlc` và **không có máy chủ PostgreSQL** (`initdb`/`pg_ctl` vắng; chỉ có `psql` client). Vì vậy claim "schema.sql chạy đạt" **không tự chạy lại được** ở đây; đã kiểm **tĩnh** thay thế (đếm bảng/trigger, rà cú pháp DDL, đối chiếu tên bảng/cột). OpenAPI đã kiểm bằng `yaml.safe_load` + rà `$ref`/`x-perm`.

---

## 1. Kết luận tổng

Bộ S2 có **chất lượng cao và nhất quán tốt** trên trục kiến trúc → chi tiết → CSDL → API → hạ tầng. Phủ **đầy đủ** các yêu cầu bắt buộc của khách hàng: tách **Platform/lõi ↔ module nghiệp vụ** (SD-01 §5.4), **RBAC hai lớp + PermissionRegistry tự khai báo + PDP 4 điểm chèn** kiểm ở máy chủ (SD-02 lõi §2), **mô hình tổ chức cấu hình được bằng `ltree`** + **quy trình động phân giải theo tổ chức** (ADR-014 tự xây Go — đúng hướng đã chọn), **Clean Architecture + Repository + DI** (DEV-01), **PostgreSQL** (ADR-004). Truy vết đầy đủ: **0** mã PERM trong OpenAPI nằm ngoài BA-04; **273** mã PERM khớp seed; mọi dòng HS-02 có cột Thiết kế.

Tuy nhiên còn **01 Major mở** (bằng chứng tự kiểm sai về một kiểm soát toàn vẹn nhật ký, kèm thiếu bảo vệ TRUNCATE cho `nhat_ky_truy_cap`) và một số Minor về nhất quán PERM/hợp đồng API. Theo quy tắc "ĐẠT chỉ khi 0 Major mở" → **kết quả: FAIL** (sửa nhanh, chủ yếu một dòng DDL + đính chính số liệu). Về DoR: **phần lõi + các luồng nghiệp vụ chính (hồ sơ/trình–duyệt/phát hành/bình luận–thẩm định) đã đủ chi tiết để vào S3**; một số luồng phụ còn để lại SD-05/đợt sau (xem §5).

---

## 2. Phát hiện mức CRITICAL

Không có.

---

## 3. Phát hiện mức MAJOR

### MJ-01 — Bằng chứng tự kiểm sai về toàn vẹn nhật ký; `nhat_ky_truy_cap` không chặn TRUNCATE
- **Vị trí:** `csdl/schema.sql` dòng 649–667 (chỉ **3** `create trigger`: `tg_nktt_chan_sua`, `tg_nktt_chan_truncate`, `tg_nktc_chan_sua`); SD-03 §6 & §9 ("48 bảng, **4 trigger**"); SD-05 §7 ("48 bảng, **4 trigger**"); SD-02-lõi §7 ("**4 trigger**").
- **Vấn đề:** Nhiều tài liệu khẳng định **"4 trigger"** và append-only cho **cả hai** bảng nhật ký, nhưng schema thực tế chỉ có **3 trigger**. `nhat_ky_thao_tac` được chặn UPDATE/DELETE **và** TRUNCATE; còn `nhat_ky_truy_cap` **chỉ** chặn UPDATE/DELETE, **thiếu trigger chặn TRUNCATE**. Đây là kiểm soát toàn vẹn nhật ký (REQ-53, BR-10, ADR-004 F-02) mà thiết kế tự nhận là có — bằng chứng tự kiểm ("thử INSERT rồi UPDATE… bị chặn") chỉ thử trên `nhat_ky_thao_tac`, không thử `nhat_ky_truy_cap`.
- **Mức:** Major — kiểm soát bảo mật/tuân thủ được nêu nhưng không khớp hiện thực, và bằng chứng tự chứng nhận không chính xác (trọng tâm xem xét theo IEEE 1028).
- **Giảm nhẹ hiện có:** vai trò CSDL quyền tối thiểu (SD-05 §6: `serve`/`worker` không có DDL/TRUNCATE) + băm móc xích + neo (anchor) (SD-05 §4.3) vẫn phát hiện/chặn ở lớp khác → không phải lỗ hổng khai thác trực tiếp, nhưng vẫn là sai lệch thiết kế↔tài liệu cần đóng trước S3.
- **Khuyến nghị:** Thêm `create trigger tg_nktc_chan_truncate before truncate on nhat_ky_truy_cap for each statement execute function f_chan_sua_xoa();` (thành đúng 4 trigger), và đính chính các con số/khẳng định "4 trigger"/append-only cho khớp; bổ sung ca kiểm thử TRUNCATE cho **cả hai** bảng nhật ký.

---

## 4. Phát hiện mức MINOR

### MN-01 — Lệch mã PERM cho "Huỷ bộ hồ sơ nháp" (I.5.06)
- **Vị trí:** `traceability.md` dòng 45 (I.5.06 → `PERM.I.5.DISCARD`) vs `api/openapi.yaml` dòng 985–990 (`DELETE /bo-ho-so/{id}` → `x-perm: PERM.I.5.DELETE`). Cả hai mã đều tồn tại trong BA-04.
- **Vấn đề:** cùng một thao tác nghiệp vụ gắn hai mã PERM khác nhau giữa truy vết và hợp đồng API → enforcement có thể kiểm sai quyền (người có DISCARD nhưng không có DELETE không huỷ nháp được, hoặc ngược lại).
- **Khuyến nghị:** chốt một mã (đề xuất dùng `PERM.I.5.DISCARD` cho huỷ nháp, giữ `PERM.I.5.DELETE` cho xoá thực thể/khác), đồng bộ OpenAPI ↔ trace trước S3.

### MN-02 — "Trình lại" (RESUBMIT, II.1.03) có quyền/cổng nhưng thiếu endpoint OpenAPI
- **Vị trí:** `BA-04-quyen.csv` có `PERM.II.1.RESUBMIT`; SD-02-nghiệp-vụ §2.2 có cổng `SubmissionService.TrinhLai`; nhưng `openapi.yaml` chỉ có `POST /bo-ho-so/{id}/trinh` (`x-perm: PERM.II.1.SUBMIT`), **không** có đường dẫn trình-lại riêng.
- **Vấn đề:** thao tác và quyền RESUBMIT không có hợp đồng API tường minh; nếu dùng chung `/trinh` thì mã PERM thực thi mơ hồ (SUBMIT vs RESUBMIT).
- **Khuyến nghị:** bổ sung endpoint trình-lại (hoặc ghi rõ `/trinh` xử lý cả trình-lại và điều kiện áp RESUBMIT), đồng bộ x-perm.

### MN-03 — Phân giải `PROJECT_ORG` phụ thuộc câu hỏi mở chưa chốt (CH-S2-09)
- **Vị trí:** SD-02-lõi §8, SD-02-nghiệp-vụ §8, SD-03 §10, SD-04 §7 — quan hệ `du_an.don_vi_id` ↔ nút tổ chức cho kiểu phân giải `PROJECT_ORG` **còn mở**.
- **Vấn đề:** kiểu phân giải `PROJECT_ORG` của máy quy trình động và bộ lọc ORG của lưới `du-an` chưa thể hiện thực đầy đủ cho đến khi chốt. Đã được ghi nhận là câu hỏi mở (đúng), không treo các kiểu phân giải khác (ORG_POSITION/REL_TO_SUBMITTER vẫn chạy).
- **Khuyến nghị:** đóng CH-S2-09 với BA trước khi lập trình `PROJECT_ORG`; các kiểu còn lại DoR-ready.

### MN-04 — Một số luồng nghiệp vụ phụ chưa có hợp đồng API (để lại SD-05/đợt sau)
- **Vị trí:** truy vết ánh xạ sang "SD-05" cho: uỷ quyền/điều phối II.5 (`uy_quyen`), sổ phát hành/in phiếu III.4, thùng rác I.10, danh mục dùng chung VI.* (CRUD + Excel), hồ sơ cá nhân/thông báo VIII.2. Bảng CSDL đã có nhưng `openapi.yaml` chưa đặc tả các endpoint này.
- **Vấn đề:** DoR đầy đủ cho lõi + luồng chính, nhưng các luồng phụ trên chỉ có mô hình dữ liệu, chưa có hợp đồng REST → cần bổ sung khi mở các màn hình tương ứng.
- **Khuyến nghị:** bổ sung các path còn thiếu theo khuôn `.../tra-cuu` + CRUD + Excel đã chuẩn hoá (SD-04 §2) trước khi vào S3 cho từng nhóm; không chặn S3 phần lõi/nghiệp vụ chính.

### MN-05 — Bằng chứng CSDL chạy trên PostgreSQL 16, mục tiêu 17 (residual, đã ghi)
- **Vị trí:** SD-03 §9, SD-05 §7, header `schema.sql`.
- **Vấn đề/khuyến nghị:** đã ghi nhận rõ "chạy lại trên 17 trước G" (REQ-N10). Theo dõi như residual, không chặn; đưa vào kiểm thử tích hợp S4.

---

## 5. Đánh giá DoR (sẵn sàng lập trình S3)

| Khối | DoR | Ghi chú |
|---|---|---|
| Lõi `phanquyen` (RBAC 2 lớp, PermissionRegistry, PDP 4 điểm chèn) | **Đủ** | Cổng Go + thuật toán Authorize/BuildDataScopeFilter + whitelist 13 lưới + chống lách rõ; kiểm thử trọng yếu nêu (SD-02 lõi §2.6) |
| Lõi `tochuc` (ltree, loại cấp tuỳ biến, OrgResolver) | **Đủ** | Cổng/repo/di chuyển nhánh/ngừng-xoá nút (BR-21) rõ; chỉ `PROJECT_ORG` chờ CH-S2-09 (MN-03) |
| Lõi `quytrinh` (máy tự xây Go, ghim phiên bản) | **Đủ** | Khớp hướng đã chọn; xử lý hồ sơ đang chạy khi sửa luồng (ghim `the_hien_quy_trinh.quy_trinh_id`) — giải đúng yêu cầu |
| Lõi `taikhoan`/phiên/OTP, `tep`, `luoi`/Excel, `nhatky`, `thongbao`, `platform` | **Đủ** | Cổng + luồng + bảng nhất quán; chú ý MJ-01 (nhật ký truy cập) |
| Nghiệp vụ `hoso`/`tailieu` | **Đủ** | Máy trạng thái bộ hồ sơ, ACL thư mục, Excel adapter, DataScope đăng ký loại đối tượng |
| Nghiệp vụ trình–duyệt–phát hành, bình luận/thẩm định | **Đủ** | Máy trạng thái phê duyệt (ANY/ALL, PASS/PASS_NOTE/RETURN) và phát hành (đóng dấu, SUPERSEDED, MUST_FIX chặn phát hành) đầy đủ; lọc phạm vi nhìn thấy SSE ở máy chủ |
| Luồng phụ II.5 / III.4 / I.10 / VI.* / VIII.2 | **Một phần** | Bảng đủ, API để lại (MN-04) |

**Kết luận DoR:** phần **lõi + nghiệp vụ chính** đủ điều kiện mở S3 ngay sau khi đóng MJ-01 và MN-01/MN-02; các luồng phụ bổ sung hợp đồng API theo khuôn sẵn có.

---

## 6. Điểm làm tốt

- **Nhất quán hiếm có giữa các tầng:** 48 bảng (đếm khớp), tên bảng/cột dùng lại đồng nhất SD-02↔SD-03↔SD-04; OpenAPI **3.1 hợp lệ**, **99 path / 118 thao tác, 100% có `x-perm`, 0 `$ref` gãy**; **0** mã PERM ngoài BA-04; **273** PERM = seed.
- **Ranh giới Platform rất rõ:** quy tắc phụ thuộc một chiều lõi↛nghiệp vụ, kiểm được bằng `go-arch-lint` (DEV-01 §7; SD-01 §5.4d cấm cạnh cụ thể) + 4 điểm mở rộng `ModuleRegistry` (Open/Closed) → đúng mục tiêu "nền tảng dùng lại cho phân hệ văn bản".
- **Chống lách DataGrid/tìm kiếm/tải tệp đúng yêu cầu F-15:** whitelist cột/toán tử + tham số hoá + **AND DataScopeFilter SAU bộ lọc người dùng**, suy phạm vi từ phiên (BR-06/07/19), áp đồng nhất cả Export Excel.
- **ADR-014 vững:** đánh giá PA1/PA2/PA3 có trọng số, chốt tự xây Go (0 bản quyền, hợp đóng gói che mã), mở đường BPMN 2.0; giải quyết "hồ sơ đang chạy khi sửa luồng" bằng ghim phiên bản + phân giải người runtime.
- **Trung thực về residual:** nêu rõ RTO 8h không khả thi khi mất toàn kho (SD-05 §4.2), 507 KB gzip vượt ngân sách, `InvalidPart` multipart, PostgreSQL 16→17, và danh sách điểm cần hạ tầng/khách hàng chốt (CFG-*).

---

## 7. Bằng chứng kiểm tự động

- `grep -c '^create table' schema.sql` = **48**; `grep -c 'create trigger'` = **3** (tài liệu nói 4 → MJ-01).
- `python3 yaml.safe_load(openapi.yaml)`: openapi **3.1.0**; **99** path; **118** operation; **0** op thiếu `x-perm`; **0** `$ref` chưa phân giải.
- `comm` mã PERM: tập PERM trong OpenAPI ⊆ PERM trong `BA-04-quyen.csv` (**0** thiếu). `grep -oE 'PERM\.' | sort -u` CSV = **273**; khớp seed `quyen=273` (SD-05 §7).
- Không chạy lại được `schema.sql`/`V2` (thiếu máy chủ PostgreSQL trong môi trường xem xét) → kiểm tĩnh.

---

```sdlc-review
target: S2
result: FAIL
critical_open: 0
major_open: 1
minor_open: 5
reviewer: doc-reviewer
```
