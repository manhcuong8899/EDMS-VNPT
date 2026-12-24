# SD-04 — Thiết kế tích hợp & hợp đồng API — EDMS ĐỢT 1

- Mã tài liệu: SD-04 (bản dự thảo S2, staging). Phạm vi: **đặc tả tích hợp REST** cho đợt 1 — nguyên tắc API,
  hợp đồng DataGrid dùng chung, danh sách trắng cột/toán tử theo loại lưới, SSE, URL ký tải tệp, và **điểm tích
  hợp đợt 2/3 để ngỏ** (chỉ nêu giao diện, không hiện thực).
- Chuẩn áp dụng: **OpenAPI 3.1** (`api/openapi.yaml`), **RFC 9457** (lỗi `application/problem+json`),
  **AsyncAPI-tinh-thần** cho SSE một chiều, **OWASP ASVS** (xác thực/phiên/CSRF). Gắn SD-01 (§6 xuyên suốt, §8
  ánh xạ UC→API), SD-02 (cổng Go), SD-03 + `csdl/schema.sql` (tên trường).
- Trạng thái: DỰ THẢO, chờ thẩm định. Không tự thẩm định.

> Đặc tả máy đọc được đặt ở [`api/openapi.yaml`](./api/openapi.yaml) (105 path, 124 thao tác, 54 schema; mọi
> thao tác ghi `x-perm`; đã kiểm cú pháp YAML + phân giải mọi `$ref`). Tài liệu này giải thích **nguyên tắc** và
> các **hợp đồng/whitelist** mà OpenAPI tham chiếu nhưng không diễn giải đầy đủ bằng lời.

---

## 1. Nguyên tắc API (áp cho toàn đợt 1)

### 1.1. Phiên bản & đường dẫn
- Phiên bản đặt ở **đường dẫn**: `/api/v1/...`. Thay đổi phá vỡ hợp đồng → `/api/v2` (song song một thời gian).
  Thêm trường **không phá vỡ** (backward-compatible) không tăng phiên bản.
- Tài nguyên đặt tên **tiếng Việt không dấu, dạng danh từ số nhiều/đơn nhất quán** theo cổng SD-02
  (`/vai-tro`, `/gan-vai-tro`, `/to-chuc/don-vi`, `/bo-ho-so`, `/tai-lieu`...). Hành động không CRUD dùng
  **sub-path động từ** (`/bo-ho-so/{id}/trinh`, `/nhiem-vu/{id}/xu-ly`, `/to-chuc/don-vi/{id}/di-chuyen`).

### 1.2. Phân trang & danh sách (DataGrid)
- **Mọi endpoint danh sách** dùng phương thức `POST .../tra-cuu` với thân `YeuCauLuoi` (lọc/sắp xếp/phân trang
  trong thân, không nhồi query string dài — hợp với AG Grid server-side, ADR-003). Chi tiết §2.
- Hai kiểu phân trang: **startRow/endRow** (cuộn vô tận AG Grid) hoặc **trang/kichThuoc** (trang cổ điển). Phản
  hồi `KetQuaLuoi { rows, tongSo }`.

### 1.3. Xác thực, phiên, CSRF (ASVS; ADR-009)
- Cookie **`__Host-edms_session`**: `HttpOnly; Secure; SameSite=Lax`; CSDL chỉ lưu **băm SHA-256** của mã phiên;
  **đổi mã phiên khi đăng nhập**; hết hạn **15' không dùng** + **hạn tuyệt đối**.
- **CSRF**: mọi thao tác ghi (POST/PUT/DELETE) yêu cầu header **`X-CSRF-Token`** khớp token lấy từ
  `GET /auth/phien-hien-tai`. SSE kiểm **`Origin`** trước khi mở luồng.
- **Suy phạm vi từ danh tính phiên ở máy chủ** — không nhận tham số phạm vi từ client (BR-06/07/19).

### 1.4. Phân quyền hai lớp cho mọi đường ra (UC-SEC-01)
- Mỗi thao tác khai `x-perm` = **PERM.\*** (BA-04). Middleware gọi `PDP.Authorize(perm, scopeRef)` **trước**
  handler; thiếu quyền → **403** (`Problem` RFC 9457) trước khi chạm dữ liệu.
- Với **danh sách/tìm/tải tệp**, ngoài Lớp 1 còn **AND `DataScopeFilter` của PDP ở máy chủ** (Lớp 2). Xem §2.3.

### 1.5. Lỗi theo RFC 9457 (`application/problem+json`)
- Thân lỗi: `type`, `title`, `status`, `detail`, `instance` + mở rộng EDMS: `maLoi` (mã nội bộ, ví dụ
  `PDP_DENY`, `COT_NGOAI_WHITELIST`, `VONG_TO_CHUC`), `viPham[]` (lỗi theo trường cho 400/validation).
- Bảng mã dùng chung (tối thiểu đợt 1):

| HTTP | Khi nào | `maLoi` tiêu biểu |
|---|---|---|
| 400 | Dữ liệu sai, cột/toán tử ngoài whitelist, lọc không tham số hoá được | `DU_LIEU_SAI`, `COT_NGOAI_WHITELIST`, `TOAN_TU_KHONG_HOP_LE` |
| 401 | Chưa xác thực/sai đăng nhập/OTP sai | `CHUA_XAC_THUC`, `OTP_SAI` |
| 403 | Thiếu PERM (Lớp 1) hoặc ngoài phạm vi (Lớp 2) | `PDP_DENY` |
| 404 | Không có hoặc ngoài phạm vi nhìn thấy (ẩn tồn tại) | `KHONG_TIM_THAY` |
| 409 | Trùng mã, còn tham chiếu, vi phạm bất biến (vòng tổ chức, đang khoá) | `TRUNG_MA`, `CON_THAM_CHIEU`, `VONG_TO_CHUC`, `DANG_KHOA` |
| 429 | Làm chậm theo tài khoản+IP | `QUA_NHIEU_YEU_CAU` |

### 1.6. Nhật ký & tác vụ nền
- Mọi thao tác ghi → `AuditLogger.GhiThaoTac` trong **cùng giao dịch** (băm móc xích, SD-02 §5.1).
- Việc nặng (export >100k dòng, import Excel lớn, hẹn giờ phát hành, quét/chuyển đổi) → **202 + tacVuId**, chạy
  qua `hang_doi_tac_vu` (`FOR UPDATE SKIP LOCKED`); worker **kiểm lại quyền/trạng thái lúc chạy**.

---

## 2. Hợp đồng DataGrid dùng chung (UC-GRID-01, REQ-11/15)

### 2.1. `YeuCauLuoi` (yêu cầu lưới)
```
YeuCauLuoi {
  startRow?, endRow?          // cuộn vô tận (AG Grid SSRM)
  trang?, kichThuoc?          // hoặc phân trang cổ điển (1-based; kichThuoc ≤ 200)
  locModel: { <cot>: LocCot } // filterModel theo cột; các cột kết hợp AND
  sapModel: [ SapCot ]        // sortModel nhiều cột, ưu tiên theo thứ tự
  tuKhoa?                     // tra cứu nhanh bỏ dấu, áp trên cột *_kd
}
LocCot {
  loai: text|number|date|set
  toanTu: <theo whitelist của cột>
  gia_tri, gia_tri_den?       // gia_tri_den cho inRange
  noi: AND|OR, dieuKien1, dieuKien2   // lồng 2 điều kiện trong cùng một cột
}
SapCot { cot, chieu: asc|desc }
KetQuaLuoi { rows[], tongSo }
```

### 2.2. Toán tử hợp lệ theo loại lọc (whitelist toán tử)
| `loai` | Toán tử cho phép |
|---|---|
| `text` | `contains`, `notContains`, `equals`, `notEqual`, `startsWith`, `endsWith` |
| `number` | `eq`, `ne`, `lt`, `le`, `gt`, `ge`, `inRange` |
| `date` | `eq`, `ne`, `lt`, `le`, `gt`, `ge`, `inRange` |
| `set` | `in` (giá trị là mảng mã thuộc tập đóng — enum/danh mục) |

### 2.3. Thứ tự áp bộ lọc ở máy chủ (CHỐNG LÁCH — BR-07)
1. **Xác thực cột & toán tử** theo whitelist của `GridRegistry` cho **từng loại lưới**; cột hoặc toán tử ngoài
   whitelist → **400** (`COT_NGOAI_WHITELIST` / `TOAN_TU_KHONG_HOP_LE`). **Không ghép chuỗi SQL** — mọi giá trị
   đi qua **tham số hoá** (`$1, $2, ...`).
2. Dựng **bộ lọc người dùng** (từ `locModel`/`tuKhoa`). `tuKhoa` áp trên **cột sinh `*_kd`** (unaccent + trgm)
   để tra cứu **bỏ dấu** (REQ-15).
3. Gọi `PDP.BuildDataScopeFilter(objectType)` và **AND mảnh phạm vi (Lớp 2) SAU cùng**. Client không thêm/bớt
   được mảnh này (suy từ danh tính phiên). `AllowAll=true` (có SCOPE.SYSTEM) → bỏ ràng buộc dòng.
4. Phân trang + `COUNT(*)` trong phạm vi → `KetQuaLuoi`. **Xuất Excel dùng đúng chuỗi bộ lọc này** (không rò dữ
   liệu ngoài phạm vi).

### 2.4. Danh sách trắng cột/toán tử theo loại lưới (ánh xạ cột lưới → cột CSDL)
> Mỗi loại lưới do module khai báo qua `GridRegistry.DangKyLuoi` (SD-02 §5.3). `objectType` quyết định cách PDP
> dựng `DataScopeFilter`. Cột không liệt kê ở đây = **không lọc/sắp được** (bị từ chối).

**(1) Lưới `tai-lieu`** — `objectType=DOC` → phạm vi qua `bo_ho_so → thu_muc/du_an → nhánh ORG`
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ma` | `tai_lieu.ma` | text | contains, equals, startsWith |
| `ten` | `tai_lieu.ten_kd` (bỏ dấu) | text | contains, equals |
| `loai_tai_lieu` | `tai_lieu.loai_tai_lieu` | set | in |
| `bo_ho_so_id` | `tai_lieu.bo_ho_so_id` | number | eq, in |
| `trang_thai_khoa` | `tai_lieu.khoa_boi IS NULL/NOT NULL` | set | in |
| `created_at` | `tai_lieu.created_at` | date | eq, inRange, ge, le |

**(2) Lưới `bo-ho-so`** — `objectType=DOCSET` → phạm vi qua `du_an_id`/`thu_muc.duong_dan`/ORG
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ma` | `bo_ho_so.ma` | text | contains, equals, startsWith |
| `ten` | `bo_ho_so.ten_kd` | text | contains, equals |
| `du_an_id` | `bo_ho_so.du_an_id` | number | eq, in |
| `loai_ho_so` | `bo_ho_so.loai_ho_so` | set | in |
| `giai_doan` | `bo_ho_so.giai_doan` | set | in |
| `bo_mon` | `bo_ho_so.bo_mon` | set | in |
| `trang_thai` | `bo_ho_so.trang_thai` | set | in |
| `revision` | `bo_ho_so.revision` | number | eq, ge, le, inRange |
| `updated_at` | `bo_ho_so.updated_at` | date | eq, inRange, ge, le |

**(3) Lưới `du-an`** — `objectType=PROJECT` → phạm vi qua `du_an.id`/`du_an.don_vi_id` (ltree ORG)
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ma` | `du_an.ma` | text | contains, equals, startsWith |
| `ten` | `du_an.ten_kd` | text | contains, equals |
| `trang_thai` | `du_an.trang_thai` | set | in |
| `don_vi_id` | `du_an.don_vi_id` | number | eq, in |

**(4) Lưới `nguoi-dung`** — `objectType=` (không ràng buộc dòng; chỉ Lớp 1 PERM.VII.1.VIEW)
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ten_dang_nhap` | `nguoi_dung.ten_dang_nhap` | text | contains, equals, startsWith |
| `ho_ten` | `nguoi_dung.ho_ten_kd` | text | contains, equals |
| `email` | `nguoi_dung.email` | text | contains, equals |
| `loai_tk` | `nguoi_dung.loai_tk` | set | in |
| `active` | `nguoi_dung.active` | set | in |
| `bi_khoa` | `nguoi_dung.bi_khoa` | set | in |

**(5) Lưới `vai-tro`** — chỉ Lớp 1 (PERM.VII.3.VIEW)
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ma` | `vai_tro.ma` | text | contains, equals |
| `ten` | `vai_tro.ten` | text | contains |
| `he_thong` | `vai_tro.he_thong` | set | in |
| `active` | `vai_tro.active` | set | in |

**(6) Lưới `to-chuc/don-vi`** — `objectType=ORG` → phạm vi qua `duong_dan` (tiền tố ltree)
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ma` | `don_vi_to_chuc.ma` | text | contains, equals, startsWith |
| `ten` | `don_vi_to_chuc.ten_kd` | text | contains, equals |
| `loai_cap_id` | `don_vi_to_chuc.loai_cap_id` | number | eq, in |
| `la_phap_nhan` | `don_vi_to_chuc.la_phap_nhan` | set | in |
| `active` | `don_vi_to_chuc.active` | set | in |

**(7) Lưới `nhat-ky/thao-tac`** — chỉ Lớp 1 (PERM.VII.4.VIEW); append-only
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `thoi_diem` | `nhat_ky_thao_tac.thoi_diem` | date | inRange, ge, le |
| `ten_dang_nhap` | `nhat_ky_thao_tac.ten_dang_nhap` | text | contains, equals |
| `hanh_dong` | `nhat_ky_thao_tac.hanh_dong` | set | in |
| `loai_doi_tuong` | `nhat_ky_thao_tac.loai_doi_tuong` | set | in |
| `id_doi_tuong` | `nhat_ky_thao_tac.id_doi_tuong` | text | equals |
| `du_an_id` | `nhat_ky_thao_tac.du_an_id` | number | eq |

**(8) Lưới `nhiem-vu` (Việc của tôi)** — luôn AND `nguoi_xu_ly_id = phiên` (ngoài PDP)
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `ten_buoc` | `nhiem_vu.ten_buoc` | text | contains |
| `trang_thai` | `nhiem_vu.trang_thai` | set | in |
| `han_xu_ly` | `nhiem_vu.han_xu_ly` | date | inRange, ge, le |
| `the_hien_id` | `nhiem_vu.the_hien_id` | number | eq |

**(9) Lưới `binh-luan`** — `objectType=DOC` + lọc **phạm vi nhìn thấy** (INTERNAL/GROUP/ALL) ở máy chủ (REQ-38)
| Cột lưới | Cột CSDL | loai | Toán tử |
|---|---|---|---|
| `tai_lieu_id` | `binh_luan.tai_lieu_id` | number | eq |
| `phien_ban_id` | `binh_luan.phien_ban_id` | number | eq |
| `loai` | `binh_luan.loai` | set | in |
| `trang_thai` | `binh_luan.trang_thai` | set | in |
| `pham_vi` | `binh_luan.pham_vi` | set | in (thêm AND điều kiện nhìn thấy máy chủ) |

**(10) Lưới `quy-trinh`**, **(11) `tham-so`**, **(12) `phat-hanh/cho`**, **(13) `y-kien`**: khai báo tương tự
qua `GridRegistry` (mã/tên/trạng thái/ngày). Nguyên tắc chung như trên; cột `*_kd` cho tra cứu bỏ dấu.

> Tổng: **13 loại lưới** có whitelist (≥4 theo yêu cầu). Lưới gắn phạm vi dữ liệu (DOC/DOCSET/PROJECT/ORG) **AND
> thêm DataScopeFilter**; lưới quản trị (người dùng/vai trò/nhật ký/tham số) chỉ cần Lớp 1.

---

## 3. Realtime, tệp, và các cổng xuyên suốt

### 3.1. SSE (`GET /su-kien`, `text/event-stream`)
- Kênh **một chiều** đẩy từ `serve`; fan-out qua **PostgreSQL LISTEN/NOTIFY** (ADR-005). Dùng cho **bình luận
  mới** (II.6.10) và **thông báo** (X.1.07).
- Máy chủ **kiểm `Origin`** khi mở luồng và **lọc phạm vi nhìn thấy TRƯỚC KHI ĐẨY** (BR-06): chỉ gửi sự kiện
  người dùng được phép thấy (bình luận theo `pham_vi`; thông báo theo người nhận).
- Định dạng sự kiện: `event: binh-luan|thong-bao`, `data: {json}`, `id: <cursor>` để client nối lại
  (`Last-Event-ID`). Đặt `Cache-Control: no-store`.

### 3.2. Tải tệp qua File Storage Gateway + URL ký (BR-12, REQ-27)
- Tải lên theo phần tới 2 GB: `POST /tai-len` → `PUT /tai-len/{phienId}/phan/{so}` → `POST .../hoan-tat`
  (kiểm **SHA-256**, xếp việc **quét mã độc** + chuyển đổi — BR-14).
- **Kiểm loại tệp bằng magic bytes (F-S2-06):** tại `.../hoan-tat`, Gateway đọc **chữ ký đầu tệp (magic bytes)**
  đối chiếu **danh sách trắng VI.15** (`danh_muc` loai=`FILE_FORMAT`, `thuoc_tinh.magic`), **KHÔNG tin
  `contentType` client**. Loại ngoài danh sách trắng ⇒ **415** và không ghi kho. Bật/tắt bằng tham số
  `tep.bat_buoc_kiem_dinh_dang` (mặc định bật). Với OOXML/RVT (ZIP/OLE) kiểm thêm cấu trúc con.
- Tải xuống/xem: `GET /tep/{id}/url-tai` → Gateway gọi **`PDP.Authorize(PERM.*.DOWNLOAD, scope)` TRƯỚC** rồi mới
  ký URL **hết hạn 15'**; mọi lượt ghi `nhat_ky_truy_cap`. Không lộ khoá kho.

### 3.3. Import/Export Excel gắn nghiệp vụ (cổng `ExcelPort` dùng chung)
- **Import** (`POST .../nhap-excel`, `multipart/form-data`): lõi đọc tệp, kiểm **sơ đồ cột + luật** do module
  khai báo (theo `LuoiDef`), kiểm **PERM.\*.IMPORT_EXCEL** + phạm vi; trả `KetQuaNhap { tongDong, soHopLe, soLoi,
  loiTheoDong[] }`. Có cờ `boQuaDongLoi`.
- **Export** (`POST .../xuat-excel`): dùng **đúng `YeuCauLuoi` + `DataScopeFilter`** như lưới (không rò ngoài
  phạm vi); >100k dòng → **202 + tacVuId** (chạy nền).
- Phủ các nghiệp vụ có import/export trong HS-02: tài khoản (VII.1.08), thành viên nhóm (VII.2.05), tổ chức
  (VI.14.05), tài liệu (I.6.08), danh mục (VI.\*), ma trận phụ trách (IV.3.03), vai trò/phân quyền (VII.3.06).

### 3.4. Thẩm định / ý kiến / bình luận gắn nghiệp vụ
- **Bình luận** (`/binh-luan`): tức thời (SSE), ghim điểm/vùng/trích đoạn, @ nhắc tên, đính kèm, **phạm vi nhìn
  thấy** kiểm máy chủ, **chuyển thành ý kiến** (`/binh-luan/{id}/chuyen-y-kien`).
- **Ý kiến thẩm định** (`/y-kien`): chính thức gắn vòng trình (`the_hien_id`), `mucDo` MUST_FIX/NOTE, `maKetQua`
  (VI.19), phản hồi/đóng-mở — phục vụ bước **kiểm tra/thẩm định** của quy trình (II.3/II.4).

---

## 4. Điểm tích hợp đợt 2/3 (để ngỏ — chỉ nêu giao diện, KHÔNG hiện thực đợt 1)

| Điểm tích hợp | Đợt | Cổng/giao diện để ngỏ (không hiện thực đợt 1) | Ghi chú |
|---|---|---|---|
| **AD/LDAPS** đăng nhập + nạp tài khoản | 2 | `NhaCungCapDanhTinh` (SD-02 §3.4): `XacThuc(ctx, tenDangNhap, matKhau)`, `DongBoTaiKhoan()` | VIII.1.01, VII.1.04 đã cấp PERM sẵn; `/auth/dang-nhap` thêm nhánh AD, không sửa nghiệp vụ |
| **Exchange/SMTP** gửi email | 2 | `Mailer.Gui(mau, nguoiNhan, biens)`; hàng đợi `loai=EMAIL` | mẫu thông báo cấu hình ở VII.5.16–18 |
| **E-LIB / kho tài liệu ngoài** | 2 | `KhoNgoai.DanhMuc()`, `KhoNgoai.Lay(id)` | chỉ khai cổng; ánh xạ sau |
| **Bộ chuyển đổi (rendition/CAD/3D)** | 2–3 | `BoChuyenDoi.Gui(tepId, loai)` + callback `/tich-hop/chuyen-doi/ket-qua`; hàng đợi `loai=CONVERT/OCR` | IX.4; bảng `ban_chuyen_doi` đã có; đợt 3 cho 3D/BCF |
| **Ký số / đóng dấu PDF** | 2–3 | `KySo.DongDau(tepId, mauDau)`; hàng đợi `loai=STAMP_PDF` | X.1.09; `phat_hanh_tai_lieu.storage_key_dong_dau` đã có |
| **Tìm kiếm toàn văn** nâng cao | 2 | `ChiMuc.Index(doc)`, `ChiMuc.TimKiem(q, scope)` | đợt 1 dùng trgm/ILIKE trên `*_kd`; ADR-007 |

> Các callback tích hợp (ví dụ `/tich-hop/chuyen-doi/ket-qua`) sẽ đặc tả ở đợt tương ứng; đợt 1 chỉ **giữ chỗ
> kiến trúc** (hàng đợi + cổng), không mở endpoint hiện thực.

---

## 5. Ánh xạ cổng SD-02 → path OpenAPI (tự kiểm phủ cổng lõi)

| Cổng lõi (SD-02) | Path OpenAPI tiêu biểu |
|---|---|
| `AuthService` / `SessionManager` | `/auth/dang-nhap`, `/auth/otp/*`, `/auth/dang-xuat`, `/auth/phien-hien-tai`, `/auth/doi-mat-khau` |
| `TwoFactorService` (2FA — ADR-009 F-03) | `/xac-thuc/2yt/xac-minh` (bước 2 đăng nhập), `/xac-thuc/2yt/ghi-danh`, `/xac-thuc/2yt/ghi-danh/xac-nhan`, `/xac-thuc/2yt`, `/xac-thuc/2yt/{id}` |
| `UserAdmin` | `/nguoi-dung`, `/nguoi-dung/{id}`, `/nguoi-dung/{id}/khoa-mo`, `.../dat-lai-mat-khau`, `.../dong-phien` (`PERM.VII.5.UPDATE` — ghi, F-S2-04) |
| `RoleAdmin` (Lớp 1) | `/vai-tro`, `/vai-tro/{id}`, `/vai-tro/{id}/quyen` |
| `RoleAdmin` (Lớp 2) | `/gan-vai-tro`, `/gan-vai-tro/{id}`, `/nguoi-dung/{id}/quyen-hieu-luc` |
| `PermissionRegistry` | `/quyen` (danh mục registry) |
| `OrgQuery`/`OrgResolver`/Admin | `/to-chuc/cay`, `/to-chuc/don-vi*`, `/to-chuc/loai-cap`, `/to-chuc/chuc-danh`, `/to-chuc/membership*` |
| `ParamStore` + QTHT | `/tham-so/*`, `/phien-dang-nhap` |
| `AuditLogger`/`AuditVerifier` | `/nhat-ky/thao-tac/tra-cuu`, `/nhat-ky/truy-cap/tra-cuu`, `/nhat-ky/kiem-toan-ven`, `/nhat-ky/tac-vu-nen/*` |
| `FileGateway` | `/tai-len*`, `/tep/{id}/url-tai` |
| `WorkflowEngine` | `/bo-ho-so/{id}/trinh`, `/bo-ho-so/{id}/trinh-lai` (RESUBMIT, II.1.03 — MN-02), `/the-hien-quy-trinh/{id}/thu-hoi`, `/nhiem-vu/*` |
| `WorkflowAdmin` | `/quy-trinh*`, `/quy-trinh/{id}/buoc`, `/kich-hoat`, `/kiem-tra-hop-le` |
| `CommentService`/`ReviewService` | `/binh-luan*`, `/y-kien*`, `/su-kien` (SSE) |
| `GridQueryRunner`/`ExcelPort` | mọi `.../tra-cuu`, `.../nhap-excel`, `.../xuat-excel` |
| `Notifier` | `/su-kien` (SSE) + thông báo (VIII.2 ở SD-05) |

---

## 6. Tự kiểm & bằng chứng

- `api/openapi.yaml`: **OpenAPI 3.1 hợp lệ** (YAML parse đạt; **0 `$ref` chưa phân giải**; **124/124 thao tác có
  `x-perm`**; **0 mã PERM ngoài BA-04**). Kiểm bằng script `yaml.safe_load` + rà cột `x-perm`/`$ref`. Bổ sung đợt
  rà soát: endpoint 2FA `/xac-thuc/2yt/*` (F-S2-01), trình lại `/bo-ho-so/{id}/trinh-lai` (MN-02); sửa `x-perm`
  `.../dong-phien`→`PERM.VII.5.UPDATE` (F-S2-04), `DELETE /bo-ho-so/{id}`→`PERM.I.5.DISCARD` (MN-01).
- **Mọi cổng lõi SD-02** có path tương ứng (§5).
- **DataGrid whitelist cho 13 loại lưới** (§2.4) ≥ 4 theo yêu cầu; tài liệu/dự án/người dùng/vai trò/nhật ký đều
  có; nêu rõ **tham số hoá** + **AND DataScopeFilter sau bộ lọc người dùng** + **tra cứu bỏ dấu `*_kd`**.
- Lỗi **RFC 9457** thống nhất (§1.5) dùng ở mọi response lỗi.

## 7. Câu hỏi mở / để lại

- **CH-S2-09** còn mở: `du_an.don_vi_id` ↔ nút tổ chức cho `PROJECT_ORG`; ảnh hưởng `DataScopeFilter` lưới
  `du-an` khi lọc theo nhánh ORG. Chốt trước khi cố định ánh xạ cột `don_vi_id`.
- **CH-S2-08** (đa pháp nhân): có cần tham số `phapNhanId` trong `YeuCauLuoi`/PDP để giới hạn hiển thị chéo pháp
  nhân không — chờ chốt quy tắc.
- **Để lại SD-05:** (a) endpoint hồ sơ cá nhân/thông báo VIII.2 chi tiết (profile, kênh nhận, theo dõi, yêu
  thích); (b) các endpoint danh mục VI.\* còn lại (dùng chung khuôn `.../tra-cuu` + CRUD + import/export) — liệt
  kê đủ trong migration seed; (c) callback tích hợp đợt 2/3; (d) cấu hình `Makefile.local` (MIGRATE_TEST_CMD),
  migration seed vai trò/tham số/danh mục nền, 3 vai trò CSDL (serve/worker/migration).
