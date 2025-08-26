# Discord Mini Bot Makefile

.PHONY: build run test clean docker-build docker-run help

# Default target
help:
	@echo "Discord Mini Bot - Available targets:"
	@echo "  build         - Build the bot binary"
	@echo "  run           - Run the bot (requires DISCORD_TOKEN)"
	@echo "  test          - Run all tests"
	@echo "  test-verbose  - Run tests with verbose output"
	@echo "  clean         - Clean build artifacts"
	@echo "  docker-build  - Build Docker image"
	@echo "  docker-run    - Run bot in Docker container"
	@echo "  lint          - Run golangci-lint (if installed)"
	@echo "  fmt           - Format Go code"
	@echo ""
	@echo "Environment variables:"
	@echo "  DISCORD_TOKEN    - Your Discord bot token (required)"
	@echo "  REPLY_PROB       - Reply probability 0.0-1.0 (default: 0.1)"
	@echo "  COOLDOWN_SEC     - Cooldown in seconds (default: 10)"
	@echo "  CHANNEL_WHITELIST - Comma-separated channel IDs (optional)"

# Build the bot binary
build:
	@echo "Building Discord Mini Bot..."
	@mkdir -p bin
	@go build -o bin/discord-mini ./cmd/bot
	@echo "✅ Build complete: bin/discord-mini"

# Run the bot
run: build
	@echo "Starting Discord Mini Bot..."
	@./bin/discord-mini

# Run all tests
test:
	@echo "Running tests..."
	@go test ./...
	@echo "✅ All tests passed"

# Run tests with verbose output
test-verbose:
	@echo "Running tests (verbose)..."
	@go test -v ./...

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@go clean
	@echo "✅ Clean complete"

# Build Docker image
docker-build:
	@echo "Building Docker image..."
	@docker build -t discord-mini-bot .
	@echo "✅ Docker image built: discord-mini-bot"

# Run bot in Docker container
docker-run:
	@echo "Running bot in Docker container..."
	@docker run --rm \
		-e DISCORD_TOKEN=${DISCORD_TOKEN} \
		-e REPLY_PROB=${REPLY_PROB} \
		-e COOLDOWN_SEC=${COOLDOWN_SEC} \
		-e CHANNEL_WHITELIST=${CHANNEL_WHITELIST} \
		discord-mini-bot

# Format Go code
fmt:
	@echo "Formatting Go code..."
	@go fmt ./...
	@echo "✅ Code formatted"

# Run linter (if golangci-lint is installed)
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
		echo "✅ Linting complete"; \
	else \
		echo "⚠️  golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# Download dependencies
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy
	@echo "✅ Dependencies updated"

# Create release build
release: clean
	@echo "Building release version..."
	@mkdir -p bin
	@CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o bin/discord-mini-linux-amd64 ./cmd/bot
	@CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -ldflags="-w -s" -o bin/discord-mini-darwin-amd64 ./cmd/bot
	@CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="-w -s" -o bin/discord-mini-windows-amd64.exe ./cmd/bot
	@echo "✅ Release builds complete"
