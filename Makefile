.PHONY: all build clean install test darwin-universal darwin-arm64 darwin-amd64 windows-amd64 windows-arm64 linux-amd64 linux-arm64 checksums archives docker-build docker-run

# Variables
BINARY_NAME=kv-inject
VERSION?=dev
DIST_DIR=./dist
LDFLAGS=-s -w
DOCKER_IMAGE?=kv-inject
DOCKER_TAG?=latest

# Default target
all: clean build

# Build all binaries
build: darwin-arm64 darwin-amd64 darwin-universal windows-amd64 windows-arm64 linux-amd64 linux-arm64

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(DIST_DIR)
	@rm -f $(BINARY_NAME)

# Create dist directory
$(DIST_DIR):
	@mkdir -p $(DIST_DIR)

# macOS builds
darwin-arm64: $(DIST_DIR)
	@echo "Building for macOS (Apple Silicon - arm64)..."
	@GOOS=darwin GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 .

darwin-amd64: $(DIST_DIR)
	@echo "Building for macOS (Intel - amd64)..."
	@GOOS=darwin GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-darwin-amd64 .

darwin-universal: darwin-arm64 darwin-amd64
	@echo "Creating universal binary for macOS..."
	@lipo -create -output $(DIST_DIR)/$(BINARY_NAME)-darwin-universal \
		$(DIST_DIR)/$(BINARY_NAME)-darwin-arm64 \
		$(DIST_DIR)/$(BINARY_NAME)-darwin-amd64
	@chmod +x $(DIST_DIR)/$(BINARY_NAME)-darwin-universal

# Windows builds
windows-amd64: $(DIST_DIR)
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-windows-amd64.exe .

windows-arm64: $(DIST_DIR)
	@echo "Building for Windows (arm64)..."
	@GOOS=windows GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-windows-arm64.exe .

# Linux builds
linux-amd64: $(DIST_DIR)
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64 .

linux-arm64: $(DIST_DIR)
	@echo "Building for Linux (arm64)..."
	@GOOS=linux GOARCH=arm64 go build -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64 .

# Create archives
archives: build
	@echo "Creating archives..."
	@cd $(DIST_DIR) && \
		tar -czf $(BINARY_NAME)-$(VERSION)-darwin-universal.tar.gz $(BINARY_NAME)-darwin-universal && \
		tar -czf $(BINARY_NAME)-$(VERSION)-darwin-arm64.tar.gz $(BINARY_NAME)-darwin-arm64 && \
		tar -czf $(BINARY_NAME)-$(VERSION)-darwin-amd64.tar.gz $(BINARY_NAME)-darwin-amd64 && \
		zip -q $(BINARY_NAME)-$(VERSION)-windows-amd64.zip $(BINARY_NAME)-windows-amd64.exe && \
		zip -q $(BINARY_NAME)-$(VERSION)-windows-arm64.zip $(BINARY_NAME)-windows-arm64.exe && \
		tar -czf $(BINARY_NAME)-$(VERSION)-linux-amd64.tar.gz $(BINARY_NAME)-linux-amd64 && \
		tar -czf $(BINARY_NAME)-$(VERSION)-linux-arm64.tar.gz $(BINARY_NAME)-linux-arm64

# Generate checksums
checksums: archives
	@echo "Generating checksums..."
	@cd $(DIST_DIR) && shasum -a 256 *.tar.gz *.zip > checksums.txt
	@echo "Checksums:"
	@cat $(DIST_DIR)/checksums.txt

# Install local binary (macOS)
install: darwin-universal
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(DIST_DIR)/$(BINARY_NAME)-darwin-universal /usr/local/bin/$(BINARY_NAME)
	@echo "Installed successfully!"

# Run tests
test:
	@echo "Running tests..."
	@go test -v ./...

# Build for local development
dev:
	@echo "Building for local development..."
	@go build -o $(BINARY_NAME) .

# Docker targets
docker-build:
	@echo "Building Docker image $(DOCKER_IMAGE):$(DOCKER_TAG)..."
	@docker build -t $(DOCKER_IMAGE):$(DOCKER_TAG) .

docker-run:
	@echo "Running Docker container..."
	@docker run --rm -it $(DOCKER_IMAGE):$(DOCKER_TAG)

# Display help
help:
	@echo "Available targets:"
	@echo "  all              - Clean and build all binaries (default)"
	@echo "  build            - Build all platform binaries"
	@echo "  clean            - Remove build artifacts"
	@echo "  dev              - Build for local development"
	@echo "  install          - Install universal macOS binary to /usr/local/bin"
	@echo "  test             - Run tests"
	@echo "  archives         - Create compressed archives"
	@echo "  checksums        - Generate SHA256 checksums"
	@echo ""
	@echo "Platform-specific builds:"
	@echo "  darwin-universal - macOS universal binary (Intel + Apple Silicon)"
	@echo "  darwin-arm64     - macOS Apple Silicon"
	@echo "  darwin-amd64     - macOS Intel"
	@echo "  windows-amd64    - Windows x64"
	@echo "  windows-arm64    - Windows ARM64"
	@echo "  linux-amd64      - Linux x64"
	@echo "  linux-arm64      - Linux ARM64"
	@echo ""
	@echo "Docker targets:"
	@echo "  docker-build     - Build Docker image"
	@echo "  docker-run       - Run Docker container"
	@echo ""
	@echo "Environment variables:"
	@echo "  VERSION          - Version string for archives (default: dev)"
	@echo "  DOCKER_IMAGE     - Docker image name (default: kv-inject)"
	@echo "  DOCKER_TAG       - Docker image tag (default: latest)"
	@echo ""
	@echo "Examples:"
	@echo "  make build"
	@echo "  make VERSION=v1.0.0 checksums"
	@echo "  make install"
	@echo "  make docker-build"
	@echo "  make DOCKER_IMAGE=myrepo/kv-inject DOCKER_TAG=v1.0.0 docker-build"
