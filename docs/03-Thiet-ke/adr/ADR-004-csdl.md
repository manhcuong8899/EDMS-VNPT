# ADR-004: Lựa chọn cơ sở dữ liệu

- **Thành phần:** CSDL
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** PostgreSQL 17 (giấy phép PostgreSQL), một Primary và một Standby
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

CSDL giữ dữ liệu nghiệp vụ, bình luận, nhật ký lưu 10 năm, chỉ mục toàn văn **theo trang** (ADR-007), phiên đăng nhập, hàng đợi tác vụ (ADR-008), `LISTEN/NOTIFY` cho SSE (ADR-005) và **siêu dữ liệu kho tệp SeaweedFS** (ADR-006).
HS-01 yêu cầu RPO gần 0 khi lỗi máy chủ, RTO không quá 15 phút. HS-01 chọn PostgreSQL 16; bản thử nghiệm cũng chạy trên 16.

### Tổng tải dồn vào PostgreSQL (khắc phục F-05 doc)

Sáu ADR cùng dùng PostgreSQL. Ước lượng tổng (sơ bộ, chốt sau thử tải gộp 100 phiên ở S4, cập nhật HS-01 mục 2.6.2):

| Nguồn tải | ADR | Ghi chú tải |
|---|---|---|
| Dữ liệu nghiệp vụ, bình luận | 001, 004 | Giao dịch chính |
| Nhật ký thao tác 10 năm | 004 | Phân vùng theo tháng; ước lượng dung lượng 3 năm và 10 năm phải tính riêng |
| Chỉ mục toàn văn theo trang | 007 | `tsvector` nhiều dòng; tốn ghi khi trích chữ |
| Phiên đăng nhập | 005, 009 | Ghi nhịp (mỗi phút), không ghi mỗi request |
| Hàng đợi tác vụ (`SKIP LOCKED`) | 008 | Vòng lặp lấy việc; cần tách tài khoản `worker` |
| `LISTEN/NOTIFY` (SSE) | 005 | **Mỗi tiến trình một kết nối riêng**, không qua pooler transaction |
| Siêu dữ liệu SeaweedFS | 006 | CSDL riêng; mất siêu dữ liệu là mất cách tìm tệp |

- **Kết nối:** `serve` + `worker` trên 2 máy, cộng kết nối riêng cho mỗi tiến trình nghe `NOTIFY`, cộng kết nối của SeaweedFS filer. Tổng phải nhỏ hơn `max_connections`; dùng pooler (PgBouncer) cho tải giao dịch, **trừ** các kết nối `LISTEN` giữ riêng.
- **Dung lượng:** phải lập dự toán 3 năm và 10 năm cho nhật ký + toàn văn + siêu dữ liệu; cấu hình DB (HS-01 ghi 8 vCPU, 16 GB, 500 GB) **xét lại** sau thử tải — 500 GB có thể không đủ cho nhật ký 10 năm + toàn văn.

## Phương án

### Phương án 1: PostgreSQL 17

- Có trong danh mục chuẩn; thời gian hỗ trợ còn lại dài hơn bản 16 một năm.
- Ubuntu 24.04 không có sẵn bản 17, phải cài từ kho của dự án PostgreSQL hoặc dùng image.

### Phương án 2: PostgreSQL 16 (theo HS-01)

- Không phải sửa thuyết minh; có sẵn trong Ubuntu 24.04.
- Hết hỗ trợ sớm hơn, phải nâng cấp bản chính sớm hơn trong vòng đời dự án.

### Phương án 3: Microsoft SQL Server

- Có hỗ trợ của hãng, T&T có thể quen công cụ Microsoft.
- Tốn bản quyền cho hai máy chủ; khác danh mục mặc định; phải viết lại SQL đã có.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 5 | 5 | 4 | PA1, PA2 có toàn văn, JSONB, SKIP LOCKED, LISTEN/NOTIFY |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 4 | 4 | Dư khả năng cho 100 phiên |
| 3. Bảo mật & tuân thủ (15%) | 4 | 4 | 4 | Đều có phân quyền, TLS |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 2 | PA3 thương mại |
| 5. Độ trưởng thành & cộng đồng (10%) | 5 | 5 | 5 | Đều trưởng thành |
| 6. Năng lực đội ngũ (10%) | 4 | 4 | 3 | HS-01 đã dùng PostgreSQL |
| 7. Chi phí sở hữu (TCO) (10%) | 5 | 4 | 2 | PA2 phải nâng bản chính sớm hơn; PA3 phí bản quyền |
| 8. Vận hành on-premise & hỗ trợ (5%) | 5 | 5 | 3 | PA3 không khớp bộ công cụ sao lưu đã chọn |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 5 | 5 | 3 | PA1, PA2 là mặc định |
| **Tổng điểm** | **4,60** | **4,50** | **3,50** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1. Khoảng cách với PA2 nhỏ (0,10 điểm); nếu T&T muốn dùng gói có sẵn của Ubuntu thì PA2 chấp nhận được, mã không đổi.

**Độ nhạy (khắc phục F-10):** toàn bộ khác biệt PA1–PA2 (0,10) nằm ở tiêu chí 7 (TCO, 10%) do bản 17 hỗ trợ dài hơn một năm. Nếu bỏ lợi thế này (ví dụ T&T chỉ muốn dùng gói bản 16 có sẵn trong Ubuntu), hai phương án **bằng điểm (4,50)**. Quyết định PA1/PA2 vì vậy **đảo được** mà không ảnh hưởng mã nguồn.

## Hệ quả

- **Điểm thiếu trong HS-01:** Patroni cần kho đồng thuận (thường là etcd) đủ ba nút để bầu máy chính an toàn; hai máy CSDL là không đủ. Đề xuất nút bầu chọn thứ ba trên BAK-01 và chốt ở SD-05.
- **Tài nguyên BAK-01 (khắc phục F-11 doc):** BAK-01 (4 vCPU, 8 GB) kiêm sao lưu, giám sát (ADR-011) **và** nút etcd/bầu chọn thứ ba. Phải cộng chung nhu cầu tài nguyên của cả ba; nếu thiếu thì đặt nút bầu chọn ở máy khác (ví dụ một máy ứng dụng) thay vì BAK-01. Chốt ở SD-05 cùng ADR-011.
- RPO gần 0 chỉ đúng khi sao chép đồng bộ hoặc độ trễ rất nhỏ. Nếu sao chép đồng bộ, Standby dừng có thể làm chậm hoặc chặn ghi; phải chọn chế độ và diễn tập.
- Migration chạy bằng công cụ có phiên bản, không sửa tay CSDL khách hàng.
- **Bảo vệ mã:** khách hàng đọc được toàn bộ lược đồ, hàm, trigger. Không đặt quy tắc nghiệp vụ trong stored procedure. Chỉ dùng trigger kỹ thuật để chặn sửa, xoá nhật ký.
- Nhật ký phân vùng theo tháng. Tài khoản ứng dụng không có quyền sửa, xoá bảng nhật ký.
- **Toàn vẹn trước quản trị viên khách hàng (QUYẾT ĐỊNH — khắc phục F-02 bảo mật):** vì quản trị CSDL phía khách hàng vẫn can thiệp được, áp dụng bắt buộc (không còn "nếu yêu cầu"):
  - **Chuỗi băm móc xích** cho bảng nhật ký thao tác và cho mỗi sự kiện **phê duyệt, phát hành**: mỗi bản ghi chứa SHA-256 của nội dung + mã băm bản ghi trước (hash chain), phát hiện được sửa/xoá giữa chừng.
  - **Ký số kèm dấu thời gian của tổ chức tin cậy (TSA)** lên bản phát hành và lên **bản kê mã băm** định kỳ.
  - **Định kỳ gửi giá trị băm gốc (anchor) ra nơi quản trị viên EDMS/khách hàng không sửa được** (ví dụ gửi VNPT hoặc kho chỉ-ghi-thêm bên ngoài).
  - Cung cấp **chức năng kiểm tra toàn vẹn độc lập** để đối chiếu chuỗi băm với anchor.
  - Chi tiết thuật toán, lịch anchor và TSA phối hợp ADR-006 (tệp) và ADR-012 (ký phát hành); **Pháp chế** đối chiếu Luật Giao dịch điện tử 20/2023/QH15 về giá trị chứng cứ (chuyển Pháp chế).
- Tổng số kết nối của `serve` và `worker` trên hai máy phải nhỏ hơn giới hạn của CSDL.
- Kiểm thử tích hợp chạy trên đúng bản chính 17; bằng chứng hiện có mới ở bản 16.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.1, 1.4.5, 2.6; danh mục chuẩn (`lua-chon-cong-nghe.md`): PostgreSQL 16/17.
- Mốc hết hỗ trợ (16 khoảng 11/2028, 17 khoảng 11/2029) và yêu cầu ba nút của Patroni: hiểu biết của người soạn, cần kiểm tra lại.
