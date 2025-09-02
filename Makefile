# Go Excel Cold Email Generator Makefile

.PHONY: run build test clean deps help dev watch start-dev run-dev

# Default target
help:
	@echo "Available commands:"
	@echo "  make run        - Run the application"
	@echo "  make run-dev    - Run in development mode (manual restart)"
	@echo "  make dev        - Run with auto-reload (recommended for development)"
	@echo "  make watch      - Same as dev"
	@echo "  make start-dev  - Setup complete development environment"
	@echo "  make build      - Build the application"
	@echo "  make test       - Run the test client"
	@echo "  make deps       - Download dependencies"
	@echo "  make clean      - Clean build artifacts and uploads"
	@echo "  make help       - Show this help message"

# Install dependencies
deps:
	go mod download
	go mod tidy

# Run the application
run:
	@echo "🚀 Starting Go Excel Cold Email Generator..."
	@echo "📝 Make sure to set your GEMINI_API_KEY in .env file"
	@echo "🌐 Server will be available at: http://localhost:8080"
	@echo "❤️  Health check: http://localhost:8080/health"
	go run main.go

# Simple development run (manual restart required)
run-dev:
	@echo "🛠️  Starting in development mode (manual restart)..."
	@echo "📝 Make sure your .env file is configured with GEMINI_API_KEY"
	@echo "🔄 Restart manually after code changes"
	@echo "🌐 Server: http://localhost:8080"
	go run main.go

# Build the application
build:
	@echo "Building application..."
	go build -o go_excel_app main.go

# Run test client
test:
	@echo "Running test client..."
	@echo "Make sure the server is running first with 'make run'"
	go run test/test_client.go

# Clean build artifacts and uploads
clean:
	@echo "Cleaning up..."
	rm -f go_excel_app
	rm -rf uploads/*
	@echo "Clean complete"

# Development run with auto-reload (requires air)
dev:
	@echo "🚀 Starting development server with auto-reload..."
	@echo "📝 Make sure your .env file is configured with GEMINI_API_KEY"
	@echo "🔄 Code changes will automatically restart the server"
	@if [ -f ~/go/bin/air ]; then \
		~/go/bin/air; \
	elif [ -f $(go env GOPATH)/bin/air ]; then \
		$(go env GOPATH)/bin/air; \
	else \
		echo "❌ Air not found. Installing..."; \
		go install github.com/air-verse/air@latest; \
		~/go/bin/air; \
	fi

# Alias for dev
watch: dev

# Complete development environment setup
start-dev:
	@echo "🔧 Setting up development environment..."
	@if [ ! -f .env ]; then \
		echo "📋 Creating .env from template..."; \
		cp .env.example .env; \
		echo "⚠️  Please edit .env and add your GEMINI_API_KEY"; \
		echo "   Get your API key from: https://makersuite.google.com/app/apikey"; \
	fi
	@echo "📦 Installing dependencies..."
	go mod download
	go mod tidy
	@echo "🏗️  Installing Air for hot-reload..."
	go install github.com/air-verse/air@latest
	@echo "✅ Development environment ready!"
	@echo "🚀 Run 'make dev' to start the development server"
