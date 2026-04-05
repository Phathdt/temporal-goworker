.PHONY: run build clean tidy fmt lint mock test test-coverage \
        infra-up infra-down \
        run-orders run-refunds run-shipments run-checkout \
        build-all services-up services-down

APP     := temporal-goworker
DIST    := dist
BINARY  := $(DIST)/$(APP)

# Run the app locally
run:
	go run main.go

# Build binary to dist/
build:
	mkdir -p $(DIST)
	go build -ldflags="-s -w" -o $(BINARY) .

# Remove dist/
clean:
	rm -rf $(DIST)

# Tidy dependencies
tidy:
	go mod tidy

# Format all Go source files
fmt:
	gofmt -w .

# Lint (requires golangci-lint)
lint:
	golangci-lint run ./...

# Generate mocks via mockery (installed as a Go tool: go get -tool github.com/vektra/mockery/v2)
mock:
	go tool mockery

# Run all tests
test:
	go test ./... -count=1

# Run unit tests with coverage report (services + repos; fails if total < 90%)
# Temporal workflow/activity packages require a live server — excluded intentionally.
test-coverage:
	go test ./modules/.../application/... ./modules/.../infrastructure/repositories/... \
		-count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out
	@go tool cover -func=coverage.out | grep -E "^total" | awk '{if ($$3+0 < 90) {print "Coverage below 90%: " $$3; exit 1}}'

# Start Temporal infrastructure (postgres + temporal + ui)
infra-up:
	docker compose up -d

# Stop and remove infrastructure containers
infra-down:
	docker compose down

# Per-service run targets
run-orders:
	go run main.go orders-svc

run-refunds:
	go run main.go refunds-svc

run-shipments:
	go run main.go shipments-svc

run-checkout:
	go run main.go checkout-svc

# Build all binaries (single binary covers all subcommands)
build-all: build

# Start infra + app service containers
services-up:
	docker compose --profile services up -d --build

# Stop infra + app service containers
services-down:
	docker compose --profile services down
