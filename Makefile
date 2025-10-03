.PHONY: build clean test run install fmt vet lint help

# Binary name
BINARY_NAME=viash-parser
BINARY_PATH=./$(BINARY_NAME)

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet

# Build the binary
build:
	$(GOBUILD) -o $(BINARY_NAME) -v .

# Clean build artifacts
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)

# Run tests
test:
	$(GOTEST) -v ./...

# Run the application with example config
run: build
	$(BINARY_PATH) parse example/config.vsh.yaml

# Install dependencies
deps:
	$(GOMOD) download
	$(GOMOD) tidy

# Install the binary globally
install:
	$(GOCMD) install .

# Format code
fmt:
	$(GOFMT) -s -w .

# Run go vet
vet:
	$(GOVET) ./...

# Run example with different formats
demo: build
	@echo "=== Pretty Format ==="
	$(BINARY_PATH) parse example/config.vsh.yaml
	@echo "\n=== Struct Format ==="
	$(BINARY_PATH) parse --format=struct example/config.vsh.yaml
	@echo "\n=== Validation Only ==="
	$(BINARY_PATH) parse --validate-only example/config.vsh.yaml

# Development setup
dev-setup: deps fmt vet

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-linux-amd64 .
	GOOS=darwin GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-darwin-amd64 .
	GOOS=windows GOARCH=amd64 $(GOBUILD) -o $(BINARY_NAME)-windows-amd64.exe .

# Help
help:
	@echo "Available targets:"
	@echo "  build      - Build the binary"
	@echo "  clean      - Clean build artifacts"
	@echo "  test       - Run tests"
	@echo "  run        - Build and run with example config"
	@echo "  demo       - Run examples with different output formats"
	@echo "  deps       - Download and tidy dependencies"
	@echo "  install    - Install binary globally"
	@echo "  fmt        - Format code"
	@echo "  vet        - Run go vet"
	@echo "  dev-setup  - Setup development environment"
	@echo "  build-all  - Build for multiple platforms"
	@echo "  help       - Show this help message"

# Default target
all: dev-setup build test
