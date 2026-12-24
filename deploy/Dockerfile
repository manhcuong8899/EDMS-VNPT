#
# EDMS đợt 1 — ảnh ứng dụng đa tầng (web React + nhị phân Go + runtime gọn).
# Dùng cho TEST trên máy chủ Ubuntu (không phải production).
#
# Bối cảnh build (context) = GỐC KHO (thư mục chứa go.mod, web/, src/, docs/).
#   docker compose build  (compose đã trỏ context: .. , dockerfile: deploy/Dockerfile)
#
# Ghi chú production (S5): bản đóng gói thật dùng garble để làm rối nhị phân Go
# (ở đây build thường với -ldflags "-s -w" để test nhanh).

# --- Tầng 1: build giao diện React -> web/dist (tĩnh) ---
FROM node:22-bookworm AS web
WORKDIR /web
# Cài phụ thuộc theo lockfile trước (tận dụng cache tầng).
COPY web/package.json web/package-lock.json ./
RUN npm ci
# Mã nguồn giao diện (node_modules/dist bị loại qua .dockerignore).
COPY web/ ./
RUN npm run build

# --- Tầng 2: biên dịch nhị phân Go ---
FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY src ./src
# Nhị phân tĩnh, bỏ bảng ký hiệu (-s -w) cho test.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -o /edms ./src/bootstrap

# --- Tầng 3: runtime gọn ---
FROM debian:bookworm-slim AS runtime
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tzdata \
 && rm -rf /var/lib/apt/lists/*
# Người dùng không đặc quyền.
RUN useradd -r -u 10001 -m -d /var/lib/edms edms
WORKDIR /opt/edms
# Nhị phân + giao diện tĩnh + tệp SQL migration (migrate đọc từ EDMS_MIGRATION_DIR).
COPY --from=build /edms /opt/edms/edms
COPY --from=web   /web/dist /opt/edms/web-dist
COPY docs/03-Thiet-ke/csdl /opt/edms/csdl
COPY deploy/entrypoint.sh /opt/edms/entrypoint.sh
RUN chmod +x /opt/edms/entrypoint.sh \
 && mkdir -p /var/lib/edms/tep /opt/edms/web-share \
 && chown -R edms:edms /var/lib/edms /opt/edms/web-share
USER edms
ENV EDMS_HTTP_ADDR=":8090" \
    EDMS_MIGRATION_DIR="/opt/edms/csdl" \
    EDMS_TEP_DIR="/var/lib/edms/tep"
EXPOSE 8090
ENTRYPOINT ["/opt/edms/entrypoint.sh"]
CMD ["serve"]
