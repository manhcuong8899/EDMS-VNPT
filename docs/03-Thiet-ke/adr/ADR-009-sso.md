# ADR-009: Lựa chọn đăng nhập và SSO

- **Thành phần:** SSO
- **Trạng thái:** Đề xuất – chờ Kiến trúc sư, ATTT phê duyệt
- **Quyết định:** EDMS xác thực trực tiếp với MS Active Directory qua LDAPS; đối tác dùng tài khoản EDMS + OTP email; bổ sung OIDC với Entra ID ở đợt 3 cho E-LIB
- **Ngày / Người quyết định:** Dự thảo 24/12/2026 / chưa có, chờ Ban KHDN chỉ định người ký

## Bối cảnh

Hai nhóm người dùng: nội bộ dùng tài khoản AD, đối tác dùng tài khoản riêng kèm OTP email (HS-01 mục 1.4.3).
HS-02 yêu cầu cấu hình OTP, chính sách mật khẩu, tra cứu và buộc kết thúc phiên ngay trong EDMS (VII.5), đồng bộ người dùng, đơn vị từ AD (IX.1).
**LDAPS là dùng chung mật khẩu, không phải đăng nhập một lần.** Người dùng vẫn nhập mật khẩu tại EDMS.

**Ngoại lệ danh mục (khắc phục F-08 doc):** hai phương án SSO tham chiếu trong danh mục chuẩn là Keycloak và SSO sẵn có của khách hàng. **PA1 "LDAPS tự viết phần đăng nhập/OTP" nằm ngoài hai phương án đó**, nên là **ngoại lệ** cần Kiến trúc sư và ATTT chấp thuận (cùng Go ở ADR-002 và hàng đợi PostgreSQL ở ADR-008). Lý do chọn ngoại lệ: khớp HS-01/HS-02, không thêm máy chủ; đánh đổi là EDMS tự chịu phần bảo mật đăng nhập nên phải kiểm thử ASVS kỹ (xem quyết định 2FA/OTP dưới).

## Phương án

### Phương án 1: LDAPS trực tiếp + tài khoản đối tác trong EDMS

- Khớp HS-01, HS-02; không thêm máy chủ.
- EDMS tự chịu trách nhiệm phần đăng nhập, OTP, khoá tài khoản nên phải kiểm thử bảo mật kỹ.

### Phương án 2: Keycloak liên kết AD

- Đăng nhập một lần thật sự qua OIDC; phần bảo mật do sản phẩm chuyên dụng xử lý.
- Thêm máy chủ Java và dự phòng; trùng màn hình quản trị với HS-02; OTP qua email có thể phải viết thêm.

### Phương án 3: Chỉ dùng Entra ID hoặc SSO sẵn có của T&T (OIDC)

- Đăng nhập một lần và xác thực đa yếu tố do T&T quản lý.
- Phụ thuộc Internet; chưa biết T&T đã đồng bộ AD lên Entra ID chưa; đối tác vẫn cần cách khác.

## Đánh giá

Thang điểm 1–5, trọng số chuẩn. Điểm là đánh giá của người soạn, chờ người xem xét kiểm tra.

| Tiêu chí (trọng số) | PA1 | PA2 | PA3 | Căn cứ chính |
|---|---|---|---|---|
| 1. Đáp ứng yêu cầu chức năng/NFR (20%) | 4 | 3 | 2 | PA1 khớp màn hình HS-02; PA3 thiếu đối tác, phụ thuộc Internet |
| 2. Hiệu năng & khả năng mở rộng (15%) | 4 | 4 | 4 | Không khác biệt ở 300 tài khoản |
| 3. Bảo mật & tuân thủ (15%) | 3 | 5 | 4 | PA1 tự viết phần đăng nhập; PA2 chuyên dụng |
| 4. Giấy phép & pháp lý (10%) | 5 | 5 | 4 | PA3 theo giấy phép Microsoft của T&T |
| 5. Độ trưởng thành & cộng đồng (10%) | 4 | 5 | 5 | PA2, PA3 trưởng thành |
| 6. Năng lực đội ngũ (10%) | 4 | 3 | 3 | PA2, PA3 cần kỹ năng OIDC |
| 7. Chi phí sở hữu (TCO) (10%) | 4 | 2 | 4 | PA2 thêm máy chủ, cập nhật |
| 8. Vận hành on-premise & hỗ trợ (5%) | 4 | 3 | 3 | PA2 thêm dịch vụ quan trọng |
| 9. Tích hợp hệ sinh thái/danh mục chuẩn (5%) | 3 | 5 | 4 | PA2 là phương án chuẩn |
| **Tổng điểm** | **3,90** | **3,85** | **3,55** | Tổng (điểm × trọng số) |

**Kết luận:** chọn PA1, nhưng khoảng cách với Keycloak rất nhỏ (0,05 điểm).
Chọn Keycloak nếu T&T yêu cầu đăng nhập một lần thật sự, hoặc ATTT không chấp nhận tự viết phần đăng nhập đối tác.

**Độ nhạy (khắc phục F-10):** khác biệt PA1–PA2 nằm ở tiêu chí 3 (Bảo mật, PA1=3 vs PA2=5) bù lại tiêu chí 7 (TCO) và 8 (vận hành). Chỉ cần ATTT đánh giá "tự viết phần đăng nhập" rủi ro hơn và hạ tiêu chí 3 của PA1 xuống 2 là **Keycloak vượt lên** (PA1 = 3,75 < PA2 = 3,85). Vì vậy việc thực hiện đầy đủ quyết định 2FA/OTP/phiên ở trên là **điều kiện giữ PA1**; không đạt thì chuyển Keycloak.

## Hệ quả

- **E-LIB cần thêm OIDC:** HS-01 yêu cầu tìm văn bản E-LIB "với quyền của chính người dùng". LDAPS không tạo ra token Microsoft 365. Đợt 3 phải cho người dùng cấp quyền qua Entra ID (OIDC, PKCE), hoặc bỏ yêu cầu này.
- Xác thực đứng sau giao diện `NhaCungCapDanhTinh`, thêm OIDC hoặc Keycloak không sửa nghiệp vụ.
- **Xác thực đa yếu tố và OTP (QUYẾT ĐỊNH — khắc phục F-03 bảo mật):** vì Web App vào từ Internet và dùng cả cho người nội bộ tại công trường, tài khoản AD chỉ một yếu tố là **không đủ**.
  - **Bắt buộc yếu tố thứ hai** với mọi đăng nhập qua RP-01 (từ Internet) và mọi quản trị viên; ưu tiên **TOTP hoặc passkey**.
  - **Đã thiết kế 2FA nội bộ/quản trị ở S2 (khắc phục F-S2-01):** schema thêm `yeu_to_totp` (bí mật TOTP **mã hoá bằng KEK ngoài CSDL**), `khoa_passkey` (chỉ khoá công khai), `ma_khoi_phuc_2yt` (mã một lần); cờ chính sách `vai_tro.bat_buoc_2yt` + tham số `2yt.bat_buoc_quan_tri`/`2yt.bat_buoc_dang_nhap_internet`; cho phép nhiều yếu tố/người dùng. API `/xac-thuc/2yt/ghi-danh`, `.../xac-nhan`, `/xac-thuc/2yt/xac-minh` (bước 2 đăng nhập); luồng đăng nhập hai bước ở SD-02 lõi §3.3/§3.5b. Email-OTP giữ cho đối tác (bổ sung dùng-một-lần `ma_otp.da_dung_luc` + gắn phiên `ngu_canh_phien`). Tài khoản `quantri` khoá tới khi đặt mật khẩu **và ghi danh 2FA** lúc cài. Phương án bù nếu khách hàng hoãn: admin chỉ mạng nội bộ + lịch bật + chấp nhận văn bản; không đạt ⇒ Keycloak (PA2).
  - **OTP email** (đối tác): sinh **ngẫu nhiên an toàn** (CSPRNG), **hạn ≤ 10 phút**, **dùng một lần**, tối đa **5 lần thử**, **gắn với phiên đăng nhập**, chỉ lưu dạng **HMAC/băm**, không lưu rõ. An toàn OTP email bằng an toàn hộp thư nên không coi là yếu tố mạnh cho quản trị.
  - **Chống khoá cứng:** thay khoá sau 5 lần sai bằng **làm chậm theo tài khoản + địa chỉ** (tránh người ngoài cố ý khoá tài khoản AD hàng loạt).
  - **Đồng bộ trạng thái AD:** kiểm tra lại trạng thái người dùng trên AD định kỳ (ví dụ mỗi 15 phút) và **huỷ phiên** khi AD vô hiệu người dùng.
  - Nếu không làm được các mục trên trong đợt 1–2, **chọn Keycloak** (PA2) để sản phẩm chuyên dụng xử lý.
- **Phiên và CSRF (QUYẾT ĐỊNH — khắc phục F-07 bảo mật):** cookie **`__Host-`**, `HttpOnly; Secure; SameSite=Lax` (hoặc `Strict`); **mã phiên ≥ 128 bit**, PostgreSQL chỉ lưu **bản băm**; **token CSRF cho mọi thao tác ghi**; hết hạn sau **15 phút không dùng** và có **hạn tuyệt đối**; đổi mã phiên khi đăng nhập; kiểm tra `Origin` cho kênh SSE (ADR-005). Mục tiêu **ASVS mức 2**, chọn lọc mức 3 cho phê duyệt và nhật ký. Thông số chi tiết để **SD-01**.
- LDAPS kiểm tra chứng chỉ, từ chối mật khẩu rỗng, chống chèn bộ lọc LDAP. Tài khoản dịch vụ chỉ có quyền đọc.
- Mật khẩu đối tác băm bằng Argon2id; không ghi mật khẩu, OTP vào nhật ký. Giới hạn số lần thử theo tài khoản và địa chỉ.
- **Chia sẻ cho đối tác không có tài khoản qua liên kết (F-12 bảo mật, chi tiết SD-01):** liên kết ngẫu nhiên ≥ 128 bit, mã truy cập gửi qua kênh khác, giới hạn lần thử, thu hồi được, ghi nhật ký; không dùng mã ngắn dễ dò từ Internet.
- AD dừng thì người dùng nội bộ không đăng nhập mới được; phiên đang mở vẫn chạy. Cần một tài khoản quản trị khẩn cấp.
- Bí mật kết nối để trong tệp có phân quyền hoặc Docker secret, thay cho Jasypt là thư viện Java.
- Đợt 1 dùng tài khoản nội bộ; AD ở đợt 2 theo PM-01.
- Kiểm thử theo OWASP ASVS về xác thực và phiên trước G4.

## Nguồn và điểm cần kiểm tra lại

- HS-01 mục 1.4.3, 1.4.4.3, 1.4.4.4; HS-02 VII.1, VII.5, VIII.1, IX.1, IX.3.15; `web-app-di-dong.md` mục 4.
- LICENSE go-ldap/ldap: MIT, đọc 24/12/2026.
- Khả năng OTP email có sẵn của Keycloak, tình trạng Entra ID của T&T: cần kiểm tra lại.
- Bản Go chưa thử với LDAPS.
