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
