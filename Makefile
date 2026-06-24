# Goprobe Makefile

BINARY_NAME=goprobe
BUILD_DIR=./build
GO=go

.PHONY: all build clean test run install lint

all: clean build

build:
	@echo "🔨 Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/netscan
	@echo "✅ Build complete: $(BUILD_DIR)/$(BINARY_NAME)"

build-all:
	@echo "🔨 Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	GOOS=linux GOARCH=amd64 $(GO) build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 ./cmd/netscan
	GOOS=darwin GOARCH=amd64 $(GO) build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 ./cmd/netscan
	GOOS=windows GOARCH=amd64 $(GO) build -ldflags="-s -w" -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe ./cmd/netscan
	@echo "✅ Multi-platform build complete"

clean:
	@echo "🧹 Cleaning..."
	@rm -rf $(BUILD_DIR)
	@echo "✅ Clean complete"

test:
	@echo "🧪 Running tests..."
	$(GO) test -v ./...

run: build
	$(BUILD_DIR)/$(BINARY_NAME) -t 127.0.0.1 -p 22,80,443

install: build
	@echo "📦 Installing to /usr/local/bin..."
	@cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/
	@echo "✅ Installed! Run: goprobe --help"

lint:
	@echo "🔍 Running linter..."
	golangci-lint run ./...

deps:
	@echo "📥 Downloading dependencies..."
	$(GO) mod download
	$(GO) mod tidy

.DEFAULT_GOAL := build
