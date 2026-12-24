# Makefile — EDMS nền Go (đợt 1). Biến kết nối CSDL qua MÔI TRƯỜNG (không gán cứng).
#
# Biến cấu hình (ghi đè khi gọi: make test EDMS_TEST_DSN=...):
#   EDMS_DB_URL       DSN cho `serve`/`migrate` (ví dụ postgres://user@host:5432/edms?sslmode=disable)
#   EDMS_TEST_DSN     DSN CSDL kiểm thử tích hợp; nếu rỗng → test tích hợp tự SKIP
#   EDMS_MIGRATION_DIR thư mục chứa schema.sql + V2 (mặc định docs/03-Thiet-ke/csdl)

GO               ?= go
# Đường dẫn TUYỆT ĐỐI để test tích hợp đọc được dù chạy từ thư mục gói.
EDMS_MIGRATION_DIR ?= $(CURDIR)/docs/03-Thiet-ke/csdl

.PHONY: build vet test test-unit test-it migrate run check tidy security fuzz race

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

## race: phát hiện tranh chấp dữ liệu (Go Race Detector) trên unit test
race:
	$(GO) test -race ./src/shared/... ./src/platform/... ./src/modules/...

## fuzz: chạy fuzz bộ phân tích DataGrid (Go built-in fuzzing) trong FUZZTIME (mặc định 15s)
FUZZTIME ?= 15s
fuzz:
	$(GO) test -run=xxx -fuzz=FuzzDungLuoi -fuzztime=$(FUZZTIME) ./src/shared/grid/

## security: cổng an toàn thông tin (ATTT).
##   Chạy ĐƯỢC ở môi trường này: go vet, go test -race, gosec, golangci-lint.
##   CẦN CI CÓ MẠNG: govulncheck (truy vấn vuln.go.dev — proxy có thể chặn).
## Các công cụ quét là THÔNG TIN (không chặn `make check`); xử lý phát hiện theo DEV-01,
## KHÔNG thêm //nolint/#nosec để qua cổng.
security:
	@echo ">> go vet"; $(GO) vet ./... || true
	@echo ">> race detector"; $(GO) test -race ./src/shared/... ./src/platform/... ./src/modules/... || true
	@echo ">> gosec (nếu đã cài: go install github.com/securego/gosec/v2/cmd/gosec@latest)"; \
		command -v gosec >/dev/null 2>&1 && gosec -quiet ./src/... || echo "   (bỏ qua: chưa cài gosec)"
	@echo ">> golangci-lint (nếu đã cài)"; \
		command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./src/... || echo "   (bỏ qua: chưa cài golangci-lint)"
	@echo ">> govulncheck (CẦN MẠNG tới vuln.go.dev — chạy ở CI)"; \
		command -v govulncheck >/dev/null 2>&1 && govulncheck ./... || echo "   (bỏ qua: chưa cài hoặc proxy chặn vuln.go.dev — chạy ở CI)"
