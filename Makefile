.PHONY: build run test docker-build docker-run clean help

# Default target
help:
	@echo "Available targets:"
	@echo "  build        - Build frontend and backend"
	@echo "  run          - Run locally (frontend + backend)"
	@echo "  test         - Run tests for both frontend and backend"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-run   - Run Docker container locally"
	@echo "  clean        - Clean build artifacts"

# Build frontend and backend
build:
	@echo "Building frontend..."
	cd frontend && npm install && npm run build
	@echo "Building backend..."
	cd backend && go mod download && go build -o bin/server main.go
	@echo "Build complete!"

# Run locally (requires both frontend and backend running separately)
run:
	@echo "Starting backend server..."
	cd backend && go run main.go

# Run tests
test:
	@echo "Running backend tests..."
	cd backend && go test ./...
	@echo "Running frontend tests..."
	cd frontend && npm test -- --run

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	docker build -t dops-demo-3:latest .

# Run Docker container locally
docker-run:
	@echo "Running Docker container..."
	docker-compose up

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf frontend/dist
	rm -rf frontend/node_modules
	rm -rf backend/bin
	@echo "Clean complete!"

