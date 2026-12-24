#!/usr/bin/env bash
# Kiểm tra nhanh hệ thống sau khi cài: HTTPS trả về trang, API đăng nhập phản hồi.
#   bash deploy/smoke-test.sh
set -euo pipefail
cd "$(dirname "$0")"
ADDR="$(grep -E '^EDMS_SERVER_ADDR=' .env | cut -d= -f2-)"
BASE="https://${ADDR}"
echo "Kiểm tra ${BASE} (bỏ qua kiểm chứng chỉ tự ký) ..."

echo -n "1) Trang web (GET /): "
code=$(curl -sk -o /dev/null -w '%{http_code}' "${BASE}/")
[ "$code" = "200" ] && echo "OK ($code)" || { echo "LỖI ($code)"; exit 1; }

echo -n "2) API còn sống (GET /api/phien-dang-nhap/hien-tai, mong 401 khi chưa đăng nhập): "
code=$(curl -sk -o /dev/null -w '%{http_code}' "${BASE}/api/phien-dang-nhap/hien-tai")
[ "$code" = "401" ] || [ "$code" = "200" ] && echo "OK ($code)" || { echo "LỖI ($code)"; exit 1; }

echo -n "3) Đăng nhập demo (POST /api/phien-dang-nhap, demo.ks): "
code=$(curl -sk -o /dev/null -w '%{http_code}' -X POST "${BASE}/api/phien-dang-nhap" \
	-H 'Content-Type: application/json' \
	--data '{"ten_dang_nhap":"demo.ks","mat_khau":"Demo@12345"}')
# 200 = đăng nhập thành công; 401 = sai mật khẩu (dữ liệu demo chưa nạp)
[ "$code" = "200" ] && echo "OK ($code) — đăng nhập được" || echo "Phản hồi $code (nếu 401: kiểm tra đã chạy seed-demo chưa)"

echo "Hoàn tất kiểm tra nhanh."
