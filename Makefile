.PHONY: build run test clean docker-build docker-run dev setup help

# Variables
BINARY_NAME=registry
DOCKER_IMAGE=cupertino-registry
GO_VERSION=1.21

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

setup: ## Setup development environment
	@echo "Setting up development environment..."
	@go mod download
	@mkdir -p packages data templates static
	@cp .env.example .env
	@echo "✅ Setup complete! Edit .env with your configuration."

build: ## Build the binary
	@echo "Building $(BINARY_NAME)..."
	@CGO_ENABLED=1 go build -ldflags="-s -w" -o $(BINARY_NAME) .
	@echo "✅ Build complete: ./$(BINARY_NAME)"

run: ## Run the development server
	@echo "Starting development server..."
	@go run .

dev: ## Run with auto-reload (requires air: go install github.com/cosmtrek/air@latest)
	@echo "Starting development server with auto-reload..."
	@air

test: ## Run tests
	@echo "Running tests..."
	@go test -v ./...

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -f $(BINARY_NAME)
	@rm -f $(BINARY_NAME)-*
	@echo "✅ Clean complete"

# Docker targets
docker-build: ## Build Docker image
	@echo "Building Docker image..."
	@docker build -t $(DOCKER_IMAGE):latest .
	@echo "✅ Docker image built: $(DOCKER_IMAGE):latest"

docker-run: ## Run Docker container
	@echo "Running Docker container..."
	@docker run --rm -p 8080:8080 \
		-v $(PWD)/packages:/app/packages \
		-v $(PWD)/data:/app/data \
		-e ADMIN_API_KEY=dev-key-123 \
		$(DOCKER_IMAGE):latest

docker-compose-up: ## Start with docker-compose
	@echo "Starting with docker-compose..."
	@docker-compose up -d
	@echo "✅ Services started. Visit http://localhost:8080"

docker-compose-down: ## Stop docker-compose services
	@echo "Stopping docker-compose services..."
	@docker-compose down
	@echo "✅ Services stopped"

docker-compose-logs: ## View docker-compose logs
	@docker-compose logs -f

# Release targets
release-linux: ## Build for Linux
	@echo "Building for Linux..."
	@CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY_NAME)-linux-amd64 .
	@echo "✅ Linux build complete: ./$(BINARY_NAME)-linux-amd64"

release-darwin: ## Build for macOS
	@echo "Building for macOS..."
	@CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o $(BINARY_NAME)-darwin-amd64 .
	@CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY_NAME)-darwin-arm64 .
	@echo "✅ macOS builds complete: ./$(BINARY_NAME)-darwin-*"

release-all: clean release-linux release-darwin ## Build for all platforms
	@echo "✅ All platform builds complete"

# Development utilities
fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

lint: ## Lint code (requires golangci-lint)
	@echo "Linting code..."
	@golangci-lint run
	@echo "✅ Linting complete"

mod-tidy: ## Tidy go modules
	@echo "Tidying go modules..."
	@go mod tidy
	@echo "✅ Modules tidied"

# Sample data for testing
populate-sample: ## Populate with sample packages
	@echo "Populating with sample packages..."
	@./scripts/populate-sample.sh || echo "Run 'make create-sample-script' first"

create-sample-script: ## Create sample data population script
	@echo "Creating sample data script..."
	@mkdir -p scripts
	@cat > scripts/populate-sample.sh << 'EOF'
#!/bin/bash
set -e

API_KEY="$${ADMIN_API_KEY:-dev-key-123}"
BASE_URL="$${BASE_URL:-http://localhost:8080}"

echo "Populating registry with sample packages..."

# Create sample packages
mkdir -p tmp/sample-packages

# Package 1: hello-world
mkdir -p tmp/sample-packages/hello-world/bin
cat > tmp/sample-packages/hello-world/bin/hello << 'HELLO'
#!/bin/bash
echo "Hello from Cupertino Package Registry!"
HELLO
chmod +x tmp/sample-packages/hello-world/bin/hello

tar -czf tmp/hello-world-1.0.0.tar.gz -C tmp/sample-packages/hello-world .

curl -X POST "$$BASE_URL/api/packages" \
  -H "X-API-Key: $$API_KEY" \
  -F 'metadata={"name":"hello-world","version":"1.0.0","description":"A simple hello world package","license":"MIT","homepage":"https://github.com/example/hello-world","files":{"bin/hello":"/usr/local/bin/hello"}}' \
  -F "file=@tmp/hello-world-1.0.0.tar.gz"

# Package 2: dev-tools
mkdir -p tmp/sample-packages/dev-tools/{bin,lib}
cat > tmp/sample-packages/dev-tools/bin/devtool << 'DEVTOOL'
#!/bin/bash
echo "Development tool v2.1.0"
echo "Usage: devtool [command]"
DEVTOOL
chmod +x tmp/sample-packages/dev-tools/bin/devtool

echo "lib content" > tmp/sample-packages/dev-tools/lib/helper.txt

tar -czf tmp/dev-tools-2.1.0.tar.gz -C tmp/sample-packages/dev-tools .

curl -X POST "$$BASE_URL/api/packages" \
  -H "X-API-Key: $$API_KEY" \
  -F 'metadata={"name":"dev-tools","version":"2.1.0","description":"Essential development tools for macOS","license":"Apache-2.0","homepage":"https://github.com/example/dev-tools","dependencies":{"git":">=2.0.0"},"files":{"bin/devtool":"/usr/local/bin/devtool","lib/":"usr/local/lib/dev-tools/"}}' \
  -F "file=@tmp/dev-tools-2.1.0.tar.gz"

# Package 3: media-converter  
mkdir -p tmp/sample-packages/media-converter/bin
cat > tmp/sample-packages/media-converter/bin/convert << 'CONVERT'
#!/bin/bash
echo "Media Converter v1.5.2"
echo "Converting media files..."
CONVERT
chmod +x tmp/sample-packages/media-converter/bin/convert

tar -czf tmp/media-converter-1.5.2.tar.gz -C tmp/sample-packages/media-converter .

curl -X POST "$$BASE_URL/api/packages" \
  -H "X-API-Key: $$API_KEY" \
  -F 'metadata={"name":"media-converter","version":"1.5.2","description":"Fast media file converter with support for multiple formats","license":"GPL-3.0","homepage":"https://github.com/example/media-converter","dependencies":{"ffmpeg":">=4.0.0"},"files":{"bin/convert":"/usr/local/bin/media-convert"}}' \
  -F "file=@tmp/media-converter-1.5.2.tar.gz"

echo "Sample packages populated successfully!"
echo "Visit $$BASE_URL to see the packages"

# Cleanup
rm -rf tmp/
EOF
	@chmod +x scripts/populate-sample.sh
	@echo "✅ Sample script created: scripts/populate-sample.sh"

# Check targets
check-deps: ## Check if required tools are installed
	@echo "Checking dependencies..."
	@command -v go >/dev/null 2>&1 || (echo "❌ Go is required but not installed" && exit 1)
	@command -v docker >/dev/null 2>&1 || (echo "⚠️  Docker not found (optional for local development)")
	@command -v curl >/dev/null 2>&1 || (echo "❌ curl is required but not installed" && exit 1)
	@echo "✅ Dependencies check complete"

check-env: ## Check environment configuration
	@echo "Checking environment..."
	@[ -f .env ] && echo "✅ .env file exists" || echo "⚠️  .env file not found (using defaults)"
	@[ -d packages ] && echo "✅ packages directory exists" || echo "ℹ️  packages directory will be created"
	@[ -d templates ] && echo "✅ templates directory exists" || echo "❌ templates directory missing"
	@[ -d static ] && echo "✅ static directory exists" || echo "❌ static directory missing"
	@echo "✅ Environment check complete"

# Default target
all: check-deps build ## Check dependencies and build

# Quick development workflow
dev-setup: setup create-sample-script ## Complete development setup
	@echo "✅ Development environment ready!"
	@echo "Next steps:"
	@echo "  1. Edit .env with your configuration"  
	@echo "  2. Run 'make run' to start the server"
	@echo "  3. Run 'make populate-sample' to add test data"