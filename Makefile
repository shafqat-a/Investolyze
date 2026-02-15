.PHONY: dev dev-down build test migrate-up migrate-down

# Start all services
dev:
	docker compose up --build

# Stop all services
dev-down:
	docker compose down

# Build backend binary
build:
	cd backend && go build -o bin/server ./cmd/server

# Run backend tests
test:
	cd backend && go test ./...

# Run migrations up (requires running PG)
migrate-up:
	cd backend && go run ./cmd/server migrate-up

# Run migrations down (requires running PG)
migrate-down:
	cd backend && go run ./cmd/server migrate-down
