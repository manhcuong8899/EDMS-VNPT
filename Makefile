# Makefile — EDMS nền Go (đợt 1). Biến kết nối CSDL qua MÔI TRƯỜNG (không gán cứng).
#
# Biến cấu hình (ghi đè khi gọi: make test EDMS_TEST_DSN=...):
#   EDMS_DB_URL       DSN cho `serve`/`migrate` (ví dụ postgres://user@host:5432/edms?sslmode=disable)
#   EDMS_TEST_DSN     DSN CSDL kiểm thử tích hợp; nếu rỗng → test tích hợp tự SKIP
#   EDMS_MIGRATION_DIR thư mục chứa schema.sql + V2 (mặc định docs/03-Thiet-ke/csdl)

GO               ?= go
# Đường dẫn TUYỆT ĐỐI để test tích hợp đọc được dù chạy từ thư mục gói.
EDMS_MIGRATION_DIR ?= $(CURDIR)/docs/03-Thiet-ke/csdl

.PHONY: build vet test test-unit test-it migrate run check tidy

## build: biên dịch toàn bộ
build:
	$(GO) build ./...

## vet: phân tích tĩnh
vet:
	$(GO) vet ./...

## test: chạy toàn bộ test (unit + tích hợp nếu có EDMS_TEST_DSN)
test:
	EDMS_MIGRATION_DIR=$(EDMS_MIGRATION_DIR) $(GO) test ./...

## test-unit: chỉ unit test (loại gói tích hợp)
test-unit:
	$(GO) test ./src/shared/... ./src/platform/... ./src/modules/...

## test-it: chỉ test tích hợp (cần EDMS_TEST_DSN)
test-it:
	EDMS_MIGRATION_DIR=$(EDMS_MIGRATION_DIR) $(GO) test ./src/tests/integration/...

## migrate: áp schema.sql + V2 (idempotent) — cần EDMS_DB_URL
migrate:
	$(GO) run ./src/bootstrap migrate

## run: chạy máy chủ — cần EDMS_DB_URL
run:
	$(GO) run ./src/bootstrap serve

## tidy: chuẩn hoá go.mod/go.sum
tidy:
	$(GO) mod tidy

## check: cổng chất lượng (build + vet + test)
check: build vet test
