-- =====================================================================
-- EDMS — ĐỢT 1 — V2: DỮ LIỆU NỀN (seed)
-- Tài liệu thiết kế: SD-05-Ha-tang-Van-hanh.md ; nối tiếp csdl/schema.sql
-- Chạy SAU schema.sql trên cùng CSDL (PostgreSQL 17; kiểm trên 16 trước G).
--   psql -v ON_ERROR_STOP=1 -f schema.sql -f V2__du_lieu_nen.sql
-- Nội dung: danh mục QUYỀN (registry, sinh từ BA-04-quyen.csv — 273 mã),
--   vai trò chuẩn + gán quyền MẪU, 3 vai trò CSDL quyền tối thiểu (ghi chú/SQL),
--   tham số hệ thống, danh mục nền (loại cấp tổ chức, chức danh, vai trò dự án,
--   danh mục dùng chung, mã kết quả kiểm tra VI.19, mẫu dấu VI.13), ngày lễ mẫu,
--   tài khoản quản trị khởi tạo (KHÓA tới khi đặt mật khẩu lúc cài — ADR-012).
-- Idempotent: dùng ON CONFLICT DO NOTHING/UPDATE để chạy lại không lỗi.
-- Nguyên tắc (ADR-002/004): KHÔNG nhúng quy tắc nghiệp vụ; KHÔNG nhúng bí mật
--   dùng chung — mật khẩu/khoá sinh tại nơi cài.
-- =====================================================================

begin;

-- ---------------------------------------------------------------------
-- 0. GHI CHÚ — 3 VAI TRÒ CSDL QUYỀN TỐI THIỂU (ADR-008 F-08)
--    KHÔNG tạo trong migration lược đồ/seed (cần quyền cao + mật khẩu sinh tại
--    nơi cài). DBA chạy khối dưới MỘT LẦN khi cài đặt, đặt mật khẩu riêng từng
--    nơi cài (ADR-012: không dùng bí mật dùng chung). Giữ ở đây làm nguồn chuẩn.
--
--    -- a) serve: đọc/ghi nghiệp vụ; KHÔNG sửa/xoá bảng nhật ký (append-only).
--    CREATE ROLE edms_serve LOGIN PASSWORD :'serve_pwd';
--    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO edms_serve;
--    GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO edms_serve;
--    REVOKE UPDATE, DELETE, TRUNCATE ON nhat_ky_thao_tac, nhat_ky_truy_cap FROM edms_serve;
--    -- (serve chỉ INSERT vào bảng nhật ký; trigger f_chan_sua_xoa chặn sửa/xoá)
--
--    -- b) worker: như serve cho tác vụ nền (hàng đợi/chuyển đổi/phát hành).
--    CREATE ROLE edms_worker LOGIN PASSWORD :'worker_pwd';
--    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO edms_worker;
--    GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO edms_worker;
--    REVOKE UPDATE, DELETE, TRUNCATE ON nhat_ky_thao_tac, nhat_ky_truy_cap FROM edms_worker;
--
--    -- c) migration: chủ sở hữu lược đồ (DDL); chỉ dùng khi nâng cấp, không chạy app.
--    CREATE ROLE edms_migrate LOGIN PASSWORD :'migrate_pwd';
--    GRANT ALL PRIVILEGES ON SCHEMA public TO edms_migrate;
--    GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO edms_migrate;
--    -- Mặc định cấp cho bảng tạo sau: ALTER DEFAULT PRIVILEGES ... (DBA bổ sung).
-- ---------------------------------------------------------------------

-- =====================================================================
-- 1. DANH MỤC QUYỀN (registry) — 273 mã PERM.* sinh từ BA-04-quyen.csv
--    Khi chạy thật, mỗi module tự đồng bộ lại khi khởi động (REQ-09); seed này
--    bảo đảm admin cấu hình được ngay sau cài. module = module khai báo quyền.
-- =====================================================================
insert into quyen(ma, phan_he, nhom, thao_tac, mo_ta, module) values
  ('PERM.I.1.VIEW','I','I.1','VIEW','Dự án trên EDMS — Xem / Tra cứu','hoso'),
  ('PERM.I.1.CREATE_PROJECT','I','I.1','CREATE_PROJECT','Dự án trên EDMS — Khởi tạo dự án','hoso'),
  ('PERM.I.1.UPDATE','I','I.1','UPDATE','Dự án trên EDMS — Sửa / Cập nhật / Cấu hình','hoso'),
  ('PERM.I.1.CHANGE_STATE','I','I.1','CHANGE_STATE','Dự án trên EDMS — Chuyển trạng thái dự án','hoso'),
  ('PERM.I.1.EXPORT_EXCEL','I','I.1','EXPORT_EXCEL','Dự án trên EDMS — Xuất Excel / Export','hoso'),
  ('PERM.I.2.VIEW','I','I.2','VIEW','Thành viên dự án — Xem / Tra cứu','hoso'),
  ('PERM.I.2.CREATE','I','I.2','CREATE','Thành viên dự án — Thêm / Tạo mới','hoso'),
  ('PERM.I.2.UPDATE','I','I.2','UPDATE','Thành viên dự án — Sửa / Cập nhật / Cấu hình','hoso'),
  ('PERM.I.2.DELETE','I','I.2','DELETE','Thành viên dự án — Xoá / Gỡ','hoso'),
  ('PERM.I.2.IMPORT_EXCEL','I','I.2','IMPORT_EXCEL','Thành viên dự án — Nhập Excel / Nhập dữ liệu','hoso'),
  ('PERM.I.2.EXPORT_EXCEL','I','I.2','EXPORT_EXCEL','Thành viên dự án — Xuất Excel / Export','hoso'),
  ('PERM.I.3.VIEW','I','I.3','VIEW','Cây thư mục dự án — Xem / Tra cứu','hoso'),
  ('PERM.I.3.CREATE','I','I.3','CREATE','Cây thư mục dự án — Thêm / Tạo mới','hoso'),
  ('PERM.I.3.UPDATE','I','I.3','UPDATE','Cây thư mục dự án — Sửa / Cập nhật / Cấu hình','hoso'),
  ('PERM.I.3.DELETE','I','I.3','DELETE','Cây thư mục dự án — Xoá / Gỡ','hoso'),
  ('PERM.I.4.VIEW','I','I.4','VIEW','Phân quyền thư mục và bộ hồ sơ — Xem / Tra cứu','hoso'),
  ('PERM.I.4.CREATE','I','I.4','CREATE','Phân quyền thư mục và bộ hồ sơ — Thêm / Tạo mới','hoso'),
  ('PERM.I.4.UPDATE','I','I.4','UPDATE','Phân quyền thư mục và bộ hồ sơ — Sửa / Cập nhật / Cấu hình','hoso'),
  ('PERM.I.4.INHERIT_TOGGLE','I','I.4','INHERIT_TOGGLE','Phân quyền thư mục và bộ hồ sơ — Ngắt / Khôi phục kế thừa quyền','hoso'),
  ('PERM.I.5.VIEW','I','I.5','VIEW','Bộ hồ sơ — Xem / Tra cứu','hoso'),
  ('PERM.I.5.CREATE','I','I.5','CREATE','Bộ hồ sơ — Thêm / Tạo mới','hoso'),
  ('PERM.I.5.UPDATE','I','I.5','UPDATE','Bộ hồ sơ — Sửa / Cập nhật / Cấu hình','hoso'),
  ('PERM.I.5.TOGGLE_ACTIVE','I','I.5','TOGGLE_ACTIVE','Bộ hồ sơ — Kích hoạt / Ngừng sử dụng','hoso'),
  ('PERM.I.5.DELETE','I','I.5','DELETE','Bộ hồ sơ — Xoá / Gỡ','hoso'),
  ('PERM.I.5.EXPORT_EXCEL','I','I.5','EXPORT_EXCEL','Bộ hồ sơ — Xuất Excel / Export','hoso'),
  ('PERM.I.5.MANAGE','I','I.5','MANAGE','Bộ hồ sơ — Quản lý mục con','hoso'),
  ('PERM.I.5.DISCARD','I','I.5','DISCARD','Bộ hồ sơ — Huỷ bản nháp','hoso'),
  ('PERM.I.6.VIEW','I','I.6','VIEW','Tài liệu trong bộ hồ sơ — Xem / Tra cứu','tailieu'),
  ('PERM.I.6.UPLOAD','I','I.6','UPLOAD','Tài liệu trong bộ hồ sơ — Tải lên tệp','tailieu'),
  ('PERM.I.6.UPDATE','I','I.6','UPDATE','Tài liệu trong bộ hồ sơ — Sửa / Cập nhật / Cấu hình','tailieu'),
  ('PERM.I.6.PRINT','I','I.6','PRINT','Tài liệu trong bộ hồ sơ — In','tailieu'),
  ('PERM.I.6.IMPORT_EXCEL','I','I.6','IMPORT_EXCEL','Tài liệu trong bộ hồ sơ — Nhập Excel / Nhập dữ liệu','tailieu'),
  ('PERM.I.6.EXPORT_EXCEL','I','I.6','EXPORT_EXCEL','Tài liệu trong bộ hồ sơ — Xuất Excel / Export','tailieu'),
  ('PERM.I.6.CHECKOUT','I','I.6','CHECKOUT','Tài liệu trong bộ hồ sơ — Khoá sửa (check-out)','tailieu'),
  ('PERM.I.6.CHECKIN','I','I.6','CHECKIN','Tài liệu trong bộ hồ sơ — Trả tệp (check-in)','tailieu'),
  ('PERM.I.6.FORCE_UNLOCK','I','I.6','FORCE_UNLOCK','Tài liệu trong bộ hồ sơ — Buộc mở khoá','tailieu'),
  ('PERM.I.6.DELETE','I','I.6','DELETE','Tài liệu trong bộ hồ sơ — Xoá / Gỡ','tailieu'),
  ('PERM.I.6.DOWNLOAD','I','I.6','DOWNLOAD','Tài liệu trong bộ hồ sơ — Tải tệp xuống','tailieu'),
  ('PERM.I.6.CONFIG','I','I.6','CONFIG','Tài liệu trong bộ hồ sơ — Khai báo / Cấu hình','tailieu'),
  ('PERM.I.7.VIEW','I','I.7','VIEW','Phiên bản và lịch sử — Xem / Tra cứu','tailieu'),
  ('PERM.I.7.RESTORE_VER','I','I.7','RESTORE_VER','Phiên bản và lịch sử — Khôi phục phiên bản cũ','tailieu'),
  ('PERM.I.7.COMPARE','I','I.7','COMPARE','Phiên bản và lịch sử — So sánh phiên bản','tailieu'),
  ('PERM.I.7.EXPORT_EXCEL','I','I.7','EXPORT_EXCEL','Phiên bản và lịch sử — Xuất Excel / Export','tailieu'),
  ('PERM.I.8.VIEW','I','I.8','VIEW','Xem trực tuyến bản vẽ, mô hình — Xem / Tra cứu','tailieu'),
  ('PERM.I.8.MEASURE','I','I.8','MEASURE','Xem trực tuyến bản vẽ, mô hình — Đo trên bản vẽ / mô hình','tailieu'),
  ('PERM.I.8.PRINT','I','I.8','PRINT','Xem trực tuyến bản vẽ, mô hình — In','tailieu'),
  ('PERM.I.10.VIEW','I','I.10','VIEW','Thùng rác dự án — Xem / Tra cứu','hoso'),
  ('PERM.I.10.RESTORE','I','I.10','RESTORE','Thùng rác dự án — Khôi phục mục đã xoá','hoso'),
  ('PERM.I.10.DELETE','I','I.10','DELETE','Thùng rác dự án — Xoá / Gỡ','hoso'),
  ('PERM.I.10.PURGE','I','I.10','PURGE','Thùng rác dự án — Xoá vĩnh viễn','hoso'),
  ('PERM.II.1.PRECHECK_SUBMIT','II','II.1','PRECHECK_SUBMIT','Trình bộ hồ sơ — Kiểm tra điều kiện trình','quytrinh'),
  ('PERM.II.1.SUBMIT','II','II.1','SUBMIT','Trình bộ hồ sơ — Trình vào quy trình','quytrinh'),
  ('PERM.II.1.RESUBMIT','II','II.1','RESUBMIT','Trình bộ hồ sơ — Trình lại','quytrinh'),
  ('PERM.II.1.RETURN','II','II.1','RETURN','Trình bộ hồ sơ — Trả lại','quytrinh'),
  ('PERM.II.1.WITHDRAW','II','II.1','WITHDRAW','Trình bộ hồ sơ — Thu hồi','quytrinh'),
  ('PERM.II.2.VIEW','II','II.2','VIEW','Việc của tôi — Xem / Tra cứu','quytrinh'),
  ('PERM.II.2.TRACK','II','II.2','TRACK','Việc của tôi — Theo dõi','quytrinh'),
  ('PERM.II.3.OPEN_TASK','II','II.3','OPEN_TASK','Xử lý bước kiểm tra – phê duyệt — Mở hồ sơ cần xử lý','quytrinh'),
  ('PERM.II.3.APPROVE_PASS','II','II.3','APPROVE_PASS','Xử lý bước kiểm tra – phê duyệt — Duyệt Đạt / chuyển bước','quytrinh'),
  ('PERM.II.3.RETURN','II','II.3','RETURN','Xử lý bước kiểm tra – phê duyệt — Trả lại','quytrinh'),
  ('PERM.II.4.REVIEW_ADD','II','II.4','REVIEW_ADD','Ý kiến kiểm tra — Thêm ý kiến kiểm tra','binhluan'),
  ('PERM.II.4.CREATE','II','II.4','CREATE','Ý kiến kiểm tra — Thêm / Tạo mới','binhluan'),
  ('PERM.II.4.REVIEW_EDIT','II','II.4','REVIEW_EDIT','Ý kiến kiểm tra — Sửa ý kiến','binhluan'),
  ('PERM.II.4.REVIEW_DELETE','II','II.4','REVIEW_DELETE','Ý kiến kiểm tra — Xoá ý kiến','binhluan'),
  ('PERM.II.4.UPDATE','II','II.4','UPDATE','Ý kiến kiểm tra — Sửa / Cập nhật / Cấu hình','binhluan'),
  ('PERM.II.4.VIEW','II','II.4','VIEW','Ý kiến kiểm tra — Xem / Tra cứu','binhluan'),
  ('PERM.II.4.REVIEW_REPLY','II','II.4','REVIEW_REPLY','Ý kiến kiểm tra — Phản hồi ý kiến','binhluan'),
  ('PERM.II.4.REVIEW_CLOSE','II','II.4','REVIEW_CLOSE','Ý kiến kiểm tra — Đóng / Mở lại ý kiến','binhluan'),
  ('PERM.II.4.EXPORT','II','II.4','EXPORT','Ý kiến kiểm tra — Xuất phiếu ý kiến','binhluan'),
  ('PERM.II.5.DELEGATE_CREATE','II','II.5','DELEGATE_CREATE','Điều phối công việc — Tạo uỷ quyền','quytrinh'),
  ('PERM.II.5.DELEGATE_MANAGE','II','II.5','DELEGATE_MANAGE','Điều phối công việc — Tra cứu / Huỷ uỷ quyền','quytrinh'),
  ('PERM.II.5.VIEW','II','II.5','VIEW','Điều phối công việc — Xem / Tra cứu','quytrinh'),
  ('PERM.II.5.REASSIGN','II','II.5','REASSIGN','Điều phối công việc — Chuyển người xử lý','quytrinh'),
  ('PERM.II.5.TRANSFER_LEAD','II','II.5','TRANSFER_LEAD','Điều phối công việc — Chuyển quyền chủ trì','quytrinh'),
  ('PERM.II.6.COMMENT_EDIT','II','II.6','COMMENT_EDIT','Bình luận trực tiếp trên tài liệu (bắt buộc) — Sửa bình luận','binhluan'),
  ('PERM.II.6.COMMENT_ADD','II','II.6','COMMENT_ADD','Bình luận trực tiếp trên tài liệu (bắt buộc) — Thêm bình luận trên tài liệu','binhluan'),
  ('PERM.II.6.UPDATE','II','II.6','UPDATE','Bình luận trực tiếp trên tài liệu (bắt buộc) — Sửa / Cập nhật / Cấu hình','binhluan'),
  ('PERM.II.6.COMMENT_REPLY','II','II.6','COMMENT_REPLY','Bình luận trực tiếp trên tài liệu (bắt buộc) — Trả lời / nhắc tên trong bình luận','binhluan'),
  ('PERM.II.6.COMMENT_ASSIGN','II','II.6','COMMENT_ASSIGN','Bình luận trực tiếp trên tài liệu (bắt buộc) — Giao người xử lý bình luận','binhluan'),
  ('PERM.II.6.COMMENT_SCOPE','II','II.6','COMMENT_SCOPE','Bình luận trực tiếp trên tài liệu (bắt buộc) — Đặt phạm vi nhìn thấy bình luận','binhluan'),
  ('PERM.II.6.COMMENT_DELETE','II','II.6','COMMENT_DELETE','Bình luận trực tiếp trên tài liệu (bắt buộc) — Xoá bình luận','binhluan'),
  ('PERM.II.6.COMMENT_CLOSE','II','II.6','COMMENT_CLOSE','Bình luận trực tiếp trên tài liệu (bắt buộc) — Đóng / Mở lại bình luận','binhluan'),
  ('PERM.II.6.COMMENT_VIEW','II','II.6','COMMENT_VIEW','Bình luận trực tiếp trên tài liệu (bắt buộc) — Xem / lọc bình luận','binhluan'),
  ('PERM.II.6.COMMENT_LIVE','II','II.6','COMMENT_LIVE','Bình luận trực tiếp trên tài liệu (bắt buộc) — Nhận bình luận tức thời','binhluan'),
  ('PERM.II.6.COMMENT_CARRY','II','II.6','COMMENT_CARRY','Bình luận trực tiếp trên tài liệu (bắt buộc) — Chuyển bình luận sang phiên bản mới','binhluan'),
  ('PERM.II.6.COMMENT_CONVERT','II','II.6','COMMENT_CONVERT','Bình luận trực tiếp trên tài liệu (bắt buộc) — Chuyển bình luận thành ý kiến/RFI','binhluan'),
  ('PERM.II.6.EXPORT','II','II.6','EXPORT','Bình luận trực tiếp trên tài liệu (bắt buộc) — Xuất PDF kèm bình luận','binhluan'),
  ('PERM.II.6.IMPORT','II','II.6','IMPORT','Bình luận trực tiếp trên tài liệu (bắt buộc) — Nhập bình luận (BCF)','binhluan'),
  ('PERM.II.6.COMMENT_TOGGLE','II','II.6','COMMENT_TOGGLE','Bình luận trực tiếp trên tài liệu (bắt buộc) — Bật / Tắt bình luận','binhluan'),
  ('PERM.III.1.VIEW','III','III.1','VIEW','Tiếp nhận hồ sơ chờ phát hành — Xem / Tra cứu','hoso'),
  ('PERM.III.1.PRECHECK_RELEASE','III','III.1','PRECHECK_RELEASE','Tiếp nhận hồ sơ chờ phát hành — Kiểm tra điều kiện phát hành','hoso'),
  ('PERM.III.1.RELEASE_CONFIRM','III','III.1','RELEASE_CONFIRM','Tiếp nhận hồ sơ chờ phát hành — Xác nhận đủ điều kiện phát hành','hoso'),
  ('PERM.III.1.RETURN','III','III.1','RETURN','Tiếp nhận hồ sơ chờ phát hành — Trả lại','hoso'),
  ('PERM.III.2.RELEASE','III','III.2','RELEASE','Phát hành — Phát hành','hoso'),
  ('PERM.III.2.SCHEDULE_RELEASE','III','III.2','SCHEDULE_RELEASE','Phát hành — Hẹn giờ phát hành','hoso'),
  ('PERM.III.2.CANCEL_SCHEDULE','III','III.2','CANCEL_SCHEDULE','Phát hành — Huỷ hẹn giờ phát hành','hoso'),
  ('PERM.III.2.REVOKE_RELEASE','III','III.2','REVOKE_RELEASE','Phát hành — Huỷ hiệu lực hồ sơ đã phát hành','hoso'),
  ('PERM.III.3.VIEW','III','III.3','VIEW','Hồ sơ được phát hành cho tôi — Xem / Tra cứu','hoso'),
  ('PERM.III.3.ACK_RECEIPT','III','III.3','ACK_RECEIPT','Hồ sơ được phát hành cho tôi — Xác nhận đã nhận hồ sơ','hoso'),
  ('PERM.III.4.VIEW','III','III.4','VIEW','Sổ phát hành — Xem / Tra cứu','hoso'),
  ('PERM.III.4.EXPORT_EXCEL','III','III.4','EXPORT_EXCEL','Sổ phát hành — Xuất Excel / Export','hoso'),
  ('PERM.III.4.PRINT','III','III.4','PRINT','Sổ phát hành — In','hoso'),
  ('PERM.III.4.REMIND','III','III.4','REMIND','Sổ phát hành — Nhắc người nhận','hoso'),
  ('PERM.IV.1.VIEW','IV','IV.1','VIEW','Danh sách quy trình — Xem / Tra cứu','quytrinh'),
  ('PERM.IV.1.CREATE','IV','IV.1','CREATE','Danh sách quy trình — Thêm / Tạo mới','quytrinh'),
  ('PERM.IV.1.UPDATE','IV','IV.1','UPDATE','Danh sách quy trình — Sửa / Cập nhật / Cấu hình','quytrinh'),
  ('PERM.IV.1.TOGGLE_ACTIVE','IV','IV.1','TOGGLE_ACTIVE','Danh sách quy trình — Kích hoạt / Ngừng sử dụng','quytrinh'),
  ('PERM.IV.1.DELETE','IV','IV.1','DELETE','Danh sách quy trình — Xoá / Gỡ','quytrinh'),
  ('PERM.IV.2.CREATE','IV','IV.2','CREATE','Cấu hình bước quy trình — Thêm / Tạo mới','quytrinh'),
  ('PERM.IV.2.UPDATE','IV','IV.2','UPDATE','Cấu hình bước quy trình — Sửa / Cập nhật / Cấu hình','quytrinh'),
  ('PERM.IV.2.DELETE','IV','IV.2','DELETE','Cấu hình bước quy trình — Xoá / Gỡ','quytrinh'),
  ('PERM.IV.2.RESUBMIT','IV','IV.2','RESUBMIT','Cấu hình bước quy trình — Trình lại','quytrinh'),
  ('PERM.IV.2.RETURN','IV','IV.2','RETURN','Cấu hình bước quy trình — Trả lại','quytrinh'),
  ('PERM.IV.2.VALIDATE','IV','IV.2','VALIDATE','Cấu hình bước quy trình — Kiểm tra hợp lệ','quytrinh'),
  ('PERM.IV.3.SUBMIT','IV','IV.3','SUBMIT','Áp dụng quy trình cho dự án — Trình vào quy trình','quytrinh'),
  ('PERM.IV.3.UPDATE','IV','IV.3','UPDATE','Áp dụng quy trình cho dự án — Sửa / Cập nhật / Cấu hình','quytrinh'),
  ('PERM.IV.3.IMPORT_EXCEL','IV','IV.3','IMPORT_EXCEL','Áp dụng quy trình cho dự án — Nhập Excel / Nhập dữ liệu','quytrinh'),
  ('PERM.IV.3.EXPORT_EXCEL','IV','IV.3','EXPORT_EXCEL','Áp dụng quy trình cho dự án — Xuất Excel / Export','quytrinh'),
  ('PERM.VI.1.VIEW','VI','VI.1','VIEW','Danh mục dự án — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.1.CREATE','VI','VI.1','CREATE','Danh mục dự án — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.1.UPDATE','VI','VI.1','UPDATE','Danh mục dự án — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.1.TOGGLE_ACTIVE','VI','VI.1','TOGGLE_ACTIVE','Danh mục dự án — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.1.DELETE','VI','VI.1','DELETE','Danh mục dự án — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.1.IMPORT_EXCEL','VI','VI.1','IMPORT_EXCEL','Danh mục dự án — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.1.EXPORT_EXCEL','VI','VI.1','EXPORT_EXCEL','Danh mục dự án — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.2.VIEW','VI','VI.2','VIEW','Danh mục giai đoạn thiết kế — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.2.CREATE','VI','VI.2','CREATE','Danh mục giai đoạn thiết kế — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.2.UPDATE','VI','VI.2','UPDATE','Danh mục giai đoạn thiết kế — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.2.TOGGLE_ACTIVE','VI','VI.2','TOGGLE_ACTIVE','Danh mục giai đoạn thiết kế — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.2.DELETE','VI','VI.2','DELETE','Danh mục giai đoạn thiết kế — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.2.EXPORT_EXCEL','VI','VI.2','EXPORT_EXCEL','Danh mục giai đoạn thiết kế — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.3.VIEW','VI','VI.3','VIEW','Danh mục hạng mục — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.3.CREATE','VI','VI.3','CREATE','Danh mục hạng mục — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.3.UPDATE','VI','VI.3','UPDATE','Danh mục hạng mục — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.3.TOGGLE_ACTIVE','VI','VI.3','TOGGLE_ACTIVE','Danh mục hạng mục — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.3.DELETE','VI','VI.3','DELETE','Danh mục hạng mục — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.3.IMPORT_EXCEL','VI','VI.3','IMPORT_EXCEL','Danh mục hạng mục — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.3.EXPORT_EXCEL','VI','VI.3','EXPORT_EXCEL','Danh mục hạng mục — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.4.VIEW','VI','VI.4','VIEW','Danh mục bộ môn — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.4.CREATE','VI','VI.4','CREATE','Danh mục bộ môn — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.4.UPDATE','VI','VI.4','UPDATE','Danh mục bộ môn — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.4.TOGGLE_ACTIVE','VI','VI.4','TOGGLE_ACTIVE','Danh mục bộ môn — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.4.DELETE','VI','VI.4','DELETE','Danh mục bộ môn — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.4.IMPORT_EXCEL','VI','VI.4','IMPORT_EXCEL','Danh mục bộ môn — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.4.EXPORT_EXCEL','VI','VI.4','EXPORT_EXCEL','Danh mục bộ môn — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.5.VIEW','VI','VI.5','VIEW','Danh mục loại hồ sơ — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.5.CREATE','VI','VI.5','CREATE','Danh mục loại hồ sơ — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.5.UPDATE','VI','VI.5','UPDATE','Danh mục loại hồ sơ — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.5.TOGGLE_ACTIVE','VI','VI.5','TOGGLE_ACTIVE','Danh mục loại hồ sơ — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.5.DELETE','VI','VI.5','DELETE','Danh mục loại hồ sơ — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.5.IMPORT_EXCEL','VI','VI.5','IMPORT_EXCEL','Danh mục loại hồ sơ — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.5.EXPORT_EXCEL','VI','VI.5','EXPORT_EXCEL','Danh mục loại hồ sơ — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.6.VIEW','VI','VI.6','VIEW','Danh mục loại tài liệu — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.6.CREATE','VI','VI.6','CREATE','Danh mục loại tài liệu — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.6.UPDATE','VI','VI.6','UPDATE','Danh mục loại tài liệu — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.6.TOGGLE_ACTIVE','VI','VI.6','TOGGLE_ACTIVE','Danh mục loại tài liệu — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.6.DELETE','VI','VI.6','DELETE','Danh mục loại tài liệu — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.6.IMPORT_EXCEL','VI','VI.6','IMPORT_EXCEL','Danh mục loại tài liệu — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.6.EXPORT_EXCEL','VI','VI.6','EXPORT_EXCEL','Danh mục loại tài liệu — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.7.VIEW','VI','VI.7','VIEW','Danh mục mã mục đích sử dụng và mục đích phát hành — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.7.CREATE','VI','VI.7','CREATE','Danh mục mã mục đích sử dụng và mục đích phát hành — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.7.UPDATE','VI','VI.7','UPDATE','Danh mục mã mục đích sử dụng và mục đích phát hành — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.7.TOGGLE_ACTIVE','VI','VI.7','TOGGLE_ACTIVE','Danh mục mã mục đích sử dụng và mục đích phát hành — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.7.DELETE','VI','VI.7','DELETE','Danh mục mã mục đích sử dụng và mục đích phát hành — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.7.EXPORT_EXCEL','VI','VI.7','EXPORT_EXCEL','Danh mục mã mục đích sử dụng và mục đích phát hành — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.8.VIEW','VI','VI.8','VIEW','Danh mục tham số dùng chung — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.8.CREATE','VI','VI.8','CREATE','Danh mục tham số dùng chung — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.8.UPDATE','VI','VI.8','UPDATE','Danh mục tham số dùng chung — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.8.TOGGLE_ACTIVE','VI','VI.8','TOGGLE_ACTIVE','Danh mục tham số dùng chung — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.8.DELETE','VI','VI.8','DELETE','Danh mục tham số dùng chung — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.8.IMPORT_EXCEL','VI','VI.8','IMPORT_EXCEL','Danh mục tham số dùng chung — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.8.EXPORT_EXCEL','VI','VI.8','EXPORT_EXCEL','Danh mục tham số dùng chung — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.9.VIEW','VI','VI.9','VIEW','Lịch làm việc — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.9.CREATE','VI','VI.9','CREATE','Lịch làm việc — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.9.UPDATE','VI','VI.9','UPDATE','Lịch làm việc — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.9.DELETE','VI','VI.9','DELETE','Lịch làm việc — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.10.VIEW','VI','VI.10','VIEW','Mẫu cấu trúc dự án — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.10.CREATE','VI','VI.10','CREATE','Mẫu cấu trúc dự án — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.10.UPDATE','VI','VI.10','UPDATE','Mẫu cấu trúc dự án — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.10.TOGGLE_ACTIVE','VI','VI.10','TOGGLE_ACTIVE','Mẫu cấu trúc dự án — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.10.DELETE','VI','VI.10','DELETE','Mẫu cấu trúc dự án — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.10.IMPORT_EXCEL','VI','VI.10','IMPORT_EXCEL','Mẫu cấu trúc dự án — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.10.EXPORT_EXCEL','VI','VI.10','EXPORT_EXCEL','Mẫu cấu trúc dự án — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.10.MANAGE','VI','VI.10','MANAGE','Mẫu cấu trúc dự án — Quản lý mục con','danhmuc'),
  ('PERM.VI.11.VIEW','VI','VI.11','VIEW','Quy tắc sinh mã hồ sơ, tài liệu — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.11.CREATE','VI','VI.11','CREATE','Quy tắc sinh mã hồ sơ, tài liệu — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.11.UPDATE','VI','VI.11','UPDATE','Quy tắc sinh mã hồ sơ, tài liệu — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.11.TOGGLE_ACTIVE','VI','VI.11','TOGGLE_ACTIVE','Quy tắc sinh mã hồ sơ, tài liệu — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.11.DELETE','VI','VI.11','DELETE','Quy tắc sinh mã hồ sơ, tài liệu — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.12.VIEW','VI','VI.12','VIEW','Quy tắc đặt tên tệp — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.12.CREATE','VI','VI.12','CREATE','Quy tắc đặt tên tệp — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.12.UPDATE','VI','VI.12','UPDATE','Quy tắc đặt tên tệp — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.12.TOGGLE_ACTIVE','VI','VI.12','TOGGLE_ACTIVE','Quy tắc đặt tên tệp — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.12.DELETE','VI','VI.12','DELETE','Quy tắc đặt tên tệp — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.12.TEST','VI','VI.12','TEST','Quy tắc đặt tên tệp — Chạy thử','danhmuc'),
  ('PERM.VI.13.VIEW','VI','VI.13','VIEW','Mẫu dấu phát hành — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.13.CREATE','VI','VI.13','CREATE','Mẫu dấu phát hành — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.13.UPDATE','VI','VI.13','UPDATE','Mẫu dấu phát hành — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.13.TOGGLE_ACTIVE','VI','VI.13','TOGGLE_ACTIVE','Mẫu dấu phát hành — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.13.DELETE','VI','VI.13','DELETE','Mẫu dấu phát hành — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.14.VIEW','VI','VI.14','VIEW','Cơ cấu tổ chức — Xem / Tra cứu','tochuc'),
  ('PERM.VI.14.CREATE','VI','VI.14','CREATE','Cơ cấu tổ chức — Thêm / Tạo mới','tochuc'),
  ('PERM.VI.14.UPDATE','VI','VI.14','UPDATE','Cơ cấu tổ chức — Sửa / Cập nhật / Cấu hình','tochuc'),
  ('PERM.VI.14.TOGGLE_ACTIVE','VI','VI.14','TOGGLE_ACTIVE','Cơ cấu tổ chức — Kích hoạt / Ngừng sử dụng','tochuc'),
  ('PERM.VI.14.DELETE','VI','VI.14','DELETE','Cơ cấu tổ chức — Xoá / Gỡ','tochuc'),
  ('PERM.VI.14.IMPORT_EXCEL','VI','VI.14','IMPORT_EXCEL','Cơ cấu tổ chức — Nhập Excel / Nhập dữ liệu','tochuc'),
  ('PERM.VI.14.EXPORT_EXCEL','VI','VI.14','EXPORT_EXCEL','Cơ cấu tổ chức — Xuất Excel / Export','tochuc'),
  ('PERM.VI.15.VIEW','VI','VI.15','VIEW','Danh mục định dạng tệp — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.15.CREATE','VI','VI.15','CREATE','Danh mục định dạng tệp — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.15.UPDATE','VI','VI.15','UPDATE','Danh mục định dạng tệp — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.15.TOGGLE_ACTIVE','VI','VI.15','TOGGLE_ACTIVE','Danh mục định dạng tệp — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.15.DELETE','VI','VI.15','DELETE','Danh mục định dạng tệp — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.15.IMPORT_EXCEL','VI','VI.15','IMPORT_EXCEL','Danh mục định dạng tệp — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.15.EXPORT_EXCEL','VI','VI.15','EXPORT_EXCEL','Danh mục định dạng tệp — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.16.VIEW','VI','VI.16','VIEW','Danh mục trường thông tin mô tả — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.16.CREATE','VI','VI.16','CREATE','Danh mục trường thông tin mô tả — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.16.UPDATE','VI','VI.16','UPDATE','Danh mục trường thông tin mô tả — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.16.TOGGLE_ACTIVE','VI','VI.16','TOGGLE_ACTIVE','Danh mục trường thông tin mô tả — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.16.DELETE','VI','VI.16','DELETE','Danh mục trường thông tin mô tả — Xoá / Gỡ','danhmuc'),
  ('PERM.VI.16.IMPORT_EXCEL','VI','VI.16','IMPORT_EXCEL','Danh mục trường thông tin mô tả — Nhập Excel / Nhập dữ liệu','danhmuc'),
  ('PERM.VI.16.EXPORT_EXCEL','VI','VI.16','EXPORT_EXCEL','Danh mục trường thông tin mô tả — Xuất Excel / Export','danhmuc'),
  ('PERM.VI.17.VIEW','VI','VI.17','VIEW','Hiển thị trạng thái hồ sơ — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.17.UPDATE','VI','VI.17','UPDATE','Hiển thị trạng thái hồ sơ — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.19.VIEW','VI','VI.19','VIEW','Danh mục mã kết quả kiểm tra — Xem / Tra cứu','danhmuc'),
  ('PERM.VI.19.CREATE','VI','VI.19','CREATE','Danh mục mã kết quả kiểm tra — Thêm / Tạo mới','danhmuc'),
  ('PERM.VI.19.UPDATE','VI','VI.19','UPDATE','Danh mục mã kết quả kiểm tra — Sửa / Cập nhật / Cấu hình','danhmuc'),
  ('PERM.VI.19.TOGGLE_ACTIVE','VI','VI.19','TOGGLE_ACTIVE','Danh mục mã kết quả kiểm tra — Kích hoạt / Ngừng sử dụng','danhmuc'),
  ('PERM.VI.19.DELETE','VI','VI.19','DELETE','Danh mục mã kết quả kiểm tra — Xoá / Gỡ','danhmuc'),
  ('PERM.VII.1.VIEW','VII','VII.1','VIEW','Tài khoản người dùng — Xem / Tra cứu','phanquyen'),
  ('PERM.VII.1.CREATE','VII','VII.1','CREATE','Tài khoản người dùng — Thêm / Tạo mới','phanquyen'),
  ('PERM.VII.1.UPDATE','VII','VII.1','UPDATE','Tài khoản người dùng — Sửa / Cập nhật / Cấu hình','phanquyen'),
  ('PERM.VII.1.TOGGLE_ACCOUNT','VII','VII.1','TOGGLE_ACCOUNT','Tài khoản người dùng — Kích hoạt / Vô hiệu hoá tài khoản','phanquyen'),
  ('PERM.VII.1.RESET_PWD','VII','VII.1','RESET_PWD','Tài khoản người dùng — Đặt lại mật khẩu / Mở khoá','phanquyen'),
  ('PERM.VII.1.IMPORT_EXCEL','VII','VII.1','IMPORT_EXCEL','Tài khoản người dùng — Nhập Excel / Nhập dữ liệu','phanquyen'),
  ('PERM.VII.1.EXPORT_EXCEL','VII','VII.1','EXPORT_EXCEL','Tài khoản người dùng — Xuất Excel / Export','phanquyen'),
  ('PERM.VII.2.VIEW','VII','VII.2','VIEW','Nhóm người dùng — Xem / Tra cứu','phanquyen'),
  ('PERM.VII.2.CREATE','VII','VII.2','CREATE','Nhóm người dùng — Thêm / Tạo mới','phanquyen'),
  ('PERM.VII.2.UPDATE','VII','VII.2','UPDATE','Nhóm người dùng — Sửa / Cập nhật / Cấu hình','phanquyen'),
  ('PERM.VII.2.TOGGLE_ACTIVE','VII','VII.2','TOGGLE_ACTIVE','Nhóm người dùng — Kích hoạt / Ngừng sử dụng','phanquyen'),
  ('PERM.VII.2.DELETE','VII','VII.2','DELETE','Nhóm người dùng — Xoá / Gỡ','phanquyen'),
  ('PERM.VII.2.IMPORT_EXCEL','VII','VII.2','IMPORT_EXCEL','Nhóm người dùng — Nhập Excel / Nhập dữ liệu','phanquyen'),
  ('PERM.VII.2.EXPORT_EXCEL','VII','VII.2','EXPORT_EXCEL','Nhóm người dùng — Xuất Excel / Export','phanquyen'),
  ('PERM.VII.3.VIEW','VII','VII.3','VIEW','Vai trò và phân quyền — Xem / Tra cứu','phanquyen'),
  ('PERM.VII.3.CREATE','VII','VII.3','CREATE','Vai trò và phân quyền — Thêm / Tạo mới','phanquyen'),
  ('PERM.VII.3.UPDATE','VII','VII.3','UPDATE','Vai trò và phân quyền — Sửa / Cập nhật / Cấu hình','phanquyen'),
  ('PERM.VII.3.TOGGLE_ACTIVE','VII','VII.3','TOGGLE_ACTIVE','Vai trò và phân quyền — Kích hoạt / Ngừng sử dụng','phanquyen'),
  ('PERM.VII.3.DELETE','VII','VII.3','DELETE','Vai trò và phân quyền — Xoá / Gỡ','phanquyen'),
  ('PERM.VII.3.EDIT_MATRIX','VII','VII.3','EDIT_MATRIX','Vai trò và phân quyền — Sửa ma trận quyền','phanquyen'),
  ('PERM.VII.3.ASSIGN_ROLE','VII','VII.3','ASSIGN_ROLE','Vai trò và phân quyền — Gán vai trò / phạm vi','phanquyen'),
  ('PERM.VII.3.REVOKE_ROLE','VII','VII.3','REVOKE_ROLE','Vai trò và phân quyền — Thu hồi vai trò / phạm vi','phanquyen'),
  ('PERM.VII.3.EXPORT_EXCEL','VII','VII.3','EXPORT_EXCEL','Vai trò và phân quyền — Xuất Excel / Export','phanquyen'),
  ('PERM.VII.4.VIEW','VII','VII.4','VIEW','Nhật ký — Xem / Tra cứu','platform'),
  ('PERM.VII.4.EXPORT_EXCEL','VII','VII.4','EXPORT_EXCEL','Nhật ký — Xuất Excel / Export','platform'),
  ('PERM.VII.4.RETRY','VII','VII.4','RETRY','Nhật ký — Chạy lại tác vụ','platform'),
  ('PERM.VII.5.VIEW','VII','VII.5','VIEW','Tham số, mẫu thông báo, phiên đăng nhập — Xem / Tra cứu','platform'),
  ('PERM.VII.5.UPDATE','VII','VII.5','UPDATE','Tham số, mẫu thông báo, phiên đăng nhập — Sửa / Cập nhật / Cấu hình','platform'),
  ('PERM.VII.5.DOWNLOAD','VII','VII.5','DOWNLOAD','Tham số, mẫu thông báo, phiên đăng nhập — Tải tệp xuống','platform'),
  ('PERM.VII.5.RESET_DEFAULT','VII','VII.5','RESET_DEFAULT','Tham số, mẫu thông báo, phiên đăng nhập — Khôi phục mặc định','platform'),
  ('PERM.VII.5.TEST','VII','VII.5','TEST','Tham số, mẫu thông báo, phiên đăng nhập — Chạy thử','platform'),
  ('PERM.VII.8.VIEW','VII','VII.8','VIEW','Vai trò dự án và mức quyền thư mục — Xem / Tra cứu','phanquyen'),
  ('PERM.VII.8.CREATE','VII','VII.8','CREATE','Vai trò dự án và mức quyền thư mục — Thêm / Tạo mới','phanquyen'),
  ('PERM.VII.8.UPDATE','VII','VII.8','UPDATE','Vai trò dự án và mức quyền thư mục — Sửa / Cập nhật / Cấu hình','phanquyen'),
  ('PERM.VII.8.TOGGLE_ACTIVE','VII','VII.8','TOGGLE_ACTIVE','Vai trò dự án và mức quyền thư mục — Kích hoạt / Ngừng sử dụng','phanquyen'),
  ('PERM.VII.8.DELETE','VII','VII.8','DELETE','Vai trò dự án và mức quyền thư mục — Xoá / Gỡ','phanquyen'),
  ('PERM.VIII.1.SELF','VIII','VIII.1','SELF','Đăng nhập và phiên làm việc — Tự phục vụ (mặc định mọi người dùng đã đăng nhập)','platform'),
  ('PERM.VIII.2.VIEW','VIII','VIII.2','VIEW','Thông tin cá nhân và thông báo — Xem / Tra cứu','platform'),
  ('PERM.VIII.2.UPDATE','VIII','VIII.2','UPDATE','Thông tin cá nhân và thông báo — Sửa / Cập nhật / Cấu hình','platform'),
  ('PERM.VIII.2.SELF','VIII','VIII.2','SELF','Thông tin cá nhân và thông báo — Tự phục vụ (mặc định mọi người dùng đã đăng nhập)','platform'),
  ('PERM.VIII.2.DELETE','VIII','VIII.2','DELETE','Thông tin cá nhân và thông báo — Xoá / Gỡ','platform'),
  ('PERM.IX.4.UPDATE','IX','IX.4','UPDATE','Tích hợp dịch vụ chuyển đổi, hiển thị mô hình — Sửa / Cập nhật / Cấu hình','tailieu'),
  ('PERM.IX.4.INTEGRATE','IX','IX.4','INTEGRATE','Tích hợp dịch vụ chuyển đổi, hiển thị mô hình — Gửi / Nhận qua dịch vụ ngoài','tailieu'),
  ('PERM.IX.4.VIEW','IX','IX.4','VIEW','Tích hợp dịch vụ chuyển đổi, hiển thị mô hình — Xem / Tra cứu','tailieu'),
  ('PERM.X.1.SYSTEM','X','X.1','SYSTEM','Dịch vụ nền tảng hệ thống — Dịch vụ tự động (hệ thống, không phân quyền người dùng)','platform')
on conflict (ma) do update
  set phan_he=excluded.phan_he, nhom=excluded.nhom, thao_tac=excluded.thao_tac,
      mo_ta=excluded.mo_ta, module=excluded.module, con_khai_bao=true, updated_at=now();

-- =====================================================================
-- 2. VAI TRÒ CHUẨN (hệ thống + dùng gán theo phạm vi) — he_thong=true: không xoá
-- =====================================================================
insert into vai_tro(ma, ten, he_thong, mo_ta) values
  ('QUAN_TRI_HE_THONG','Quản trị hệ thống', true,  'Tài khoản, phân quyền, cơ cấu tổ chức, nhật ký, tham số'),
  ('QUAN_TRI_NGHIEP_VU','Quản trị nghiệp vụ', true, 'Danh mục dùng chung, cấu hình quy trình'),
  ('QUAN_LY_DU_AN','Quản lý dự án', true, 'Quản trị dự án, thành viên, thùng rác, điều phối'),
  ('NGUOI_LAP_HO_SO','Người lập hồ sơ', true, 'Lập bộ hồ sơ/tài liệu và trình quy trình'),
  ('NGUOI_KIEM_TRA','Người kiểm tra', true, 'Xử lý bước kiểm tra, ý kiến kiểm tra'),
  ('NGUOI_PHE_DUYET','Người phê duyệt', true, 'Xử lý bước phê duyệt (thẩm định)'),
  ('DAU_MOI_PHAT_HANH','Đầu mối phát hành', true, 'Tiếp nhận, phát hành, sổ phát hành'),
  ('THANH_VIEN_DU_AN','Thành viên dự án', true, 'Tra cứu/bình luận/ý kiến theo quyền được cấp'),
  ('NGUOI_NHAN_PHAT_HANH','Người nhận phát hành', true, 'Xem và xác nhận hồ sơ được phát hành'),
  ('DOI_TAC','Đối tác (tư vấn/nhà thầu)', true, 'Đăng nhập OTP; bình luận nếu được cấp'),
  ('MOI_NGUOI_DUNG','Mọi người dùng', true, 'Vai trò nền: tra cứu dự án, Việc của tôi, tiện ích cá nhân')
on conflict (ma) do nothing;

-- Chính sách BẮT BUỘC 2FA cho vai trò quản trị (ADR-009 F-03). Đăng nhập qua Internet (RP-01)
-- bắt buộc 2FA theo tham số toàn cục ở mục 6; không nhúng bí mật — người dùng tự ghi danh TOTP/passkey.
update vai_tro set bat_buoc_2yt=true where ma in ('QUAN_TRI_HE_THONG','QUAN_TRI_NGHIEP_VU');

-- =====================================================================
-- 3. GÁN QUYỀN MẪU cho vai trò (vai_tro_quyen) — Lớp 1.
--    MẪU đề xuất (từ cột "Vai trò mặc định" BA-04); admin tinh chỉnh trên giao
--    diện VII.3. Dùng INSERT..SELECT theo mẫu mã quyền để bám sát registry.
-- =====================================================================
-- Quản trị hệ thống: quản trị người dùng/vai trò/tổ chức/nhật ký/tham số + phân quyền thư mục + điều phối + tích hợp
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='QUAN_TRI_HE_THONG' and (
     q.ma like 'PERM.VII.%' or q.ma like 'PERM.VI.14.%' or q.ma like 'PERM.I.4.%'
     or q.ma like 'PERM.II.5.%' or q.ma like 'PERM.IX.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Quản trị nghiệp vụ: danh mục dùng chung (trừ tổ chức) + cấu hình quy trình
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='QUAN_TRI_NGHIEP_VU' and (
     (q.ma like 'PERM.VI.%' and q.ma not like 'PERM.VI.14.%')
     or q.ma like 'PERM.IV.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Quản lý dự án: toàn phân hệ I + II + III.4(sổ) + IV.3(áp dụng) + nhóm người dùng + nhật ký + tiện ích
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='QUAN_LY_DU_AN' and (
     q.ma like 'PERM.I.%' or q.ma like 'PERM.II.%' or q.ma like 'PERM.III.4.%'
     or q.ma like 'PERM.IV.3.%' or q.ma like 'PERM.VII.2.%' or q.ma like 'PERM.VII.4.%'
     or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Người lập hồ sơ: bộ hồ sơ/tài liệu/phiên bản + trình + Việc của tôi + ý kiến + bình luận + tiện ích
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='NGUOI_LAP_HO_SO' and (
     q.ma like 'PERM.I.5.%' or q.ma like 'PERM.I.6.%' or q.ma like 'PERM.I.7.%'
     or q.ma like 'PERM.I.8.%' or q.ma like 'PERM.II.1.%' or q.ma like 'PERM.II.2.%'
     or q.ma like 'PERM.II.4.%' or q.ma like 'PERM.II.6.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Người kiểm tra: Việc của tôi + xử lý bước + ý kiến + bình luận + tiện ích
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='NGUOI_KIEM_TRA' and (
     q.ma like 'PERM.II.2.%' or q.ma like 'PERM.II.3.%' or q.ma like 'PERM.II.4.%'
     or q.ma like 'PERM.II.6.%' or q.ma like 'PERM.I.8.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Người phê duyệt: như người kiểm tra (xử lý bước phê duyệt)
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='NGUOI_PHE_DUYET' and (
     q.ma like 'PERM.II.2.%' or q.ma like 'PERM.II.3.%' or q.ma like 'PERM.II.4.%'
     or q.ma like 'PERM.II.6.%' or q.ma like 'PERM.I.8.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Đầu mối phát hành: phát hành III.* + Việc của tôi + tiện ích
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='DAU_MOI_PHAT_HANH' and (
     q.ma like 'PERM.III.%' or q.ma like 'PERM.II.2.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Thành viên dự án: tra cứu/xem/tải + ý kiến + bình luận + tiện ích (phạm vi do Lớp 2)
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='THANH_VIEN_DU_AN' and (
     q.ma in ('PERM.I.1.VIEW','PERM.I.3.VIEW','PERM.I.5.VIEW','PERM.I.6.VIEW',
              'PERM.I.6.DOWNLOAD','PERM.I.7.VIEW')
     or q.ma like 'PERM.I.8.%' or q.ma like 'PERM.II.4.%' or q.ma like 'PERM.II.6.%'
     or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Người nhận phát hành: xem + xác nhận (III.3) + tiện ích
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='NGUOI_NHAN_PHAT_HANH' and (
     q.ma like 'PERM.III.3.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Đối tác: bình luận (nếu được cấp) + tiện ích
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='DOI_TAC' and (q.ma like 'PERM.II.6.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;
-- Mọi người dùng: tra cứu dự án + Việc của tôi + tiện ích cá nhân
insert into vai_tro_quyen(vai_tro_id, quyen_ma)
  select v.id, q.ma from vai_tro v join quyen q on true
  where v.ma='MOI_NGUOI_DUNG' and (
     q.ma in ('PERM.I.1.VIEW') or q.ma like 'PERM.II.2.%' or q.ma like 'PERM.VIII.%')
on conflict do nothing;

-- =====================================================================
-- 4. VAI TRÒ DỰ ÁN (vai_tro_du_an) — cấu hình VII.8; gán theo từng dự án
-- =====================================================================
insert into vai_tro_du_an(ma, ten) values
  ('QL_DU_AN','Quản lý dự án'),
  ('NGUOI_LAP','Người lập hồ sơ'),
  ('NGUOI_KIEM_TRA','Người kiểm tra'),
  ('NGUOI_PHE_DUYET','Người phê duyệt'),
  ('DAU_MOI_PH','Đầu mối phát hành'),
  ('THANH_VIEN','Thành viên dự án')
on conflict (ma) do nothing;

-- =====================================================================
-- 5. DANH MỤC TỔ CHỨC NỀN (module tochuc) — cấu hình được, triển khai cho
--    Tập đoàn/Tổng công ty. Admin có thể thêm/sửa loại cấp (REQ-51).
-- =====================================================================
-- 5.1. Loại cấp tổ chức mẫu (thu_tu_cap: 1 = cao nhất; chỉ cấp 1 cho làm gốc)
insert into loai_cap_to_chuc(ma, ten, thu_tu_cap, cho_lam_goc) values
  ('TAP_DOAN','Tập đoàn', 1, true),
  ('TONG_CONG_TY','Tổng công ty', 2, true),
  ('CONG_TY','Công ty', 3, true),
  ('BAN','Ban', 4, false),
  ('PHONG','Phòng', 5, false),
  ('TO','Tổ/Đội', 6, false)
on conflict (ma) do nothing;

-- 5.2. Chức danh mẫu — loai_vi_tri dùng cho máy quy trình phân giải người (ADR-014)
insert into chuc_danh(ma, ten, loai_vi_tri) values
  ('TONG_GIAM_DOC','Tổng giám đốc','TRUONG_DON_VI'),
  ('GIAM_DOC','Giám đốc','TRUONG_DON_VI'),
  ('PHO_GIAM_DOC','Phó giám đốc','PHO_DON_VI'),
  ('TRUONG_BAN','Trưởng ban','TRUONG_DON_VI'),
  ('TRUONG_PHONG','Trưởng phòng','TRUONG_PHONG'),
  ('PHO_PHONG','Phó phòng','TRUONG_PHONG'),
  ('TO_TRUONG','Tổ trưởng','TRUONG_PHONG'),
  ('NHAN_VIEN','Nhân viên','NHAN_VIEN')
on conflict (ma) do nothing;

-- =====================================================================
-- 6. THAM SỐ HỆ THỐNG (tham_so) — giá trị mặc định; admin sửa ở VII.5.
--    Không chứa bí mật; kieu ∈ INT/TEXT/BOOL/JSON.
-- =====================================================================
insert into tham_so(khoa, gia_tri, mo_ta, nhom, kieu) values
  ('phien.het_han_khong_dung_phut','15','Phiên hết hạn sau số phút không hoạt động (BR-13)','BAO_MAT','INT'),
  ('phien.het_han_tuyet_doi_gio','12','Hạn tuyệt đối của phiên (giờ)','BAO_MAT','INT'),
  ('dang_nhap.khoa_sau_so_lan_sai','5','Khoá tài khoản sau số lần đăng nhập sai','BAO_MAT','INT'),
  ('otp.het_han_phut','5','OTP hết hạn (phút) — đối tác (BR-13)','BAO_MAT','INT'),
  ('otp.so_lan_thu_toi_da','5','Số lần nhập OTP tối đa','BAO_MAT','INT'),
  ('2yt.bat_buoc_quan_tri','true','Bắt buộc yếu tố thứ hai cho vai trò quản trị (ADR-009 F-03)','BAO_MAT','BOOL'),
  ('2yt.bat_buoc_dang_nhap_internet','true','Bắt buộc 2FA cho mọi đăng nhập qua RP-01/Internet (ADR-009 F-03)','BAO_MAT','BOOL'),
  ('tep.bat_buoc_kiem_dinh_dang','true','Kiểm loại tệp theo danh sách trắng bằng magic bytes khi tải lên (F-S2-06)','TEP','BOOL'),
  ('mat_khau.do_dai_toi_thieu','10','Độ dài mật khẩu tối thiểu','BAO_MAT','INT'),
  ('tai_len.kich_thuoc_toi_da_mb','2048','Kích thước tệp tải lên tối đa (MB) — REQ-21','TEP','INT'),
  ('tai_len.kich_thuoc_phan_mb','16','Kích thước mỗi phần tải lên theo phần (MB)','TEP','INT'),
  ('url_ky.het_han_phut','15','URL ký tải/đọc tệp hết hạn (phút) — BR-12','TEP','INT'),
  ('clamav.max_file_mb','100','Giới hạn ClamAV; tệp vượt → trạng thái "chưa quét được" (ADR-006 F-06)','BAO_MAT','INT'),
  ('quet_ma_doc.coi_vuot_gioi_han_la_sach','false','Tệp vượt giới hạn KHÔNG coi là sạch','BAO_MAT','BOOL'),
  ('nhat_ky.luu_tru_nam','10','Thời gian lưu nhật ký (năm) — ADR-004','NHAT_KY','INT'),
  ('nhat_ky.anchor_lich_cron','0 2 * * *','Lịch neo giá trị băm gốc ra ngoài (ADR-004 F-02)','NHAT_KY','TEXT'),
  ('sao_luu.rpo_phut','15','Mục tiêu điểm khôi phục (RPO, phút) — CSDL','SAO_LUU','INT'),
  ('sao_luu.tep_rpo_gio','4','RPO kho tệp đề xuất (giờ) — ADR-006 CH-10','SAO_LUU','INT'),
  ('hang_doi.so_lan_thu_mac_dinh','5','Số lần thử lại tác vụ nền mặc định (ADR-008)','HANG_DOI','INT'),
  ('hang_doi.backoff_phut','[1,5,15,30,60]','Giãn cách thử lại (phút) theo lần — JSON mảng','HANG_DOI','JSON'),
  ('sse.heartbeat_giay','20','Nhịp giữ kết nối SSE (giây) — ADR-005','REALTIME','INT'),
  ('ma_ho_so.mau_dinh_dang','{PRJ}-{DISC}-{SEQ:4}','Mẫu sinh mã hồ sơ mặc định (VI.11, BR-01)','MA_DINH_DANH','TEXT'),
  ('to_chuc.cho_da_phap_nhan','false','Bật mô hình đa pháp nhân (CH-S2-08) — chờ chốt','TO_CHUC','BOOL')
on conflict (khoa) do nothing;

-- =====================================================================
-- 7. DANH MỤC DÙNG CHUNG NỀN (danh_muc) — loai theo VI.*; admin bổ sung.
-- =====================================================================
-- 7.1. Giai đoạn thiết kế (VI.2) — loai=STAGE
insert into danh_muc(loai, ma, ten, thu_tu) values
  ('STAGE','TKCS','Thiết kế cơ sở',1),
  ('STAGE','TKKT','Thiết kế kỹ thuật',2),
  ('STAGE','TKBVTC','Thiết kế bản vẽ thi công',3),
  ('STAGE','HOAN_CONG','Hoàn công',4)
on conflict (loai, ma) do nothing;
-- 7.2. Bộ môn (VI.4) — loai=DISCIPLINE
insert into danh_muc(loai, ma, ten, thu_tu) values
  ('DISCIPLINE','KT','Kiến trúc',1),
  ('DISCIPLINE','KC','Kết cấu',2),
  ('DISCIPLINE','ME','Cơ điện (M&E)',3),
  ('DISCIPLINE','CP','Cấp thoát nước',4),
  ('DISCIPLINE','HT','Hạ tầng',5)
on conflict (loai, ma) do nothing;
-- 7.3. Loại hồ sơ (VI.5) — loai=DOSSIER_TYPE
insert into danh_muc(loai, ma, ten, thu_tu) values
  ('DOSSIER_TYPE','BANVE','Bản vẽ',1),
  ('DOSSIER_TYPE','THUYETMINH','Thuyết minh',2),
  ('DOSSIER_TYPE','DUTOAN','Dự toán',3),
  ('DOSSIER_TYPE','BAOCAO','Báo cáo',4)
on conflict (loai, ma) do nothing;
-- 7.4. Loại tài liệu (VI.6) — loai=DOC_TYPE
insert into danh_muc(loai, ma, ten, thu_tu) values
  ('DOC_TYPE','DWG','Bản vẽ CAD (DWG)',1),
  ('DOC_TYPE','PDF','Tài liệu PDF',2),
  ('DOC_TYPE','DOC','Văn bản (DOC/DOCX)',3),
  ('DOC_TYPE','XLS','Bảng tính (XLS/XLSX)',4),
  ('DOC_TYPE','RVT','Mô hình BIM (RVT)',5)
on conflict (loai, ma) do nothing;
-- 7.5. Mã mục đích sử dụng / phát hành (VI.7) — loai=PURPOSE
insert into danh_muc(loai, ma, ten, thu_tu) values
  ('PURPOSE','IFR','Phát hành để xem xét (For Review)',1),
  ('PURPOSE','IFA','Phát hành để phê duyệt (For Approval)',2),
  ('PURPOSE','IFC','Phát hành để thi công (For Construction)',3),
  ('PURPOSE','IFI','Phát hành để thông tin (For Information)',4)
on conflict (loai, ma) do nothing;
-- 7.6. Mã KẾT QUẢ KIỂM TRA (VI.19) — loai=REVIEW_RESULT; dùng ở nhiem_vu.ma_ket_qua / y_kien
insert into danh_muc(loai, ma, ten, thu_tu, thuoc_tinh) values
  ('REVIEW_RESULT','DAT','Đạt',1,'{"ket_luan":"PASS"}'),
  ('REVIEW_RESULT','DAT_LUU_Y','Đạt kèm lưu ý',2,'{"ket_luan":"PASS_NOTE"}'),
  ('REVIEW_RESULT','KHONG_DAT','Không đạt (trả lại)',3,'{"ket_luan":"RETURN"}')
on conflict (loai, ma) do nothing;
-- 7.7. MẪU DẤU PHÁT HÀNH (VI.13) — loai=RELEASE_STAMP; thuoc_tinh giữ cấu hình bố cục dấu
insert into danh_muc(loai, ma, ten, thu_tu, thuoc_tinh) values
  ('RELEASE_STAMP','MAC_DINH','Dấu phát hành mặc định',1,
    '{"vi_tri":"BOTTOM_RIGHT","truong":["so_phieu","muc_dich","revision","ngay_phat_hanh"],"khung":true}'),
  ('RELEASE_STAMP','IFC','Dấu For Construction',2,
    '{"vi_tri":"TOP_RIGHT","mau":"#C00000","truong":["IFC","revision","ngay_phat_hanh"]}')
on conflict (loai, ma) do nothing;
-- 7.8. Trạng thái hồ sơ hiển thị (VI.17) — loai=DOCSET_STATUS (nhãn/màu hiển thị)
insert into danh_muc(loai, ma, ten, thu_tu, thuoc_tinh) values
  ('DOCSET_STATUS','DRAFT','Nháp',1,'{"mau":"#9E9E9E"}'),
  ('DOCSET_STATUS','IN_REVIEW','Đang kiểm tra',2,'{"mau":"#1E88E5"}'),
  ('DOCSET_STATUS','RETURNED','Bị trả lại',3,'{"mau":"#E53935"}'),
  ('DOCSET_STATUS','WAIT_ISSUE','Chờ phát hành',4,'{"mau":"#FB8C00"}'),
  ('DOCSET_STATUS','ISSUED','Đã phát hành',5,'{"mau":"#43A047"}'),
  ('DOCSET_STATUS','REVOKED','Đã huỷ hiệu lực',6,'{"mau":"#6D4C41"}')
on conflict (loai, ma) do nothing;
-- 7.9. DANH MỤC ĐỊNH DẠNG TỆP (VI.15) — loai=FILE_FORMAT; danh sách TRẮNG cho tải lên (F-S2-06).
--      thuoc_tinh.magic = tiền tố byte (hex) để kiểm bằng MAGIC BYTES ở Gateway — KHÔNG tin content_type client.
--      magic rỗng ([]) = định dạng văn bản/không có chữ ký cố định (kiểm bằng cách khác, vd quét UTF-8/zip con).
insert into danh_muc(loai, ma, ten, thu_tu, thuoc_tinh) values
  ('FILE_FORMAT','PDF','PDF',1,'{"duoi":["pdf"],"magic":["25504446"],"mime":"application/pdf"}'),
  ('FILE_FORMAT','PNG','Ảnh PNG',2,'{"duoi":["png"],"magic":["89504E470D0A1A0A"],"mime":"image/png"}'),
  ('FILE_FORMAT','JPG','Ảnh JPEG',3,'{"duoi":["jpg","jpeg"],"magic":["FFD8FF"],"mime":"image/jpeg"}'),
  ('FILE_FORMAT','OOXML','Office/OOXML (DOCX/XLSX/PPTX)',4,'{"duoi":["docx","xlsx","pptx"],"magic":["504B0304"],"mime":"application/zip","ghi_chu":"ZIP OOXML — kiểm thêm [Content_Types].xml"}'),
  ('FILE_FORMAT','OLE','Office cũ (DOC/XLS/PPT)',5,'{"duoi":["doc","xls","ppt"],"magic":["D0CF11E0A1B11AE1"],"mime":"application/x-ole-storage"}'),
  ('FILE_FORMAT','DWG','Bản vẽ AutoCAD DWG',6,'{"duoi":["dwg"],"magic":["4143313032","4143313031","4143313030","4143313031"],"mime":"image/vnd.dwg","ghi_chu":"AC10xx"}'),
  ('FILE_FORMAT','ZIP','Nén ZIP',7,'{"duoi":["zip"],"magic":["504B0304","504B0506"],"mime":"application/zip"}'),
  ('FILE_FORMAT','RVT','Mô hình BIM Revit (RVT)',8,'{"duoi":["rvt"],"magic":["D0CF11E0A1B11AE1"],"mime":"application/octet-stream","ghi_chu":"RVT là OLE compound"}')
on conflict (loai, ma) do nothing;

-- =====================================================================
-- 8. NGÀY LỄ MẪU (ngay_le) — VI.9; mẫu tối thiểu, admin cập nhật theo năm.
-- =====================================================================
insert into ngay_le(ngay, ten, lam_viec) values
  (date '2027-01-01','Tết Dương lịch', false),
  (date '2027-04-30','Ngày Giải phóng miền Nam', false),
  (date '2027-05-01','Ngày Quốc tế Lao động', false),
  (date '2027-09-02','Quốc khánh', false)
on conflict (ngay) do nothing;

-- =====================================================================
-- 9. TÀI KHOẢN QUẢN TRỊ KHỞI TẠO (bootstrap) — KHÓA tới khi đặt mật khẩu lúc cài.
--    ADR-012/ADR-002: KHÔNG nhúng mật khẩu dùng chung. mat_khau_hash là sentinel
--    KHÔNG xác thực được; bi_khoa=true; phai_doi_mk=true. Trình cài đặt chạy lệnh
--    `edms set-admin-password` (sinh hash bcrypt/argon2 tại chỗ) rồi mở khoá.
-- =====================================================================
insert into nguoi_dung(ten_dang_nhap, ho_ten, email, loai_tk, mat_khau_hash,
                       active, bi_khoa, phai_doi_mk)
values ('quantri','Quản trị hệ thống', null, 'NOI_BO',
        '!SET_AT_INSTALL_DISABLED', true, true, true)
on conflict do nothing;

-- Gán vai trò QUAN_TRI_HE_THONG phạm vi toàn hệ thống (SCOPE.SYSTEM) cho tài khoản này
insert into gan_vai_tro(loai_chu_the, nguoi_dung_id, vai_tro_id, scope_type, ke_thua)
  select 'USER', nd.id, vt.id, 'SYSTEM', false
  from nguoi_dung nd, vai_tro vt
  where nd.ten_dang_nhap='quantri' and vt.ma='QUAN_TRI_HE_THONG'
    and not exists (select 1 from gan_vai_tro g
                    where g.nguoi_dung_id=nd.id and g.vai_tro_id=vt.id and g.scope_type='SYSTEM');

commit;

-- =====================================================================
-- HẾT V2 — DỮ LIỆU NỀN ĐỢT 1
-- Tự kiểm nhanh (chạy tay sau khi nạp):
--   select count(*) from quyen;              -- kỳ vọng 273
--   select count(*) from vai_tro;            -- kỳ vọng 11
--   select v.ma, count(*) from vai_tro_quyen vq join vai_tro v on v.id=vq.vai_tro_id group by v.ma;
--   select loai, count(*) from danh_muc group by loai order by loai;
-- =====================================================================
