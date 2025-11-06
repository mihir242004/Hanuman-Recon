.PHONY: build clean test install run-server run-cli dev deps lint format

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=go vet

# Binary names
SERVER_BINARY=hanuman-server
CLI_BINARY=hanuman

# Build directory
BIN_DIR=bin

# Build the application
build:
	@echo "Building Hanuman-Recon..."
	@mkdir -p $(BIN_DIR)
	$(GOBUILD) -o $(BIN_DIR)/$(SERVER_BINARY) ./cmd/server
	$(GOBUILD) -o $(BIN_DIR)/$(CLI_BINARY) ./cmd/hanuman
	@echo "Build completed successfully!"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	@rm -rf $(BIN_DIR)
	@echo "Clean completed!"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy
	@echo "Dependencies updated!"

# Build and install to /usr/local/bin
install: build
	@echo "Installing Hanuman-Recon..."
	sudo cp $(BIN_DIR)/$(SERVER_BINARY) /usr/local/bin/
	sudo cp $(BIN_DIR)/$(CLI_BINARY) /usr/local/bin/
	@echo "Installation completed!"
	@echo "Run 'hanuman-server' to start the web interface"
	@echo "Run 'hanuman --help' to use the CLI"

# Run web server
run-server: build
	@echo "Starting Hanuman-Recon web server..."
	./$(BIN_DIR)/$(SERVER_BINARY)

# Run CLI (show help)
run-cli: build
	@echo "Hanuman-Recon CLI:"
	./$(BIN_DIR)/$(CLI_BINARY) --help

# Development mode with hot reload
dev:
	@echo "Starting development server..."
	@if ! command -v gin &> /dev/null; then \
		echo "Installing gin for hot reload..."; \
		$(GOGET) github.com/gin-gonic/gin; \
	fi
	gin run ./cmd/server

# Lint code
lint:
	@echo "Running linter..."
	@if ! command -v golangci-lint &> /dev/null; then \
		echo "Installing golangci-lint..."; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin v1.54.2; \
	fi
	golangci-lint run

# Format code
format:
	@echo "Formatting code..."
	$(GOFMT) -s -w .

# Vet code
vet:
	@echo "Vetting code..."
	$(GOVET) ./...

# Build release binaries for multiple platforms
release:
	@echo "Building release binaries..."
	@mkdir -p $(BIN_DIR)/release

	# Linux AMD64
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/release/$(CLI_BINARY)-linux-amd64 ./cmd/hanuman
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/release/$(SERVER_BINARY)-linux-amd64 ./cmd/server

	# Darwin AMD64
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/release/$(CLI_BINARY)-darwin-amd64 ./cmd/hanuman
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/release/$(SERVER_BINARY)-darwin-amd64 ./cmd/server

	# Darwin ARM64
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BIN_DIR)/release/$(CLI_BINARY)-darwin-arm64 ./cmd/hanuman
	GOOS=darwin GOARCH=arm64 $(GOBUILD) -o $(BIN_DIR)/release/$(SERVER_BINARY)-darwin-arm64 ./cmd/server

	# Windows AMD64
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/release/$(CLI_BINARY)-windows-amd64.exe ./cmd/hanuman
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BIN_DIR)/release/$(SERVER_BINARY)-windows-amd64.exe ./cmd/server

	@echo "Release binaries built in $(BIN_DIR)/release/"
	@ls -la $(BIN_DIR)/release/

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t hanuman-recon:latest .
	@echo "Docker image built successfully!"

# Create Docker image
docker-image:
	@echo "Creating Docker image..."
	docker build -t hanuman-recon:$(shell git rev-parse --short HEAD) .
	docker tag hanuman-recon:$(shell git rev-parse --short HEAD) hanuman-recon:latest

# Run with Docker
docker-run:
	@echo "Running Hanuman-Recon in Docker..."
	docker run -p 8080:8080 -v $(HOME)/.hanuman-recon:/root/.hanuman-recon hanuman-recon:latest

# Setup development environment
setup-dev:
	@echo "Setting up development environment..."
	$(GOGET) -u github.com/gin-gonic/gin
	$(GOGET) -u github.com/gorilla/websocket
	$(GOGET) -u github.com/mattn/go-sqlite3
	$(GOGET) -u github.com/spf13/cobra
	$(GOGET) -u github.com/spf13/viper
	$(GOGET) -u github.com/sirupsen/logrus
	$(GOGET) -u github.com/google/uuid
	$(GOGET) -u github.com/stretchr/testify/assert
	$(GOGET) -u golang.org/x/tools/cmd/golangci-lint
	@echo "Development environment setup completed!"

# Quick check to ensure everything builds
check:
	@echo "Quick build check..."
	$(GOBUILD) -o /tmp/hanuman-build-test ./cmd/server
	$(GOBUILD) -o /tmp/hanuman-build-test ./cmd/hanuman
	@rm -f /tmp/hanuman-build-test
	@echo "Build check passed!"

# Show help
help:
	@echo "Hanuman-Recon Build System"
	@echo ""
	@echo "Available targets:"
	@echo "  build          - Build the application"
	@echo "  clean          - Clean build artifacts"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage report"
	@echo "  deps           - Download/update dependencies"
	@echo "  install        - Build and install to /usr/local/bin"
	@echo "  run-server     - Build and run the web server"
	@echo "  run-cli        - Build and show CLI help"
	@echo "  dev            - Run in development mode with hot reload"
	@echo "  lint           - Run linter"
	@echo "  format         - Format code"
	@echo "  vet            - Vet code"
	@echo "  release        - Build release binaries for multiple platforms"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run in Docker container"
	@echo "  setup-dev      - Setup development environment"
	@echo "  check          - Quick build check"
	@echo "  help           - Show this help message"