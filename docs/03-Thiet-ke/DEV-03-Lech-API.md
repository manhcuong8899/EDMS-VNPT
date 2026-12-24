# DEV-03 — Nhật ký lệch API (so với `api/openapi.yaml`)

Ghi các điểm hiện thực lệch khỏi đặc tả OpenAPI đã baseline, kèm lý do + đề xuất đồng bộ.

## Đợt 1 — slice Hồ sơ/Tài liệu/Tệp

### L-01. Tải xuống tài liệu: định tuyến theo TÀI LIỆU thay vì theo TỆP
- **OpenAPI:** `GET /tep/{id}/url-tai` (tham số `id` = id tệp) trả URL ký; kiểm
  `PDP.Authorize(PERM.I.6.DOWNLOAD, scope)` trước khi ký.
- **Hiện thực:** `GET /tai-lieu/{id}/url-tai` (id = id **tài liệu**) trả URL ký, cộng
  `GET /tai-lieu/{id}/tai-xuong?exp&sig` để **stream** nội dung (URL ký hết hạn 15' hoặc kiểm
  quyền trực tiếp từ phiên).
- **Lý do:** phạm vi phân quyền tải xuống là ĐỐI TƯỢNG TÀI LIỆU (DOC scope), không phải khoá
  tệp. Một tệp (`tep_luu_tru`) có thể được nhiều phiên bản/tài liệu tham chiếu ⇒ ánh xạ ngược
  tệp→tài liệu không đơn trị; định tuyến theo tài liệu cho kiểm quyền máy chủ chính xác, chống
  IDOR/BOLA. Gateway `tep` vẫn stream theo `tepId` nội bộ (module `hoso` phân giải phiên bản
  hiện tại → `tepId`).
- **Bảo mật giữ nguyên:** kiểm `PERM.I.6.DOWNLOAD` (Lớp 1) + phạm vi DOC (Lớp 2) TRƯỚC khi phát
  URL ký; URL ký bằng HMAC (`baomat.Khoa`), hạn 15'; phản hồi `Cache-Control: no-store`,
  `X-Content-Type-Options: nosniff`, `Content-Disposition` tên tệp đã làm sạch.
- **Đề xuất đồng bộ:** cập nhật OpenAPI sang `/tai-lieu/{id}/url-tai` + `/tai-lieu/{id}/tai-xuong`;
  giữ `/tep/{id}/url-tai` cho các tệp không thuộc tài liệu (đính kèm bình luận…) ở đợt sau.

### L-02. Thêm phiên bản tài liệu: đường dẫn
- **OpenAPI:** `POST /tai-lieu/{id}/phien-ban` (I.6.05). **Hiện thực:** trùng khớp. (không lệch)

### Chưa hiện thực trong slice này (đã nêu phạm vi, không phải lệch)
- `/du-an/{id}/thanh-vien*`, `/thu-muc/{id}/di-chuyen`, `/thu-muc/{id}/quyen`,
  `/tai-lieu/{id}/tra-tep` (check-in), import/export Excel tài liệu, `/tai-lieu/nhap-excel` —
  thuộc đợt/slice sau; quyền đã khai báo sẵn để phân quyền nhất quán.

### L-03. CRUD cây tổ chức (bổ sung cho giao diện, chưa có trong baseline OpenAPI)
Giao diện quản trị cần thao tác trực tiếp trên cây đơn vị (người dùng yêu cầu cấu hình cơ cấu
tổ chức linh hoạt, không chỉ qua Excel). Thêm:
- `POST /api/to-chuc` (VI.14.CREATE) — tạo đơn vị, tính ltree từ cha trong giao dịch.
- `PUT /api/to-chuc/{id}` (VI.14.UPDATE) — sửa tên/mã/loại cấp.
- `POST /api/to-chuc/{id}/di-chuyen` (VI.14.UPDATE) — đổi cha, tính lại ltree toàn bộ hậu duệ, chặn chuyển vào hậu duệ (chống vòng → 409).
- `POST /api/to-chuc/{id}/ngung` (VI.14.TOGGLE_ACTIVE) — ngừng/khôi phục; chặn khi còn người/dự án gắn (409).

### L-04. Đọc/sửa/gán định nghĩa quy trình + theo dõi (IV.1/IV.2/IV.3/II.2)
Giao diện cấu hình luồng cần đọc/sửa định nghĩa đã có và gán cho dự án.
- `POST /quy-trinh/tra-cuu` (IV.1.VIEW) — lưới định nghĩa; `GET /quy-trinh/{id}` (IV.1.VIEW) — định nghĩa + bước + chuyển tiếp.
- `PUT|DELETE /quy-trinh/{id}/buoc/{buocId}`, `DELETE /quy-trinh/{id}/chuyen-tiep/{ctId}` (IV.2.UPDATE/DELETE) — chỉ cho bản DRAFT.
- `POST /quy-trinh/{id}/phien-ban-moi` (IV.1.CREATE) — nhân bản sang DRAFT mới khi định nghĩa đã dùng (giữ bất biến cho thể hiện đang chạy — ADR-014).
- `PUT /du-an/{id}/quy-trinh`, `PUT /bo-ho-so/{id}/quy-trinh` (IV.3.UPDATE) — chỉ gán bản ACTIVE.
- `GET /bo-ho-so/{id}/the-hien` (II.2.TRACK) — tiến trình thể hiện + nhiệm vụ/ai xử lý.
- `GET /nhiem-vu/{id}` — bổ sung trả `loaiBuoc`/`cheDo`/`buocThuTu` để UI hiện đúng nhãn hành động.
- Sửa lỗi tiềm ẩn: `POST /quy-trinh` (TaoDinhNghia) dùng `$1` ở hai ngữ cảnh kiểu khác nhau → ép `$1::text`.

### L-05. Phát hành: hẹn giờ + phát hành cho tôi (III.2/III.3)
- `POST /bo-ho-so/{id}/hen-phat-hanh` (III.2.SCHEDULE_RELEASE) — phiếu SCHEDULED + đặt tác vụ nền qua taskqueue.
- `POST /phat-hanh/{id}/huy-hen` (III.2.CANCEL_SCHEDULE).
- `POST /phat-hanh/cho-toi/tra-cuu` (III.3.VIEW) — phạm vi cá nhân theo người nhận (áp ở máy chủ).
- `POST /phat-hanh/{id}/xac-nhan-nhan` (III.3.ACK_RECEIPT) — alias của `/phat-hanh/{id}/xac-nhan`.
- Để lại: worker thực thi tác vụ `SCHEDULE_RELEASE` khi tới hạn (khung taskqueue đã sẵn); nhập tài khoản từ Excel (VII.1.08) — nhạy cảm bảo mật, làm luồng riêng sau.
