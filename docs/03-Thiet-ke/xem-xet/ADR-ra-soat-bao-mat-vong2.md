# Báo cáo xem xét T-S2-01 (VÒNG 2) – Rà soát bảo mật phần lựa chọn công nghệ EDMS

- Phạm vi: ADR-001..013 (đã sửa), `TOM-TAT-LUA-CHON-CONG-NGHE.md` (đã sửa), `thu-nghiem/KQ-thu-nghiem-bao-ve-ma-nguon.md`, `thu-nghiem/KQ-thu-nghiem-bo-sung.md`, mã nguồn thử `thu-nghiem/ma-nguon/`; HS-01 mục 1.4, 2.5, 2.6, 2.8.
- Chuẩn đối chiếu: OWASP ASVS 4.0.3, OWASP Top 10, STRIDE, CWE.
- Người xem xét: security-auditor · Thời điểm: 24/12/2026 · Vòng: 2 (sau khi nhóm soạn sửa theo báo cáo vòng 1 `ADR-ra-soat-bao-mat.md`).
- Phương pháp: đọc toàn văn các ADR và tài liệu thử; đối chiếu từng phát hiện F-01..F-14 vòng 1 với văn bản quyết định trong ADR tương ứng; đọc mã nguồn thử (`poc-go2/main.go`, `poc-luoi/`) tìm bí mật cứng và cách dựng câu truy vấn.

Đây vẫn là rà soát **tài liệu thiết kế công nghệ (S2)**. Chưa có mã Go của EDMS thật để kiểm thử xâm nhập; nhiều quyết định mới sẽ phải kiểm chứng lại ở S3/S4/G2.

## 1. Kết quả tổng

**ĐẠT (PASS)** để khép giai đoạn S2: **0 Critical, 0 Major mở, 1 Minor mở (mới).** Toàn bộ 6 Major (F-01..F-06) và 8 Minor (F-07..F-14) của vòng 1 đã được đưa thành **QUYẾT ĐỊNH** trong đúng ADR, hoặc chuyển đúng tuyến (Pháp chế / SD-01 / SD-05) và được ADR ghi nhận rõ. Tuyên bố che mã đã được hạ về đúng mức bằng chứng. Phát sinh 1 Minor mới (F-15) thuộc chi tiết SD-04/SD-01, không chặn S2.

PASS kèm điều kiện: chủ dự án **chấp nhận bằng văn bản** các rủi ro tồn dư nêu ở mục 4, và các "điều kiện trước khi phê duyệt" trong ADR-002 (thử dịch ngược Ghidra/IDA; thử LDAPS/Graph/DOCX) vẫn phải hoàn tất trước cổng G2.

## 2. Bảng F vòng 1 → trạng thái vòng 2

| Mã | Mức (V1) | Đưa vào ADR | Trạng thái V2 | Vị trí / bằng chứng |
|---|---|---|---|---|
| F-01 | Major | ADR-002, TOM-TAT §2, KQ-bo-sung §4 | **Đã khép** | ADR-002 "Mức bảo vệ đã kiểm chứng" + "Phần garble KHÔNG che": nêu rõ tên trường JSON (`trangThai`, `soYKienMo`, `ketQua`, `updatedAt`), cột CSDL (`group_name`, `updated_at`), biến môi trường (`POC_DB`), và bộ nhớ khi chạy (`CHO_PHAT_HANH`) **vẫn lộ**; "che mã là rào cản đọc hiểu, không phải mã hoá". Thêm QUYẾT ĐỊNH tách DTO/domain, bỏ thẻ `db:`, đọc cột theo vị trí (SD-01). Đo lại vòng 2 bản `-literals` (không `-tiny`): tên hàm/thông báo/SQL = 0 (`KQ-bo-sung §4`). |
| F-02 | Major | ADR-004 | **Đã khép** | ADR-004 Hệ quả "Toàn vẹn trước quản trị viên khách hàng (QUYẾT ĐỊNH)": chuỗi băm móc xích **bắt buộc** (bỏ "nếu yêu cầu") cho nhật ký + sự kiện phê duyệt/phát hành; ký số kèm dấu thời gian TSA; anchor ra nơi ngoài tầm quản trị viên; chức năng kiểm tra toàn vẹn độc lập; đối chiếu Luật 20/2023/QH15 (Pháp chế). |
| F-03 | Major | ADR-009 | **Đã khép** | ADR-009 Hệ quả "Xác thực đa yếu tố và OTP (QUYẾT ĐỊNH)": bắt buộc yếu tố thứ hai cho RP-01 + quản trị viên (TOTP/passkey); OTP CSPRNG, **hạn ≤ 10 phút**, dùng một lần, ≤ 5 lần thử, gắn phiên, lưu HMAC; làm chậm thay khoá cứng; đồng bộ trạng thái AD mỗi ~15 phút và huỷ phiên; không đạt → Keycloak. |
| F-04 | Major | ADR-006 | **Đã khép** | ADR-006 "Bảo vệ kho tệp SeaweedFS (QUYẾT ĐỊNH)": phân vùng mạng chỉ mở S3/TLS cho APP/CONV; JWT + mTLS + danh tính S3 riêng, CORS theo tên miền, tắt liệt kê filer; SSE-KMS/OpenBao hoặc KEK tách CSDL + sao lưu; sao lưu mã hoá khoá khác; kiểm thử truy cập vô danh mọi cổng. Loại trừ rõ `security.toml` mặc định. |
| F-05 | Major | ADR-012 | **Đã khép** | ADR-012 Hệ quả "SBOM, quét lỗ hổng và cổng chặn (QUYẾT ĐỊNH)": SBOM từ `go.mod`/`go.sum` (không từ tệp đã che) + npm, gộp SBOM image; `govulncheck` chế độ mã nguồn trên commit phát hành; ký bản kê hash↔commit↔SBOM↔quét; **cổng phát hành fail nếu SBOM có 0 thư viện Go**; theo dõi OSV. |
| F-06 | Major | ADR-006 | **Đã khép** | ADR-006 "Cô lập bộ đọc/chuyển tệp (QUYẾT ĐỊNH)": container không mạng, không root, FS chỉ đọc, bỏ capability, seccomp, giới hạn CPU/RAM/thời gian, không bí mật CSDL; ClamAV đặt giới hạn + **bật `AlertExceedsMax`** + trạng thái "chưa quét được" (không coi là sạch); khu cách ly; chống nén bom; thử EICAR trong tệp >100 MB và ~2 GB. |
| F-07 | Minor | ADR-009 | **Đã khép** | ADR-009 "Phiên và CSRF (QUYẾT ĐỊNH)": cookie `__Host-`, `HttpOnly; Secure; SameSite=Lax/Strict`; mã phiên ≥128 bit lưu băm; token CSRF mọi thao tác ghi; hết hạn 15 phút + hạn tuyệt đối; đổi mã khi đăng nhập; kiểm `Origin` cho SSE; mục tiêu ASVS mức 2, chọn lọc mức 3. |
| F-08 | Minor | ADR-008 | **Đã khép** | ADR-008 Hệ quả "An toàn nội dung tác vụ": bảng tác vụ chỉ chứa mã tham chiếu (không OTP/URL ký/PII rõ); tách tài khoản CSDL `serve`/`worker`/migration; kiểm tra lại quyền + trạng thái phê duyệt lúc chạy; ghi nhật ký chạy lại/tạm dừng. |
| F-09 | Minor | ADR-003, ADR-013 | **Đã khép** | ADR-003 Hệ quả "CSP và an toàn pdf.js" + ADR-013 Hệ quả: CSP không script nội tuyến; tắt chạy script trong PDF đối tác; luôn vá pdf.js; phục vụ dạng đính kèm/tên miền riêng; nháp trên thiết bị có hạn, xoá khi phiên hết/đăng xuất. |
| F-10 | Minor | ADR-012 (+ mục "Độ nhạy" ở 004/006/008/009) | **Đã khép** | ADR-012 "Quản lý bí mật và khoá khi khách hàng có quyền root": sinh bí mật riêng tại từng nơi cài, không nhúng bí mật dùng chung VNPT; khoá ký/seed trong HSM, hai người duyệt; chặn cài lùi. Các ADR bổ sung phân tích độ nhạy điểm số (F-10 doc). |
| F-11 | Minor | ADR-012 (bảng hợp đồng) | **Đã khép (chuyển Pháp chế)** | ADR-012 bảng "Biện pháp": bổ sung quyền kiểm thử bảo mật của khách hàng, thời hạn vá, trách nhiệm quản trị root, gửi mã bên thứ ba giữ hộ, danh mục bàn giao, ràng buộc nhà thầu vận hành; đối chiếu Luật 20/2023/QH15. Đúng là việc của Pháp chế; ADR ghi nhận rõ ở mức S2. |
| F-12 | Minor | ADR-009 | **Đã khép (chi tiết SD-01)** | ADR-009 Hệ quả "Chia sẻ qua liên kết": liên kết ngẫu nhiên ≥128 bit, mã truy cập kênh khác, giới hạn lần thử, thu hồi, ghi nhật ký, không mã ngắn. |
| F-13 | Minor | ADR-001, TOM-TAT §4 | **Đã khép** | ADR-001 Hệ quả: CONV-01 **không giữ mật khẩu CSDL, không mở 5432**, lấy việc qua API nội bộ + URL ký. TOM-TAT §4 thêm hàng sửa HS-01 mục 2.5.2 dòng 4/6. |
| F-14 | Minor | KQ-thu-nghiem §1, ADR-002 | **Đã khép** | Đã ghi SHA-256 (8 ký tự) các tệp đã đo (`c889d720`/`95298846`/`b09f9244`) và cập nhật số `PocController` **31 lần** (khớp chạy lại `tim.py`). |

Kết quả: 6/6 Major khép, 8/8 Minor khép.

## 3. Kiểm chứng tuyên bố che mã (đúng mức bằng chứng — F-01)

- `KQ-bo-sung §4` đo đúng bản phát hành đề xuất: `garble -literals build -trimpath -ldflags="-s -w"` (có `-literals`, **không** `-tiny`), garble v0.18.0, Go 1.27.5. Tên hàm nghiệp vụ, thông báo tiếng Việt, `pg_notify` = 0; còn `DejaVuSans` 1 lần (tên phông thư viện, chấp nhận).
- `KQ-bo-sung §4` và ADR-002 **ghi trung thực**: che mã **không** làm mất tên trường JSON của API và tên cột CSDL (cần cho giao tiếp, khách hàng đọc được qua lược đồ/OpenAPI), **không** chống phân tích bộ nhớ tiến trình lúc chạy; "che mã là rào cản đọc hiểu, không phải mã hoá".
- Thước đo loại trừ (b) trong ADR-002 định nghĩa rõ cái gì **không** làm trượt (tên trường JSON, tên cột, tên phương thức chuẩn) và cái gì làm trượt (bytecode/IL dịch ngược, tên hàm nghiệp vụ/thông báo tĩnh). Tuyên bố "đạt (b)" vì vậy **không mạnh hơn bằng chứng**.
- **Tồn dư:** chưa thử dịch ngược luồng xử lý bằng Ghidra/IDA (ADR-002 "Điều kiện trước khi phê duyệt" mục 1 — vẫn mở, đúng chỗ, là điều kiện G2 chứ không chặn S2).

Kết luận mục 2+3: tuyên bố che mã đã nêu **đúng mức**.

## 4. Phát hiện mới (vòng 2)

| Mã | Mức | Vị trí | Mô tả và bằng chứng | Khuyến nghị | Trạng thái |
|---|---|---|---|---|---|
| F-15 | Minor | ADR-003 "DataGrid"; KQ-bo-sung §5; ADR-007 | Yêu cầu mới của khách hàng (DataGrid lọc/tra cứu trên lưới) đưa `filterModel` + `sortModel` từ trình duyệt xuống máy chủ để dựng câu lọc/sắp xếp/`unaccent`. Đây là **bề mặt tấn công mới chưa có ở vòng 1**: nếu dịch thẳng tên cột/toán tử/chiều sắp xếp do client gửi thành SQL thì có nguy cơ chèn SQL và chèn cột sắp xếp (CWE-89), lọc/sắp xếp theo cột người dùng không được phép, và bỏ qua lọc phân quyền theo dòng (OWASP A01/A03; ASVS V5.3). ADR mới nói "API lọc phía máy chủ là hợp đồng bắt buộc trong SD-04" nhưng **chưa nêu** yêu cầu an toàn. Mã thử `poc-go2/main.go` chưa hiện thực phần dịch filter nên chưa có bằng chứng an toàn. | SD-04/SD-01 **bắt buộc**: (1) danh sách trắng cột được lọc/sắp xếp và toán tử cho phép, ánh xạ sang tên cột thật ở máy chủ; (2) tham số hoá mọi giá trị (pgx), không nối chuỗi; (3) áp lọc phân quyền theo dòng **sau** bộ lọc người dùng, không để client thấy dòng ngoài quyền; (4) giới hạn kích thước trang/khối và tổng số dòng xuất. | Mở |

**Quan sát không tính là phát hiện (đã đúng hướng, ghi để theo dõi S3/S4):**
- `pdfcpu` cần `EnsureDefaultConfigAt(dir)` ghi cấu hình phông lúc chạy (`KQ-bo-sung §1`), trong khi container xử lý tệp để **FS chỉ đọc** (ADR-006 F-06). Cần một điểm ghi tạm (tmpfs) hoặc nạp cấu hình sẵn lúc dựng image. Chi tiết vận hành SD; không phải lỗ hổng.
- `InvalidPart` khi multipart đồng thời 4 phần trên SeaweedFS thử nghiệm (`KQ-bo-sung §3`): là điểm nhạy cảm cấu hình đồng thời, ADR-006 đã ghi nhận và hẹn chốt Concurrency/checksum ở S2 và kiểm thử lại S4. Không phải vấn đề bảo mật.
- Mã nguồn thử sạch bí mật cứng: `poc-go2/main.go` dùng `os.Getenv("POC_DB")` và `pg_notify` tham số hoá (`$1`); không thấy mật khẩu/khoá/token nhúng.

## 5. Rủi ro tồn dư cần chủ dự án chấp nhận bằng văn bản

1. **Lộ mô hình dữ liệu và trạng thái khi chạy:** tên trường JSON, tên cột CSDL còn trong tệp đã che; người có quyền root trên máy khách hàng đọc được bộ nhớ tiến trình (tuyến API, thông báo đã giải, hằng trạng thái), sao chép được tệp chạy. garble làm tăng công sức dịch ngược, **không** ngăn tuyệt đối (ADR-002). Giảm nhẹ bằng tách DTO/domain, bỏ thẻ `db:`, đọc cột theo vị trí — nhưng vẫn còn lộ mức "chấp nhận được".
2. **Toàn vẹn pháp lý phụ thuộc biện pháp bù:** quản trị viên khách hàng vẫn can thiệp được CSDL/tệp; tính bất biến dựa vào chuỗi băm + TSA + anchor ngoài (ADR-004/006/012). Hiệu lực chứng cứ cần **Pháp chế** xác nhận theo Luật 20/2023/QH15.
3. **Tự viết phần đăng nhập/OTP (ngoại lệ danh mục):** giữ PA1 (LDAPS tự viết) là **điều kiện** phải thực hiện đầy đủ 2FA/OTP/phiên ADR-009; nếu đợt 1–2 không đạt, chuyển Keycloak. Rủi ro tự chịu phần bảo mật đăng nhập.
4. **Ba ngoại lệ ngoài danh mục chuẩn** (Go — ADR-002; hàng đợi PostgreSQL — ADR-008; LDAPS tự viết — ADR-009) cần Kiến trúc sư + ATTT chấp thuận chính thức.
5. **Điều kiện G2 còn mở (không chặn S2):** thử dịch ngược bản garble bằng Ghidra/IDA; thử Go với LDAPS, Microsoft Graph, xuất DOCX; chốt cấu hình multipart SeaweedFS; sửa cam kết RTO cho kịch bản mất toàn kho (~35 giờ @ 1 Gbps).

## 6. Kết luận

So với vòng 1 (0 Critical, 6 Major, 8 Minor — FAIL), vòng 2 đã khép toàn bộ Major và Minor; không còn Major mở. ATTT **đồng ý hướng chọn công nghệ** (Go + garble `-literals`, PostgreSQL, SeaweedFS sau Gateway, hàng đợi PostgreSQL, LDAPS + 2FA, Docker + SBOM/ký, React + AG Grid Community) ở mức S2, với điều kiện chủ dự án chấp nhận bằng văn bản các rủi ro tồn dư mục 5 và hoàn tất các điều kiện G2. Phát hiện mới F-15 (Minor) giao SD-04/SD-01, không chặn S2.

**Giới hạn:** chưa truy vấn OSV trực tiếp (chưa có kết luận lỗ hổng thư viện cụ thể); nguồn garble/SeaweedFS/ClamAV đọc ở nhánh chính 24/12/2026, đối chiếu lại khi chốt phiên bản. Đánh giá này ở mức tài liệu công nghệ; kiểm chứng thực thi thuộc S3/S4.

```sdlc-review
target: T-S2-01
result: PASS
critical_open: 0
major_open: 0
minor_open: 1
reviewer: security-auditor
```
