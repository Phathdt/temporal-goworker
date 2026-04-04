.PHONY: run build tidy lint infra-up infra-down

# Run the app locally
run:
	go run main.go

# Build binary
build:
	go build -o tempora-goworker .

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
