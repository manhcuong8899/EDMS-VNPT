# Giả định về mô hình tổ chức (CHƯA được khách hàng xác nhận — thiết kế để đổi được)

Người dùng chưa chốt ba điểm CH-S2-07/08/09; theo đề xuất đã nêu, thiết kế tạm theo các giả định
sau, đánh dấu là **giả định**, và để cấu hình/đổi được về sau (không viết cứng):

- **GĐ-01 (CH-S2-07):** Mỗi đơn vị có **một đơn vị cha** (cây đơn cha, dùng ltree). Nếu sau cần
  nhiều cha/ma trận → chuyển sang closure table; cổng OrgResolver giữ nguyên.
- **GĐ-02 (CH-S2-08, đa pháp nhân):** Có **bộ danh mục, vai trò, quy trình CHUNG của tập đoàn**;
  **từng pháp nhân được bổ sung hoặc điều chỉnh riêng**. Tham số `to_chuc.cho_da_phap_nhan` bật
  được; danh mục/vai trò/quy trình có cột phạm vi (chung toàn tập đoàn / riêng pháp nhân) để kế thừa
  và ghi đè. Đợt 1 mặc định dùng chung, chừa điểm mở rộng.
- **GĐ-03 (CH-S2-09):** Dự án gắn với **một đơn vị chủ trì** (`du_an.don_vi_id`), có thể thêm
  **đơn vị phối hợp**; kiểu phân giải quy trình `PROJECT_ORG` dùng đơn vị chủ trì của dự án.

Khi khách hàng xác nhận hoặc đổi, cập nhật thiết kế tương ứng (mở CR nếu đã baseline).
