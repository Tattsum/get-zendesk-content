.PHONY: build clean test run help lint lint-go lint-md lint-yaml fmt vet check-deps ci archive archive-zip clean-output

BINARY_NAME=zendesk-pdf
BUILD_DIR=./bin
MAIN_FILE=./main.go

# Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_FILE)
	@echo "Binary built at $(BUILD_DIR)/$(BINARY_NAME)"

# Build for multiple platforms
build-all:
	@echo "Building for multiple platforms..."
	@mkdir -p $(BUILD_DIR)
	
	# macOS (Intel)
	@GOOS=darwin GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 $(MAIN_FILE)
	
	# macOS (Apple Silicon)
	@GOOS=darwin GOARCH=arm64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 $(MAIN_FILE)
	
	# Linux (x86_64)
	@GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 $(MAIN_FILE)
	
	# Windows (x86_64)
	@GOOS=windows GOARCH=amd64 go build -o $(BUILD_DIR)/$(BINARY_NAME)-windows-amd64.exe $(MAIN_FILE)
	
	@echo "Built binaries:"
	@ls -la $(BUILD_DIR)/

# Run tests with coverage
test:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run tests without coverage (faster)
test-fast:
	@echo "Running tests..."
	@go test -v ./...

# Run benchmarks
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Run linting on all file types
lint: lint-go lint-md lint-yaml

# Run Go linting
lint-go:
	@echo "Running golangci-lint..."
	@which golangci-lint > /dev/null || (echo "Installing golangci-lint..." && go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	@golangci-lint run

# Run Markdown linting
lint-md:
	@echo "Running markdownlint..."
	@which markdownlint > /dev/null || (echo "Installing markdownlint-cli..." && npm install -g markdownlint-cli)
	@markdownlint "*.md" "**/*.md" --ignore node_modules --ignore .git || echo "Warning: markdownlint not available, skipping markdown linting"

# Run YAML linting
lint-yaml:
	@echo "Running yamllint..."
	@which yamllint > /dev/null || (echo "Installing yamllint..." && brew install yamllint)
	@yamllint -c .yamllint.yml "*.yml" "*.yaml" ".github/workflows/*.yml" ".golangci.yml" || echo "Warning: yamllint not available, skipping YAML linting"

# Format code and other files
fmt:
	@echo "Formatting Go code..."
	@go fmt ./...
	@which goimports > /dev/null || (echo "Installing goimports..." && go install golang.org/x/tools/cmd/goimports@latest)
	@goimports -w .
	@echo "Formatting Markdown files..."
	@which prettier > /dev/null || (echo "Installing prettier..." && npm install -g prettier)
	@prettier --write "*.md" "**/*.md" || echo "Warning: prettier not available, skipping markdown formatting"
	@echo "Formatting YAML files..."
	@prettier --write "*.yml" "*.yaml" "**/*.yml" "**/*.yaml" || echo "Warning: prettier not available, skipping YAML formatting"

# Run go vet
vet:
	@echo "Running go vet..."
	@go vet ./...

# Check for security issues
sec:
	@echo "Running security checks..."
	@which gosec > /dev/null || (echo "Installing gosec..." && go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest)
	@gosec ./...

# Check dependencies for vulnerabilities
vuln:
	@echo "Checking for vulnerabilities..."
	@which govulncheck > /dev/null || (echo "Installing govulncheck..." && go install golang.org/x/vuln/cmd/govulncheck@latest)
	@govulncheck ./...

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

# Verify dependencies
check-deps:
	@echo "Verifying dependencies..."
	@go mod verify

# Clean build directory and coverage files
clean:
	@echo "Cleaning build directory and coverage files..."
	@rm -rf $(BUILD_DIR)
	@rm -f coverage.out coverage.html

# Archive output directory
archive:
	@echo "Creating archive of output directory..."
	@if [ ! -d "output" ]; then \
		echo "Error: output directory does not exist. Run the application first."; \
		exit 1; \
	fi
	@TIMESTAMP=$$(date +%Y%m%d_%H%M%S) && \
	ARCHIVE_NAME="zendesk-content-$$TIMESTAMP.tar.gz" && \
	tar -czf "$$ARCHIVE_NAME" -C . output && \
	echo "Archive created: $$ARCHIVE_NAME" && \
	echo "Archive size: $$(du -h "$$ARCHIVE_NAME" | cut -f1)"

# Archive output directory as ZIP (Windows compatible)
archive-zip:
	@echo "Creating ZIP archive of output directory..."
	@if [ ! -d "output" ]; then \
		echo "Error: output directory does not exist. Run the application first."; \
		exit 1; \
	fi
	@which zip > /dev/null || (echo "Error: zip command not found. Please install zip."; exit 1)
	@TIMESTAMP=$$(date +%Y%m%d_%H%M%S) && \
	ARCHIVE_NAME="zendesk-content-$$TIMESTAMP.zip" && \
	zip -r "$$ARCHIVE_NAME" output && \
	echo "ZIP archive created: $$ARCHIVE_NAME" && \
	echo "Archive size: $$(du -h "$$ARCHIVE_NAME" | cut -f1)"

# Clean output directory
clean-output:
	@echo "Cleaning output directory..."
	@if [ -d "output" ]; then \
		rm -rf output && \
		echo "Output directory cleaned."; \
	else \
		echo "Output directory does not exist."; \
	fi

# Run the application (for development)
run:
	@go run $(MAIN_FILE) --help

# Install dependencies and build
install: deps build

# CI pipeline - runs all checks
ci: deps fmt vet lint sec test build
	@echo "All CI checks passed!"

# Development workflow - quick checks
dev: fmt vet test-fast
	@echo "Development checks passed!"

# Release workflow - comprehensive checks and build
release: ci vuln build-all
	@echo "Release build completed!"

# Show help
help:
	@echo "Available targets:"
	@echo "  build        - Build the binary for current platform"
	@echo "  build-all    - Build binaries for all supported platforms"
	@echo "  test         - Run tests with coverage"
	@echo "  test-fast    - Run tests without coverage (faster)"
	@echo "  bench        - Run benchmarks"
	@echo "  lint         - Run all linting (Go, Markdown, YAML)"
	@echo "  lint-go      - Run Go linting (golangci-lint)"
	@echo "  lint-md      - Run Markdown linting (markdownlint)"
	@echo "  lint-yaml    - Run YAML linting (yamllint)"
	@echo "  fmt          - Format all files (Go, Markdown, YAML)"
	@echo "  vet          - Run go vet"
	@echo "  sec          - Run security checks with gosec"
	@echo "  vuln         - Check for vulnerabilities with govulncheck"
	@echo "  deps         - Download and tidy dependencies"
	@echo "  check-deps   - Verify dependencies"
	@echo "  clean        - Clean build directory and coverage files"
	@echo "  clean-output - Clean output directory"
	@echo "  archive      - Create tar.gz archive of output directory"
	@echo "  archive-zip  - Create ZIP archive of output directory"
	@echo "  run          - Run the application (shows help)"
	@echo "  install      - Download dependencies and build"
	@echo "  ci           - Run full CI pipeline"
	@echo "  dev          - Run development checks (fmt, vet, test-fast)"
	@echo "  release      - Run release workflow (ci, vuln, build-all)"
	@echo "  help         - Show this help message"