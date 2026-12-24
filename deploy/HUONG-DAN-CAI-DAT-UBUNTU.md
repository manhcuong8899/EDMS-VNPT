# Hướng dẫn cài đặt EDMS (đợt 1) lên máy chủ Ubuntu để TEST

Tài liệu này hướng dẫn **từng bước, từng câu lệnh** để dựng hệ thống EDMS đợt 1
trên một máy chủ Ubuntu trống và đăng nhập thử bằng tài khoản demo. Hướng dẫn
viết cho **môi trường thử nghiệm nội bộ**, không phải production.

> **Tóm tắt siêu nhanh (nếu bạn đã quen Ubuntu):**
> ```bash
> sudo apt update && sudo apt install -y git curl
> git clone https://github.com/manhcuong8899/EDMS-VNPT.git
> cd EDMS-VNPT
> sudo bash deploy/cai-dat.sh
> ```
> Rồi mở `https://<IP-máy-chủ>`, bỏ qua cảnh báo chứng chỉ, đăng nhập
> `demo.ks` / `Demo@12345`.

---

## 0. Chuẩn bị

Bạn cần:

- Một máy chủ **Ubuntu 20.04 trở lên** (hoặc máy ảo), có kết nối Internet.
- Quyền **sudo** (quyền quản trị) trên máy đó.
- Biết **địa chỉ IP** của máy chủ trong mạng (xem ở Bước 2).
- Một máy tính khác cùng mạng, có trình duyệt (Chrome/Edge/Firefox) để truy cập.

Hệ thống sẽ chạy trong **3 container Docker**:

| Container | Vai trò | Cổng |
|-----------|---------|------|
| `db`    | PostgreSQL 16 (cơ sở dữ liệu) | nội bộ |
| `app`   | Ứng dụng EDMS (Go) + giao diện web | nội bộ (8090) |
| `caddy` | Máy chủ web, bật HTTPS, chuyển tiếp API | **80, 443** |

Bạn chỉ cần truy cập qua cổng **443 (HTTPS)**.

---

## 1. Cài các gói cơ bản

Đăng nhập vào máy chủ (qua SSH hoặc trực tiếp), rồi chạy:

```bash
sudo apt update
sudo apt install -y git curl ca-certificates
```

---

## 2. Xác định địa chỉ IP của máy chủ

```bash
ip -4 addr show | grep inet
```

Tìm dòng có địa chỉ mạng nội bộ của bạn, ví dụ `inet 192.168.1.50/24` →
IP máy chủ là **192.168.1.50**. Ghi nhớ IP này, lát nữa sẽ dùng để truy cập.

---

## 3. Cài Docker

> Nếu máy đã có Docker, bỏ qua bước này (kiểm tra bằng `docker --version`).
> Script `cai-dat.sh` ở Bước 5 cũng **tự cài Docker** nếu thiếu — bạn có thể
> bỏ qua Bước 3 này và để script làm.

Cách cài thủ công (kho chính thức, dùng được cả trên Ubuntu 20.04):

```bash
curl -fsSL https://get.docker.com | sudo sh
```

Kiểm tra:

```bash
sudo docker --version
sudo docker compose version
```

Cả hai lệnh phải in ra số phiên bản. (Nếu `docker compose version` báo lỗi,
chạy `sudo apt install -y docker-compose-plugin`.)

---

## 4. Tải mã nguồn về

```bash
cd ~
git clone https://github.com/manhcuong8899/EDMS-VNPT.git
cd EDMS-VNPT
```

---

## 5. Cài đặt tự động (khuyến nghị)

Chạy **một lệnh duy nhất**:

```bash
sudo bash deploy/cai-dat.sh
```

Script sẽ tự động:

1. Cài Docker nếu chưa có.
2. Tạo tệp cấu hình `deploy/.env` và **tự sinh** các khoá bảo mật
   (`EDMS_HMAC_KEY`, `EDMS_KEK`) cùng mật khẩu cơ sở dữ liệu ngẫu nhiên.
3. Tự điền IP máy chủ (từ lệnh `hostname -I`). **Hãy kiểm tra** IP này đúng
   với IP bạn sẽ dùng để truy cập; nếu sai, sửa dòng `EDMS_SERVER_ADDR`
   trong `deploy/.env` rồi chạy lại script.
4. Sinh chứng chỉ HTTPS tự ký khớp với IP đó.
5. Dựng ảnh Docker (lần đầu mất vài phút để tải và biên dịch).
6. Khởi động cơ sở dữ liệu, nạp cấu trúc bảng (**migrate**) và **dữ liệu demo**.
7. Khởi động ứng dụng và máy chủ web.

Khi xong, màn hình in ra địa chỉ truy cập và danh sách tài khoản demo.

> **Nếu muốn làm thủ công từng bước thay vì dùng script**, xem [Phụ lục A](#phụ-lục-a--cài-đặt-thủ-công-từng-bước).

---

## 6. Truy cập hệ thống

Trên máy tính khác cùng mạng, mở trình duyệt và vào:

```
https://<IP-máy-chủ>
```

Ví dụ: `https://192.168.1.50`

**Trình duyệt sẽ cảnh báo chứng chỉ không tin cậy** — điều này **bình thường**
vì ta dùng chứng chỉ tự ký cho môi trường test. Hãy bấm:

- **Chrome/Edge:** "Nâng cao" → "Tiếp tục truy cập ... (không an toàn)".
- **Firefox:** "Nâng cao" → "Chấp nhận rủi ro và tiếp tục".

> **Lưu ý quan trọng về bảo mật:** Hệ thống bắt buộc dùng **HTTPS**. Cookie
> phiên đăng nhập có tiền tố `__Host-` nên **chỉ hoạt động qua HTTPS**. Hãy
> truy cập bằng `https://`, **không** dùng `http://`.

---

## 7. Đăng nhập bằng tài khoản demo

Mật khẩu chung cho mọi tài khoản demo: **`Demo@12345`**

| Tên đăng nhập | Vai trò |
|---------------|---------|
| `demo.ks`       | Kỹ sư — soạn hồ sơ, tải tài liệu |
| `demo.kiemtra`  | Người kiểm tra |
| `demo.phduyet`  | Người phê duyệt |
| `demo.cnda`     | Chủ nhiệm dự án |
| `demo.phathanh` | Đầu mối phát hành |
| `demo.admin`    | Quản trị hệ thống (lần đầu cần ghi danh 2FA) |

Đăng nhập thử bằng `demo.ks` / `Demo@12345`. Bạn sẽ thấy dự án demo,
cây thư mục, danh sách tài liệu, chức năng bình luận, quy trình trình–duyệt–phát hành.

> ⚠️ **Mật khẩu demo `Demo@12345` là công khai, chỉ dùng để thử.** Trước khi
> đưa vào sử dụng thật, phải đổi hoặc xoá các tài khoản demo và đặt mật khẩu mạnh.

---

## 8. Các lệnh quản lý thường dùng

Chạy trong thư mục `~/EDMS-VNPT`:

```bash
# Xem trạng thái các container
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env ps

# Xem log (Ctrl+C để thoát)
docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env logs -f

# Kiểm tra nhanh hệ thống sau cài
bash deploy/smoke-test.sh

# Dừng hệ thống (giữ nguyên dữ liệu)
bash deploy/dung.sh

# Dừng và XOÁ SẠCH dữ liệu (làm lại từ đầu)
bash deploy/dung.sh --xoa-het

# Khởi động lại sau khi đã dừng
cd ~/EDMS-VNPT && sudo bash deploy/cai-dat.sh
```

---

## 9. Xử lý sự cố

| Hiện tượng | Nguyên nhân & cách xử lý |
|------------|--------------------------|
| Trình duyệt báo "không truy cập được" | Kiểm tra tường lửa mở cổng 443: `sudo ufw allow 443/tcp` (và `80/tcp`). Kiểm tra container chạy: `docker compose ... ps`. |
| Đăng nhập báo sai mật khẩu | Dữ liệu demo chưa nạp. Chạy lại: `docker compose -f deploy/docker-compose.prod.yml --env-file deploy/.env run --rm app seed-demo` |
| Đăng nhập xong bị đẩy ra ngay | Bạn đang dùng `http://` thay vì `https://`, hoặc IP truy cập khác IP trong chứng chỉ. Dùng đúng `https://<IP>` khớp `EDMS_SERVER_ADDR`. |
| Bị chặn "429 Too Many Requests" khi đăng nhập nhiều lần | Giới hạn tần suất. Chờ ~1 phút, hoặc nới `EDMS_RATE_AUTH_RPS`/`EDMS_RATE_AUTH_BURST` trong `deploy/.env` rồi khởi động lại. |
| `app` khởi động rồi tắt | Xem log: `docker compose ... logs app`. Thường do thiếu `EDMS_HMAC_KEY`/`EDMS_KEK` trong `.env` (phải là chuỗi hex 64 ký tự). |
| Cổng 80/443 đã bị dịch vụ khác chiếm | Dừng dịch vụ đó (vd `sudo systemctl stop apache2`/`nginx`) hoặc đổi cổng publish của `caddy` trong compose. |

---

## 10. Gỡ bỏ hoàn toàn

```bash
cd ~/EDMS-VNPT
bash deploy/dung.sh --xoa-het       # xoá container + dữ liệu
docker rmi edms-app:test            # xoá ảnh ứng dụng (tuỳ chọn)
cd ~ && rm -rf ~/EDMS-VNPT          # xoá mã nguồn (tuỳ chọn)
```

---

## Phụ lục A — Cài đặt thủ công từng bước

Nếu muốn hiểu rõ từng bước thay vì dùng `cai-dat.sh`:

```bash
cd ~/EDMS-VNPT/deploy

# 1) Tạo tệp cấu hình từ mẫu
cp .env.sample .env

# 2) Sửa .env: đặt EDMS_SERVER_ADDR = IP máy chủ, rồi sinh khoá:
nano .env     # sửa EDMS_SERVER_ADDR, EDMS_DB_PASSWORD
# Sinh 2 khoá (chạy 2 lần, dán vào EDMS_HMAC_KEY và EDMS_KEK):
openssl rand -hex 32

# 3) Sinh chứng chỉ HTTPS tự ký
bash sinh-chung-chi.sh

# 4) Dựng và khởi động cơ sở dữ liệu
docker compose -f docker-compose.prod.yml --env-file .env up -d --build db

# 5) Nạp cấu trúc bảng
docker compose -f docker-compose.prod.yml --env-file .env run --rm app migrate

# 6) Nạp dữ liệu demo
docker compose -f docker-compose.prod.yml --env-file .env run --rm app seed-demo

# 7) Khởi động ứng dụng và web
docker compose -f docker-compose.prod.yml --env-file .env up -d app caddy
```

---

## Phụ lục B — Lưu ý khi chuyển sang dùng thật (không phải test)

Khi chuyển từ test sang môi trường thật, **bắt buộc**:

1. **Đổi/xoá toàn bộ tài khoản demo** và mật khẩu `Demo@12345`.
2. Thay chứng chỉ tự ký bằng **chứng chỉ thật** (Let's Encrypt hoặc CA nội bộ).
   Caddy hỗ trợ cấp tự động nếu có tên miền công khai.
3. Sinh lại `EDMS_HMAC_KEY`, `EDMS_KEK` và **lưu trữ an toàn** (không để trong git).
4. Đặt mật khẩu cơ sở dữ liệu mạnh, không mở cổng DB ra ngoài.
5. Siết lại giới hạn tần suất (`EDMS_RATE_*`).
6. Bật sao lưu định kỳ volume `edms_db` và `edms_tep`.
7. Đặt mật khẩu cho tài khoản quản trị gốc bằng lệnh:
   `docker compose ... run --rm app set-admin-password` (theo hướng dẫn in ra).

> Phần cứng hoá production đầy đủ sẽ được chuẩn hoá ở công đoạn **S5 (Đóng gói)**
> và **S6 (Bàn giao)** của quy trình, bao gồm cả che mã nguồn (garble).
