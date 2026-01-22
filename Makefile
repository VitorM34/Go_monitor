# Service Monitor Makefile

.PHONY: help build run test clean docker-build docker-run docker-stop logs dev

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the Go application"
	@echo "  run          - Run the application locally"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run with Docker Compose"
	@echo "  docker-stop  - Stop Docker Compose"
	@echo "  logs         - Show Docker Compose logs"
	@echo "  dev          - Run in development mode"
	@echo "  migrate-up   - Run database migrations up"
	@echo "  migrate-down - Run database migrations down"

# Build the application
build:
	@echo "Building service-monitor..."
	go build -o bin/service-monitor ./cmd/server

# Run the application locally (requires PostgreSQL)
run:
	@echo "Running service-monitor..."
	go run ./cmd/server

# Run tests
test:
	@echo "Running tests..."
	go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	docker system prune -f

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t service-monitor:latest .

# Run with Docker Compose
docker-run:
	@echo "Starting services with Docker Compose..."
	docker-compose up -d

# Stop Docker Compose
docker-stop:
	@echo "Stopping Docker Compose services..."
	docker-compose down

# Show logs
logs:
	@echo "Showing Docker Compose logs..."
	docker-compose logs -f

# Development mode (with hot reload)
dev:
	@echo "Starting in development mode..."
	docker-compose up --build

# Database migrations
migrate-up:
	@echo "Running database migrations up..."
	docker-compose exec service-monitor ./main migrate up

migrate-down:
	@echo "Running database migrations down..."
	docker-compose exec service-monitor ./main migrate down

# Create a new service via API (example)
create-example-service:
	@echo "Creating example HTTP service..."
	curl -X POST http://localhost:8080/api/v1/services \
		-H "Content-Type: application/json" \
		-d '{"name":"Google","type":"http","endpoint":"https://google.com","interval":30,"timeout":5,"expected_status":200}'

# Create example TCP service
create-tcp-service:
	@echo "Creating example TCP service..."
	curl -X POST http://localhost:8080/api/v1/services \
		-H "Content-Type: application/json" \
		-d '{"name":"Local PostgreSQL","type":"tcp","endpoint":"localhost:5432","interval":60,"timeout":3}'

# Get all services
get-services:
	@echo "Getting all services..."
	curl -s http://localhost:8080/api/v1/services | jq .

# Get metrics
get-metrics:
	@echo "Getting metrics..."
	curl -s http://localhost:8080/api/v1/metrics | jq .

# Get incidents
get-incidents:
	@echo "Getting incidents..."
	curl -s http://localhost:8080/api/v1/incidents | jq .

# Health check
health:
	@echo "Checking application health..."
	curl -s http://localhost:8080/api/v1/health | jq .

# Setup development environment
setup-dev:
	@echo "Setting up development environment..."
	cp .env.example .env
	@echo "Please edit .env file with your configuration"
	@echo "Then run: make docker-run"

# Install dependencies
deps:
	@echo "Installing Go dependencies..."
	go mod download
	go mod tidy

# Format code
fmt:
	@echo "Formatting Go code..."
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Linting Go code..."
	golangci-lint run

# Generate API documentation (if using swag)
docs:
	@echo "Generating API documentation..."
	# swag init -g cmd/server/main.go

# Backup database
backup-db:
	@echo "Backing up database..."
	docker-compose exec postgres pg_dump -U monitor service_monitor > backup_$(shell date +%Y%m%d_%H%M%S).sql

# Restore database
restore-db:
	@echo "Restoring database..."
	@read -p "Enter backup file name: " file; \
	docker-compose exec -T postgres psql -U monitor service_monitor < $$file