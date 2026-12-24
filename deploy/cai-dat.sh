#!/usr/bin/env bash
# ============================================================================
# EDMS đợt 1 — CÀI ĐẶT TỰ ĐỘNG lên máy chủ Ubuntu để TEST (không phải production).
#
# Chạy:   sudo bash deploy/cai-dat.sh
#
# Script sẽ:
#   1) Cài Docker + Docker Compose nếu máy chưa có.
#   2) Tạo tệp cấu hình .env (sinh khoá bảo mật + mật khẩu CSDL tự động).
#   3) Sinh chứng chỉ HTTPS tự ký theo IP/tên miền máy chủ.
#   4) Dựng và khởi động 3 container (CSDL, ứng dụng, máy chủ web HTTPS).
#   5) Nạp cấu trúc CSDL + dữ liệu demo.
#   6) In ra địa chỉ truy cập và tài khoản demo.
# ============================================================================
set -euo pipefail
cd "$(dirname "$0")"

say() { printf '\n\033[1;34m==> %s\033[0m\n' "$*"; }
COMPOSE="docker compose -f docker-compose.prod.yml"

# --- 1. Docker ---
if ! command -v docker >/dev/null 2>&1; then
	say "Cài đặt Docker (kho chính thức, hỗ trợ cả Ubuntu 20.04/focal)..."
	curl -fsSL https://get.docker.com | sh
fi
if ! docker compose version >/dev/null 2>&1; then
	echo "LỖI: không tìm thấy 'docker compose'. Hãy cài Docker Compose plugin rồi chạy lại." >&2
	exit 1
fi

# --- 2. .env ---
if [ ! -f .env ]; then
	say "Tạo tệp cấu hình .env..."
	cp .env.sample .env
	# Tự phát hiện IP nội bộ chính của máy (có thể sửa lại trong .env nếu cần).
	IP="$(hostname -I 2>/dev/null | awk '{print $1}')"
	[ -n "${IP:-}" ] && sed -i "s|^EDMS_SERVER_ADDR=.*|EDMS_SERVER_ADDR=${IP}|" .env
	# Sinh khoá bảo mật + mật khẩu CSDL (dùng hex để an toàn cho chuỗi kết nối).
	sed -i "s|^EDMS_HMAC_KEY=.*|EDMS_HMAC_KEY=$(openssl rand -hex 32)|" .env
	sed -i "s|^EDMS_KEK=.*|EDMS_KEK=$(openssl rand -hex 32)|" .env
	sed -i "s|^EDMS_DB_PASSWORD=.*|EDMS_DB_PASSWORD=$(openssl rand -hex 24)|" .env
	echo "Đã tạo .env. Địa chỉ máy chủ: $(grep -E '^EDMS_SERVER_ADDR=' .env | cut -d= -f2-)"
	echo "(Nếu truy cập bằng địa chỉ khác, sửa EDMS_SERVER_ADDR trong deploy/.env rồi chạy lại script.)"
fi

ADDR="$(grep -E '^EDMS_SERVER_ADDR=' .env | cut -d= -f2-)"

# --- 3. Chứng chỉ TLS tự ký ---
if [ ! -f certs/edms.crt ]; then
	say "Sinh chứng chỉ HTTPS tự ký cho ${ADDR}..."
	bash sinh-chung-chi.sh "$ADDR"
fi

# --- 4. Dựng + khởi động ---
say "Dựng ảnh và khởi động CSDL..."
$COMPOSE --env-file .env up -d --build db
say "Chờ CSDL sẵn sàng..."
for i in $(seq 1 60); do
	h="$($COMPOSE ps db --format '{{.Health}}' 2>/dev/null || true)"
	[ "$h" = "healthy" ] && { echo "CSDL sẵn sàng."; break; }
	sleep 2
done

# --- 5. Nạp cấu trúc + dữ liệu demo ---
say "Nạp cấu trúc CSDL (migrate)..."
$COMPOSE --env-file .env run --rm app migrate
say "Nạp dữ liệu demo (seed-demo)..."
$COMPOSE --env-file .env run --rm app seed-demo

say "Khởi động ứng dụng và máy chủ web..."
$COMPOSE --env-file .env up -d app caddy

# --- 6. Kết quả ---
cat <<EOF

\033[1;32m================  CÀI ĐẶT XONG  ================\033[0m
Mở trình duyệt:   https://${ADDR}
(Chấp nhận cảnh báo chứng chỉ tự ký — đây là mạng test.)

Tài khoản demo (mật khẩu: Demo@12345):
  demo.ks        — Kỹ sư (soạn hồ sơ)
  demo.kiemtra   — Người kiểm tra
  demo.phduyet   — Người phê duyệt
  demo.cnda      — Chủ nhiệm dự án
  demo.phathanh  — Đầu mối phát hành
  demo.admin     — Quản trị hệ thống (cần ghi danh 2FA lần đầu)

Lệnh hữu ích:
  docker compose -f deploy/docker-compose.prod.yml ps        # xem trạng thái
  docker compose -f deploy/docker-compose.prod.yml logs -f   # xem log
  bash deploy/dung.sh                                        # dừng hệ thống
EOF
