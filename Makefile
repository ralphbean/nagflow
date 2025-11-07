# Makefile for NagFlow

# Binary name
BINARY_NAME=nagflow

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt
GOMOD=$(GOCMD) mod

# Build directory
BUILD_DIR=.

.PHONY: all build clean test test-unit test-lint test-smoke help

# Default target
all: build

# Build the application
build:
	@echo "Building $(BINARY_NAME)..."
	$(GOBUILD) -o $(BUILD_DIR)/$(BINARY_NAME) -v

# Run all tests (meta-target)
test: test-lint test-unit test-smoke
	@echo "All tests passed!"

# Run linting checks
test-lint:
	@echo "Running gofmt check..."
	@test -z "$$(gofmt -l .)" || (echo "Code is not formatted. Run 'go fmt ./...'"; exit 1)
	@echo "Running go vet..."
	$(GOVET) ./...
	@echo "Linting passed!"

# Run unit tests
test-unit:
	@echo "Running unit tests..."
	$(GOTEST) -v ./tests/unit/...
	@echo "Unit tests passed!"

# Run smoke tests
test-smoke: build
	@echo "Running smoke tests..."
	@./hack/smoke-test.sh
	@echo "Smoke tests passed!"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	$(GOCLEAN)
	rm -f $(BUILD_DIR)/$(BINARY_NAME)
	@echo "Clean complete!"

# Download and verify dependencies
deps:
	@echo "Downloading dependencies..."
	$(GOMOD) download
	$(GOMOD) verify
	@echo "Dependencies ready!"

# Help target
help:
	@echo "NagFlow Makefile targets:"
	@echo "  make build      - Build the application"
	@echo "  make test       - Run all tests (lint + unit + smoke)"
	@echo "  make test-lint  - Run linting checks (fmt + vet)"
	@echo "  make test-unit  - Run unit tests"
	@echo "  make test-smoke - Run smoke tests (requires build)"
	@echo "  make clean      - Remove build artifacts"
	@echo "  make deps       - Download and verify dependencies"
	@echo "  make help       - Show this help message"
