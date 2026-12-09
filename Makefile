# Makefile for rental-ad-parser

.PHONY: help build test clean run run-test run-postgres dbutil stats list export clear install deps api-server api-test telegram-notify

# Default target
help:
	@echo "Available targets:"
	@echo "  build           - Build all binaries"
	@echo "  test            - Run all tests"
	@echo "  clean           - Clean build artifacts and test files"
	@echo "  run             - Run parser with default config"
	@echo "  run-test        - Run parser with test config (2 pages)"
	@echo "  run-postgres    - Run parser with PostgreSQL config"
	@echo "  api-server      - Start API server"
	@echo "  api-test        - Test API server with sample requests"
	@echo "  dbutil          - Show dbutil help"
	@echo "  stats           - Show database statistics"
	@echo "  list            - List all ads in database"
	@echo "  export          - Export ads to CSV"
	@echo "  clear           - Clear database (interactive)"
	@echo "  install         - Install dependencies"
	@echo "  deps            - Update dependencies"
	@echo "  demo            - Run database demo"
	@echo "  telegram-notify - Send latest 10 ads to Telegram"
	@echo "  docker-up       - Start services with Docker Compose"
	@echo "  docker-down     - Stop services with Docker Compose"
	@echo "  docker-logs     - Follow Docker logs"
	@echo "  docker-ps       - Show Docker container status"

# Build targets
build:
	@echo "Building parser..."
	@go build -o bin/parser ./cmd/parser
	@echo "Building dbutil..."
	@go build -o bin/dbutil ./cmd/dbutil
	@echo "Building test-db..."
	@go build -o bin/test-db ./cmd/test-db
	@echo "Building api-server..."
	@go build -o bin/api-server ./cmd/api-server
	@echo "Building telegram-notifier..."
	@go build -o bin/telegram-notifier ./cmd/telegram-notifier
	@echo "Build complete!"

# Test targets
test:
	@echo "Running tests..."
	@go test ./... -v

test-db:
	@echo "Running database tests..."
	@go test ./internal/storage -v

# Clean targets
clean:
	@echo "Cleaning up..."
	@rm -rf bin/
	@rm -f *.db
	@rm -f *_export.csv
	@rm -f test_*.csv
	@rm -f parser dbutil test-db api-server
	@echo "Clean complete!"

# Run targets
run:
	@echo "Running parser with default config..."
	@go run ./cmd/parser

run-test:
	@echo "Running parser with test config (2 pages)..."
	@go run ./cmd/parser -config=test-config.yaml

run-postgres:
	@echo "Running parser with PostgreSQL config..."
	@go run ./cmd/parser -config=config-postgres.yaml

telegram-notify:
	@echo "Sending latest 10 ads to Telegram..."
	@go run ./cmd/telegram-notifier -config=config.yaml

# API server targets
api-server:
	@echo "Starting API server..."
	@go run ./cmd/api-server -config=config-api.yaml

api-test:
	@echo "Testing API server..."
	@echo "Make sure the API server is running first with 'make api-server'"
	@echo ""
	@echo "Testing health endpoint..."
	@curl -s http://localhost:8080/api/v1/health | python3 -m json.tool || echo "API server not running or curl/python3 not available"
	@echo ""
	@echo "Testing ads endpoint..."
	@curl -s -H "X-API-Key: your-secret-api-key" "http://localhost:8080/api/v1/ads?page=1&page_size=5" | python3 -m json.tool || echo "API server not running or curl/python3 not available"
	@echo ""
	@echo "Testing stats endpoint..."
	@curl -s http://localhost:8080/api/v1/stats | python3 -m json.tool || echo "API server not running or curl/python3 not available"

# Database utility targets
dbutil:
	@go run ./cmd/dbutil

stats:
	@echo "Database statistics:"
	@go run ./cmd/dbutil -action=stats

list:
	@echo "Listing all ads:"
	@go run ./cmd/dbutil -action=list

export:
	@echo "Exporting to export.csv..."
	@go run ./cmd/dbutil -action=export-csv -output=export.csv
	@echo "Export complete!"

clear:
	@echo "Clearing database..."
	@go run ./cmd/dbutil -action=clear

# Demo and development targets
demo:
	@echo "Running database demo..."
	@go run ./cmd/test-db

# Dependency management
install:
	@echo "Installing dependencies..."
	@go mod download
	@go mod tidy

deps:
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy

# Development targets
dev-setup:
	@echo "Setting up development environment..."
	@mkdir -p bin/
	@cp config.yaml dev-config.yaml
	@echo "Development setup complete!"

# Docker targets (if needed in future)
docker-build:
	@echo "Building Docker image..."
	@docker build -t rental-ad-parser .

docker-run:
	@echo "Running in Docker..."
	@docker run --rm -v $(PWD):/data rental-ad-parser

# Docker Compose targets
docker-up:
	@echo "Starting services with Docker Compose..."
	@docker-compose up --build -d

docker-down:
	@echo "Stopping services with Docker Compose..."
	@docker-compose down

docker-logs:
	@echo "Following logs..."
	@docker-compose logs -f

docker-ps:
	@echo "Container status:"
	@docker-compose ps

# Linting and formatting
fmt:
	@echo "Formatting code..."
	@go fmt ./...

vet:
	@echo "Running go vet..."
	@go vet ./...

lint: fmt vet
	@echo "Linting complete!"

# Full development cycle
dev: clean install build test lint
	@echo "Development cycle complete!"

# Production targets
release: clean lint test build
	@echo "Release build complete!"
	@ls -la bin/

# Database management
db-backup:
	@echo "Creating database backup..."
	@cp rental_ads.db rental_ads_backup_$(shell date +%Y%m%d_%H%M%S).db
	@echo "Backup created!"

db-restore:
	@echo "Restoring database from backup..."
	@ls -la rental_ads_backup_*.db
	@echo "Choose a backup file to restore manually"

# Benchmarks
bench:
	@echo "Running benchmarks..."
	@go test ./internal/storage -bench=. -benchmem

# Coverage
coverage:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Quick start guide
quickstart:
	@echo "Quick start guide:"
	@echo "1. make install    - Install dependencies"
	@echo "2. make demo       - Run database demo"
	@echo "3. make run-test   - Run parser with test config"
	@echo "4. make stats      - View statistics"
	@echo "5. make export     - Export to CSV"
	@echo "6. make api-server - Start API server"
