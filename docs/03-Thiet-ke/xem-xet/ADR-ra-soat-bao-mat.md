# Báo cáo xem xét T-S2-01 – Rà soát bảo mật phần lựa chọn công nghệ EDMS

- Phạm vi: ADR-001 đến 009, 011, 012, 013 (trọng tâm 001, 002, 003, 006, 008, 009, 012, 013); `TOM-TAT-LUA-CHON-CONG-NGHE.md`; `thu-nghiem/KQ-thu-nghiem-bao-ve-ma-nguon.md`; HS-01 mục 1.4, 2.5, 2.6, 2.8. ADR-010 không xem.
- Chuẩn đối chiếu: OWASP ASVS 4.0.3, OWASP Top 10, STRIDE, CWE
- Người xem xét: security-auditor · Thời điểm: 24/12/2026
- Phương pháp: đọc toàn văn; phân tích tệp chạy bằng `strings`, `readelf`, `go version -m`, `go tool nm`, tìm chuỗi UTF-8/UTF-16; chạy cục bộ `go-garble` và đọc bộ nhớ của chính tiến trình đó; đọc tài liệu gốc của garble, SeaweedFS, ClamAV

Đây là rà soát tài liệu dự thảo. Chưa có mã Go của EDMS, SD-01 hay hệ thống để kiểm thử.

## Kết quả theo danh mục xem xét

| # | Hạng mục | Kết luận | Ghi chú |
|---|---|---|---|
| 1 | Bảo vệ mã nguồn bằng Go + garble | Đạt có điều kiện | Hướng chọn hợp lý; bằng chứng hiện có nói tốt hơn thực tế (F-01) |
| 2 | Toàn vẹn hồ sơ có giá trị pháp lý | Không đạt | Chưa có biện pháp trước quản trị viên phía khách hàng (F-02) |
| 3 | Đăng nhập từ Internet | Không đạt | Tài khoản AD chỉ có một yếu tố; OTP chưa có thông số (F-03) |
| 4 | Kho tệp: xác thực, mã hoá, khoá | Không đạt | ADR-006 chưa quyết định (F-04) |
| 5 | Chuỗi cung ứng | Không đạt | Quét trên tệp đã che không thấy thư viện (F-05) |
| 6 | Xử lý tệp tải lên | Không đạt | Tệp lớn lọt quét mã độc; công cụ đọc tệp chưa cô lập (F-06) |
| 7 | Phiên, cookie, CSRF | Đạt có điều kiện | Hướng đúng, thiếu thông số (F-07) |
| 8 | Hàng đợi trên PostgreSQL | Đạt có điều kiện | F-08 |
| 9 | Giao diện, PWA | Đạt có điều kiện | F-09 |
| 10 | Bí mật, khoá khi khách hàng có quyền root | Đạt có điều kiện | F-10 |
| 11 | Hợp đồng | Đạt có điều kiện | F-11 |

## Kiểm chứng tệp chạy

SHA-256 (8 ký tự đầu): `go-garble` c889d720, `go-thuong` 95298846, `edms` b09f9244.

| Nội dung tìm | go-garble | go-thuong | edms (Java mã máy) |
|---|---|---|---|
| Bảng ký hiệu | Không có | Không có | Không có |
| `go version -m` | `unknown` | Đủ phiên bản Go và thư viện | Không áp dụng |
| Tên hàm `kiemTraPheDuyet` | 0 | 1 | 0 |
| Đường dẫn thư viện `jackc` / `excelize` | 0 / 0 | 10.877 / 1.082 | 0 / 0 |
| Tên lớp, gói EDMS | 0 | `pocgo` 5 | `vn.vnpt.edms` 60; `PocController` 31 |
| Tuyến `/poc/duyet` | 0 | 1 | 2 |
| Thông báo "bắt buộc sửa" | 0 | 1 | 2 |
| Câu SQL ứng dụng (`select key,value…`) | 0 | 1 | 4; còn thấy nhiều câu `create table` của lược đồ EDMS |
| **Tên trường JSON** `trangThai`, `soYKienMo` | **Còn** | Còn | Còn |
| **Tên cột CSDL** `group_name`, `updated_at` | **Còn, 6 lần mỗi tên** | Còn | Còn |
| **Biến môi trường** `POC_DB`, khoá `ketQua` | **Còn** | Còn | `ketQua` còn |

**Tệp đã che vẫn lộ:**

- Cấu trúc bản ghi đọc được nguyên vẹn, chỉ tên trường Go bị đổi:
  `struct { Fqu2zsp6aAm string "json:\"key\" db:\"key\""; … HRKXtWa7 string "json:\"groupName\" db:\"group_name\"" …}`
- Câu SQL nội bộ của thư viện (ví dụ `SELECT parent.oid, parent.typbasetype`) và chuỗi định dạng Office, đủ để đoán thư viện đang dùng.
- Tên phương thức chuẩn như `ServeHTTP`, `MarshalJSON`, `QueryRow`.

**Khi đang chạy, đọc bộ nhớ tiến trình:**

- Ngay sau khởi động: thấy các tuyến `POST /poc/duyet`, `GET /poc/settings`, `/poc/excel`.
- Sau khi gọi API phê duyệt: thấy thêm "bắt buộc sửa" và `CHO_PHAT_HANH`.
- Tên hàm `kiemTraPheDuyet` vẫn không thấy.

**Kết luận kiểm chứng:** tuyên bố "không thấy tên hàm, tên gói, thông báo" **đúng với tệp nằm yên**. Tuyên bố chung "không thấy tên" **chưa đúng**. garble bỏ được tên và cấu trúc mã nguồn, nhưng không che mô hình dữ liệu và giao diện API. Người có quyền root đọc được chuỗi đã giải khi chạy.
**Chưa làm:** dịch ngược luồng xử lý bằng Ghidra/IDA; đo bản chỉ dùng `-literals`.

## Đe dọa chính (STRIDE)

| Loại | Kịch bản | Biện pháp đã có | Còn thiếu |
|---|---|---|---|
| S – Giả mạo | Dò mật khẩu AD hoặc chiếm hộp thư đối tác qua Internet | LDAPS, OTP, giới hạn lần thử | F-03 |
| T – Sửa đổi | Quản trị viên sửa bản ghi phê duyệt hoặc tệp đã phát hành | SHA-256, trigger chặn sửa nhật ký | F-02 |
| R – Chối bỏ | Người duyệt phủ nhận; nhật ký do khách hàng kiểm soát | Nhật ký chỉ ghi thêm | F-02 |
| I – Lộ thông tin | Đọc thẳng cổng nội bộ SeaweedFS; lấy bản sao lưu có cả khoá | URL ký 15 phút | F-04 |
| I – Lộ mã | Phân tích tệp chạy, bộ nhớ, JavaScript | garble, nghiệp vụ ở máy chủ | F-01 |
| D – Từ chối dịch vụ | Cố ý làm khoá tài khoản; tệp nén bom, mô hình quá lớn | Giới hạn kích thước, tách `worker` | F-03, F-06 |
| E – Leo quyền | Tệp độc khai thác LibreOffice, Poppler, bộ chuyển đổi CAD | Container riêng | F-06 |

## Phát hiện

| Mã | Mức | Vị trí | Mô tả và bằng chứng | Khuyến nghị | Trạng thái |
|---|---|---|---|---|---|
| F-01 | Major | KQ-thu-nghiem §1; ADR-002 "Mức bảo vệ đã kiểm chứng"; TOM-TAT §2 | Kết luận đạt điều kiện (b) dựa trên 6 chuỗi trong `tim.py`; chỉ 3 chuỗi có trong nguồn Go, nên 3 số 0 còn lại không chứng minh gì. Tên trường JSON, tên cột, cấu trúc bản ghi, biến môi trường vẫn còn; tuyến API và thông báo hiện trong bộ nhớ. Bản bỏ `-tiny` mà ADR đề nghị chưa đo (CWE-656) | (1) Sửa ba tài liệu, nêu rõ phần còn lộ và chủ dự án chấp nhận bằng văn bản. (2) Sinh danh sách quét tự động từ mã nguồn, OpenAPI, migration; luôn đối chứng với bản thường. (3) Bỏ thẻ `db:` và `RowToStructByName`, đọc cột theo vị trí; tách kiểu dữ liệu API khỏi kiểu nghiệp vụ. (4) Đo lại đúng cờ phát hành và thử Ghidra/IDA trên một quy tắc phê duyệt trước khi duyệt ADR-002 | Mở |
| F-02 | Major | ADR-004, 006, 009, 012; HS-01 1.4.5 ("tài sản pháp lý"), mục 1 ("nhật ký bất biến") | Quản trị viên khách hàng sửa được CSDL, tệp, mã băm và nhật ký cùng lúc. ADR-004 chỉ nêu chuỗi băm "nếu yêu cầu"; Object Lock không chặn người có root trên OBJ-01. Hồ sơ vì thế khó chứng minh nguyên vẹn khi tranh chấp (CWE-345, CWE-778; ASVS V7.3) | (1) Bắt buộc chuỗi băm cho nhật ký và sự kiện phê duyệt, phát hành. (2) Ký số kèm dấu thời gian của tổ chức tin cậy lên bản phát hành và bản kê mã băm. (3) Định kỳ gửi giá trị băm gốc ra nơi quản trị viên EDMS không sửa được. (4) Có chức năng kiểm tra toàn vẹn độc lập. (5) Pháp chế đối chiếu Luật 20/2023/QH15 | Mở |
| F-03 | Major | ADR-009; HS-01 1.4.3, 2.5.2 dòng 1, 1.4.2 | Web App di động vào từ Internet, dùng cả cho người nội bộ tại công trường, nhưng tài khoản AD chỉ cần mật khẩu. Lộ mật khẩu AD là vào được EDMS. OTP email chưa có hạn dùng, số lần thử, dùng một lần; an toàn của nó bằng an toàn hộp thư. Khoá sau 5 lần sai cho phép người ngoài cố ý khoá tài khoản. Chưa nêu cách cắt phiên khi AD vô hiệu người dùng (CWE-308, CWE-307, CWE-645; ASVS 2.2.1, 2.2.2, 2.7.2, 2.7.3, 4.3.1) | (1) Bắt buộc yếu tố thứ hai với mọi đăng nhập qua RP-01 và mọi quản trị viên; ưu tiên TOTP hoặc passkey. (2) OTP: sinh ngẫu nhiên an toàn, hạn không quá 10 phút, dùng một lần, tối đa 5 lần thử, gắn với phiên đăng nhập, chỉ lưu dạng HMAC. (3) Làm chậm theo tài khoản + địa chỉ thay cho khoá cứng. (4) Kiểm tra lại trạng thái AD định kỳ, ví dụ 15 phút, và huỷ phiên. (5) Nếu không làm được trong đợt 1–2 thì chọn Keycloak | Mở |
| F-04 | Major | ADR-006; HS-01 1.4.1, 2.5.2 dòng 5 | ADR không nêu xác thực giữa các thành phần, cũng không chọn kiểu mã hoá hay nơi giữ khoá. Mẫu `security.toml` của SeaweedFS để trống khoá JWT, CORS là `*`, bật liệt kê thư mục filer; tài liệu hãng ghi REST của master chưa được bảo vệ. Ai chạm được cổng nội bộ có thể đọc hoặc xoá tệp, bỏ qua S3 và Gateway. Với `-encryptVolumeData`, khoá nằm trong siêu dữ liệu, tức PostgreSQL; nếu sao lưu cả hai sang BAK-01 thì khoá đi cùng dữ liệu (CWE-306, CWE-1188, CWE-321; ASVS V6.4, V9.2) | (1) Chỉ mở cổng S3 có TLS cho APP-01/02 và CONV-01; master, volume, filer chỉ nghe nội bộ, chặn tường lửa. (2) Đặt đủ khoá JWT, mTLS, danh tính S3 riêng cho từng dịch vụ, quyền tối thiểu; CORS theo tên miền. (3) Chọn SSE-KMS với OpenBao, hoặc SSE-S3 với KEK tách khỏi CSDL và bản sao lưu. (4) Mã hoá bản sao lưu bằng khoá khác, có quy trình khôi phục khoá. (5) Tải tệp đi qua Gateway để kiểm tra quyền và ghi nhật ký; URL ký chỉ dùng nội bộ. (6) Thử truy cập không xác thực vào mọi cổng | Mở |
| F-05 | Major | ADR-012 (syft, quét image); ADR-002 | `go version -m go-garble` trả về `unknown`: garble đã xoá danh sách thư viện. Công cụ đọc thông tin này từ tệp chạy sẽ không thấy thư viện Go, nên SBOM thiếu và cổng "không còn HIGH, CRITICAL" có thể đạt giả. Suy luận này chưa thử bằng chính syft hoặc trivy (CWE-1104, CWE-1395; ASVS 14.2.1, 14.2.5) | (1) Tạo SBOM từ `go.mod` và tệp khoá npm, gộp với SBOM của image. (2) Chạy `govulncheck` ở chế độ mã nguồn trên đúng commit phát hành. (3) Ký bản kê gắn mã băm tệp chạy với commit, SBOM, kết quả quét. (4) Cổng phát hành báo lỗi nếu SBOM có 0 thư viện Go. (5) Theo dõi lỗ hổng mới cho bản đã giao | Mở |
| F-06 | Major | ADR-006, 007, 012; HS-01 1.4.1 (tệp tới 2 GB) | Tệp do đối tác gửi được LibreOffice, Poppler, Tesseract, ClamAV và bộ chuyển đổi CAD phân tích; ADR chỉ nói "container riêng", chưa có cách ly. ClamAV mặc định không quét tệp trên 100 MB, `AlertExceedsMax` mặc định là `no`, và không quét được tệp trên 2 GB. Tệp lớn vì thế có thể được coi là sạch (CWE-434, CWE-400, CWE-693; ASVS 12.1, 12.4.2) | (1) Container xử lý tệp: không mạng, không root, hệ tệp chỉ đọc, bỏ capability, seccomp, giới hạn CPU, RAM, thời gian; không có bí mật CSDL. (2) Đặt giới hạn ClamAV phù hợp, bật `AlertExceedsMax`; thêm trạng thái "chưa quét được", không coi là sạch. (3) Giữ tệp ở khu cách ly tới khi có kết quả. (4) Giới hạn tỉ lệ giải nén, số trang, kích thước mô hình. (5) Thử EICAR đặt trong tệp trên 100 MB và gần 2 GB | Mở |
| F-07 | Minor | ADR-009, ADR-005 | Hướng phiên ở máy chủ là đúng. Còn thiếu: giá trị `SameSite`, cơ chế CSRF, hạn tuyệt đối, đổi mã khi đăng nhập, kiểm tra `Origin` cho kênh tức thời, mức ASVS mục tiêu (ASVS V3, 4.2.2) | Cookie `__Host-`, `SameSite=Lax` hoặc `Strict`; mã phiên từ 128 bit, CSDL chỉ lưu bản băm; token CSRF cho mọi thao tác ghi; hết hạn sau 15 phút không dùng và hạn tuyệt đối. Đề nghị ASVS mức 2, thêm mục chọn lọc mức 3 cho phê duyệt, nhật ký | Mở |
| F-08 | Minor | ADR-008 | Bảng tác vụ có thể chứa OTP, URL ký, dữ liệu cá nhân và hiện trên màn hình quản trị. Tác vụ hẹn giờ có thể chạy sau khi quyền hoặc phê duyệt đã bị thu hồi | Tác vụ chỉ chứa mã tham chiếu; OTP không đi qua nội dung tác vụ dạng rõ; kiểm tra lại quyền, trạng thái lúc chạy; tách tài khoản CSDL của `serve`, `worker`, migration; ghi nhật ký khi chạy lại hoặc tạm dừng | Mở |
| F-09 | Minor | ADR-003, ADR-013 | Chưa nêu CSP và cấu hình an toàn cho pdf.js khi mở PDF của đối tác. Bản nháp trên thiết bị còn lại nếu người dùng không đăng xuất | CSP không cho script nội tuyến; tắt chạy script trong PDF, luôn vá pdf.js; tệp tải lên phục vụ dạng đính kèm hoặc từ tên miền riêng; nháp có hạn và xoá khi phiên hết | Mở |
| F-10 | Minor | ADR-009, ADR-012 | Docker secret và tệp phân quyền không chống được root. ADR chưa nói rõ điều này, chưa có quy trình sinh và đổi khoá. Khoá ký gói, seed, mã nguồn từng bản là tài sản nhạy cảm nhất nhưng chưa có người giữ | Sinh bí mật riêng tại từng nơi cài, thuộc khách hàng; không đưa bí mật dùng chung của VNPT vào gói; quy trình đổi khoá. Khoá ký trong thiết bị phần cứng, hai người duyệt; giao khoá công khai qua kênh khác; giới hạn người đọc kho seed. Chặn cài lùi về bản có lỗ hổng | Mở |
| F-11 | Minor | ADR-012; HS-01 2.8 | Có điều khoản cấm dịch ngược nhưng thiếu quyền kiểm thử bảo mật của khách hàng, thời hạn vá lỗi, trách nhiệm quản trị root. "Tài liệu thiết kế" ở HS-01 2.8 vẫn mâu thuẫn với yêu cầu giữ mã | Pháp chế bổ sung các điều trên, phương án gửi mã cho bên thứ ba giữ, danh mục tài liệu bàn giao; ràng buộc cả nhà thầu vận hành của khách hàng | Mở |
| F-12 | Minor | HS-01 (chia sẻ cho đối tác không có tài khoản); ADR-009 | Nhóm người nhận qua liên kết và mã truy cập chưa có trong ADR; mã ngắn có thể bị dò từ Internet | Liên kết ngẫu nhiên từ 128 bit, mã truy cập gửi kênh khác, giới hạn lần thử, thu hồi được, ghi nhật ký | Mở |
| F-13 | Minor | HS-01 2.5.2 dòng 4; ADR-001; TOM-TAT §4 | ADR-001 nói CONV-01 không giữ mật khẩu CSDL, nhưng HS-01 vẫn mở 5432 từ CONV-01 và TOM-TAT chưa liệt kê chỗ sửa này | Thêm vào TOM-TAT §4: bỏ luồng CONV-01 tới DB; CONV-01 chỉ gọi API nội bộ và URL ký | Mở |
| F-14 | Minor | KQ-thu-nghiem §1 | Tài liệu ghi `PocController` 14 lần; chạy lại đúng `tim.py` trên tệp hiện có ra 31 | Ghi SHA-256 tệp đã đo và cập nhật số | Mở |

## Kết luận

**KHÔNG ĐẠT** để phê duyệt ở trạng thái hiện tại: 0 Critical, 6 Major, 8 Minor.

Không phát hiện nào buộc phải bỏ Go + garble, SeaweedFS hay PostgreSQL. ATTT có thể đồng ý hướng chọn sau khi F-01 đến F-06 được đưa thành quyết định trong ADR và có bằng chứng thử cho F-01, F-04, F-05, F-06. Phần chi tiết của F-07 đến F-13 có thể chuyển sang SD-01.

**Rủi ro còn lại cần chủ dự án chấp nhận:** khách hàng luôn sao chép được tệp chạy, đọc được bộ nhớ, lược đồ CSDL và JavaScript. garble làm tăng công sức dịch ngược, không ngăn tuyệt đối.

**Giới hạn:** chưa tra được cơ sở dữ liệu lỗ hổng OSV vì mạng của phiên làm việc chặn, nên chưa có kết luận về lỗ hổng của các thư viện. Nguồn garble, SeaweedFS, ClamAV đọc ở nhánh chính ngày 24/12/2026; cần đối chiếu lại với phiên bản chốt.

```sdlc-review
target: T-S2-01
result: FAIL
critical_open: 0
major_open: 6
minor_open: 8
reviewer: security-auditor
```
