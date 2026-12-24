#!/usr/bin/env bash
# Dừng hệ thống EDMS (giữ nguyên dữ liệu trong volume).
#   bash deploy/dung.sh            # dừng container
#   bash deploy/dung.sh --xoa-het  # dừng VÀ xoá sạch dữ liệu (CSDL, tệp, chứng chỉ Caddy)
set -euo pipefail
cd "$(dirname "$0")"
if [ "${1:-}" = "--xoa-het" ]; then
	echo "Dừng và XOÁ SẠCH dữ liệu..."
	docker compose -f docker-compose.prod.yml --env-file .env down -v
else
	echo "Dừng hệ thống (dữ liệu được giữ lại)..."
	docker compose -f docker-compose.prod.yml --env-file .env down
fi
echo "Xong."
