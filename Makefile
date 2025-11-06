.PHONY: build run test clean install dev help

# Variables
BINARY_NAME=browser
BUILD_DIR=bin
CMD_DIR=cmd/browser
GO=go

# Default target
all: build

## help: Display this help message
help:
	@echo "Available targets:"
	@echo "  build      - Build the browser binary"
	@echo "  run        - Run the browser"
	@echo "  dev        - Run in development mode with auto-reload"
	@echo "  test       - Run tests"
	@echo "  clean      - Clean build artifacts"
	@echo "  install    - Install dependencies"
	@echo "  lint       - Run linter"

## build: Build the browser binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/$(BINARY_NAME) ./$(CMD_DIR)
	@echo "Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

## run: Run the browser
run: build
	@echo "Starting browser..."
	./$(BUILD_DIR)/$(BINARY_NAME)

## run-headless: Run browser in headless mode
run-headless: build
	@echo "Starting browser in headless mode..."
	./$(BUILD_DIR)/$(BINARY_NAME) -headless

## run-url: Run browser with initial URL
run-url: build
	@echo "Starting browser with URL..."
	./$(BUILD_DIR)/$(BINARY_NAME) -url "https://www.google.com"

## dev: Run in development mode
dev:
	@echo "Starting in development mode..."
	$(GO) run ./$(CMD_DIR) -url "https://www.google.com"

## test: Run tests
test:
	@echo "Running tests..."
	$(GO) test -v -race -cover ./...

## test-coverage: Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	$(GO) test -v -race -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## clean: Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	@echo "Clean complete"

## install: Install dependencies
install:
	@echo "Installing dependencies..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "Dependencies installed"

## lint: Run linter
lint:
	@echo "Running linter..."
	golangci-lint run ./...

## fmt: Format code
fmt:
	@echo "Formatting code..."
	$(GO) fmt ./...
	gofmt -s -w .

## vet: Run go vet
vet:
	@echo "Running go vet..."
	$(GO) vet ./...

## mod-update: Update dependencies
mod-update:
	@echo "Updating dependencies..."
	$(GO) get -u ./...
	$(GO) mod tidy
