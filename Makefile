.PHONY: docs run-test dev-testx mocks tests

# Generate Swagger documentation
docs:
	@echo "Generating Swagger docs..."
	swag init -g cmd/server/main.go -o ./docs

# Run the application
run-test:
	@echo "Starting server..."
	GO_ENV=test go run ./cmd/server

# Run in test mode (generate docs + start server)
dev-test:
	@echo "Running in development mode..."
	make docs && make run-test

# Generate all mocks (via go:generate)
mocks:
	@echo "Generating mocks..."
	go generate ./...

# Run all tests with verbose output and race detector
tests:
	@echo "Running all tests..."
	ENV=test go test ./... -v -race -count=1

# Start full environment (MySQL + App)
up:
	@echo "Starting Docker environment..."
	docker compose up -d
	sleep 5
	GO_ENV=dev go run ./cmd/server

# Stop containers
down:
	@echo "Stopping Docker environment..."
	docker-compose down
