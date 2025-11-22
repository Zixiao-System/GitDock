.PHONY: build run test clean docker-build docker-up docker-down install-deps

# Build the application
build:
	CGO_ENABLED=1 go build -o bin/gitdock ./cmd/server

# Run the application
run:
	./bin/gitdock

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf repositories/
	rm -rf ci-workspace/

# Install dependencies (requires libgit2)
install-deps:
	go mod download
	go mod tidy

# Docker operations
docker-build:
	docker build -t gitdock:latest .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f gitdock

# Development
dev:
	go run ./cmd/server

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Generate go.sum
mod-tidy:
	go mod tidy
