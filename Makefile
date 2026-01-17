.PHONY: run build test clean db-migrate db-sample docker-up docker-down

# Run the development server
run:
	go run cmd/server/main.go

# Build the production binary
build:
	go build -o goblog cmd/server/main.go

# Run tests
test:
	go test ./...

# Clean build artifacts
clean:
	rm -f goblog

# Run database migrations
db-migrate:
	@echo "Running database migrations..."
	@go run cmd/server/main.go migrate

# Load sample data
db-sample:
	@echo "Loading sample data..."
	@psql -h localhost -U postgres -d goblog -f migrations/sample_data.sql

# Start Docker containers
docker-up:
	docker-compose up -d

# Stop Docker containers
docker-down:
	docker-compose down

# Create .env from example
env:
	@if [ ! -f .env ]; then cp .env.example .env; echo ".env created from .env.example"; else echo ".env already exists"; fi

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run migrations and load sample data
setup: env
	@echo "Setting up the database..."
	@psql -h localhost -U postgres -d postgres -c "CREATE DATABASE goblog;" || true
	@psql -h localhost -U postgres -d goblog -f migrations/001_initial.sql
	@psql -h localhost -U postgres -d goblog -f migrations/sample_data.sql
	@echo "Database setup complete!"

# Format code
fmt:
	go fmt ./...

# Run linter
lint:
	golangci-lint run

# Full setup from scratch
init: env deps setup
	@echo "Project initialized successfully!"
	@echo "Run 'make run' to start the server"
