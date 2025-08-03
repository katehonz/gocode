# Default model
MODEL ?= qwen3-coder:latest

# Build variables
LDFLAGS := -ldflags "-X github.com/katehonz/gocode/config.BuildModel=$(MODEL)"

# Default host and port
OLLAMA_HOST ?= 127.0.0.1
OLLAMA_PORT ?= 11434

.PHONY: build build-qwen build-llama build-gemma build-mistral build-phi clean run

# Default build
build:
	go build $(LDFLAGS) -o gocode main.go

# Model-specific builds
build-qwen:
	@echo "Building with Qwen model..."
	go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=qwen3-coder:latest" -o gocode-qwen main.go

build-llama:
	@echo "Building with Llama model..."
	go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=llama3.2" -o gocode-llama main.go

build-gemma:
	@echo "Building with Gemma model..."
	go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=gemma2:2b" -o gocode-gemma main.go

build-mistral:
	@echo "Building with Mistral model..."
	go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=mistral" -o gocode-mistral main.go

build-phi:
	@echo "Building with Phi model..."
	go build -ldflags "-X github.com/katehonz/gocode/config.BuildModel=phi3" -o gocode-phi main.go

# Build all models
build-all: build-qwen build-llama build-gemma build-mistral build-phi

# Run with environment variables
run: build
	OLLAMA_HOST=$(OLLAMA_HOST) OLLAMA_PORT=$(OLLAMA_PORT) ./gocode

# Clean build artifacts
clean:
	rm -f gocode gocode-*

# Install dependencies
deps:
	go mod download

# Run tests
test:
	go test ./...

# Development mode with hot reload (requires air)
dev:
	air

# Format code
fmt:
	go fmt ./...

# Lint code (requires golangci-lint)
lint:
	golangci-lint run

# Help
help:
	@echo "Available targets:"
	@echo "  make build          - Build with default model ($(MODEL))"
	@echo "  make build MODEL=X  - Build with specific model"
	@echo "  make build-qwen     - Build with Qwen model"
	@echo "  make build-llama    - Build with Llama model"
	@echo "  make build-gemma    - Build with Gemma model"
	@echo "  make build-mistral  - Build with Mistral model"
	@echo "  make build-phi      - Build with Phi model"
	@echo "  make build-all      - Build all model variants"
	@echo "  make run            - Build and run with environment variables"
	@echo "  make clean          - Remove build artifacts"
	@echo "  make deps           - Download dependencies"
	@echo "  make test           - Run tests"
	@echo "  make fmt            - Format code"
	@echo "  make lint           - Lint code"
	@echo ""
	@echo "Environment variables:"
	@echo "  MODEL       - Model to build with (default: qwen3)"
	@echo "  OLLAMA_HOST - Ollama server host (default: 127.0.0.1)"
	@echo "  OLLAMA_PORT - Ollama server port (default: 11434)"