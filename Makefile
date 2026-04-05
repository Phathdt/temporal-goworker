.PHONY: run build clean tidy lint infra-up infra-down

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

# Lint (requires golangci-lint)
lint:
	golangci-lint run ./...

# Start Temporal infrastructure (postgres + temporal + ui)
infra-up:
	docker compose up -d

# Stop and remove infrastructure containers
infra-down:
	docker compose down
