# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary info
BINARY_NAME=flaunch-anti-bot
BINARY_PATH=./bin/$(BINARY_NAME)
MAIN_PATH=./cmd/server

# Build targets
.PHONY: all build clean test run deps help

# Default target
all: clean deps build

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p bin
	$(GOBUILD) -o $(BINARY_PATH) $(MAIN_PATH)
	@echo "Binary built: $(BINARY_PATH)"

# Build for multiple platforms
build-cross:
	@echo "Building for multiple platforms..."
	@mkdir -p bin
	# Linux amd64
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o ./bin/$(BINARY_NAME)-linux-amd64 $(MAIN_PATH)
	@echo "Cross-platform binaries built in ./bin/"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	@rm -rf bin/
	@echo "Cleaned build artifacts"

# Run tests
test:
	@echo "Running tests..."
	$(GOTEST) -v ./...

# Run tests excluding integration tests
test-unit:
	@echo "Running unit tests..."
	$(GOTEST) -v ./... -short

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests with coverage (excluding integration tests)
test-coverage-unit:
	@echo "Running unit tests with coverage..."
	$(GOTEST) -v -short -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) tidy

# Run the application
run: build
	@echo "Running $(BINARY_NAME)..."
	$(BINARY_PATH)

# Run in development mode (with go run)
dev:
	@echo "Running in development mode..."
	$(GOCMD) run $(MAIN_PATH)

# Format code
fmt:
	@echo "Formatting code..."
	$(GOCMD) fmt ./...

# Lint code (requires golangci-lint)
lint:
	@echo "Running linter..."
	golangci-lint run

# Install development tools
install-tools:
	@echo "Installing development tools..."
	$(GOGET) -u github.com/golangci/golangci-lint/cmd/golangci-lint

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary"
	@echo "  build-cross  - Build for multiple platforms"
	@echo "  clean        - Clean build artifacts"
	@echo "  test         - Run all tests"
	@echo "  test-unit    - Run unit tests (excluding integration)"
	@echo "  test-coverage- Run tests with coverage report"
	@echo "  test-coverage-unit - Run unit tests with coverage report"
	@echo "  deps         - Download dependencies"
	@echo "  run          - Build and run the application"
	@echo "  dev          - Run in development mode"
	@echo "  fmt          - Format code"
	@echo "  lint         - Run linter"
	@echo "  install-tools- Install development tools"
	@echo "  help         - Show this help message" 