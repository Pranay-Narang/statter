# Variables
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')

LDFLAGS := -X github.com/Pranay-Narang/statter/internal/utils.Version=$(VERSION) \
           -X github.com/Pranay-Narang/statter/internal/utils.Commit=$(COMMIT) \
           -X github.com/Pranay-Narang/statter/internal/utils.BuildTime=$(BUILD_TIME)

.DEFAULT_GOAL := help

.PHONY: help
help:
	@echo "Statter - PostgreSQL Schema Explorer & Performance Monitor"
	@echo ""
	@echo "  make install-deps    Install Go and Node dependencies"
	@echo "  make build-frontend  Build React frontend"
	@echo "  make build           Build Go binary with embedded frontend"
	@echo "  make dev-backend     Run Go backend in development mode"
	@echo "  make dev-frontend    Run Vite dev server"
	@echo "  make test            Run unit tests"
	@echo "  make clean           Remove build artifacts"
	@echo "  make all             Clean and build everything"
	@echo ""

.PHONY: install-deps
install-deps:
	@echo "Installing Go dependencies..."
	go mod download
	@echo "Installing Node dependencies..."
	cd web && npm install
	@echo "Dependencies installed successfully"

.PHONY: build-frontend
build-frontend:
	@echo "Building frontend..."
	cd web && npm run build
	@echo "Frontend built successfully"

.PHONY: build
build: build-frontend
	@echo "Copying frontend to embed location..."
	@rm -rf internal/server/web
	@mkdir -p internal/server/web
	@cp -r web/dist internal/server/web/
	@echo "Building backend with embedded frontend..."
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/statter ./cmd/statter
	@echo "Build complete: bin/statter"
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"

.PHONY: dev-backend
dev-backend:
	@echo "Starting backend in development mode..."
	go run -ldflags "$(LDFLAGS)" ./cmd/statter $(ARGS)

.PHONY: dev-frontend
dev-frontend:
	@echo "Starting frontend development server..."
	cd web && npm run dev

.PHONY: test
test:
	@echo "Running unit tests..."
	go test -v ./...

.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf web/dist/
	rm -rf internal/server/web/
	@echo "Clean complete"

.PHONY: all
all: clean build
	@echo "Full build complete"
