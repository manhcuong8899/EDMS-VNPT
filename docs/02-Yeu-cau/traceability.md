# Ma trận truy vết — EDMS ĐỢT 1 (staging S1)

Ánh xạ: mã chức năng HS-02 (đợt 1) → mã quyền BA-04 (PERM.*) → Use Case (BA-02) → REQ (BA-02).
Phạm vi: 50 nhóm chức năng đợt 1 (PM-01 mục 2.4), 275 dòng chức năng HS-02.
Mỗi dòng HS-02 có ≥ 1 mã quyền và ≥ 1 Use Case. Cột Use Case/SRS đã điền ở BA-02 (S1); dòng "Tra cứu danh sách" thêm UC-GRID-01 (lưới), mọi đường ra dữ liệu áp UC-SEC-01 (kiểm tra quyền máy chủ), các dòng liên quan phạm vi/quy trình theo tổ chức áp UC-ORG-01 (phân giải theo mô hình tổ chức). Tệp này do BA sở hữu.

> **Mô hình tổ chức cấu hình được (YC mục 7, bật đợt 1):** nhóm VI.14 là nền cho `SCOPE.ORG` (kế thừa theo cây) và quy trình động (cử người theo vị trí/quan hệ tổ chức). REQ mới: REQ-59 (chức danh/membership), REQ-60 (gán vai trò theo nút + kế thừa), REQ-61 (phân giải union, kiểm máy chủ), REQ-62 (quy trình động theo tổ chức), REQ-63 (di chuyển/ngừng-xoá nút), REQ-64 (import/export cây). UC mới: UC-ORG-01; UC-VI-07 nâng chi tiết.

> **Ghi chú đợt triển khai:** phần lớn dòng thuộc đợt 1. Một số dòng được **cấp mã quyền sẵn** ở đợt 1 nhưng **nghiệm thu ở đợt tương ứng** — đánh dấu ở cột SRS/REQ:
> - **Đợt 2** (tích hợp AD): VIII.1.01 (đăng nhập bằng tài khoản AD), VII.1.04 (thêm tài khoản từ AD).
> - **Đợt 3** (bản vẽ 3D/CAD, BCF): I.7.04, I.8.04, I.8.05, I.8.06, II.4.02, II.6.03, II.6.15.
> Các dòng này cấp mã quyền sẵn để phân quyền nhất quán; chức năng và tiêu chí nghiệm thu chốt ở đợt ghi kèm.

> **Security Middleware Platform (NGANG — UC-SEC-01, ADR-015):** chuỗi phòng thủ 10 lớp dùng chung cho mọi
> module. **Mã nguồn chính:** `src/platform/secmw/` (`secmw.go` lắp chuỗi `LapChuoi`; `headers.go` Security
> Headers; `limits.go` Request Size/Timeout; `ratelimit.go` + interface `BoGioiHan` Rate Limiting; `ip.go`
> lấy IP an toàn theo `SoProxyTinCay`; `validate.go` `DocVaXacThuc[T]` Input Validation + chống Mass
> Assignment; `response.go` Response Control + masking; `authz.go` helper `BuocQuyen`). Lắp tại
> `src/bootstrap/app.go`; cấu hình `src/platform/config/config.go`. Lớp 5 Authentication/CSRF:
> `src/modules/taikhoan/taikhoan/middleware.go`. SQLi/Fuzz: `src/shared/grid/` (+ `fuzz_test.go`). Công cụ
> ATTT: `make security`, `.golangci.yml`. Kiểm thử: `src/platform/secmw/*_test.go`,
> `src/tests/integration/security_it_test.go` (`TestSecMWChuoiNenTang`).

> **File Storage Gateway (module `tep`, đợt 1 — REQ-21, SD-04 §3.2, ATTT-01):** cổng lưu trữ đối tượng tới
> SeaweedFS + bảo mật File Upload/Path Traversal/SSRF. **Mã nguồn chính:** `src/modules/tep/` — `internal/domain/`
> (`magic.go` nhận loại tệp thật bằng **magic bytes** đối chiếu danh sách trắng VI.15; `khoa.go` sinh/làm sạch
> **khoá đối tượng chống path-traversal** từ uuid máy chủ; `ssrf.go` chặn IP nội bộ/metadata),
> `internal/application/` (`gateway.go` phiên tải lên theo phần + SHA-256 + móc quét ClamAV; `ports.go`),
> `internal/infrastructure/` (`store_local.go` kho cục bộ/test, `store_seaweed.go` adapter filer + timeout/retry,
> `repo.go`, `thamso.go`), `internal/presentation/handler.go`, `tep/module.go`. Endpoint:
> `/tai-len`, `/tai-len/{phienId}/phan/{so}`, `/tai-len/{phienId}/hoan-tat`. Bảng: `tep_luu_tru`, `phien_tai_len`.
> Kiểm thử: `tep/internal/domain/domain_test.go`, `tep/internal/application/gateway_test.go`.

> **Hồ sơ/Tài liệu (module `hoso`, đợt 1 — I.1/I.3/I.5/I.6/I.7):** dự án/thư mục(ltree)/bộ hồ sơ/tài liệu+phiên
> bản, lưới DataGrid áp **DataScopeFilter DOC/FOLDER/PROJECT**, tải xuống **kiểm quyền máy chủ theo tài liệu** +
> URL ký. **Mã nguồn chính:** `src/modules/hoso/` — `internal/domain/types.go`, `internal/application/`
> (`service.go`, `ports.go`), `internal/infrastructure/` (`repo_duan.go`, `repo_thumuc.go`, `repo_bohoso.go`,
> `repo_tailieu.go`, `helpers.go`), `internal/presentation/` (`handler.go`, `taixuong.go` URL ký + stream,
> `grids.go`, `dto.go`, `helper.go`), `hoso/module.go`. Builder phạm vi DOC/FOLDER/PROJECT:
> `src/modules/phanquyen/internal/application/pdp.go` (`filterPROJECT/filterFOLDER/filterDOC` + port
> `PhanGiaiThuMuc`). Lắp tại `src/bootstrap/app.go`. Kiểm thử:
> `src/modules/phanquyen/internal/application/pdp_datascope_test.go`,
> `src/tests/integration/hoso_it_test.go` (`TestHoSoLuongChinhVaDataScope`).

> **Slice nghiệp vụ đợt 1 — Quy trình động + Phát hành + Bình luận + Thông báo (UC-II/III, UC-ORG-01,
> ADR-014/ADR-005):** máy quy trình tự xây có phiên bản + ghim phiên bản lúc trình + phân giải người
> thực hiện động (ROLE/USER/ORG_POSITION/REL_TO_SUBMITTER/PROJECT_ORG) + tách bạch người thực hiện/phê
> duyệt; phát hành khoá sửa + số phiếu + Revision; bình luận trực tiếp gắn phiên bản + SSE một chiều đã
> lọc phạm vi nhìn thấy ở máy chủ; hộp thông báo + SSE per-user. **Mã nguồn chính:**
> `src/modules/quytrinh/` (`internal/domain/types.go` máy trạng thái thuần; `internal/application/`
> `service.go`+`ports.go` phân giải động/ghim phiên bản; `internal/infrastructure/repo.go` giao dịch máy
> trạng thái; `internal/presentation/` `handler.go`,`grids.go`,`helper.go`; `quytrinh/module.go` nhóm
> II.1/II.2/II.3/II.5 + IV.1/IV.2/IV.3),
> `src/modules/phathanh/` (`internal/domain/types.go`, `internal/application/service.go`,
> `internal/infrastructure/repo.go` khoá sửa + SUPERSEDED, `internal/presentation/`
> `handler.go`,`grids.go`, `phathanh/module.go` nhóm III.*),
> `src/modules/binhluan/` (`internal/domain/types.go` quy tắc `NhinThayDuoc` lọc phạm vi,
> `internal/application/` `service.go`+`ports.go` fan-out SSE theo kênh ALL/INTERNAL/per-user,
> `internal/infrastructure/repo.go` lọc phạm vi tại máy chủ, `internal/presentation/handler.go`,
> `binhluan/module.go` nhóm II.4 + II.6),
> `src/modules/thongbao/` (`internal/application/service.go`, `internal/infrastructure/repo.go`,
> `internal/presentation/handler.go`, `thongbao/module.go`), khung SSE `src/platform/sse/`
> (`sse.go` hub + `DangKyNhieu`, `serve.go` `PhucVu`+`KiemOrigin`). Lắp tại `src/bootstrap/app.go`.
> Kiểm thử: `src/modules/quytrinh/internal/{domain,application}/*_test.go` (5 kiểu phân giải, ghim phiên
> bản, tách bạch, chuyển bước hợp lệ/không hợp lệ), `src/modules/binhluan/internal/{domain,application}/*_test.go`
> (lọc phạm vi + fan-out SSE), `src/platform/sse/sse_test.go`,
> `src/tests/integration/nghiepvu_it_test.go` (`TestLuongNghiepVuDayDu`: cấu hình quy trình → trình →
> đúng người/sai người 403 → phát hành khoá sửa → bình luận phát SSE nhận được → thiếu quyền xem chặn
> bình luận/SSE).

> **Giao diện Quản trị đợt 1 (FE-2 — React/AntD 6/AG Grid 37, UC-GRID-01 + UC-VII-01/03, UC-VI-07/UC-ORG-01):**
> màn hình quản trị + lưới dùng chung. **Mã nguồn FE chính** (dưới `web/src/`): lưới server-side
> `components/grid/` (`LuoiServer.tsx` lọc/sắp theo cột + phân trang + xuất Excel + biến thể di động;
> `anhXa.ts` ánh xạ filterModel/sortModel AG Grid → hợp đồng `YeuCauLuoi` whitelist backend;
> `dangKyAgGrid.ts` đăng ký module + theme + locale vi); lớp gọi API `api/admin.ts`+`api/adminTypes.ts`,
> đường dẫn `api/endpoints.ts` (khớp `*/module.go` thật); màn hình `pages/admin/` — `NguoiDungPage`+
> `NguoiDungForm`+`GanVaiTroModal` (VII.1 + gán vai trò theo phạm vi VII.3), `NhomPage` (VII.2),
> `VaiTroPage` + trình soạn ma trận quyền `maTranQuyen.ts` (VII.3/VII.8), `ToChucPage`+`cayToChuc.ts`
> (VI.14 cây + nhập/xuất Excel dry-run), `DanhMucPage` (VI.8), `ThamSoPage` (VII.5), `NhatKyPage` (VII.4 +
> Kiểm toàn vẹn). Nối route tách-mã-theo-tuyến tại `App.tsx`; menu lọc quyền `layout/menu.ts`. Kiểm thử
> Vitest: `components/grid/anhXa.test.ts`, `pages/admin/{nguoiDungQuyTac,maTranQuyen,cayToChuc}.test.ts`,
> `pages/admin/ToChucPage.test.tsx` (render cây + thao tác + lỗi 403). *Lưu ý:* VI.14.02/03/04
> (thêm/sửa/di chuyển/ngừng đơn vị) ở FE thực hiện qua **nhập Excel** vì backend chỉ phơi cây + Excel
> (`tochuc/module.go`); CRUD nút trực tiếp chờ endpoint — xem báo cáo FE-2.

| Mã HS-02 | Nhóm | Chức năng | Mã quyền (BA-04) | Use Case (BA-02) | SRS/REQ | Thiết kế (SD-04/API · bảng) |
|---|---|---|---|---|---|---|
| I.1.01 | I.1 | Tra cứu danh sách dự án | `PERM.I.1.VIEW` | UC-I-01; UC-GRID-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.1.02 | I.1 | Xem chi tiết dự án | `PERM.I.1.VIEW` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.1.03 | I.1 | Khởi tạo dự án từ mẫu cấu trúc | `PERM.I.1.CREATE_PROJECT` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.1.04 | I.1 | Khởi tạo dự án bằng cách sao chép cấu trúc | `PERM.I.1.CREATE_PROJECT` ; `PERM.I.1.UPDATE` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.1.05 | I.1 | Cập nhật thông tin dự án | `PERM.I.1.UPDATE` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.1.06 | I.1 | Chuyển trạng thái dự án | `PERM.I.1.CHANGE_STATE` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.1.07 | I.1 | Export danh sách dự án | `PERM.I.1.EXPORT_EXCEL` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `POST /du-an/xuat` (`hoso/.../presentation/excel.go` `XuatDuAn`); `shared/excel`; `du_an` |
| I.1.08 | I.1 | Cấu hình tuỳ chọn nghiệp vụ của dự án | `PERM.I.1.UPDATE` | UC-I-01 | REQ-16 | SD-04 §5; `/du-an`, `/du-an/tra-cuu`; `du_an` |
| I.2.01 | I.2 | Tra cứu danh sách thành viên dự án | `PERM.I.2.VIEW` | UC-I-02; UC-GRID-01 | REQ-17 | SD-04 §5; `/du-an/{id}/thanh-vien*`; `thanh_vien_du_an`,`vai_tro_du_an` |
| I.2.02 | I.2 | Thêm thành viên dự án | `PERM.I.2.CREATE` | UC-I-02 | REQ-17 | SD-04 §5; `/du-an/{id}/thanh-vien*`; `thanh_vien_du_an`,`vai_tro_du_an` |
| I.2.03 | I.2 | Sửa vai trò thành viên dự án | `PERM.I.2.UPDATE` | UC-I-02 | REQ-17 | SD-04 §5; `/du-an/{id}/thanh-vien*`; `thanh_vien_du_an`,`vai_tro_du_an` |
| I.2.04 | I.2 | Gỡ thành viên khỏi dự án | `PERM.I.2.DELETE` | UC-I-02 | REQ-17 | SD-04 §5; `/du-an/{id}/thanh-vien*`; `thanh_vien_du_an`,`vai_tro_du_an` |
| I.2.05 | I.2 | Import thành viên dự án từ Excel | `PERM.I.2.IMPORT_EXCEL` | UC-I-02 | REQ-17 | SD-04 §5; `GET /du-an/thanh-vien/mau`, `POST /du-an/{id}/thanh-vien/nhap?dryRun` (`hoso/.../presentation/excel.go` `NhapThanhVien`; `application/excelapp.go` `NhapThanhVien` kiểm dòng/FK + all-or-nothing; `infrastructure/repo_thanhvien.go`); `shared/excel`; `thanh_vien_du_an`,`vai_tro_du_an` |
| I.2.06 | I.2 | Export danh sách thành viên dự án | `PERM.I.2.EXPORT_EXCEL` | UC-I-02 | REQ-17 | SD-04 §5; `GET /du-an/{id}/thanh-vien/xuat` (`hoso/.../presentation/excel.go` `XuatThanhVien` áp phạm vi PROJECT); `shared/excel`; `thanh_vien_du_an`,`vai_tro_du_an` |
| I.3.01 | I.3 | Xem cây thư mục dự án | `PERM.I.3.VIEW` | UC-I-03 | REQ-18 | SD-04 §2.4(3); `/du-an/{id}/cay-thu-muc`,`/thu-muc*`; `thu_muc` |
| I.3.02 | I.3 | Thêm thư mục | `PERM.I.3.CREATE` | UC-I-03 | REQ-18 | SD-04 §2.4(3); `/du-an/{id}/cay-thu-muc`,`/thu-muc*`; `thu_muc` |
| I.3.03 | I.3 | Sửa thư mục | `PERM.I.3.UPDATE` | UC-I-03 | REQ-18 | SD-04 §2.4(3); `/du-an/{id}/cay-thu-muc`,`/thu-muc*`; `thu_muc` |
| I.3.04 | I.3 | Di chuyển thư mục | `PERM.I.3.UPDATE` | UC-I-03 | REQ-18 | SD-04 §2.4(3); `/du-an/{id}/cay-thu-muc`,`/thu-muc*`; `thu_muc` |
| I.3.05 | I.3 | Xoá thư mục | `PERM.I.3.DELETE` | UC-I-03 | REQ-18 | SD-04 §2.4(3); `/du-an/{id}/cay-thu-muc`,`/thu-muc*`; `thu_muc` |
| I.4.01 | I.4 | Xem bảng quyền | `PERM.I.4.VIEW` | UC-I-04 | REQ-13 | SD-04 §5; `/thu-muc/{id}/quyen`,`.../ke-thua-quyen`; `thu_muc_quyen` |
| I.4.02 | I.4 | Thêm quyền | `PERM.I.4.CREATE` | UC-I-04 | REQ-13 | SD-04 §5; `/thu-muc/{id}/quyen`,`.../ke-thua-quyen`; `thu_muc_quyen` |
| I.4.03 | I.4 | Sửa mức quyền / Thu hồi quyền | `PERM.I.4.UPDATE` | UC-I-04 | REQ-13 | SD-04 §5; `/thu-muc/{id}/quyen`,`.../ke-thua-quyen`; `thu_muc_quyen` |
| I.4.04 | I.4 | Ngắt / Khôi phục kế thừa quyền | `PERM.I.4.INHERIT_TOGGLE` | UC-I-04 | REQ-13 | SD-04 §5; `/thu-muc/{id}/quyen`,`.../ke-thua-quyen`; `thu_muc_quyen` |
| I.4.05 | I.4 | Xem quyền hiệu lực của người dùng | `PERM.I.4.VIEW` | UC-I-04 | REQ-13 | SD-04 §5; `/thu-muc/{id}/quyen`,`.../ke-thua-quyen`; `thu_muc_quyen` |
| I.5.01 | I.5 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ hồ sơ | `PERM.I.5.VIEW` ; `PERM.I.5.CREATE` ; `PERM.I.5.UPDATE` ; `PERM.I.5.TOGGLE_ACTIVE` ; `PERM.I.5.DELETE` | UC-I-05; UC-GRID-01 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.02 | I.5 | Export danh sách bộ hồ sơ | `PERM.I.5.EXPORT_EXCEL` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `POST /bo-ho-so/xuat` (`hoso/.../presentation/excel.go` `XuatBoHoSo` áp lưới+phạm vi FOLDER); `shared/excel`; `bo_ho_so` |
| I.5.03 | I.5 | Xem chi tiết bộ hồ sơ | `PERM.I.5.VIEW` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.04 | I.5 | Cập nhật thông tin bộ hồ sơ | `PERM.I.5.UPDATE` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.05 | I.5 | Quản lý nhóm con trong bộ hồ sơ | `PERM.I.5.MANAGE` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.06 | I.5 | Huỷ bộ hồ sơ nháp | `PERM.I.5.DISCARD` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.07 | I.5 | Di chuyển bộ hồ sơ | `PERM.I.5.UPDATE` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.08 | I.5 | Sao chép bộ hồ sơ | `PERM.I.5.UPDATE` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.09 | I.5 | Mở lần sửa đổi bộ hồ sơ đã phát hành | `PERM.I.5.UPDATE` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.5.10 | I.5 | Huỷ lần sửa đổi | `PERM.I.5.UPDATE` | UC-I-05 | REQ-19 | SD-04 §2.4(2); `/bo-ho-so*`; `bo_ho_so` |
| I.6.01 | I.6 | Tra cứu danh sách tài liệu | `PERM.I.6.VIEW` | UC-I-06; UC-GRID-01 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.02 | I.6 | Xem chi tiết tài liệu | `PERM.I.6.VIEW` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.03 | I.6 | Tải lên tài liệu | `PERM.I.6.UPLOAD` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.04 | I.6 | Bổ sung tệp tham chiếu của mô hình | `PERM.I.6.UPLOAD` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.05 | I.6 | Tải phiên bản mới cho tài liệu | `PERM.I.6.UPLOAD` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.06 | I.6 | Cập nhật thông tin tài liệu | `PERM.I.6.UPDATE` ; `PERM.I.6.PRINT` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.07 | I.6 | Cập nhật thông tin tài liệu hàng loạt | `PERM.I.6.UPDATE` ; `PERM.I.6.PRINT` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.08 | I.6 | Export / Import thông tin tài liệu bằng Excel | `PERM.I.6.IMPORT_EXCEL` ; `PERM.I.6.EXPORT_EXCEL` ; `PERM.I.6.PRINT` | UC-I-07 | REQ-26 | SD-04 §2.4(1),§3.2,§3.3; `POST /tai-lieu/xuat`, `GET /tai-lieu/mau`, `POST /tai-lieu/nhap?dryRun` (`hoso/.../presentation/excel.go`; `application/excelapp.go` `XuatTaiLieu`/`NhapTaiLieu` kiểm FK bộ hồ sơ + phạm vi FOLDER); `shared/excel` (escape injection); `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.09 | I.6 | Khoá tài liệu để sửa (check-out) | `PERM.I.6.CHECKOUT` ; `PERM.I.6.UPDATE` | UC-I-08 | REQ-24 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.10 | I.6 | Trả tệp đã sửa (check-in) | `PERM.I.6.CHECKIN` ; `PERM.I.6.UPDATE` | UC-I-08 | REQ-24 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.11 | I.6 | Huỷ khoá / Buộc mở khoá tài liệu | `PERM.I.6.FORCE_UNLOCK` | UC-I-08 | REQ-24 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.12 | I.6 | Di chuyển tài liệu | `PERM.I.6.UPDATE` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.13 | I.6 | Xoá tài liệu | `PERM.I.6.DELETE` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.14 | I.6 | Tải xuống tài liệu | `PERM.I.6.DOWNLOAD` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.15 | I.6 | Tải xuống cả bộ hồ sơ / nhiều tài liệu | `PERM.I.6.DOWNLOAD` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.16 | I.6 | Khai báo mẫu khung tên của dự án | `PERM.I.6.CONFIG` | UC-I-06 | REQ-21 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.6.17 | I.6 | Trích xuất thông tin từ khung tên bản vẽ | `PERM.I.6.EXPORT_EXCEL` ; `PERM.I.6.CONFIG` | UC-I-07 | REQ-26 | SD-04 §2.4(1),§3.2,§3.3; `/tai-lieu*`,`/tai-len*`,`/tep/{id}/url-tai`; `tai_lieu`,`phien_ban_tai_lieu`,`tep_luu_tru` |
| I.7.01 | I.7 | Xem danh sách phiên bản tài liệu | `PERM.I.7.VIEW` | UC-I-09 | REQ-25 | SD-04 §5; `/tai-lieu/{id}/phien-ban`; `phien_ban_tai_lieu` |
| I.7.02 | I.7 | Khôi phục phiên bản cũ | `PERM.I.7.RESTORE_VER` | UC-I-09 | REQ-25 | SD-04 §5; `/tai-lieu/{id}/phien-ban`; `phien_ban_tai_lieu` |
| I.7.03 | I.7 | So sánh hai phiên bản bản vẽ 2D | `PERM.I.7.COMPARE` | UC-I-09 | REQ-25 | SD-04 §5; `/tai-lieu/{id}/phien-ban`; `phien_ban_tai_lieu` |
| I.7.04 | I.7 | So sánh hai phiên bản mô hình 3D | `PERM.I.7.COMPARE` | UC-I-09 | REQ-25 · **Đợt 3** | SD-04 §5; `/tai-lieu/{id}/phien-ban`; `phien_ban_tai_lieu` |
| I.7.05 | I.7 | Xem lịch sử thao tác bộ hồ sơ | `PERM.I.7.VIEW` | UC-I-09 | REQ-25 | SD-04 §5; `/tai-lieu/{id}/phien-ban`; `phien_ban_tai_lieu` |
| I.7.06 | I.7 | Export lịch sử thao tác bộ hồ sơ | `PERM.I.7.EXPORT_EXCEL` | UC-I-09 | REQ-25 | SD-04 §5; `/tai-lieu/{id}/phien-ban`; `phien_ban_tai_lieu` |
| I.8.01 | I.8 | Xem bản vẽ 2D và văn bản | `PERM.I.8.VIEW` | UC-I-10 | REQ-28 | SD-04 §3.2; `/tep/{id}/url-tai` (trình xem); `tep_luu_tru`,`ban_chuyen_doi` (3D đợt 3) |
| I.8.02 | I.8 | Đo trên bản vẽ 2D | `PERM.I.8.MEASURE` | UC-I-10 | REQ-28 | SD-04 §3.2; `/tep/{id}/url-tai` (trình xem); `tep_luu_tru`,`ban_chuyen_doi` (3D đợt 3) |
| I.8.03 | I.8 | In tài liệu từ trình xem | `PERM.I.8.PRINT` | UC-I-10 | REQ-28 | SD-04 §3.2; `/tep/{id}/url-tai` (trình xem); `tep_luu_tru`,`ban_chuyen_doi` (3D đợt 3) |
| I.8.04 | I.8 | Xem mô hình 3D | `PERM.I.8.VIEW` | UC-I-10 | REQ-28 · **Đợt 3** | SD-04 §3.2; `/tep/{id}/url-tai` (trình xem); `tep_luu_tru`,`ban_chuyen_doi` (3D đợt 3) |
| I.8.05 | I.8 | Xem thuộc tính cấu kiện, mặt cắt, đo 3D | `PERM.I.8.VIEW` ; `PERM.I.8.MEASURE` | UC-I-10 | REQ-28 · **Đợt 3** | SD-04 §3.2; `/tep/{id}/url-tai` (trình xem); `tep_luu_tru`,`ban_chuyen_doi` (3D đợt 3) |
| I.8.06 | I.8 | Xem hợp nhất nhiều mô hình | `PERM.I.8.VIEW` | UC-I-10 | REQ-28 · **Đợt 3** | SD-04 §3.2; `/tep/{id}/url-tai` (trình xem); `tep_luu_tru`,`ban_chuyen_doi` (3D đợt 3) |
| I.10.01 | I.10 | Tra cứu thùng rác | `PERM.I.10.VIEW` | UC-I-11 | REQ-29 | SD-05 (thùng rác); `deleted_at` trên `thu_muc`,`bo_ho_so`,`tai_lieu` |
| I.10.02 | I.10 | Khôi phục mục đã xoá | `PERM.I.10.RESTORE` ; `PERM.I.10.DELETE` | UC-I-11 | REQ-29 | SD-05 (thùng rác); `deleted_at` trên `thu_muc`,`bo_ho_so`,`tai_lieu` |
| I.10.03 | I.10 | Xoá vĩnh viễn | `PERM.I.10.PURGE` ; `PERM.I.10.DELETE` | UC-I-11 | REQ-29 | SD-05 (thùng rác); `deleted_at` trên `thu_muc`,`bo_ho_so`,`tai_lieu` |
| II.1.01 | II.1 | Kiểm tra điều kiện trình | `PERM.II.1.PRECHECK_SUBMIT` | UC-II-01 | REQ-30 | SD-04 §5; `/bo-ho-so/{id}/trinh`,`.../kiem-tra-trinh`,`/the-hien-quy-trinh/{id}/thu-hoi`; `the_hien_quy_trinh` |
| II.1.02 | II.1 | Trình bộ hồ sơ | `PERM.II.1.SUBMIT` | UC-II-01 | REQ-30 | SD-04 §5; `/bo-ho-so/{id}/trinh`,`.../kiem-tra-trinh`,`/the-hien-quy-trinh/{id}/thu-hoi`; `the_hien_quy_trinh` |
| II.1.03 | II.1 | Trình lại bộ hồ sơ bị trả lại | `PERM.II.1.RESUBMIT` ; `PERM.II.1.RETURN` | UC-II-01 | REQ-30 | SD-04 §5; `/bo-ho-so/{id}/trinh-lai` (RESUBMIT),`.../trinh`,`.../kiem-tra-trinh`,`/the-hien-quy-trinh/{id}/thu-hoi`; `the_hien_quy_trinh` |
| II.1.04 | II.1 | Thu hồi bộ hồ sơ đã trình | `PERM.II.1.SUBMIT` ; `PERM.II.1.WITHDRAW` | UC-II-01 | REQ-30 | SD-04 §5; `/bo-ho-so/{id}/trinh`,`.../kiem-tra-trinh`,`/the-hien-quy-trinh/{id}/thu-hoi`; `the_hien_quy_trinh` |
| II.2.01 | II.2 | Tra cứu danh sách việc cần xử lý | `PERM.II.2.VIEW` | UC-II-02; UC-GRID-01 | REQ-32 | SD-04 §2.4(8); `/nhiem-vu/tra-cuu`; `nhiem_vu` |
| II.2.02 | II.2 | Tra cứu danh sách việc đã xử lý | `PERM.II.2.VIEW` | UC-II-02; UC-GRID-01 | REQ-32 | SD-04 §2.4(8); `/nhiem-vu/tra-cuu`; `nhiem_vu` |
| II.2.03 | II.2 | Theo dõi hồ sơ tôi lập | `PERM.II.2.TRACK` | UC-II-02 | REQ-32 | SD-04 §2.4(8); `/nhiem-vu/tra-cuu`; `nhiem_vu` |
| II.3.01 | II.3 | Mở hồ sơ cần xử lý | `PERM.II.3.OPEN_TASK` | UC-II-03 | REQ-33 | SD-04 §5; `/nhiem-vu/{id}`,`.../xu-ly`; `nhiem_vu`,`chuyen_tiep` |
| II.3.02 | II.3 | Duyệt Đạt hoặc Đạt kèm lưu ý và chuyển bước | `PERM.II.3.APPROVE_PASS` | UC-II-03 | REQ-33 | SD-04 §5; `/nhiem-vu/{id}`,`.../xu-ly`; `nhiem_vu`,`chuyen_tiep` |
| II.3.03 | II.3 | Trả lại bộ hồ sơ | `PERM.II.3.RETURN` | UC-II-03 | REQ-33 | SD-04 §5; `/nhiem-vu/{id}`,`.../xu-ly`; `nhiem_vu`,`chuyen_tiep` |
| II.4.01 | II.4 | Thêm ý kiến đánh dấu trên bản vẽ 2D | `PERM.II.4.REVIEW_ADD` ; `PERM.II.4.CREATE` | UC-II-04 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.02 | II.4 | Thêm ý kiến trên mô hình 3D | `PERM.II.4.REVIEW_ADD` ; `PERM.II.4.CREATE` | UC-II-04 | REQ-34 · **Đợt 3** | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.03 | II.4 | Thêm ý kiến chung cho bộ hồ sơ | `PERM.II.4.REVIEW_ADD` ; `PERM.II.4.CREATE` | UC-II-04 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.04 | II.4 | Sửa / Xoá ý kiến | `PERM.II.4.REVIEW_EDIT` ; `PERM.II.4.REVIEW_DELETE` ; `PERM.II.4.UPDATE` | UC-II-04 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.05 | II.4 | Tra cứu danh sách ý kiến | `PERM.II.4.VIEW` | UC-II-04; UC-GRID-01 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.06 | II.4 | Phản hồi ý kiến | `PERM.II.4.REVIEW_REPLY` | UC-II-04 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.07 | II.4 | Đóng / Mở lại ý kiến | `PERM.II.4.REVIEW_CLOSE` | UC-II-04 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.4.08 | II.4 | Export phiếu ý kiến | `PERM.II.4.EXPORT` | UC-II-04 | REQ-34 | SD-04 §3.4; `/y-kien*`; `y_kien_kiem_tra` |
| II.5.01 | II.5 | Tạo uỷ quyền xử lý | `PERM.II.5.DELEGATE_CREATE` | UC-II-05 | REQ-39 | SD-05 (uỷ quyền/điều phối); `uy_quyen`,`nhiem_vu` |
| II.5.02 | II.5 | Tra cứu / Huỷ uỷ quyền | `PERM.II.5.DELEGATE_MANAGE` ; `PERM.II.5.VIEW` | UC-II-05 | REQ-39 | SD-05 (uỷ quyền/điều phối); `uy_quyen`,`nhiem_vu` |
| II.5.03 | II.5 | Chuyển người xử lý một công việc | `PERM.II.5.REASSIGN` | UC-II-05 | REQ-39 | SD-05 (uỷ quyền/điều phối); `uy_quyen`,`nhiem_vu` |
| II.5.04 | II.5 | Chuyển hàng loạt công việc của một người | `PERM.II.5.REASSIGN` | UC-II-05 | REQ-39 | SD-05 (uỷ quyền/điều phối); `uy_quyen`,`nhiem_vu` |
| II.5.05 | II.5 | Chuyển quyền chủ trì bộ hồ sơ | `PERM.II.5.TRANSFER_LEAD` | UC-II-05 | REQ-39 | SD-05 (uỷ quyền/điều phối); `uy_quyen`,`nhiem_vu` |
| II.6.01 | II.6 | Bôi chọn đoạn chữ để bình luận, tô sáng, đề nghị sửa | `PERM.II.6.COMMENT_EDIT` ; `PERM.II.6.COMMENT_ADD` ; `PERM.II.6.UPDATE` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.02 | II.6 | Ghim điểm, khung vùng, mũi tên, vẽ tự do trên trang | `PERM.II.6.COMMENT_ADD` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.03 | II.6 | Bình luận theo cấu kiện, góc nhìn trên mô hình 3D | `PERM.II.6.COMMENT_ADD` | UC-II-06 | REQ-35 · **Đợt 3** | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.04 | II.6 | Trả lời, nhắc tên bằng @, đính kèm ảnh, tệp | `PERM.II.6.COMMENT_REPLY` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.05 | II.6 | Giao người xử lý và hạn cho bình luận | `PERM.II.6.COMMENT_ASSIGN` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.06 | II.6 | Chọn phạm vi nhìn thấy nội bộ, nhóm, mọi người xem | `PERM.II.6.COMMENT_SCOPE` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.07 | II.6 | Sửa / Xoá bình luận của mình | `PERM.II.6.COMMENT_EDIT` ; `PERM.II.6.COMMENT_DELETE` ; `PERM.II.6.UPDATE` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.08 | II.6 | Đóng / Mở lại bình luận | `PERM.II.6.COMMENT_CLOSE` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.09 | II.6 | Xem, lọc danh sách bình luận và đi tới vị trí | `PERM.II.6.COMMENT_VIEW` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.10 | II.6 | Hiển thị bình luận mới tức thời | `PERM.II.6.COMMENT_LIVE` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.11 | II.6 | Chuyển bình luận sang phiên bản mới, xác nhận vị trí | `PERM.II.6.COMMENT_CARRY` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.12 | II.6 | Chuyển bình luận thành ý kiến kiểm tra hoặc yêu cầu làm rõ | `PERM.II.6.COMMENT_CONVERT` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.13 | II.6 | Xuất PDF kèm bình luận | `PERM.II.6.EXPORT` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.14 | II.6 | Export bảng tổng hợp bình luận và phản hồi | `PERM.II.6.EXPORT` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.15 | II.6 | Export / Import bình luận mô hình theo BCF | `PERM.II.6.EXPORT` ; `PERM.II.6.IMPORT` | UC-II-06 | REQ-35 · **Đợt 3** | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| II.6.16 | II.6 | Bật / Tắt bình luận theo dự án, trạng thái hồ sơ | `PERM.II.6.COMMENT_TOGGLE` | UC-II-06 | REQ-35 | SD-04 §2.4(9),§3.1,§3.4; `/binh-luan*`,`/su-kien` (SSE); `binh_luan`,`binh_luan_nhom_nhin`,`binh_luan_nhac` |
| III.1.01 | III.1 | Tra cứu danh sách chờ phát hành | `PERM.III.1.VIEW` | UC-III-01; UC-GRID-01 | REQ-40 | SD-04 §2.4(12); `/phat-hanh/cho-tra-cuu`; `the_hien_quy_trinh`,`bo_ho_so` |
| III.1.02 | III.1 | Kiểm tra điều kiện phát hành | `PERM.III.1.PRECHECK_RELEASE` | UC-III-01 | REQ-40 | SD-04 §2.4(12); `/phat-hanh/cho-tra-cuu`; `the_hien_quy_trinh`,`bo_ho_so` |
| III.1.03 | III.1 | Xác nhận đủ điều kiện phát hành | `PERM.III.1.RELEASE_CONFIRM` | UC-III-01 | REQ-40 | SD-04 §2.4(12); `/phat-hanh/cho-tra-cuu`; `the_hien_quy_trinh`,`bo_ho_so` |
| III.1.04 | III.1 | Trả lại tại bước phát hành | `PERM.III.1.RETURN` | UC-III-01 | REQ-40 | SD-04 §2.4(12); `/phat-hanh/cho-tra-cuu`; `the_hien_quy_trinh`,`bo_ho_so` |
| III.2.01 | III.2 | Phát hành ngay | `PERM.III.2.RELEASE` | UC-III-02 | REQ-41 | SD-04 §5,§1.6; `/phat-hanh`,`.../huy`; `phat_hanh`,`phat_hanh_tai_lieu` |
| III.2.02 | III.2 | Hẹn giờ phát hành | `PERM.III.2.SCHEDULE_RELEASE` | UC-III-02 | REQ-41 | SD-04 §5,§1.6; `/phat-hanh`,`.../huy`; `phat_hanh`,`phat_hanh_tai_lieu` |
| III.2.03 | III.2 | Huỷ hẹn giờ phát hành | `PERM.III.2.CANCEL_SCHEDULE` | UC-III-02 | REQ-41 | SD-04 §5,§1.6; `/phat-hanh`,`.../huy`; `phat_hanh`,`phat_hanh_tai_lieu` |
| III.2.04 | III.2 | Phát hành bổ sung người nhận | `PERM.III.2.RELEASE` | UC-III-02 | REQ-41 | SD-04 §5,§1.6; `/phat-hanh`,`.../huy`; `phat_hanh`,`phat_hanh_tai_lieu` |
| III.2.05 | III.2 | Huỷ hiệu lực hồ sơ đã phát hành | `PERM.III.2.REVOKE_RELEASE` | UC-III-02 | REQ-41 | SD-04 §5,§1.6; `/phat-hanh`,`.../huy`; `phat_hanh`,`phat_hanh_tai_lieu` |
| III.3.01 | III.3 | Tra cứu hồ sơ được phát hành cho tôi | `PERM.III.3.VIEW` | UC-III-03 | REQ-45 | SD-04 §5; `/phat-hanh/{id}/xac-nhan-nhan`; `phat_hanh_nguoi_nhan` |
| III.3.02 | III.3 | Xem hồ sơ được phát hành | `PERM.III.3.VIEW` | UC-III-03 | REQ-45 | SD-04 §5; `/phat-hanh/{id}/xac-nhan-nhan`; `phat_hanh_nguoi_nhan` |
| III.3.03 | III.3 | Xác nhận đã nhận hồ sơ | `PERM.III.3.ACK_RECEIPT` | UC-III-03 | REQ-45 | SD-04 §5; `/phat-hanh/{id}/xac-nhan-nhan`; `phat_hanh_nguoi_nhan` |
| III.4.01 | III.4 | Tra cứu sổ phát hành | `PERM.III.4.VIEW` | UC-III-04 | REQ-44 | SD-05 (sổ phát hành/in phiếu); `phat_hanh`,`phat_hanh_nguoi_nhan` |
| III.4.02 | III.4 | Xem chi tiết phiếu phát hành | `PERM.III.4.VIEW` | UC-III-04 | REQ-44 | SD-05 (sổ phát hành/in phiếu); `phat_hanh`,`phat_hanh_nguoi_nhan` |
| III.4.03 | III.4 | In phiếu phát hành / Export sổ phát hành | `PERM.III.4.EXPORT_EXCEL` ; `PERM.III.4.PRINT` | UC-III-04 | REQ-44 | SD-05 (sổ phát hành/in phiếu); `POST /phat-hanh/xuat` (`phathanh/.../presentation/excel.go` `XuatSoPhatHanh` áp lưới+phạm vi FOLDER); `shared/excel`; `phat_hanh`,`phat_hanh_nguoi_nhan` |
| III.4.04 | III.4 | Nhắc người nhận chưa xác nhận | `PERM.III.4.REMIND` | UC-III-04 | REQ-44 | SD-05 (sổ phát hành/in phiếu); `phat_hanh`,`phat_hanh_nguoi_nhan` |
| IV.1.01 | IV.1 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá quy trình | `PERM.IV.1.VIEW` ; `PERM.IV.1.CREATE` ; `PERM.IV.1.UPDATE` ; `PERM.IV.1.TOGGLE_ACTIVE` ; `PERM.IV.1.DELETE` | UC-IV-01; UC-GRID-01 | REQ-46 | SD-04 §2.4(10),§5; `/quy-trinh*`,`.../kich-hoat`; `dinh_nghia_quy_trinh` |
| IV.1.02 | IV.1 | Xem chi tiết quy trình | `PERM.IV.1.VIEW` | UC-IV-01 | REQ-46 | SD-04 §2.4(10),§5; `/quy-trinh*`,`.../kich-hoat`; `dinh_nghia_quy_trinh` |
| IV.1.03 | IV.1 | Sửa thông tin quy trình | `PERM.IV.1.UPDATE` | UC-IV-01 | REQ-46 | SD-04 §2.4(10),§5; `/quy-trinh*`,`.../kich-hoat`; `dinh_nghia_quy_trinh` |
| IV.1.04 | IV.1 | Kích hoạt quy trình | `PERM.IV.1.TOGGLE_ACTIVE` | UC-IV-01 | REQ-46 | SD-04 §2.4(10),§5; `/quy-trinh*`,`.../kich-hoat`; `dinh_nghia_quy_trinh` |
| IV.1.05 | IV.1 | Ngừng sử dụng quy trình | `PERM.IV.1.TOGGLE_ACTIVE` | UC-IV-01 | REQ-46 | SD-04 §2.4(10),§5; `/quy-trinh*`,`.../kich-hoat`; `dinh_nghia_quy_trinh` |
| IV.1.06 | IV.1 | Nhân bản quy trình | `PERM.IV.1.UPDATE` | UC-IV-01 | REQ-46 | SD-04 §2.4(10),§5; `/quy-trinh*`,`.../kich-hoat`; `dinh_nghia_quy_trinh` |
| IV.2.01 | IV.2 | Thêm bước quy trình | `PERM.IV.2.CREATE` | UC-IV-02 | REQ-46 | SD-04 §5; `/quy-trinh/{id}/buoc`,`.../kiem-tra-hop-le`; `buoc_quy_trinh`,`chuyen_tiep` |
| IV.2.02 | IV.2 | Sửa / Xoá / Sắp xếp bước quy trình | `PERM.IV.2.UPDATE` ; `PERM.IV.2.DELETE` | UC-IV-02 | REQ-46 | SD-04 §5; `/quy-trinh/{id}/buoc`,`.../kiem-tra-hop-le`; `buoc_quy_trinh`,`chuyen_tiep` |
| IV.2.03 | IV.2 | Cấu hình trả lại và trình lại | `PERM.IV.2.RESUBMIT` ; `PERM.IV.2.RETURN` ; `PERM.IV.2.UPDATE` | UC-IV-02 | REQ-46 | SD-04 §5; `/quy-trinh/{id}/buoc`,`.../kiem-tra-hop-le`; `buoc_quy_trinh`,`chuyen_tiep` |
| IV.2.04 | IV.2 | Kiểm tra hợp lệ quy trình | `PERM.IV.2.VALIDATE` | UC-IV-02 | REQ-46 | SD-04 §5; `/quy-trinh/{id}/buoc`,`.../kiem-tra-hop-le`; `buoc_quy_trinh`,`chuyen_tiep` |
| IV.3.01 | IV.3 | Gán quy trình mặc định cho thư mục / loại hồ sơ | `PERM.IV.3.SUBMIT` ; `PERM.IV.3.UPDATE` | UC-IV-03 | REQ-47 | SD-04 §5; `/quy-trinh/ma-tran-phu-trach/{boHoSoId}`; `buoc_quy_trinh`,`du_an` |
| IV.3.02 | IV.3 | Cấu hình ma trận người phụ trách | `PERM.IV.3.UPDATE` | UC-IV-03; UC-ORG-01 | REQ-47 ; REQ-62 | SD-04 §5; `/quy-trinh/ma-tran-phu-trach/{boHoSoId}`; `buoc_quy_trinh`,`du_an` |
| IV.3.03 | IV.3 | Import / Export ma trận người phụ trách | `PERM.IV.3.IMPORT_EXCEL` ; `PERM.IV.3.EXPORT_EXCEL` | UC-IV-03 | REQ-47 | SD-04 §5; `/quy-trinh/ma-tran-phu-trach/{boHoSoId}`; `buoc_quy_trinh`,`du_an` |
| VI.1.01 | VI.1 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá dự án | `PERM.VI.1.VIEW` ; `PERM.VI.1.CREATE` ; `PERM.VI.1.UPDATE` ; `PERM.VI.1.TOGGLE_ACTIVE` ; `PERM.VI.1.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-04 §2.4(3); `/du-an*` (danh mục dự án dùng chung) |
| VI.1.02 | VI.1 | Import từ Excel, export danh sách dự án | `PERM.VI.1.IMPORT_EXCEL` ; `PERM.VI.1.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-04 §2.4(3); `/du-an*` (danh mục dự án dùng chung) |
| VI.2.01 | VI.2 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá giai đoạn thiết kế | `PERM.VI.2.VIEW` ; `PERM.VI.2.CREATE` ; `PERM.VI.2.UPDATE` ; `PERM.VI.2.TOGGLE_ACTIVE` ; `PERM.VI.2.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.2.02 | VI.2 | Export danh sách giai đoạn thiết kế | `PERM.VI.2.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.3.01 | VI.3 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá hạng mục | `PERM.VI.3.VIEW` ; `PERM.VI.3.CREATE` ; `PERM.VI.3.UPDATE` ; `PERM.VI.3.TOGGLE_ACTIVE` ; `PERM.VI.3.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.3.02 | VI.3 | Import từ Excel, export danh sách hạng mục | `PERM.VI.3.IMPORT_EXCEL` ; `PERM.VI.3.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.4.01 | VI.4 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá bộ môn | `PERM.VI.4.VIEW` ; `PERM.VI.4.CREATE` ; `PERM.VI.4.UPDATE` ; `PERM.VI.4.TOGGLE_ACTIVE` ; `PERM.VI.4.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.4.02 | VI.4 | Import từ Excel, export danh sách bộ môn | `PERM.VI.4.IMPORT_EXCEL` ; `PERM.VI.4.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.5.01 | VI.5 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá loại hồ sơ | `PERM.VI.5.VIEW` ; `PERM.VI.5.CREATE` ; `PERM.VI.5.UPDATE` ; `PERM.VI.5.TOGGLE_ACTIVE` ; `PERM.VI.5.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.5.02 | VI.5 | Import từ Excel, export danh sách loại hồ sơ | `PERM.VI.5.IMPORT_EXCEL` ; `PERM.VI.5.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.5.03 | VI.5 | Cấu hình loại hồ sơ | `PERM.VI.5.UPDATE` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.6.01 | VI.6 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá loại tài liệu | `PERM.VI.6.VIEW` ; `PERM.VI.6.CREATE` ; `PERM.VI.6.UPDATE` ; `PERM.VI.6.TOGGLE_ACTIVE` ; `PERM.VI.6.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.6.02 | VI.6 | Import từ Excel, export danh sách loại tài liệu | `PERM.VI.6.IMPORT_EXCEL` ; `PERM.VI.6.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.7.01 | VI.7 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá mã mục đích sử dụng | `PERM.VI.7.VIEW` ; `PERM.VI.7.CREATE` ; `PERM.VI.7.UPDATE` ; `PERM.VI.7.TOGGLE_ACTIVE` ; `PERM.VI.7.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.7.02 | VI.7 | Export danh sách mã mục đích sử dụng | `PERM.VI.7.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.7.03 | VI.7 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá mục đích phát hành | `PERM.VI.7.VIEW` ; `PERM.VI.7.CREATE` ; `PERM.VI.7.UPDATE` ; `PERM.VI.7.TOGGLE_ACTIVE` ; `PERM.VI.7.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.7.04 | VI.7 | Export danh sách mục đích phát hành | `PERM.VI.7.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.8.01 | VI.8 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá tham số dùng chung | `PERM.VI.8.VIEW` ; `PERM.VI.8.CREATE` ; `PERM.VI.8.UPDATE` ; `PERM.VI.8.TOGGLE_ACTIVE` ; `PERM.VI.8.DELETE` | UC-VI-01; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.8.02 | VI.8 | Import từ Excel, export danh sách tham số dùng chung | `PERM.VI.8.IMPORT_EXCEL` ; `PERM.VI.8.EXPORT_EXCEL` | UC-VI-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.9.01 | VI.9 | Xem lịch làm việc | `PERM.VI.9.VIEW` | UC-VI-02 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.9.02 | VI.9 | Thêm / Sửa / Xoá ngày nghỉ, ngày làm bù | `PERM.VI.9.CREATE` ; `PERM.VI.9.UPDATE` ; `PERM.VI.9.DELETE` | UC-VI-02 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.9.03 | VI.9 | Cấu hình giờ làm việc chuẩn | `PERM.VI.9.UPDATE` | UC-VI-02 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.9.04 | VI.9 | Sao chép lịch năm trước | `PERM.VI.9.UPDATE` | UC-VI-02 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.10.01 | VI.10 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá mẫu cấu trúc | `PERM.VI.10.VIEW` ; `PERM.VI.10.CREATE` ; `PERM.VI.10.UPDATE` ; `PERM.VI.10.TOGGLE_ACTIVE` ; `PERM.VI.10.DELETE` | UC-VI-03; UC-GRID-01 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.02 | VI.10 | Dựng cây thư mục mẫu | `PERM.VI.10.CREATE` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.03 | VI.10 | Gán thuộc tính và quy trình mặc định cho thư mục mẫu | `PERM.VI.10.UPDATE` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.04 | VI.10 | Gán quyền mặc định cho thư mục mẫu | `PERM.VI.10.UPDATE` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.05 | VI.10 | Xem trước mẫu cấu trúc | `PERM.VI.10.VIEW` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.06 | VI.10 | Kích hoạt / Ngừng sử dụng mẫu | `PERM.VI.10.TOGGLE_ACTIVE` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.07 | VI.10 | Nhân bản mẫu cấu trúc | `PERM.VI.10.UPDATE` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.08 | VI.10 | Import / Export mẫu cấu trúc | `PERM.VI.10.IMPORT_EXCEL` ; `PERM.VI.10.EXPORT_EXCEL` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.10.09 | VI.10 | Quản lý mẫu danh mục hồ sơ theo loại dự án, giai đoạn | `PERM.VI.10.MANAGE` | UC-VI-03 | REQ-49 | SD-04 §3.3; mẫu cấu trúc; `mau_cau_truc` |
| VI.11.01 | VI.11 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá quy tắc mã | `PERM.VI.11.VIEW` ; `PERM.VI.11.CREATE` ; `PERM.VI.11.UPDATE` ; `PERM.VI.11.TOGGLE_ACTIVE` ; `PERM.VI.11.DELETE` | UC-VI-04; UC-GRID-01 | REQ-50 | SD-05; quy tắc mã; `bo_dem_ma`,`danh_muc` |
| VI.11.02 | VI.11 | Sửa / Xoá quy tắc mã | `PERM.VI.11.UPDATE` ; `PERM.VI.11.DELETE` | UC-VI-04 | REQ-50 | SD-05; quy tắc mã; `bo_dem_ma`,`danh_muc` |
| VI.11.03 | VI.11 | Gán quy tắc mã cho loại hồ sơ / dự án | `PERM.VI.11.UPDATE` | UC-VI-04 | REQ-50 | SD-05; quy tắc mã; `bo_dem_ma`,`danh_muc` |
| VI.12.01 | VI.12 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá quy tắc tên tệp | `PERM.VI.12.VIEW` ; `PERM.VI.12.CREATE` ; `PERM.VI.12.UPDATE` ; `PERM.VI.12.TOGGLE_ACTIVE` ; `PERM.VI.12.DELETE` | UC-VI-05; UC-GRID-01 | REQ-50 | SD-05; quy tắc tên tệp; `danh_muc` |
| VI.12.02 | VI.12 | Thử quy tắc với tên tệp mẫu | `PERM.VI.12.TEST` | UC-VI-05 | REQ-50 | SD-05; quy tắc tên tệp; `danh_muc` |
| VI.12.03 | VI.12 | Sửa / Xoá / Gán quy tắc tên tệp | `PERM.VI.12.UPDATE` ; `PERM.VI.12.DELETE` | UC-VI-05 | REQ-50 | SD-05; quy tắc tên tệp; `danh_muc` |
| VI.13.01 | VI.13 | Tra cứu danh sách mẫu dấu | `PERM.VI.13.VIEW` | UC-VI-06; UC-GRID-01 | REQ-48 | SD-05; mẫu dấu; `danh_muc` |
| VI.13.02 | VI.13 | Thêm mới / Sửa mẫu dấu | `PERM.VI.13.CREATE` ; `PERM.VI.13.UPDATE` | UC-VI-06 | REQ-48 | SD-05; mẫu dấu; `danh_muc` |
| VI.13.03 | VI.13 | Xem thử mẫu dấu | `PERM.VI.13.VIEW` | UC-VI-06 | REQ-48 | SD-05; mẫu dấu; `danh_muc` |
| VI.13.04 | VI.13 | Gán mẫu dấu / Ngừng sử dụng / Xoá mẫu dấu | `PERM.VI.13.UPDATE` ; `PERM.VI.13.TOGGLE_ACTIVE` ; `PERM.VI.13.DELETE` | UC-VI-06 | REQ-48 | SD-05; mẫu dấu; `danh_muc` |
| VI.14.01 | VI.14 | Xem cây cơ cấu tổ chức | `PERM.VI.14.VIEW` | UC-VI-07; UC-GRID-01; UC-ORG-01 | REQ-51 | SD-04 §2.4(6); `/to-chuc/*`; `don_vi_to_chuc`,`loai_cap_to_chuc`,`chuc_danh`,`nguoi_dung_don_vi` |
| VI.14.02 | VI.14 | Thêm mới đơn vị (nút, loại cấp, chức danh, membership) | `PERM.VI.14.CREATE` | UC-VI-07 | REQ-51 ; REQ-59 | SD-04 §2.4(6); `/to-chuc/*`; `don_vi_to_chuc`,`loai_cap_to_chuc`,`chuc_danh`,`nguoi_dung_don_vi` |
| VI.14.03 | VI.14 | Sửa / Di chuyển đơn vị | `PERM.VI.14.UPDATE` | UC-VI-07 | REQ-51 ; REQ-59 ; REQ-63 | SD-04 §2.4(6); `/to-chuc/*`; `don_vi_to_chuc`,`loai_cap_to_chuc`,`chuc_danh`,`nguoi_dung_don_vi` |
| VI.14.04 | VI.14 | Ngừng sử dụng / Xoá đơn vị | `PERM.VI.14.TOGGLE_ACTIVE` ; `PERM.VI.14.DELETE` | UC-VI-07 | REQ-51 ; REQ-63 | SD-04 §2.4(6); `/to-chuc/*`; `don_vi_to_chuc`,`loai_cap_to_chuc`,`chuc_danh`,`nguoi_dung_don_vi` |
| VI.14.05 | VI.14 | Import / Export cơ cấu tổ chức | `PERM.VI.14.IMPORT_EXCEL` ; `PERM.VI.14.EXPORT_EXCEL` | UC-VI-07 | REQ-64 | SD-04 §2.4(6); `GET /api/to-chuc/xuat`, `GET /api/to-chuc/mau`, `POST /api/to-chuc/nhap?dryRun` (`tochuc/.../presentation/excel.go`; `application/excelapp.go` `NhapDonVi` kiểm FK loại cấp/cha + phạm vi ORG, gốc chỉ AllowAll; `infrastructure/repo_excel.go` tính ltree); `shared/excel`; `don_vi_to_chuc`,`loai_cap_to_chuc`,`chuc_danh`,`nguoi_dung_don_vi` |
| VI.15.01 | VI.15 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá định dạng tệp | `PERM.VI.15.VIEW` ; `PERM.VI.15.CREATE` ; `PERM.VI.15.UPDATE` ; `PERM.VI.15.TOGGLE_ACTIVE` ; `PERM.VI.15.DELETE` | UC-VI-08; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.15.02 | VI.15 | Import từ Excel, export danh sách định dạng tệp | `PERM.VI.15.IMPORT_EXCEL` ; `PERM.VI.15.EXPORT_EXCEL` | UC-VI-08 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.16.01 | VI.16 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá trường thông tin mô tả | `PERM.VI.16.VIEW` ; `PERM.VI.16.CREATE` ; `PERM.VI.16.UPDATE` ; `PERM.VI.16.TOGGLE_ACTIVE` ; `PERM.VI.16.DELETE` | UC-VI-09; UC-GRID-01 | REQ-52 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.16.02 | VI.16 | Import từ Excel, export danh sách trường thông tin mô tả | `PERM.VI.16.IMPORT_EXCEL` ; `PERM.VI.16.EXPORT_EXCEL` | UC-VI-09 | REQ-52 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.16.03 | VI.16 | Đổi kiểu dữ liệu trường đã có dữ liệu | `PERM.VI.16.UPDATE` | UC-VI-09 | REQ-52 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.17.01 | VI.17 | Tra cứu danh sách trạng thái hồ sơ | `PERM.VI.17.VIEW` | UC-VI-10; UC-GRID-01 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.17.02 | VI.17 | Sửa tên hiển thị và màu trạng thái | `PERM.VI.17.UPDATE` | UC-VI-10 | REQ-48 | SD-05 (danh mục dùng chung · khuôn `.../tra-cuu`+CRUD+Excel); `danh_muc`/`tham_so`/`ngay_le` |
| VI.19.01 | VI.19 | Tra cứu mã kết quả kiểm tra | `PERM.VI.19.VIEW` | UC-VI-11 | REQ-48 | SD-05; mã kết quả kiểm tra; `danh_muc` |
| VI.19.02 | VI.19 | Thêm mới / Sửa mã kết quả kiểm tra | `PERM.VI.19.CREATE` ; `PERM.VI.19.UPDATE` | UC-VI-11 | REQ-48 | SD-05; mã kết quả kiểm tra; `danh_muc` |
| VI.19.03 | VI.19 | Ngừng sử dụng / Xoá mã kết quả kiểm tra | `PERM.VI.19.TOGGLE_ACTIVE` ; `PERM.VI.19.DELETE` | UC-VI-11 | REQ-48 | SD-05; mã kết quả kiểm tra; `danh_muc` |
| VII.1.01 | VII.1 | Tra cứu danh sách tài khoản | `PERM.VII.1.VIEW` | UC-VII-01; UC-GRID-01 | REQ-04 | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.02 | VII.1 | Xem chi tiết tài khoản | `PERM.VII.1.VIEW` | UC-VII-01 | REQ-04 | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.03 | VII.1 | Thêm tài khoản nội bộ (ngoài AD) | `PERM.VII.1.CREATE` | UC-VII-01 | REQ-04 | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.04 | VII.1 | Thêm tài khoản từ AD | `PERM.VII.1.CREATE` | UC-VII-01 | REQ-04 · **Đợt 2** | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.05 | VII.1 | Cập nhật tài khoản | `PERM.VII.1.UPDATE` | UC-VII-01 | REQ-04 | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.06 | VII.1 | Kích hoạt / Vô hiệu hoá tài khoản | `PERM.VII.1.TOGGLE_ACCOUNT` | UC-VII-01 | REQ-04 | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.07 | VII.1 | Đặt lại mật khẩu / Mở khoá tài khoản | `PERM.VII.1.RESET_PWD` | UC-VII-01 | REQ-04 | SD-04 §2.4(4),§3.3; `/nguoi-dung*`; `nguoi_dung` |
| VII.1.08 | VII.1 | Import / Export tài khoản | `PERM.VII.1.IMPORT_EXCEL` ; `PERM.VII.1.EXPORT_EXCEL` | UC-VII-01 | REQ-04 | SD-04 §2.4(4),§3.3; `POST /nguoi-dung/xuat` (`taikhoan/.../presentation/excel.go` `XuatNguoiDung` áp lưới VII.1, không lộ hash/2FA); `shared/excel`; _Import tài khoản: DEV-03 (chưa hiện thực đợt này)_; `nguoi_dung` |
| VII.2.01 | VII.2 | Tra cứu danh sách nhóm | `PERM.VII.2.VIEW` | UC-VII-02; UC-GRID-01 | REQ-08 | SD-04 §5; `/nhom*`,`/nhom/{id}/thanh-vien`; `nhom_nguoi_dung`,`nhom_thanh_vien` |
| VII.2.02 | VII.2 | Thêm mới / Sửa nhóm | `PERM.VII.2.CREATE` ; `PERM.VII.2.UPDATE` | UC-VII-02 | REQ-08 | SD-04 §5; `/nhom*`,`/nhom/{id}/thanh-vien`; `nhom_nguoi_dung`,`nhom_thanh_vien` |
| VII.2.03 | VII.2 | Xoá / Ngừng sử dụng nhóm | `PERM.VII.2.TOGGLE_ACTIVE` ; `PERM.VII.2.DELETE` | UC-VII-02 | REQ-08 | SD-04 §5; `/nhom*`,`/nhom/{id}/thanh-vien`; `nhom_nguoi_dung`,`nhom_thanh_vien` |
| VII.2.04 | VII.2 | Thêm / Gỡ thành viên nhóm | `PERM.VII.2.CREATE` ; `PERM.VII.2.DELETE` | UC-VII-02 | REQ-08 | SD-04 §5; `/nhom*`,`/nhom/{id}/thanh-vien`; `nhom_nguoi_dung`,`nhom_thanh_vien` |
| VII.2.05 | VII.2 | Import / Export thành viên nhóm | `PERM.VII.2.IMPORT_EXCEL` ; `PERM.VII.2.EXPORT_EXCEL` | UC-VII-02 | REQ-08 | SD-04 §5; `/nhom*`,`/nhom/{id}/thanh-vien`; `nhom_nguoi_dung`,`nhom_thanh_vien` |
| VII.3.01 | VII.3 | Tra cứu, thêm mới, cập nhật, ngừng sử dụng/kích hoạt lại, xoá vai trò | `PERM.VII.3.VIEW` ; `PERM.VII.3.CREATE` ; `PERM.VII.3.UPDATE` ; `PERM.VII.3.TOGGLE_ACTIVE` ; `PERM.VII.3.DELETE` | UC-VII-03; UC-GRID-01 | REQ-07 | SD-04 §5; `/vai-tro*`,`/gan-vai-tro*`,`/quyen`; `vai_tro`,`vai_tro_quyen`,`gan_vai_tro`,`quyen` |
| VII.3.02 | VII.3 | Sửa ma trận quyền của vai trò | `PERM.VII.3.EDIT_MATRIX` ; `PERM.VII.3.UPDATE` | UC-VII-03 | REQ-07 | SD-04 §5; `/vai-tro*`,`/gan-vai-tro*`,`/quyen`; `vai_tro`,`vai_tro_quyen`,`gan_vai_tro`,`quyen` |
| VII.3.03 | VII.3 | Nhân bản / Xoá vai trò | `PERM.VII.3.UPDATE` ; `PERM.VII.3.DELETE` | UC-VII-03 | REQ-07 | SD-04 §5; `/vai-tro*`,`/gan-vai-tro*`,`/quyen`; `vai_tro`,`vai_tro_quyen`,`gan_vai_tro`,`quyen` |
| VII.3.04 | VII.3 | Gán vai trò và phạm vi dữ liệu cho người dùng | `PERM.VII.3.ASSIGN_ROLE` | UC-VII-03; UC-ORG-01 | REQ-07 ; REQ-08 ; REQ-60 | SD-04 §5; `/vai-tro*`,`/gan-vai-tro*`,`/quyen`; `vai_tro`,`vai_tro_quyen`,`gan_vai_tro`,`quyen` |
| VII.3.05 | VII.3 | Thu hồi vai trò / phạm vi dữ liệu | `PERM.VII.3.REVOKE_ROLE` | UC-VII-03 | REQ-07 | SD-04 §5; `/vai-tro*`,`/gan-vai-tro*`,`/quyen`; `vai_tro`,`vai_tro_quyen`,`gan_vai_tro`,`quyen` |
| VII.3.06 | VII.3 | Xem quyền hiệu lực và Export ma trận phân quyền | `PERM.VII.3.VIEW` ; `PERM.VII.3.EXPORT_EXCEL` | UC-VII-03 | REQ-07 | SD-04 §5; `/vai-tro*`,`/gan-vai-tro*`,`/quyen`; `vai_tro`,`vai_tro_quyen`,`gan_vai_tro`,`quyen` |
| VII.4.01 | VII.4 | Tra cứu nhật ký thao tác | `PERM.VII.4.VIEW` | UC-VII-04 | REQ-53 | SD-04 §2.4(7); `/nhat-ky/*`,`.../kiem-toan-ven`; `nhat_ky_thao_tac`,`nhat_ky_truy_cap`,`hang_doi_tac_vu` |
| VII.4.02 | VII.4 | Xem chi tiết nhật ký thao tác | `PERM.VII.4.VIEW` | UC-VII-04 | REQ-53 | SD-04 §2.4(7); `/nhat-ky/*`,`.../kiem-toan-ven`; `nhat_ky_thao_tac`,`nhat_ky_truy_cap`,`hang_doi_tac_vu` |
| VII.4.03 | VII.4 | Export nhật ký thao tác | `PERM.VII.4.EXPORT_EXCEL` | UC-VII-04 | REQ-53 | SD-04 §2.4(7); `/nhat-ky/*`,`.../kiem-toan-ven`; `nhat_ky_thao_tac`,`nhat_ky_truy_cap`,`hang_doi_tac_vu` |
| VII.4.04 | VII.4 | Tra cứu và Export nhật ký truy cập | `PERM.VII.4.VIEW` ; `PERM.VII.4.EXPORT_EXCEL` | UC-VII-04 | REQ-53 | SD-04 §2.4(7); `/nhat-ky/*`,`.../kiem-toan-ven`; `nhat_ky_thao_tac`,`nhat_ky_truy_cap`,`hang_doi_tac_vu` |
| VII.4.05 | VII.4 | Tra cứu nhật ký hệ thống và tác vụ nền | `PERM.VII.4.VIEW` | UC-VII-04 | REQ-53 | SD-04 §2.4(7); `/nhat-ky/*`,`.../kiem-toan-ven`; `nhat_ky_thao_tac`,`nhat_ky_truy_cap`,`hang_doi_tac_vu` |
| VII.4.06 | VII.4 | Chạy lại tác vụ nền bị lỗi | `PERM.VII.4.RETRY` | UC-VII-04 | REQ-53 | SD-04 §2.4(7); `/nhat-ky/*`,`.../kiem-toan-ven`; `nhat_ky_thao_tac`,`nhat_ky_truy_cap`,`hang_doi_tac_vu` |
| VII.5.01 | VII.5 | Tra cứu danh sách tham số hệ thống | `PERM.VII.5.VIEW` | UC-VII-05; UC-GRID-01 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.02 | VII.5 | Cấu hình tham số đăng nhập và phiên làm việc | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.03 | VII.5 | Cấu hình tham số xác thực OTP | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.04 | VII.5 | Cấu hình chính sách mật khẩu tài khoản ngoài AD | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.05 | VII.5 | Cấu hình tham số tệp và tải xuống | `PERM.VII.5.DOWNLOAD` ; `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.06 | VII.5 | Cấu hình tham số hiển thị | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.07 | VII.5 | Cấu hình tham số quy trình và hạn xử lý | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.08 | VII.5 | Cấu hình tham số phát hành | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.09 | VII.5 | Cấu hình tham số thông báo | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.10 | VII.5 | Cấu hình tham số tích hợp | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.11 | VII.5 | Cấu hình tham số chia sẻ đối tác | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.12 | VII.5 | Cấu hình tham số tìm kiếm và chỉ mục | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.13 | VII.5 | Cấu hình tham số lưu trữ, nhật ký và sao lưu | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.14 | VII.5 | Khôi phục giá trị mặc định của tham số | `PERM.VII.5.RESET_DEFAULT` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.15 | VII.5 | Xem lịch sử thay đổi tham số | `PERM.VII.5.VIEW` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.16 | VII.5 | Tra cứu mẫu thông báo email | `PERM.VII.5.VIEW` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.17 | VII.5 | Sửa mẫu thông báo email | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.18 | VII.5 | Gửi thử / Bật tắt mẫu thông báo | `PERM.VII.5.TEST` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.19 | VII.5 | Tra cứu phiên đăng nhập / Buộc kết thúc phiên | `PERM.VII.5.VIEW` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.5.20 | VII.5 | Cấu hình quy tắc gửi thông báo theo sự kiện | `PERM.VII.5.UPDATE` | UC-VII-05 | REQ-54 | SD-04 §5; `/tham-so/*`,`/phien-dang-nhap`; `tham_so`,`phien_lam_viec` |
| VII.8.01 | VII.8 | Tra cứu danh mục quyền chức năng | `PERM.VII.8.VIEW` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.02 | VII.8 | Tra cứu danh sách vai trò dự án | `PERM.VII.8.VIEW` | UC-VII-06; UC-GRID-01 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.03 | VII.8 | Thêm mới / Sửa vai trò dự án | `PERM.VII.8.CREATE` ; `PERM.VII.8.UPDATE` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.04 | VII.8 | Cấu hình quyền chức năng của vai trò dự án | `PERM.VII.8.UPDATE` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.05 | VII.8 | Ngừng sử dụng / Xoá vai trò dự án | `PERM.VII.8.TOGGLE_ACTIVE` ; `PERM.VII.8.DELETE` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.06 | VII.8 | Tra cứu mức quyền thư mục | `PERM.VII.8.VIEW` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.07 | VII.8 | Cấu hình hành động của mức quyền thư mục | `PERM.VII.8.UPDATE` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VII.8.08 | VII.8 | Cấu hình chính sách phân quyền | `PERM.VII.8.UPDATE` | UC-VII-06 | REQ-08 | SD-05 (vai trò dự án/mức quyền thư mục); `vai_tro_du_an`,`thu_muc_quyen`,`quyen` |
| VIII.1.01 | VIII.1 | Đăng nhập bằng tài khoản AD | `PERM.VIII.1.SELF` | UC-VIII-01 | REQ-01 · **Đợt 2** | SD-04 §1.3; `/auth/*`; `nguoi_dung`,`phien_lam_viec`,`ma_otp` |
| VIII.1.02 | VIII.1 | Đăng nhập bằng tài khoản ngoài AD và xác thực OTP | `PERM.VIII.1.SELF` | UC-VIII-01 | REQ-01 | SD-04 §1.3; `/auth/*`; `nguoi_dung`,`phien_lam_viec`,`ma_otp` |
| VIII.1.03 | VIII.1 | Đăng xuất | `PERM.VIII.1.SELF` | UC-VIII-01 | REQ-01 | SD-04 §1.3; `/auth/*`; `nguoi_dung`,`phien_lam_viec`,`ma_otp` |
| VIII.1.04 | VIII.1 | Duy trì phiên và tự động đăng xuất | `PERM.VIII.1.SELF` | UC-VIII-01 | REQ-01 | SD-04 §1.3; `/auth/*`; `nguoi_dung`,`phien_lam_viec`,`ma_otp` |
| VIII.1.05 | VIII.1 | Đổi mật khẩu | `PERM.VIII.1.SELF` | UC-VIII-01 | REQ-01 | SD-04 §1.3; `/auth/*`; `nguoi_dung`,`phien_lam_viec`,`ma_otp` |
| VIII.1.06 | VIII.1 | Quên mật khẩu và đặt lại qua liên kết | `PERM.VIII.1.SELF` | UC-VIII-01 | REQ-01 | SD-04 §1.3; `/auth/*`; `nguoi_dung`,`phien_lam_viec`,`ma_otp` |
| VIII.2.01 | VIII.2 | Xem và sửa thông tin cá nhân | `PERM.VIII.2.VIEW` ; `PERM.VIII.2.UPDATE` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.02 | VIII.2 | Chọn ngôn ngữ giao diện | `PERM.VIII.2.SELF` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.03 | VIII.2 | Cấu hình kênh nhận thông báo | `PERM.VIII.2.UPDATE` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.04 | VIII.2 | Xem danh sách thông báo | `PERM.VIII.2.VIEW` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.05 | VIII.2 | Mở thông báo / Đánh dấu đã đọc / Xoá thông báo | `PERM.VIII.2.DELETE` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.06 | VIII.2 | Đăng ký theo dõi dự án / thư mục / bộ hồ sơ | `PERM.VIII.2.SELF` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.07 | VIII.2 | Tra cứu / Huỷ theo dõi | `PERM.VIII.2.VIEW` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.08 | VIII.2 | Yêu thích và truy cập gần đây | `PERM.VIII.2.SELF` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.09 | VIII.2 | Xem hướng dẫn sử dụng | `PERM.VIII.2.VIEW` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| VIII.2.10 | VIII.2 | Gửi yêu cầu hỗ trợ | `PERM.VIII.2.SELF` | UC-VIII-02 | REQ-55 | SD-05 (hồ sơ cá nhân/thông báo); `thong_bao`,`nguoi_dung` |
| IX.4.01 | IX.4 | Cấu hình kết nối dịch vụ chuyển đổi | `PERM.IX.4.UPDATE` | UC-IX-01 | REQ-56 | SD-04 §4 (đợt 2); `ban_chuyen_doi`,`hang_doi_tac_vu` |
| IX.4.02 | IX.4 | Gửi tệp chuyển đổi và nhận kết quả | `PERM.IX.4.INTEGRATE` | UC-IX-01 | REQ-56 | SD-04 §4 (đợt 2); `ban_chuyen_doi`,`hang_doi_tac_vu` |
| IX.4.03 | IX.4 | Tra cứu tệp lỗi chuyển đổi và chuyển đổi lại | `PERM.IX.4.VIEW` | UC-IX-01 | REQ-56 | SD-04 §4 (đợt 2); `ban_chuyen_doi`,`hang_doi_tac_vu` |
| X.1.01 | X.1 | Kiểm soát truy cập dữ liệu | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.02 | X.1 | Ghi nhật ký thao tác | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.03 | X.1 | Lưu trữ tệp và quét mã độc | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.04 | X.1 | Sinh mã định danh và số phiên bản | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.05 | X.1 | Bộ máy xử lý quy trình | `PERM.X.1.SYSTEM` | UC-X-01; UC-ORG-01 | REQ-57 ; REQ-62 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.06 | X.1 | Tính hạn, nhắc hạn, cảnh báo quá hạn | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.07 | X.1 | Dịch vụ thông báo | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.08 | X.1 | Tác vụ hẹn giờ và tác vụ nền | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.09 | X.1 | Đóng dấu PDF | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.10 | X.1 | Đánh chỉ mục tìm kiếm | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.11 | X.1 | Sao lưu và khôi phục dữ liệu | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |
| X.1.12 | X.1 | Đa ngôn ngữ và đa thiết bị | `PERM.X.1.SYSTEM` | UC-X-01 | REQ-57 | SD-04 §1.4,§1.6,§3; (nền tảng xuyên suốt) nhiều bảng |

---

## Ánh xạ MÃ NGUỒN — Đợt 1 nền backend Go (slice nền + tochuc + phanquyen)

> Bổ sung cột truy vết sang mã nguồn Go cho phần đã hiện thực (nền tảng + 2 module lõi).
> Phần nghiệp vụ (hoso/tailieu/phathanh), đăng nhập/2FA, quản trị hệ thống, frontend: slice sau.

| Thành phần / REQ · UC | Module · tệp chính (đường dẫn trong repo) | Kiểm thử |
|---|---|---|
| Hợp đồng DataGrid (REQ-11, UC-GRID-01, UC-SEC-01; SD-04 §2) — whitelist cột/toán tử, WHERE tham số hoá, AND DataScopeFilter | `src/shared/grid/grid.go` | `src/shared/grid/grid_test.go` |
| Lỗi RFC 9457 + kiểu lỗi miền (SD-04 §1.5) | `src/shared/errs/errs.go`, `src/platform/httpx/problem.go` | (qua handler + integration) |
| Phân trang dùng chung | `src/shared/paging/paging.go` | — |
| Nạp cấu hình qua ENV (DEV-01 §4) | `src/platform/config/config.go` | — |
| pgxpool | `src/platform/db/db.go` | — |
| Trình chạy migration idempotent (schema.sql + V2) | `src/platform/migrate/migrate.go` | `TestMigrationIdempotent` |
| Dữ liệu DEMO opt-in (tổ chức đa cấp, tài khoản + vai trò nghiệp vụ theo phạm vi, dự án/thư mục/bộ hồ sơ/tài liệu, quy trình mẫu) — TÁCH khỏi nền V2; CHỈ nạp khi `edms seed-demo` (không do `migrate`) | `docs/03-Thiet-ke/csdl/DEMO__du_lieu_demo.sql`, `src/platform/seeddemo/seeddemo.go`, `src/bootstrap/main.go` (lệnh `seed-demo [--reset]`) | integration `TestSeedDemoIdempotentVaNoiDung`, `TestSeedDemoDangNhapVaPhanQuyen` |
| Máy chủ HTTP + middleware (request-id, nhật ký, hồi lỗi, CSRF, phiên tạm) | `src/platform/httpx/{server,middleware,problem}.go` | smoke `/healthz` |
| Danh tính phiên trong ctx (BR-06) | `src/platform/danhtinh/danhtinh.go` | (qua PDP test) |
| Nhật ký băm móc xích (REQ-53, BR-10; SD-02 §5.1) | `src/platform/audit/audit.go` | `TestNhatKyBamMocXich`, `TestAppendOnlyChanSuaXoa` |
| Hàng đợi tác vụ nền SKIP LOCKED (ADR-008) — khung | `src/platform/taskqueue/taskqueue.go` | — |
| Hub SSE (ADR-005) — khung | `src/platform/sse/sse.go` | `src/platform/sse/sse_test.go` |
| **tochuc** — cây đơn vị ltree, OrgResolver (REQ-51,59,63,64; UC-VI-07, UC-ORG-01) | `src/modules/tochuc/tochuc/module.go`, `internal/{domain,application,infrastructure,presentation}/*.go` | `internal/application/service_test.go`, integration `TestOrgResolverThucVaDataScope` |
| **phanquyen** — PermissionRegistry (REQ-09, UC-VII-03) | `src/modules/phanquyen/internal/application/registry.go`, `internal/infrastructure/repo.go` | `registry_test.go`, integration `TestRegistryDongBoThucVaGoBo` |
| **phanquyen** — PDP hai lớp + BuildDataScopeFilter (REQ-60,61; BR-06,07; UC-SEC-01) | `src/modules/phanquyen/internal/application/pdp.go` | `pdp_test.go`, integration `TestOrgResolverThucVaDataScope` |
| Cổng công khai phân quyền (PDP, Registry, ScopeRef, DataScopeFilter, KhaiBaoQuyen) | `src/modules/phanquyen/phanquyen/{types,module}.go` | — |
| Lắp tay DI + đăng ký quyền + định tuyến lõi (DEV-01 §3) | `src/bootstrap/{app,main}.go` | smoke `/api/quyen`, `/api/to-chuc/cay`, `/api/phan-giai-quyen` |

Endpoint lõi đã chứng minh: `GET /healthz`, `GET /api/quyen`, `GET /api/to-chuc/cay` (áp DataScopeFilter), `POST /api/phan-giai-quyen` (dev — kiểm PDP).
