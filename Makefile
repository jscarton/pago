# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
BINARY_NAME=pago
BINARY_UNIX=$(BINARY_NAME)_unix

# Build the binary
build:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/example

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)_linux_amd64 -v ./cmd/example
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)_windows_amd64.exe -v ./cmd/example
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)_darwin_amd64 -v ./cmd/example
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BINARY_NAME)_darwin_arm64 -v ./cmd/example

# Run tests
test:
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with race detection
test-race:
	$(GOTEST) -v -race ./...

# Run integration tests (requires database)
test-integration:
	@echo "Running integration tests..."
	@echo "Make sure PostgreSQL is running and accessible"
	$(GOTEST) -v -tags=integration ./...

# Run benchmarks
bench:
	$(GOTEST) -v -bench=. ./...

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)
	rm -f $(BINARY_NAME)_*
	rm -f coverage.out
	rm -f coverage.html
	rm -f examples/basic/pago-basic
	rm -f examples/advanced/pago-advanced

# Download dependencies
deps:
	$(GOMOD) download
	$(GOMOD) verify

# Tidy dependencies
tidy:
	$(GOMOD) tidy

# Run linter
lint:
	golangci-lint run

# Run security scan
security:
	@echo "Running security scan with Gosec..."
	@if ! command -v gosec >/dev/null 2>&1; then \
		echo "Installing Gosec..."; \
		go install github.com/securego/gosec/v2/cmd/gosec@v2.19.0; \
	fi
	@$(GOCMD) run github.com/securego/gosec/v2/cmd/gosec@v2.19.0 ./... || echo "Security scan completed with findings"

# Format code
fmt:
	$(GOCMD) fmt ./...

# Run the application
run:
	$(GOBUILD) -o $(BINARY_NAME) -v ./cmd/example
	./$(BINARY_NAME)

# Run with environment variables
run-env:
	DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=testdb DB_SSLMODE=disable PORT=8080 $(MAKE) run

# Setup environment configuration
setup-env:
	@./setup-env.sh

# Copy environment example
env-example:
	@cp env.example .env
	@echo "Created .env file from env.example"
	@echo "Please edit .env with your configuration"

# Validate environment configuration
validate-env:
	@echo "Validating environment configuration..."
	@if [ -f .env ]; then \
		echo "✓ .env file exists"; \
		echo "Environment variables:"; \
		grep -v '^#' .env | grep -v '^$$' || echo "No environment variables set"; \
	else \
		echo "✗ .env file not found. Run 'make env-example' first"; \
		exit 1; \
	fi

# Build examples
build-examples:
	$(GOBUILD) -o examples/basic/pago-basic ./examples/basic
	$(GOBUILD) -o examples/advanced/pago-advanced ./examples/advanced

# Run examples
run-basic:
	$(GOBUILD) -o examples/basic/pago-basic ./examples/basic
	cd examples/basic && ./pago-basic

run-advanced:
	$(GOBUILD) -o examples/advanced/pago-advanced ./examples/advanced
	cd examples/advanced && ./pago-advanced

# Docker commands
docker-build:
	docker build -t $(BINARY_NAME) .

docker-run:
	docker run -p 8080:8080 $(BINARY_NAME)

docker-run-env:
	docker run -p 8080:8080 -e DB_HOST=host.docker.internal -e DB_PORT=5432 -e DB_USER=postgres -e DB_PASSWORD=postgres -e DB_NAME=testdb -e DB_SSLMODE=disable $(BINARY_NAME)

# Docker Compose commands
docker-compose-up:
	docker compose up -d || docker-compose up -d

docker-compose-down:
	docker compose down || docker-compose down

docker-compose-logs:
	docker compose logs -f || docker-compose logs -f

docker-compose-build:
	docker compose build || docker-compose build

docker-compose-restart:
	docker compose restart || docker-compose restart

docker-compose-test:
	docker compose up --build --abort-on-container-exit || docker-compose up --build --abort-on-container-exit

# Generate documentation
docs:
	$(GOCMD) doc -all ./... > docs.txt
	@echo "Documentation generated: docs.txt"

# Check code quality
check: fmt lint test
	@echo "Code quality checks completed"

# Full CI pipeline
ci: deps check test-coverage security
	@echo "CI pipeline completed successfully"

# Development setup
dev-setup: install-tools setup-env
	@echo "Development environment setup complete"

# Install tools
install-tools:
	$(GOGET) github.com/golangci/golangci-lint/cmd/golangci-lint
	$(GOGET) github.com/securego/gosec/v2/cmd/gosec@v2.19.0
	@echo "Development tools installed successfully"

# Help
help:
	@echo "Available targets:"
	@echo "  build          - Build the binary"
	@echo "  build-all      - Build for multiple platforms"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  test-race      - Run tests with race detection"
	@echo "  test-integration - Run integration tests (requires database)"
	@echo "  bench          - Run benchmarks"
	@echo "  clean          - Clean build artifacts"
	@echo "  deps           - Download dependencies"
	@echo "  tidy           - Tidy dependencies"
	@echo "  lint           - Run linter"
	@echo "  security       - Run security scan"
	@echo "  fmt            - Format code"
	@echo "  run            - Run the application"
	@echo "  run-env        - Run with environment variables"
	@echo "  setup-env      - Interactive environment setup"
	@echo "  env-example    - Copy environment example file"
	@echo "  validate-env   - Validate environment configuration"
	@echo "  build-examples - Build example applications"
	@echo "  run-basic      - Run basic example"
	@echo "  run-advanced   - Run advanced example"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  docker-run-env - Run Docker container with environment"
	@echo "  docker-compose-up - Start services with Docker Compose"
	@echo "  docker-compose-down - Stop services with Docker Compose"
	@echo "  docker-compose-logs - View Docker Compose logs"
	@echo "  docker-compose-build - Build services with Docker Compose"
	@echo "  docker-compose-test - Test services with Docker Compose"
	@echo "  docs           - Generate documentation"
	@echo "  check          - Run code quality checks (fmt, lint, test)"
	@echo "  ci             - Run full CI pipeline"
	@echo "  dev-setup      - Setup development environment"
	@echo "  install-tools  - Install development tools"
	@echo "  help           - Show this help message"

.PHONY: build build-all test test-coverage test-race test-integration bench clean deps tidy lint security fmt run run-env setup-env env-example validate-env build-examples run-basic run-advanced docker-build docker-run docker-run-env docker-compose-up docker-compose-down docker-compose-logs docker-compose-build docker-compose-restart docker-compose-test docs check ci dev-setup install-tools help
