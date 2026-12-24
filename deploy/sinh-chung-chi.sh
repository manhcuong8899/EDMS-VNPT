#!/usr/bin/env bash
# Sinh chứng chỉ TLS TỰ KÝ cho máy chủ TEST, SAN khớp địa chỉ truy cập
# (IP nội bộ hoặc tên miền) để trình duyệt chấp nhận sau khi bỏ qua cảnh báo.
#
# Dùng:  bash sinh-chung-chi.sh <IP-hoặc-tên-miền>
#   (nếu bỏ trống, đọc EDMS_SERVER_ADDR trong .env)
set -euo pipefail
cd "$(dirname "$0")"

ADDR="${1:-}"
if [ -z "$ADDR" ] && [ -f .env ]; then
	ADDR="$(grep -E '^EDMS_SERVER_ADDR=' .env | cut -d= -f2-)"
fi
if [ -z "$ADDR" ]; then
	echo "Thiếu địa chỉ máy chủ. Dùng: bash sinh-chung-chi.sh <IP-hoặc-tên-miền>" >&2
	exit 1
fi

mkdir -p certs
# Phân biệt IP và tên miền để đặt SAN đúng loại.
if printf '%s' "$ADDR" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$'; then
	SAN="IP:${ADDR}"
else
	SAN="DNS:${ADDR}"
fi

openssl req -x509 -newkey rsa:2048 -nodes \
	-keyout certs/edms.key -out certs/edms.crt \
	-days 825 -subj "/CN=${ADDR}" \
	-addext "subjectAltName=${SAN}"
chmod 600 certs/edms.key
echo "Đã tạo chứng chỉ tự ký cho: ${ADDR}  (certs/edms.crt, certs/edms.key)"
