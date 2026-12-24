#!/bin/sh
# Điểm vào ảnh app EDMS.
# - Khi chạy `serve`: sao chép giao diện tĩnh (web-dist) sang volume dùng chung
#   (edms_web) để Caddy phục vụ same-origin, rồi chạy máy chủ.
# - Các lệnh khác (migrate, seed-demo, ...) được truyền thẳng cho nhị phân.
set -e

if [ "$1" = "serve" ] || [ -z "$1" ]; then
	# web-share là điểm gắn volume dùng chung với Caddy (nếu có).
	if [ -d /opt/edms/web-share ]; then
		# Làm mới nội dung tĩnh mỗi lần khởi động (nguồn chuẩn nằm trong ảnh).
		cp -a /opt/edms/web-dist/. /opt/edms/web-share/ 2>/dev/null || true
	fi
fi

exec /opt/edms/edms "$@"
