#!/bin/bash

# Go Excel Cold Email Generator Startup Script

set -e

echo "🚀 Starting Go Excel Cold Email Generator..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | cut -d' ' -f3 | sed 's/go//')
echo "✅ Go version: $GO_VERSION"

# Check if .env file exists
if [ ! -f .env ]; then
    echo "⚠️  .env file not found. Creating from template..."
    cp .env.example .env
    echo "📝 Please edit .env file and add your MISTRAL_API_KEY"
    echo "   You can get your API key from: https://console.mistral.ai/"
    echo ""
    read -p "Press Enter after updating .env file..." -r
fi

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
fi

# Check if MISTRAL_API_KEY is set
if [ -z "$MISTRAL_API_KEY" ] || [ "$MISTRAL_API_KEY" = "your_mistral_api_key_here" ]; then
    echo "❌ MISTRAL_API_KEY is not set in .env file"
    echo "   Please update your .env file with a valid Mistral API key"
    exit 1
fi

echo "✅ Environment variables loaded"

# Install dependencies
echo "📦 Installing dependencies..."
go mod download
go mod tidy

# Create uploads directory
mkdir -p uploads
echo "✅ Created uploads directory"

# Build the application
echo "🔨 Building application..."
go build -o go_excel_app main.go
echo "✅ Build completed"

# Start the server
echo "🌟 Starting server on port ${PORT:-8080}..."
echo "   Health check: http://localhost:${PORT:-8080}/health"
echo "   API endpoint: http://localhost:${PORT:-8080}/upload-spreadsheet"
echo ""
echo "   Workers: ${WORKERS:-10}"
echo "   Max retries: ${MAX_RETRIES:-3}"
echo ""
echo "📋 To test the server, run: make test"
echo "🛑 To stop the server, press Ctrl+C"
echo ""

./go_excel_app
