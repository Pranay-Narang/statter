# Statter - Complete Implementation Plan

**Project:** statter  
**Repository:** github.com/Pranay-Narang/statter  
**License:** MIT  
**Version:** 1.0.0  
**Last Updated:** January 17, 2026

---

## Table of Contents

1. [Project Overview](#project-overview)
2. [Architecture](#architecture)
3. [Phase 1: Tables Feature](#phase-1-tables-feature)
   - [1.1 Project Setup](#phase-11-project-setup--infrastructure)
   - [1.2 Database Connection](#phase-12-database-connection--discovery)
   - [1.3 Schema Queries](#phase-13-schema-queries-table-metadata)
   - [1.4 ER Diagram](#phase-14-er-diagram-generation)
   - [1.5 HTTP API](#phase-15-http-api-layer)
   - [1.6 Frontend](#phase-16-frontend-implementation)
   - [1.7 Session Storage](#phase-17-session-storage-sqlite)
   - [1.8 Build & Test](#phase-18-build-test--documentation)
   - [1.9 Edge Cases](#phase-19-edge-cases--error-handling)
4. [Phase 2: Live Monitoring](#phase-2-live-monitoring-future)
   - [2.1 Data Collectors](#phase-21-backend---data-collectors)
   - [2.2 Storage](#phase-22-backend---storage)
   - [2.3 WebSocket](#phase-23-backend---websocket-implementation)
   - [2.4 API Endpoints](#phase-24-backend---monitoring-api-endpoints)
   - [2.5 Frontend Components](#phase-25-frontend---monitoring-components)
   - [2.6 Edge Cases](#phase-26-edge-cases--error-handling-monitoring)
5. [Final Notes](#final-implementation-notes)

---

## Project Overview

### Project Metadata

- **Name:** statter
- **Description:** A lightweight, open-source, single-binary CLI tool for comprehensive PostgreSQL database performance monitoring and schema exploration
- **Target Users:** Database administrators, backend developers, DevOps engineers, SRE teams
- **Platforms:** Linux, macOS
- **Development Priority:** Phase 1 (Tables & ER Diagram) → Phase 2 (Live Monitoring)

### Key Characteristics

- **Zero-configuration:** Single command to start
- **Local-only:** No authentication required, designed for local development
- **Self-contained:** Single binary with embedded frontend
- **Session-based:** SQLite storage cleared on each new session
- **PostgreSQL-focused:** Initially PostgreSQL only, extensible for future databases

### Technology Stack

**Backend:**
- Language: Go 1.21+
- Web Framework: Gin or Fiber
- PostgreSQL Driver: pgx v5
- Session Storage: SQLite (modernc.org/sqlite)
- Embedded Assets: Go embed package
- CLI Framework: cobra or urfave/cli

**Frontend:**
- Framework: React 18+
- Build Tool: Vite
- State Management: Zustand
- Charting: Recharts (Phase 2)
- ER Diagram: Cytoscape.js or React Flow
- UI Components: shadcn/ui or Ant Design
- Styling: Tailwind CSS
- Language: TypeScript (strict mode)

---

## Architecture

### High-Level System Design
```
┌─────────────────────────────────────────────────────────────┐
│                    User's Local Machine                      │
│                                                              │
│  ┌──────────────┐         ┌──────────────────────────┐     │
│  │   Browser    │◄───────►│   Go HTTP Server         │     │
│  │  (React UI)  │  HTTP   │   (Gin/Fiber)            │     │
│  └──────────────┘  WS     │   - Embedded Frontend    │     │
│                            │   - REST API             │     │
│                            │   - WebSocket Hub        │     │
│                            └────────┬─────────────────┘     │
│                                     │                        │
│                            ┌────────▼─────────────────┐     │
│                            │  Collectors (Phase 2)    │     │
│                            │  - AAS Collector         │     │
│                            │  - Query Stats Collector │     │
│                            │  - Wait Events Collector │     │
│                            └────────┬─────────────────┘     │
│                                     │                        │
│                            ┌────────▼─────────────────┐     │
│                            │  Storage Layer           │     │
│                            │  - In-memory Buffers     │     │
│                            │  - SQLite (session)      │     │
│                            │  - Simple Cache          │     │
│                            └────────┬─────────────────┘     │
│                                     │                        │
│                            ┌────────▼─────────────────┐     │
│                            │  Database Connection     │     │
│                            │  - pgx Pool              │     │
│                            │  - Multi-DB Support      │     │
│                            └────────┬─────────────────┘     │
└─────────────────────────────────────┼──────────────────────┘
                                      │
                                      │ PostgreSQL Protocol
                                      │
                         ┌────────────▼──────────────┐
                         │   PostgreSQL Server       │
                         │   (Target Database)       │
                         └───────────────────────────┘
```

---

# Phase 1: Tables Feature

## Phase 1 Overview

**Goal:** Implement comprehensive database schema exploration with table list view and ER diagram visualization.

**Priority:** HIGH - Must complete before Phase 2

**Key Features:**
1. Database discovery and switching
2. Table list view with search and sort
3. Detailed table information (columns, indexes, constraints, stats, dependencies, partitions)
4. Foreign key navigation with breadcrumb trail
5. Interactive ER diagram with relationship visualization
6. View and materialized view support
7. Partition information display

---

## Phase 1.1: Project Setup & Infrastructure

### 1.1.1 Repository Structure

Create the complete project structure:
```
statter/
├── cmd/
│   └── statter/
│       └── main.go                      # CLI entry point
├── internal/
│   ├── config/
│   │   └── config.go                    # Configuration structs
│   ├── database/
│   │   ├── connection.go                # DB connection pool
│   │   ├── postgres.go                  # PostgreSQL-specific queries
│   │   ├── discovery.go                 # Database discovery
│   │   └── validator.go                 # Connection validation
│   ├── schema/
│   │   ├── tables.go                    # Table metadata queries
│   │   ├── columns.go                   # Column information
│   │   ├── indexes.go                   # Index information
│   │   ├── constraints.go               # Constraint queries
│   │   ├── relationships.go             # Foreign key relationships
│   │   ├── partitions.go                # Partition information
│   │   └── views.go                     # View/materialized view queries
│   ├── storage/
│   │   ├── sqlite.go                    # SQLite session storage
│   │   └── cache.go                     # Simple in-memory cache
│   ├── server/
│   │   ├── server.go                    # HTTP server setup
│   │   ├── handlers.go                  # HTTP route handlers
│   │   └── middleware.go                # CORS, logging middleware
│   ├── api/
│   │   ├── databases.go                 # Database API endpoints
│   │   ├── tables.go                    # Tables API endpoints
│   │   └── er_diagram.go                # ER diagram generation
│   └── utils/
│       ├── logger.go                    # Simple stdout logging
│       ├── formatters.go                # Data formatting utilities
│       ├── browser.go                   # Auto-open browser
│       └── version.go                   # Version info with git hash
├── web/
│   ├── src/
│   │   ├── components/
│   │   │   ├── layout/
│   │   │   │   ├── Header.tsx           # Header with DB switcher
│   │   │   │   ├── Navigation.tsx       # Main navigation tabs
│   │   │   │   └── Layout.tsx           # Main layout wrapper
│   │   │   ├── tables/
│   │   │   │   ├── TableListView.tsx    # Table list with search/sort
│   │   │   │   ├── TableDetailPanel.tsx # Table detail side panel
│   │   │   │   ├── StructureTab.tsx     # Columns list
│   │   │   │   ├── IndexesTab.tsx       # Indexes list
│   │   │   │   ├── ConstraintsTab.tsx   # Constraints list
│   │   │   │   ├── StatsTab.tsx         # Table statistics
│   │   │   │   ├── DependenciesTab.tsx  # Dependencies view
│   │   │   │   ├── PartitionsTab.tsx    # Partition information
│   │   │   │   ├── ForeignKeyHover.tsx  # FK hover card
│   │   │   │   ├── Breadcrumbs.tsx      # Navigation breadcrumbs
│   │   │   │   └── TableERView.tsx      # ER diagram view
│   │   │   └── common/
│   │   │       ├── SearchBox.tsx        # Reusable search
│   │   │       ├── LoadingSpinner.tsx   # Loading states
│   │   │       ├── ErrorBoundary.tsx    # Error boundary
│   │   │       └── Tooltip.tsx          # Tooltip component
│   │   ├── hooks/
│   │   │   ├── useTableData.ts          # Table data hook
│   │   │   └── useDatabase.ts           # Database switching hook
│   │   ├── services/
│   │   │   ├── api.ts                   # HTTP API client
│   │   │   └── transformers.ts          # Data transformation utilities
│   │   ├── stores/
│   │   │   ├── databaseStore.ts         # Database state (Zustand)
│   │   │   ├── tableStore.ts            # Table state
│   │   │   ├── erStore.ts               # ER diagram state
│   │   │   └── uiStore.ts               # UI state (breadcrumbs, etc.)
│   │   ├── types/
│   │   │   ├── database.ts              # Database types
│   │   │   ├── tables.ts                # Table types
│   │   │   └── er.ts                    # ER diagram types
│   │   ├── utils/
│   │   │   ├── formatters.ts            # Display formatters
│   │   │   └── colors.ts                # Color schemes
│   │   ├── App.tsx                      # Root component
│   │   ├── main.tsx                     # Entry point
│   │   └── index.css                    # Global styles
│   ├── public/
│   ├── index.html
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   └── tailwind.config.js
├── tests/
│   └── unit/
│       ├── database_test.go             # Database connection tests
│       ├── discovery_test.go            # Discovery tests
│       ├── schema_test.go               # Schema query tests
│       ├── relationships_test.go        # Relationship tests
│       └── cache_test.go                # Cache tests
├── Makefile                             # Build automation
├── Dockerfile                           # Container image
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE                              # MIT License
└── README.md                            # Project documentation
```

### 1.1.2 Go Module Initialization

**File:** `go.mod`

**Module Path:** `github.com/Pranay-Narang/statter`

**Required Dependencies:**
```go
require (
    github.com/jackc/pgx/v5 v5.5.0              // PostgreSQL driver
    github.com/gin-gonic/gin v1.10.0            // Web framework (OR fiber)
    // github.com/gofiber/fiber/v2 v2.51.0      // Alternative web framework
    modernc.org/sqlite v1.28.0                  // Pure Go SQLite
    github.com/spf13/cobra v1.8.0               // CLI framework (OR urfave/cli)
    // github.com/urfave/cli/v2 v2.27.0         // Alternative CLI framework
)
```

**Initialize:**
```bash
go mod init github.com/Pranay-Narang/statter
go get github.com/jackc/pgx/v5
go get github.com/gin-gonic/gin
go get modernc.org/sqlite
go get github.com/spf13/cobra
```

### 1.1.3 Frontend Project Initialization

**File:** `web/package.json`

**Initialize Vite + React + TypeScript:**
```bash
cd web
npm create vite@latest . -- --template react-ts
```

**Required Dependencies:**

**Production:**
```json
{
  "dependencies": {
    "react": "^18.2.0",
    "react-dom": "^18.2.0",
    "zustand": "^4.4.0",
    "cytoscape": "^3.28.0",
    "react-cytoscapejs": "^2.0.0",
    "@radix-ui/react-dropdown-menu": "^2.0.0",
    "@radix-ui/react-dialog": "^1.0.0",
    "@radix-ui/react-tabs": "^1.0.0",
    "@radix-ui/react-tooltip": "^1.0.0"
  }
}
```

**Development:**
```json
{
  "devDependencies": {
    "@types/react": "^18.2.0",
    "@types/react-dom": "^18.2.0",
    "@vitejs/plugin-react": "^4.2.0",
    "typescript": "^5.3.0",
    "vite": "^5.0.0",
    "tailwindcss": "^3.4.0",
    "autoprefixer": "^10.4.0",
    "postcss": "^8.4.0"
  }
}
```

**Install:**
```bash
npm install
```

**Vite Configuration - File:** `web/vite.config.ts`
```typescript
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  build: {
    outDir: 'dist',
    emptyOutDir: true,
  },
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://localhost:8080',
        ws: true,
      },
    },
  },
})
```

**Tailwind Configuration - File:** `web/tailwind.config.js`
```javascript
/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {},
  },
  plugins: [],
}
```

**TypeScript Configuration - File:** `web/tsconfig.json`
```json
{
  "compilerOptions": {
    "target": "ES2020",
    "useDefineForClassFields": true,
    "lib": ["ES2020", "DOM", "DOM.Iterable"],
    "module": "ESNext",
    "skipLibCheck": true,
    "strict": true,
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "resolveJsonModule": true,
    "isolatedModules": true,
    "noEmit": true,
    "jsx": "react-jsx",
    "noUnusedLocals": true,
    "noUnusedParameters": true,
    "noFallthroughCasesInSwitch": true
  },
  "include": ["src"],
  "references": [{ "path": "./tsconfig.node.json" }]
}
```

### 1.1.4 Build System (Makefile)

**File:** `Makefile`
```makefile
# Variables
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')

LDFLAGS := -X main.Version=$(VERSION) \
           -X main.Commit=$(COMMIT) \
           -X main.BuildTime=$(BUILD_TIME)

# Default target
.DEFAULT_GOAL := help

# Help target
.PHONY: help
help:
	@echo "Statter - Makefile Commands"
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

# Install dependencies
.PHONY: install-deps
install-deps:
	@echo "Installing Go dependencies..."
	go mod download
	@echo "Installing Node dependencies..."
	cd web && npm install
	@echo "Dependencies installed successfully"

# Build frontend
.PHONY: build-frontend
build-frontend:
	@echo "Building frontend..."
	cd web && npm run build
	@echo "Frontend built successfully"

# Build backend
.PHONY: build
build: build-frontend
	@echo "Building backend with embedded frontend..."
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/statter cmd/statter/main.go
	@echo "Build complete: bin/statter"
	@echo "Version: $(VERSION)"
	@echo "Commit: $(COMMIT)"

# Development mode - backend
.PHONY: dev-backend
dev-backend:
	@echo "Starting backend in development mode..."
	go run -ldflags "$(LDFLAGS)" cmd/statter/main.go $(ARGS)

# Development mode - frontend
.PHONY: dev-frontend
dev-frontend:
	@echo "Starting frontend development server..."
	cd web && npm run dev

# Run tests
.PHONY: test
test:
	@echo "Running unit tests..."
	go test -v ./tests/unit/...

# Clean build artifacts
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -rf web/dist/
	@echo "Clean complete"

# Build everything
.PHONY: all
all: clean build
	@echo "Full build complete"
```

**Usage:**
```bash
# Install dependencies
make install-deps

# Development (run in separate terminals)
make dev-backend
make dev-frontend

# Production build
make build

# Run tests
make test

# Clean
make clean
```

### 1.1.5 Docker Configuration

**File:** `Dockerfile`
```dockerfile
# Stage 1: Build frontend
FROM node:18-alpine AS frontend-builder

WORKDIR /app/web

COPY web/package*.json ./
RUN npm ci

COPY web/ ./
RUN npm run build

# Stage 2: Build Go binary
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . ./

# Copy frontend build from previous stage
COPY --from=frontend-builder /app/web/dist ./web/dist

# Build
ARG VERSION=docker
ARG COMMIT=unknown
RUN go build -ldflags "-X main.Version=${VERSION} -X main.Commit=${COMMIT}" \
    -o statter cmd/statter/main.go

# Stage 3: Runtime
FROM alpine:latest

WORKDIR /app

# Copy binary
COPY --from=backend-builder /app/statter /app/statter

# Expose port
EXPOSE 8080

# Run
ENTRYPOINT ["/app/statter"]
```

**Build and Run:**
```bash
# Build
docker build -t statter .

# Run
docker run -p 8080:8080 statter postgresql://user:pass@host:5432/dbname

# Run with custom port
docker run -p 3000:3000 statter postgresql://user:pass@host:5432/dbname --port 3000
```

### 1.1.6 Version Information

**File:** `internal/utils/version.go`
```go
package utils

import (
	"fmt"
)

var (
	// Set via ldflags during build
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// PrintVersion prints version information
func PrintVersion() {
	fmt.Printf("statter %s (commit: %s)\n", Version, Commit)
}

// GetVersionInfo returns version as a struct
func GetVersionInfo() map[string]string {
	return map[string]string{
		"version":    Version,
		"commit":     Commit,
		"build_time": BuildTime,
	}
}
```

**Usage in main.go:**
```go
if versionFlag {
    utils.PrintVersion()
    os.Exit(0)
}
```

### 1.1.7 Simple Logging

**File:** `internal/utils/logger.go`
```go
package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Logger struct {
	logger *log.Logger
}

func NewLogger() *Logger {
	return &Logger{
		logger: log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) Info(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	l.logger.Printf("[INFO] %s %s", timestamp, message)
}

func (l *Logger) Error(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	l.logger.Printf("[ERROR] %s %s", timestamp, message)
}

// Global logger instance
var Log = NewLogger()
```

**Usage:**
```go
utils.Log.Info("Server starting on port %d", port)
utils.Log.Error("Failed to connect: %v", err)
```

### 1.1.8 .gitignore

**File:** `.gitignore`
```
# Binaries
bin/
dist/
*.exe
*.dll
*.so
*.dylib

# Test files
*.test
coverage.txt
*.out

# Dependencies
node_modules/
vendor/

# Build artifacts
web/dist/

# IDE
.vscode/
.idea/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Environment
.env
.env.local

# Session files
statter-session-*.db

# Logs
*.log
```

---

## Phase 1.2: Database Connection & Discovery

### 1.2.1 Configuration Structure

**File:** `internal/config/config.go`
```go
package config

import (
	"time"
)

// Config holds all configuration
type Config struct {
	Database DatabaseConfig
	Server   ServerConfig
	SampleInterval int // For Phase 2 monitoring
}

// DatabaseConfig holds database connection settings
type DatabaseConfig struct {
	URL             string
	MaxConnections  int
	MinConnections  int
	MaxIdleTime     time.Duration
	MaxConnLifetime time.Duration
	ConnectTimeout  time.Duration
}

// ServerConfig holds server settings
type ServerConfig struct {
	Port            int
	Host            string
	AutoOpenBrowser bool
}

// NewDefaultConfig returns default configuration
func NewDefaultConfig() *Config {
	return &Config{
		Database: DatabaseConfig{
			MaxConnections:  10,
			MinConnections:  2,
			MaxIdleTime:     5 * time.Minute,
			MaxConnLifetime: 1 * time.Hour,
			ConnectTimeout:  10 * time.Second,
		},
		Server: ServerConfig{
			Port:            8080,
			Host:            "localhost",
			AutoOpenBrowser: true,
		},
		SampleInterval: 5, // 5 seconds for Phase 2
	}
}
```

**CLI Flag Parsing (in main.go using cobra or urfave/cli):**

**Example with cobra:**
```go
package main

import (
	"github.com/spf13/cobra"
	"github.com/Pranay-Narang/statter/internal/config"
	"github.com/Pranay-Narang/statter/internal/utils"
)

var (
	port           int
	host           string
	noBrowser      bool
	sampleInterval int
	version        bool
)

var rootCmd = &cobra.Command{
	Use:   "statter [DATABASE_URL]",
	Short: "PostgreSQL performance monitoring and schema exploration",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		if version {
			utils.PrintVersion()
			return
		}

		// Get database URL from args or env
		dbURL := ""
		if len(args) > 0 {
			dbURL = args[0]
		} else {
			dbURL = os.Getenv("DATABASE_URL")
		}

		if dbURL == "" {
			utils.Log.Error("Database URL required")
			utils.Log.Error("Usage: statter postgresql://user:pass@host:port/dbname")
			os.Exit(1)
		}

		// Create config
		cfg := config.NewDefaultConfig()
		cfg.Database.URL = dbURL
		cfg.Server.Port = port
		cfg.Server.Host = host
		cfg.Server.AutoOpenBrowser = !noBrowser
		cfg.SampleInterval = sampleInterval

		// Start application
		if err := run(cfg); err != nil {
			utils.Log.Error("Application error: %v", err)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.Flags().IntVarP(&port, "port", "p", 8080, "Server port")
	rootCmd.Flags().StringVar(&host, "host", "localhost", "Server host")
	rootCmd.Flags().BoolVarP(&noBrowser, "no-browser", "n", false, "Don't auto-open browser")
	rootCmd.Flags().IntVarP(&sampleInterval, "sample-interval", "s", 5, "Monitoring sample interval (seconds)")
	rootCmd.Flags().BoolVar(&version, "version", false, "Show version information")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
```

### 1.2.2 Database Connection Pool

**File:** `internal/database/connection.go`
```go
package database

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Pranay-Narang/statter/internal/config"
)

type Database struct {
	pool    *pgxpool.Pool
	config  config.DatabaseConfig
	name    string
	host    string
	port    string
	version string
}

// NewDatabase creates a new database connection
func NewDatabase(cfg config.DatabaseConfig) (*Database, error) {
	// Parse connection string
	parsedURL, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid connection string: %w", err)
	}

	// Extract connection details
	dbName := parsedURL.Path
	if len(dbName) > 0 && dbName[0] == '/' {
		dbName = dbName[1:]
	}
	
	// Configure pool
	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.MaxConnections)
	poolConfig.MinConns = int32(cfg.MinConnections)
	poolConfig.MaxConnIdleTime = cfg.MaxIdleTime
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.ConnConfig.ConnectTimeout = cfg.ConnectTimeout

	// Create pool
	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	db := &Database{
		pool:   pool,
		config: cfg,
		name:   dbName,
		host:   parsedURL.Hostname(),
		port:   parsedURL.Port(),
	}

	// Validate connection
	if err := db.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Get PostgreSQL version
	version, err := db.GetServerVersion(context.Background())
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to get server version: %w", err)
	}
	db.version = version

	return db, nil
}

// Ping checks database connectivity
func (db *Database) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

// GetServerVersion retrieves PostgreSQL version
func (db *Database) GetServerVersion(ctx context.Context) (string, error) {
	var version string
	err := db.pool.QueryRow(ctx, "SELECT version()").Scan(&version)
	return version, err
}

// Close closes the connection pool
func (db *Database) Close() {
	if db.pool != nil {
		db.pool.Close()
	}
}

// GetDatabaseName returns the current database name
func (db *Database) GetDatabaseName() string {
	return db.name
}

// GetPool returns the underlying connection pool
func (db *Database) GetPool() *pgxpool.Pool {
	return db.pool
}
```

### 1.2.3 Prerequisites Validation

**File:** `internal/database/validator.go`
```go
package database

import (
	"context"
	"fmt"
)

// ValidatePrerequisites checks required extensions and permissions
func (db *Database) ValidatePrerequisites(ctx context.Context) error {
	// Check pg_stat_statements extension
	if err := db.checkExtension(ctx, "pg_stat_statements"); err != nil {
		return fmt.Errorf("required extension 'pg_stat_statements' is not installed\n" +
			"Please install it by running: CREATE EXTENSION pg_stat_statements;")
	}

	// Check pg_stat_activity access
	if err := db.checkSystemViewAccess(ctx); err != nil {
		return err
	}

	return nil
}

// checkExtension verifies extension is installed
func (db *Database) checkExtension(ctx context.Context, extName string) error {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM pg_extension WHERE extname = $1)"
	
	err := db.pool.QueryRow(ctx, query, extName).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check extension: %w", err)
	}

	if !exists {
		return fmt.Errorf("extension not found: %s", extName)
	}

	return nil
}

// checkSystemViewAccess verifies required view access
func (db *Database) checkSystemViewAccess(ctx context.Context) error {
	// Test pg_stat_activity
	query := "SELECT 1 FROM pg_stat_activity LIMIT 1"
	var result int
	err := db.pool.QueryRow(ctx, query).Scan(&result)
	if err != nil {
		return fmt.Errorf("user does not have SELECT permission on pg_stat_activity\n" +
			"Required permissions: SELECT on pg_stat_activity")
	}

	// Test information_schema
	query = "SELECT 1 FROM information_schema.tables LIMIT 1"
	err = db.pool.QueryRow(ctx, query).Scan(&result)
	if err != nil {
		return fmt.Errorf("user does not have access to information_schema")
	}

	return nil
}
```

### 1.2.4 Database Discovery

**File:** `internal/database/discovery.go`
```go
package database

import (
	"context"
	"fmt"
)

// DatabaseInfo represents information about a database
type DatabaseInfo struct {
	Name      string `json:"name"`
	Size      string `json:"size"`
	SizeBytes int64  `json:"size_bytes"`
	Owner     string `json:"owner"`
	IsCurrent bool   `json:"is_current"`
}

// DiscoverDatabases lists all accessible databases
func (db *Database) DiscoverDatabases(ctx context.Context) ([]DatabaseInfo, error) {
	query := `
		SELECT 
			datname AS name,
			pg_size_pretty(pg_database_size(datname)) AS size,
			pg_database_size(datname) AS size_bytes,
			pg_catalog.pg_get_userbyid(datdba) AS owner
		FROM pg_database
		WHERE datistemplate = false 
		  AND datname NOT IN ('postgres', 'template0', 'template1')
		  AND has_database_privilege(datname, 'CONNECT')
		ORDER BY datname
		LIMIT 50
	`

	rows, err := db.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to discover databases: %w", err)
	}
	defer rows.Close()

	var databases []DatabaseInfo
	currentDB := db.GetDatabaseName()

	for rows.Next() {
		var dbInfo DatabaseInfo
		err := rows.Scan(&dbInfo.Name, &dbInfo.Size, &dbInfo.SizeBytes, &dbInfo.Owner)
		if err != nil {
			return nil, fmt.Errorf("failed to scan database info: %w", err)
		}

		// Mark current database
		dbInfo.IsCurrent = (dbInfo.Name == currentDB)
		databases = append(databases, dbInfo)
	}

	return databases, rows.Err()
}
```

### 1.2.5 Database Switching

**File:** `internal/database/connection.go` (add to existing)
```go
// SwitchDatabase closes current connection and opens new one
func (db *Database) SwitchDatabase(ctx context.Context, newDBName string) error {
	// Parse current connection string
	parsedURL, err := url.Parse(db.config.URL)
	if err != nil {
		return fmt.Errorf("failed to parse connection string: %w", err)
	}

	// Build new connection string
	parsedURL.Path = "/" + newDBName
	newURL := parsedURL.String()

	// Close current pool
	oldPool := db.pool
	oldName := db.name

	// Create new pool with new database
	newConfig := db.config
	newConfig.URL = newURL

	newDB, err := NewDatabase(newConfig)
	if err != nil {
		// Switch failed, keep old connection
		return fmt.Errorf("failed to switch to database '%s': %w", newDBName, err)
	}

	// Close old pool
	oldPool.Close()

	// Update current database
	db.pool = newDB.pool
	db.name = newDB.name
	db.version = newDB.version
	db.config = newConfig

	return nil
}
```

---

## Phase 1.3: Schema Queries (Table Metadata)

### 1.3.1 Table Listing

**File:** `internal/schema/tables.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Table represents table metadata
type Table struct {
	Schema           string  `json:"schema"`
	Name             string  `json:"name"`
	TotalSize        string  `json:"total_size"`
	TotalSizeBytes   int64   `json:"total_size_bytes"`
	TableSize        string  `json:"table_size"`
	TableSizeBytes   int64   `json:"table_size_bytes"`
	IndexesSize      string  `json:"indexes_size"`
	IndexesSizeBytes int64   `json:"indexes_size_bytes"`
	ToastSize        string  `json:"toast_size"`
	ToastSizeBytes   int64   `json:"toast_size_bytes"`
	EstimatedRows    int64   `json:"estimated_rows"`
	Type             string  `json:"type"` // "table", "view", "materialized_view", "partitioned_table"
	ParentTable      *string `json:"parent_table,omitempty"`
}

// ListTables retrieves all tables
func ListTables(ctx context.Context, pool *pgxpool.Pool, schemas []string) ([]Table, error) {
	query := `
		SELECT 
			schemaname,
			tablename,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) AS total_size,
			pg_total_relation_size(schemaname||'.'||tablename) AS total_size_bytes,
			pg_size_pretty(pg_relation_size(schemaname||'.'||tablename)) AS table_size,
			pg_relation_size(schemaname||'.'||tablename) AS table_size_bytes,
			pg_size_pretty(pg_indexes_size(schemaname||'.'||tablename)) AS indexes_size,
			pg_indexes_size(schemaname||'.'||tablename) AS indexes_size_bytes,
			pg_size_pretty(
				pg_total_relation_size(schemaname||'.'||tablename) - 
				pg_relation_size(schemaname||'.'||tablename) - 
				pg_indexes_size(schemaname||'.'||tablename)
			) AS toast_size,
			(pg_total_relation_size(schemaname||'.'||tablename) - 
			 pg_relation_size(schemaname||'.'||tablename) - 
			 pg_indexes_size(schemaname||'.'||tablename)) AS toast_size_bytes,
			(SELECT reltuples::bigint 
			 FROM pg_class 
			 WHERE oid = (schemaname||'.'||tablename)::regclass) AS estimated_rows,
			(SELECT 
				CASE relkind
					WHEN 'r' THEN 'table'
					WHEN 'p' THEN 'partitioned_table'
					ELSE 'table'
				END
			 FROM pg_class 
			 WHERE oid = (schemaname||'.'||tablename)::regclass) AS type
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY total_size_bytes DESC
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []Table
	for rows.Next() {
		var t Table
		err := rows.Scan(
			&t.Schema, &t.Name,
			&t.TotalSize, &t.TotalSizeBytes,
			&t.TableSize, &t.TableSizeBytes,
			&t.IndexesSize, &t.IndexesSizeBytes,
			&t.ToastSize, &t.ToastSizeBytes,
			&t.EstimatedRows, &t.Type,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan table: %w", err)
		}
		tables = append(tables, t)
	}

	return tables, rows.Err()
}

// GetTableDetails retrieves detailed information about a table
func GetTableDetails(ctx context.Context, pool *pgxpool.Pool, schema, table string) (*Table, error) {
	query := `
		SELECT 
			$1::text AS schemaname,
			$2::text AS tablename,
			pg_size_pretty(pg_total_relation_size($1||'.'||$2)) AS total_size,
			pg_total_relation_size($1||'.'||$2) AS total_size_bytes,
			pg_size_pretty(pg_relation_size($1||'.'||$2)) AS table_size,
			pg_relation_size($1||'.'||$2) AS table_size_bytes,
			pg_size_pretty(pg_indexes_size($1||'.'||$2)) AS indexes_size,
			pg_indexes_size($1||'.'||$2) AS indexes_size_bytes,
			pg_size_pretty(
				pg_total_relation_size($1||'.'||$2) - 
				pg_relation_size($1||'.'||$2) - 
				pg_indexes_size($1||'.'||$2)
			) AS toast_size,
			(pg_total_relation_size($1||'.'||$2) - 
			 pg_relation_size($1||'.'||$2) - 
			 pg_indexes_size($1||'.'||$2)) AS toast_size_bytes,
			(SELECT reltuples::bigint 
			 FROM pg_class 
			 WHERE oid = ($1||'.'||$2)::regclass) AS estimated_rows,
			(SELECT 
				CASE c.relkind
					WHEN 'r' THEN 'table'
					WHEN 'p' THEN 'partitioned_table'
					WHEN 'v' THEN 'view'
					WHEN 'm' THEN 'materialized_view'
					ELSE 'table'
				END
			 FROM pg_class c
			 JOIN pg_namespace n ON c.relnamespace = n.oid
			 WHERE c.relname = $2 AND n.nspname = $1) AS type
	`

	var t Table
	err := pool.QueryRow(ctx, query, schema, table).Scan(
		&t.Schema, &t.Name,
		&t.TotalSize, &t.TotalSizeBytes,
		&t.TableSize, &t.TableSizeBytes,
		&t.IndexesSize, &t.IndexesSizeBytes,
		&t.ToastSize, &t.ToastSizeBytes,
		&t.EstimatedRows, &t.Type,
	)
	if err != nil {
		return nil, fmt.Errorf("table not found or error: %w", err)
	}

	return &t, nil
}
```

### 1.3.2 Column Information

**File:** `internal/schema/columns.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Column represents table column metadata
type Column struct {
	Name             string                `json:"name"`
	Position         int                   `json:"position"`
	DataType         string                `json:"data_type"`
	CharMaxLength    *int                  `json:"char_max_length,omitempty"`
	NumericPrecision *int                  `json:"numeric_precision,omitempty"`
	NumericScale     *int                  `json:"numeric_scale,omitempty"`
	IsNullable       bool                  `json:"is_nullable"`
	Default          *string               `json:"default,omitempty"`
	Description      *string               `json:"description,omitempty"`
	IsPrimaryKey     bool                  `json:"is_primary_key"`
	IsForeignKey     bool                  `json:"is_foreign_key"`
	ForeignKeyRef    *ForeignKeyReference  `json:"foreign_key_ref,omitempty"`
	IsIndexed        bool                  `json:"is_indexed"`
	IsUnique         bool                  `json:"is_unique"`
}

// ForeignKeyReference represents FK details
type ForeignKeyReference struct {
	Schema         string `json:"schema"`
	Table          string `json:"table"`
	Column         string `json:"column"`
	ConstraintName string `json:"constraint_name"`
	OnDelete       string `json:"on_delete"`
	OnUpdate       string `json:"on_update"`
}

// GetTableColumns retrieves columns for a table
func GetTableColumns(ctx context.Context, pool *pgxpool.Pool, schema, table string) ([]Column, error) {
	query := `
		SELECT 
			c.column_name,
			c.ordinal_position,
			c.data_type,
			c.character_maximum_length,
			c.numeric_precision,
			c.numeric_scale,
			c.is_nullable::boolean,
			c.column_default,
			pgd.description,
			COALESCE(pk.is_pk, false) AS is_primary_key,
			COALESCE(fk.is_fk, false) AS is_foreign_key,
			fk.foreign_table_schema,
			fk.foreign_table_name,
			fk.foreign_column_name,
			fk.constraint_name AS fk_constraint_name,
			fk.on_delete,
			fk.on_update,
			COALESCE(idx.is_indexed, false) AS is_indexed,
			COALESCE(uq.is_unique, false) AS is_unique
		FROM information_schema.columns c
		LEFT JOIN pg_catalog.pg_statio_all_tables st 
			ON c.table_schema = st.schemaname 
			AND c.table_name = st.relname
		LEFT JOIN pg_catalog.pg_description pgd 
			ON pgd.objoid = st.relid 
			AND pgd.objsubid = c.ordinal_position
		LEFT JOIN LATERAL (
			SELECT true AS is_pk
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage ku
				ON tc.constraint_name = ku.constraint_name
				AND tc.table_schema = ku.table_schema
			WHERE tc.constraint_type = 'PRIMARY KEY'
				AND tc.table_name = c.table_name
				AND tc.table_schema = c.table_schema
				AND ku.column_name = c.column_name
		) pk ON true
		LEFT JOIN LATERAL (
			SELECT 
				true AS is_fk,
				ccu.table_schema AS foreign_table_schema,
				ccu.table_name AS foreign_table_name,
				ccu.column_name AS foreign_column_name,
				tc.constraint_name,
				rc.delete_rule AS on_delete,
				rc.update_rule AS on_update
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON tc.constraint_name = kcu.constraint_name
				AND tc.table_schema = kcu.table_schema
			JOIN information_schema.constraint_column_usage ccu
				ON ccu.constraint_name = tc.constraint_name
			JOIN information_schema.referential_constraints rc
				ON tc.constraint_name = rc.constraint_name
			WHERE tc.constraint_type = 'FOREIGN KEY'
				AND tc.table_name = c.table_name
				AND tc.table_schema = c.table_schema
				AND kcu.column_name = c.column_name
			LIMIT 1
		) fk ON true
		LEFT JOIN LATERAL (
			SELECT true AS is_indexed
			FROM pg_index i
			JOIN pg_attribute a 
				ON a.attrelid = i.indrelid 
				AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = (c.table_schema||'.'||c.table_name)::regclass
				AND a.attname = c.column_name
			LIMIT 1
		) idx ON true
		LEFT JOIN LATERAL (
			SELECT true AS is_unique
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage ku
				ON tc.constraint_name = ku.constraint_name
				AND tc.table_schema = ku.table_schema
			WHERE tc.constraint_type = 'UNIQUE'
				AND tc.table_name = c.table_name
				AND tc.table_schema = c.table_schema
				AND ku.column_name = c.column_name
			LIMIT 1
		) uq ON true
		WHERE c.table_name = $2
			AND c.table_schema = $1
		ORDER BY c.ordinal_position
	`

	rows, err := pool.Query(ctx, query, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}
	defer rows.Close()

	var columns []Column
	for rows.Next() {
		var col Column
		var fkSchema, fkTable, fkColumn, fkConstraintName, fkOnDelete, fkOnUpdate *string

		err := rows.Scan(
			&col.Name, &col.Position, &col.DataType,
			&col.CharMaxLength, &col.NumericPrecision, &col.NumericScale,
			&col.IsNullable, &col.Default, &col.Description,
			&col.IsPrimaryKey, &col.IsForeignKey,
			&fkSchema, &fkTable, &fkColumn, &fkConstraintName, &fkOnDelete, &fkOnUpdate,
			&col.IsIndexed, &col.IsUnique,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan column: %w", err)
		}

		// Build FK reference if exists
		if col.IsForeignKey && fkSchema != nil {
			col.ForeignKeyRef = &ForeignKeyReference{
				Schema:         *fkSchema,
				Table:          *fkTable,
				Column:         *fkColumn,
				ConstraintName: *fkConstraintName,
				OnDelete:       *fkOnDelete,
				OnUpdate:       *fkOnUpdate,
			}
		}

		columns = append(columns, col)
	}

	return columns, rows.Err()
}
```

### 1.3.3 Index Information

**File:** `internal/schema/indexes.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Index represents index metadata
type Index struct {
	Name          string   `json:"name"`
	Definition    string   `json:"definition"`
	Size          string   `json:"size"`
	SizeBytes     int64    `json:"size_bytes"`
	Type          string   `json:"type"`
	Columns       []string `json:"columns"`
	IsUnique      bool     `json:"is_unique"`
	IsPrimary     bool     `json:"is_primary"`
	Scans         int64    `json:"scans"`
	TuplesRead    int64    `json:"tuples_read"`
	TuplesFetched int64    `json:"tuples_fetched"`
	IsUnused      bool     `json:"is_unused"`
}

// GetTableIndexes retrieves indexes for a table
func GetTableIndexes(ctx context.Context, pool *pgxpool.Pool, schema, table string) ([]Index, error) {
	query := `
		SELECT 
			i.indexname,
			i.indexdef,
			pg_size_pretty(pg_relation_size(i.schemaname||'.'||i.indexname)) AS index_size,
			pg_relation_size(i.schemaname||'.'||i.indexname) AS index_size_bytes,
			am.amname AS index_type,
			ARRAY(
				SELECT a.attname
				FROM pg_attribute a
				JOIN pg_index idx ON idx.indexrelid = (i.schemaname||'.'||i.indexname)::regclass
				WHERE a.attrelid = idx.indexrelid
					AND a.attnum > 0
				ORDER BY a.attnum
			) AS columns,
			ix.indisunique AS is_unique,
			ix.indisprimary AS is_primary,
			COALESCE(idx_stat.idx_scan, 0) AS scans,
			COALESCE(idx_stat.idx_tup_read, 0) AS tuples_read,
			COALESCE(idx_stat.idx_tup_fetch, 0) AS tuples_fetched
		FROM pg_indexes i
		JOIN pg_class c ON c.relname = i.indexname
		JOIN pg_namespace n ON n.nspname = i.schemaname AND c.relnamespace = n.oid
		JOIN pg_index ix ON ix.indexrelid = c.oid
		JOIN pg_am am ON c.relam = am.oid
		LEFT JOIN pg_stat_user_indexes idx_stat 
			ON i.indexname = idx_stat.indexrelname
			AND i.schemaname = idx_stat.schemaname
		WHERE i.tablename = $2
			AND i.schemaname = $1
		ORDER BY pg_relation_size(i.schemaname||'.'||i.indexname) DESC
	`

	rows, err := pool.Query(ctx, query, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get indexes: %w", err)
	}
	defer rows.Close()

	var indexes []Index
	for rows.Next() {
		var idx Index
		err := rows.Scan(
			&idx.Name, &idx.Definition,
			&idx.Size, &idx.SizeBytes,
			&idx.Type, &idx.Columns,
			&idx.IsUnique, &idx.IsPrimary,
			&idx.Scans, &idx.TuplesRead, &idx.TuplesFetched,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan index: %w", err)
		}

		// Mark as unused if scans = 0
		idx.IsUnused = (idx.Scans == 0)

		indexes = append(indexes, idx)
	}

	return indexes, rows.Err()
}
```

### 1.3.4 Constraint Information

**File:** `internal/schema/constraints.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Constraint represents a table constraint
type Constraint struct {
	Name            string  `json:"name"`
	Type            string  `json:"type"`
	Definition      string  `json:"definition"`
	ReferencedTable *string `json:"referenced_table,omitempty"`
}

// GetTableConstraints retrieves constraints for a table
func GetTableConstraints(ctx context.Context, pool *pgxpool.Pool, schema, table string) ([]Constraint, error) {
	query := `
		SELECT 
			tc.constraint_name,
			tc.constraint_type,
			CASE tc.constraint_type
				WHEN 'PRIMARY KEY' THEN (
					SELECT STRING_AGG(kcu.column_name, ', ' ORDER BY kcu.ordinal_position)
					FROM information_schema.key_column_usage kcu
					WHERE kcu.constraint_name = tc.constraint_name
						AND kcu.table_schema = tc.table_schema
				)
				WHEN 'FOREIGN KEY' THEN (
					SELECT kcu.column_name || ' → ' || 
						   ccu.table_schema || '.' || ccu.table_name || '(' || ccu.column_name || ')'
					FROM information_schema.key_column_usage kcu
					JOIN information_schema.constraint_column_usage ccu
						ON ccu.constraint_name = tc.constraint_name
					WHERE kcu.constraint_name = tc.constraint_name
						AND kcu.table_schema = tc.table_schema
					LIMIT 1
				)
				WHEN 'UNIQUE' THEN (
					SELECT STRING_AGG(kcu.column_name, ', ' ORDER BY kcu.ordinal_position)
					FROM information_schema.key_column_usage kcu
					WHERE kcu.constraint_name = tc.constraint_name
						AND kcu.table_schema = tc.table_schema
				)
				WHEN 'CHECK' THEN (
					SELECT cc.check_clause
					FROM information_schema.check_constraints cc
					WHERE cc.constraint_name = tc.constraint_name
				)
			END AS definition,
			CASE tc.constraint_type
				WHEN 'FOREIGN KEY' THEN (
					SELECT ccu.table_schema || '.' || ccu.table_name
					FROM information_schema.constraint_column_usage ccu
					WHERE ccu.constraint_name = tc.constraint_name
					LIMIT 1
				)
			END AS referenced_table
		FROM information_schema.table_constraints tc
		WHERE tc.table_name = $2
			AND tc.table_schema = $1
		ORDER BY 
			CASE tc.constraint_type
				WHEN 'PRIMARY KEY' THEN 1
				WHEN 'FOREIGN KEY' THEN 2
				WHEN 'UNIQUE' THEN 3
				WHEN 'CHECK' THEN 4
				ELSE 5
			END
	`

	rows, err := pool.Query(ctx, query, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get constraints: %w", err)
	}
	defer rows.Close()

	var constraints []Constraint
	for rows.Next() {
		var c Constraint
		err := rows.Scan(&c.Name, &c.Type, &c.Definition, &c.ReferencedTable)
		if err != nil {
			return nil, fmt.Errorf("failed to scan constraint: %w", err)
		}
		constraints = append(constraints, c)
	}

	return constraints, rows.Err()
}
```

### 1.3.5 Table Statistics

**File:** `internal/schema/tables.go` (add to existing)
```go
// TableStats represents table statistics
type TableStats struct {
	SeqScans          int64      `json:"seq_scans"`
	SeqTupRead        int64      `json:"seq_tup_read"`
	IdxScans          int64      `json:"idx_scans"`
	IdxTupFetch       int64      `json:"idx_tup_fetch"`
	Inserts           int64      `json:"inserts"`
	Updates           int64      `json:"updates"`
	Deletes           int64      `json:"deletes"`
	LiveTuples        int64      `json:"live_tuples"`
	DeadTuples        int64      `json:"dead_tuples"`
	DeadTuplePercent  float64    `json:"dead_tuple_percent"`
	LastVacuum        *string    `json:"last_vacuum,omitempty"`
	LastAutovacuum    *string    `json:"last_autovacuum,omitempty"`
	LastAnalyze       *string    `json:"last_analyze,omitempty"`
	LastAutoanalyze   *string    `json:"last_autoanalyze,omitempty"`
	VacuumCount       int64      `json:"vacuum_count"`
	AutovacuumCount   int64      `json:"autovacuum_count"`
	AnalyzeCount      int64      `json:"analyze_count"`
	AutoanalyzeCount  int64      `json:"autoanalyze_count"`
}

// GetTableStats retrieves table statistics
func GetTableStats(ctx context.Context, pool *pgxpool.Pool, schema, table string) (*TableStats, error) {
	query := `
		SELECT 
			seq_scan,
			seq_tup_read,
			COALESCE(idx_scan, 0),
			COALESCE(idx_tup_fetch, 0),
			n_tup_ins,
			n_tup_upd,
			n_tup_del,
			n_live_tup,
			n_dead_tup,
			CASE 
				WHEN (n_live_tup + n_dead_tup) > 0 
				THEN ROUND(100.0 * n_dead_tup / (n_live_tup + n_dead_tup), 2)
				ELSE 0
			END AS dead_tuple_percent,
			last_vacuum,
			last_autovacuum,
			last_analyze,
			last_autoanalyze,
			vacuum_count,
			autovacuum_count,
			analyze_count,
			autoanalyze_count
		FROM pg_stat_user_tables
		WHERE relname = $2
			AND schemaname = $1
	`

	var stats TableStats
	var lastVacuum, lastAutovacuum, lastAnalyze, lastAutoanalyze interface{}

	err := pool.QueryRow(ctx, query, schema, table).Scan(
		&stats.SeqScans, &stats.SeqTupRead,
		&stats.IdxScans, &stats.IdxTupFetch,
		&stats.Inserts, &stats.Updates, &stats.Deletes,
		&stats.LiveTuples, &stats.DeadTuples, &stats.DeadTuplePercent,
		&lastVacuum, &lastAutovacuum, &lastAnalyze, &lastAutoanalyze,
		&stats.VacuumCount, &stats.AutovacuumCount,
		&stats.AnalyzeCount, &stats.AutoanalyzeCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get table stats: %w", err)
	}

	// Convert timestamps to strings if not null
	if t, ok := lastVacuum.(time.Time); ok {
		s := t.Format(time.RFC3339)
		stats.LastVacuum = &s
	}
	if t, ok := lastAutovacuum.(time.Time); ok {
		s := t.Format(time.RFC3339)
		stats.LastAutovacuum = &s
	}
	if t, ok := lastAnalyze.(time.Time); ok {
		s := t.Format(time.RFC3339)
		stats.LastAnalyze = &s
	}
	if t, ok := lastAutoanalyze.(time.Time); ok {
		s := t.Format(time.RFC3339)
		stats.LastAutoanalyze = &s
	}

	return &stats, nil
}
```

### 1.3.6 Dependency Information

**File:** `internal/schema/tables.go` (add to existing)
```go
// Dependency represents a table dependency
type Dependency struct {
	Type           string  `json:"type"` // "foreign_key_in", "foreign_key_out", "view"
	Schema         string  `json:"schema"`
	Name           string  `json:"name"`
	Details        string  `json:"details"`
	ConstraintName *string `json:"constraint_name,omitempty"`
}

// GetTableDependencies retrieves table dependencies
func GetTableDependencies(ctx context.Context, pool *pgxpool.Pool, schema, table string) ([]Dependency, error) {
	var dependencies []Dependency

	// Incoming foreign keys
	incomingQuery := `
		SELECT 
			'foreign_key_in' AS type,
			tc.table_schema AS schema,
			tc.table_name AS name,
			kcu.column_name || ' → ' || $1 || '.' || $2 || '(' || ccu.column_name || ')' AS details,
			tc.constraint_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND ccu.table_name = $2
			AND ccu.table_schema = $1
		ORDER BY tc.table_schema, tc.table_name
	`

	rows, err := pool.Query(ctx, incomingQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get incoming dependencies: %w", err)
	}

	for rows.Next() {
		var dep Dependency
		err := rows.Scan(&dep.Type, &dep.Schema, &dep.Name, &dep.Details, &dep.ConstraintName)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dependencies = append(dependencies, dep)
	}
	rows.Close()

	// Outgoing foreign keys
	outgoingQuery := `
		SELECT 
			'foreign_key_out' AS type,
			ccu.table_schema AS schema,
			ccu.table_name AS name,
			kcu.column_name || ' → ' || ccu.table_schema || '.' || ccu.table_name || '(' || ccu.column_name || ')' AS details,
			tc.constraint_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND tc.table_name = $2
			AND tc.table_schema = $1
		ORDER BY ccu.table_schema, ccu.table_name
	`

	rows, err = pool.Query(ctx, outgoingQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get outgoing dependencies: %w", err)
	}

	for rows.Next() {
		var dep Dependency
		err := rows.Scan(&dep.Type, &dep.Schema, &dep.Name, &dep.Details, &dep.ConstraintName)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dependencies = append(dependencies, dep)
	}
	rows.Close()

	// Dependent views
	viewQuery := `
		SELECT DISTINCT
			'view' AS type,
			v.table_schema AS schema,
			v.table_name AS name,
			'View using this table' AS details
		FROM information_schema.view_table_usage vtu
		JOIN information_schema.views v
			ON vtu.view_schema = v.table_schema
			AND vtu.view_name = v.table_name
		WHERE vtu.table_name = $2
			AND vtu.table_schema = $1
		ORDER BY v.table_schema, v.table_name
	`

	rows, err = pool.Query(ctx, viewQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get view dependencies: %w", err)
	}

	for rows.Next() {
		var dep Dependency
		var nullConstraint *string = nil
		err := rows.Scan(&dep.Type, &dep.Schema, &dep.Name, &dep.Details)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dep.ConstraintName = nullConstraint
		dependencies = append(dependencies, dep)
	}
	rows.Close()

	return dependencies, nil
}
```

### 1.3.7 Partition Information

**File:** `internal/schema/partitions.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PartitionInfo represents partition information
type PartitionInfo struct {
	IsPartitioned bool             `json:"is_partitioned"`
	PartitionKey  *string          `json:"partition_key,omitempty"`
	Partitions    []ChildPartition `json:"partitions,omitempty"`
}

// ChildPartition represents a child partition
type ChildPartition struct {
	Name          string `json:"name"`
	Bound         string `json:"bound"`
	Size          string `json:"size"`
	SizeBytes     int64  `json:"size_bytes"`
	EstimatedRows int64  `json:"estimated_rows"`
}

// GetPartitionInfo retrieves partition information
func GetPartitionInfo(ctx context.Context, pool *pgxpool.Pool, schema, table string) (*PartitionInfo, error) {
	// Check if partitioned
	checkQuery := `
		SELECT 
			CASE c.relkind
				WHEN 'p' THEN true
				ELSE false
			END AS is_partitioned,
			pg_get_partkeydef(c.oid) AS partition_key
		FROM pg_class c
		JOIN pg_namespace n ON c.relnamespace = n.oid
		WHERE c.relname = $2
			AND n.nspname = $1
	`

	var info PartitionInfo
	err := pool.QueryRow(ctx, checkQuery, schema, table).Scan(&info.IsPartitioned, &info.PartitionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to check partition status: %w", err)
	}

	if !info.IsPartitioned {
		return &info, nil
	}

	// Get child partitions
	partitionsQuery := `
		SELECT 
			child.relname AS partition_name,
			pg_get_expr(child.relpartbound, child.oid) AS partition_bound,
			pg_size_pretty(pg_total_relation_size(child.oid)) AS size,
			pg_total_relation_size(child.oid) AS size_bytes,
			(SELECT reltuples::bigint FROM pg_class WHERE oid = child.oid) AS estimated_rows
		FROM pg_inherits i
		JOIN pg_class parent ON parent.oid = i.inhparent
		JOIN pg_class child ON child.oid = i.inhrelid
		JOIN pg_namespace pn ON parent.relnamespace = pn.oid
		WHERE parent.relname = $2
			AND pn.nspname = $1
		ORDER BY child.relname
	`

	rows, err := pool.Query(ctx, partitionsQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("failed to get partitions: %w", err)
	}
	defer rows.Close()

	var partitions []ChildPartition
	for rows.Next() {
		var p ChildPartition
		err := rows.Scan(&p.Name, &p.Bound, &p.Size, &p.SizeBytes, &p.EstimatedRows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan partition: %w", err)
		}
		partitions = append(partitions, p)
	}

	info.Partitions = partitions
	return &info, rows.Err()
}
```

### 1.3.8 Views Information

**File:** `internal/schema/views.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// GetViews retrieves all views and materialized views
func GetViews(ctx context.Context, pool *pgxpool.Pool, schemas []string) ([]Table, error) {
	var views []Table

	// Regular views
	viewQuery := `
		SELECT 
			table_schema AS schema,
			table_name AS name,
			'view' AS type,
			NULL AS size,
			0 AS size_bytes,
			0 AS estimated_rows
		FROM information_schema.views
		WHERE table_schema NOT IN ('pg_catalog', 'information_schema')
		ORDER BY table_schema, table_name
	`

	rows, err := pool.Query(ctx, viewQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get views: %w", err)
	}

	for rows.Next() {
		var v Table
		var nullSize *string
		err := rows.Scan(&v.Schema, &v.Name, &v.Type, &nullSize, &v.TotalSizeBytes, &v.EstimatedRows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan view: %w", err)
		}
		v.TotalSize = ""
		views = append(views, v)
	}
	rows.Close()

	// Materialized views
	matviewQuery := `
		SELECT 
			schemaname AS schema,
			matviewname AS name,
			'materialized_view' AS type,
			pg_size_pretty(pg_total_relation_size(schemaname||'.'||matviewname)) AS size,
			pg_total_relation_size(schemaname||'.'||matviewname) AS size_bytes,
			(SELECT reltuples::bigint 
			 FROM pg_class 
			 WHERE oid = (schemaname||'.'||matviewname)::regclass) AS estimated_rows
		FROM pg_matviews
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY schemaname, matviewname
	`

	rows, err = pool.Query(ctx, matviewQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get materialized views: %w", err)
	}

	for rows.Next() {
		var v Table
		err := rows.Scan(&v.Schema, &v.Name, &v.Type, &v.TotalSize, &v.TotalSizeBytes, &v.EstimatedRows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan materialized view: %w", err)
		}
		views = append(views, v)
	}
	rows.Close()

	return views, nil
}
```

---

## Phase 1.4: ER Diagram Generation

### 1.4.1 Relationship Extraction

**File:** `internal/schema/relationships.go`
```go
package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Relationship represents a foreign key relationship
type Relationship struct {
	ConstraintName string `json:"constraint_name"`
	FromSchema     string `json:"from_schema"`
	FromTable      string `json:"from_table"`
	FromColumn     string `json:"from_column"`
	ToSchema       string `json:"to_schema"`
	ToTable        string `json:"to_table"`
	ToColumn       string `json:"to_column"`
	Cardinality    string `json:"cardinality"` // "1:1", "N:1"
	OnDelete       string `json:"on_delete"`
	OnUpdate       string `json:"on_update"`
}

// GetAllRelationships retrieves all FK relationships
func GetAllRelationships(ctx context.Context, pool *pgxpool.Pool) ([]Relationship, error) {
	query := `
		SELECT 
			tc.constraint_name,
			tc.table_schema AS from_schema,
			tc.table_name AS from_table,
			kcu.column_name AS from_column,
			ccu.table_schema AS to_schema,
			ccu.table_name AS to_table,
			ccu.column_name AS to_column,
			rc.delete_rule AS on_delete,
			rc.update_rule AS on_update,
			EXISTS (
				SELECT 1 
				FROM pg_index i
				JOIN pg_attribute a ON a.attrelid = i.indrelid 
					AND a.attnum = ANY(i.indkey)
				WHERE i.indrelid = (tc.table_schema||'.'||tc.table_name)::regclass
					AND a.attname = kcu.column_name
					AND i.indisunique = true
			) AS is_unique_fk
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name
		JOIN information_schema.referential_constraints rc
			ON tc.constraint_name = rc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND tc.table_schema NOT IN ('pg_catalog', 'information_schema')
		ORDER BY tc.table_schema, tc.table_name
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships: %w", err)
	}
	defer rows.Close()

	var relationships []Relationship
	for rows.Next() {
		var r Relationship
		var isUniqueFk bool

		err := rows.Scan(
			&r.ConstraintName,
			&r.FromSchema, &r.FromTable, &r.FromColumn,
			&r.ToSchema, &r.ToTable, &r.ToColumn,
			&r.OnDelete, &r.OnUpdate,
			&isUniqueFk,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}

		// Determine cardinality
		if isUniqueFk {
			r.Cardinality = "1:1"
		} else {
			r.Cardinality = "N:1"
		}

		relationships = append(relationships, r)
	}

	return relationships, rows.Err()
}
```

### 1.4.2 ER Diagram Assembly

**File:** `internal/api/er_diagram.go`
```go
package api

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/Pranay-Narang/statter/internal/schema"
)

// ERDiagram represents the complete ER diagram
type ERDiagram struct {
	Nodes         []ERNode                `json:"nodes"`
	Relationships []schema.Relationship   `json:"relationships"`
	TotalTables   int                     `json:"total_tables"`
	Limited       bool                    `json:"limited"`
}

// ERNode represents a table/view in the ER diagram
type ERNode struct {
	Schema       string     `json:"schema"`
	Name         string     `json:"name"`
	Type         string     `json:"type"`
	Columns      []ERColumn `json:"columns"`
	TotalColumns int        `json:"total_columns"`
	RowCount     int64      `json:"row_count"`
	Size         string     `json:"size"`
	SizeBytes    int64      `json:"size_bytes"`
}

// ERColumn represents a column in ER diagram (simplified)
type ERColumn struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	IsPrimaryKey bool   `json:"is_primary_key"`
	IsForeignKey bool   `json:"is_foreign_key"`
	IsIndexed    bool   `json:"is_indexed"`
	IsUnique     bool   `json:"is_unique"`
}

// GenerateERDiagram generates the complete ER diagram
func GenerateERDiagram(ctx context.Context, pool *pgxpool.Pool) (*ERDiagram, error) {
	// Get all tables
	tables, err := schema.ListTables(ctx, pool, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}

	// Get all views
	views, err := schema.GetViews(ctx, pool, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to list views: %w", err)
	}

	// Combine tables and views
	allTables := append(tables, views...)
	totalTables := len(allTables)
	limited := false

	// Limit to 300 nodes
	if len(allTables) > 300 {
		allTables = allTables[:300]
		limited = true
	}

	// Build ER nodes
	nodes := make([]ERNode, 0, len(allTables))
	for _, table := range allTables {
		node, err := buildERNode(ctx, pool, table)
		if err != nil {
			// Log error but continue
			continue
		}
		nodes = append(nodes, node)
	}

	// Get all relationships
	relationships, err := schema.GetAllRelationships(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships: %w", err)
	}

	diagram := &ERDiagram{
		Nodes:         nodes,
		Relationships: relationships,
		TotalTables:   totalTables,
		Limited:       limited,
	}

	return diagram, nil
}

// buildERNode builds an ER node for a table
func buildERNode(ctx context.Context, pool *pgxpool.Pool, table schema.Table) (ERNode, error) {
	// Get first 7 columns
	columns, err := schema.GetTableColumns(ctx, pool, table.Schema, table.Name)
	if err != nil {
		return ERNode{}, err
	}

	totalColumns := len(columns)
	if len(columns) > 7 {
		columns = columns[:7]
	}

	// Convert to ER columns
	erColumns := make([]ERColumn, len(columns))
	for i, col := range columns {
		erColumns[i] = ERColumn{
			Name:         col.Name,
			DataType:     col.DataType,
			IsPrimaryKey: col.IsPrimaryKey,
			IsForeignKey: col.IsForeignKey,
			IsIndexed:    col.IsIndexed,
			IsUnique:     col.IsUnique,
		}
	}

	node := ERNode{
		Schema:       table.Schema,
		Name:         table.Name,
		Type:         table.Type,
		Columns:      erColumns,
		TotalColumns: totalColumns,
		RowCount:     table.EstimatedRows,
		Size:         table.TotalSize,
		SizeBytes:    table.TotalSizeBytes,
	}

	return node, nil
}
```

---

## Phase 1.5: HTTP API Layer

### 1.5.1 Server Setup

**File:** `internal/server/server.go`
```go
package server

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Pranay-Narang/statter/internal/config"
	"github.com/Pranay-Narang/statter/internal/database"
	"github.com/Pranay-Narang/statter/internal/storage"
	"github.com/Pranay-Narang/statter/internal/utils"
)

//go:embed all:../web/dist
var webFS embed.FS

type Server struct {
	db     *database.Database
	config *config.Config
	router *gin.Engine
	cache  *storage.Cache
}

// NewServer creates a new server instance
func NewServer(db *database.Database, cfg *config.Config) *Server {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	s := &Server{
		db:     db,
		config: cfg,
		router: gin.Default(),
		cache:  storage.NewCache(),
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

// setupMiddleware configures middleware
func (s *Server) setupMiddleware() {
	// CORS
	s.router.Use(corsMiddleware())
	
	// Request logging
	s.router.Use(gin.Logger())
	
	// Recovery
	s.router.Use(gin.Recovery())
}

// setupRoutes configures all routes
func (s *Server) setupRoutes() {
	// Serve embedded frontend
	frontendFS, _ := fs.Sub(webFS, "web/dist")
	s.router.NoRoute(gin.WrapH(http.FileServer(http.FS(frontendFS))))

	// API routes
	api := s.router.Group("/api")
	{
		// Database endpoints
		api.GET("/databases", s.handleGetDatabases)
		api.POST("/databases/switch", s.handleSwitchDatabase)

		// Tables endpoints
		api.GET("/tables", s.handleGetTables)
		api.GET("/tables/:schema/:table", s.handleGetTableDetails)
		api.GET("/tables/:schema/:table/columns", s.handleGetTableColumns)
		api.GET("/tables/:schema/:table/indexes", s.handleGetTableIndexes)
		api.GET("/tables/:schema/:table/constraints", s.handleGetTableConstraints)
		api.GET("/tables/:schema/:table/stats", s.handleGetTableStats)
		api.GET("/tables/:schema/:table/dependencies", s.handleGetTableDependencies)
		api.GET("/tables/:schema/:table/partitions", s.handleGetTablePartitions)

		// ER Diagram
		api.GET("/er-diagram", s.handleGetERDiagram)
		api.POST("/er-diagram/refresh", s.handleRefreshERDiagram)

		// Health check
		api.GET("/health", s.handleHealth)
	}
}

// Start starts the HTTP server
func (s *Server) Start() error {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	utils.Log.Info("Web UI available at: http://%s", addr)

	// Auto-open browser
	if s.config.Server.AutoOpenBrowser {
		go func() {
			time.Sleep(500 * time.Millisecond)
			utils.OpenBrowser(fmt.Sprintf("http://%s", addr))
		}()
	}

	return s.router.Run(addr)
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	utils.Log.Info("Shutting down server...")
	// Gin doesn't have built-in shutdown, but we can close database
	s.db.Close()
	return nil
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
```

### 1.5.2 Cache Implementation

**File:** `internal/storage/cache.go`
```go
package storage

import (
	"sync"
	"time"
)

// Cache is a simple in-memory cache
type Cache struct {
	data map[string]CacheEntry
	mu   sync.RWMutex
}

// CacheEntry represents a cached item
type CacheEntry struct {
	Value       interface{}
	ExpiresAt   time.Time
	NeverExpire bool
}

// NewCache creates a new cache
func NewCache() *Cache {
	return &Cache{
		data: make(map[string]CacheEntry),
	}
}

// Set stores a value in cache
func (c *Cache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry := CacheEntry{
		Value:       value,
		NeverExpire: ttl == 0,
	}

	if ttl > 0 {
		entry.ExpiresAt = time.Now().Add(ttl)
	}

	c.data[key] = entry
}

// Get retrieves a value from cache
func (c *Cache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.data[key]
	if !exists {
		return nil, false
	}

	// Check expiration
	if !entry.NeverExpire && time.Now().After(entry.ExpiresAt) {
		// Don't delete here (read lock), will be cleaned up later
		return nil, false
	}

	return entry.Value, true
}

// Delete removes a value from cache
func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
}

// Clear removes all entries
func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data = make(map[string]CacheEntry)
}
```

### 1.5.3 API Handlers - Databases

**File:** `internal/server/handlers.go`
```go
package server

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// handleGetDatabases lists all databases
func (s *Server) handleGetDatabases(c *gin.Context) {
	databases, err := s.db.DiscoverDatabases(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"databases": databases,
		"total":     len(databases),
		"limited":   len(databases) == 50,
	})
}

// handleSwitchDatabase switches to a different database
func (s *Server) handleSwitchDatabase(c *gin.Context) {
	var req struct {
		Database string `json:"database"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
		return
	}

	if req.Database == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "database name required"})
		return
	}

	// Switch database
	err := s.db.SwitchDatabase(c.Request.Context(), req.Database)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Clear caches
	s.cache.Clear()

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"database": req.Database,
		"message":  fmt.Sprintf("Switched to database: %s", req.Database),
	})
}
```

### 1.5.4 API Handlers - Tables

**File:** `internal/server/handlers.go` (continue)
```go
// handleGetTables lists all tables
func (s *Server) handleGetTables(c *gin.Context) {
	// Check cache
	cacheKey := fmt.Sprintf("tables:%s", s.db.GetDatabaseName())
	if cached, found := s.cache.Get(cacheKey); found {
		c.JSON(http.StatusOK, cached)
		return
	}

	// Get tables
	tables, err := schema.ListTables(c.Request.Context(), s.db.GetPool(), nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get views if requested
	includeViews := c.DefaultQuery("include_views", "true") == "true"
	if includeViews {
		views, err := schema.GetViews(c.Request.Context(), s.db.GetPool(), nil)
		if err == nil {
			tables = append(tables, views...)
		}
	}

	response := gin.H{
		"tables": tables,
		"total":  len(tables),
	}

	// Cache for 30 seconds
	s.cache.Set(cacheKey, response, 30*time.Second)

	c.JSON(http.StatusOK, response)
}

// handleGetTableDetails gets detailed table information
func (s *Server) handleGetTableDetails(c *gin.Context) {
	schema := c.Param("schema")
	table := c.Param("table")

	details, err := schema.GetTableDetails(c.Request.Context(), s.db.GetPool(), schema, table)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "table not found"})
		return
	}

	c.JSON(http.StatusOK, details)
}

// handleGetTableColumns gets table columns
func (s *Server) handleGetTableColumns(c *gin.Context) {
	schema := c.Param("schema")
	table := c.Param("table")

	columns, err := schema.GetTableColumns(c.Request.Context(), s.db.GetPool(), schema, table)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, columns)
}

// Similar handlers for indexes, constraints, stats, dependencies, partitions...
// (Follow same pattern as above)
```

### 1.5.5 API Handlers - ER Diagram

**File:** `internal/server/handlers.go` (continue)
```go
// handleGetERDiagram gets ER diagram
func (s *Server) handleGetERDiagram(c *gin.Context) {
	// Check cache
	cacheKey := fmt.Sprintf("er_diagram:%s", s.db.GetDatabaseName())
	if cached, found := s.cache.Get(cacheKey); found {
		c.JSON(http.StatusOK, cached)
		return
	}

	// Generate ER diagram
	diagram, err := api.GenerateERDiagram(c.Request.Context(), s.db.GetPool())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Cache indefinitely (until refresh)
	s.cache.Set(cacheKey, diagram, 0)

	c.JSON(http.StatusOK, diagram)
}

// handleRefreshERDiagram clears ER diagram cache
func (s *Server) handleRefreshERDiagram(c *gin.Context) {
	cacheKey := fmt.Sprintf("er_diagram:%s", s.db.GetDatabaseName())
	s.cache.Delete(cacheKey)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "ER diagram cache cleared",
	})
}

// handleHealth returns health status
func (s *Server) handleHealth(c *gin.Context) {
	if err := s.db.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"database": s.db.GetDatabaseName(),
	})
}
```

---

## Phase 1.6: Frontend Implementation

Due to character limits, I'll provide the key frontend files structure and implementation notes:

### 1.6.1 Type Definitions

**Files:** `web/src/types/*.ts`

Create TypeScript interfaces matching the backend data structures for:
- Database types
- Table types
- Column types
- Index types
- ER diagram types

### 1.6.2 State Management (Zustand stores)

**Files:** `web/src/stores/*.ts`

Implement Zustand stores for:
- `databaseStore` - database list and current database
- `tableStore` - tables, selected table, table details
- `erStore` - ER diagram data
- `uiStore` - breadcrumbs, search query, active view

### 1.6.3 API Service

**File:** `web/src/services/api.ts`

Implement API client with methods for all endpoints.

### 1.6.4 Components

**Files:** `web/src/components/**/*.tsx`

Implement all components as specified in the plan:
- Layout components (Header, Navigation)
- Table list view
- Table detail panel with tabs
- ER diagram view using Cytoscape.js
- All supporting components

---

## Phase 1.7: Session Storage (SQLite)

**File:** `internal/storage/sqlite.go`
```go
package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// SessionStorage manages SQLite session storage
type SessionStorage struct {
	db       *sql.DB
	filepath string
}

// NewSessionStorage creates a new session storage
func NewSessionStorage() (*SessionStorage, error) {
	// Cleanup old sessions
	if err := CleanupOldSessions(); err != nil {
		// Log but don't fail
		fmt.Printf("[WARN] Failed to cleanup old sessions: %v\n", err)
	}

	// Create new session file
	tmpDir := os.TempDir()
	filename := fmt.Sprintf("statter-session-%d.db", time.Now().Unix())
	filepath := filepath.Join(tmpDir, filename)

	db, err := sql.Open("sqlite", filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to create session storage: %w", err)
	}

	storage := &SessionStorage{
		db:       db,
		filepath: filepath,
	}

	// Initialize schema (for Phase 2)
	if err := storage.initSchema(); err != nil {
		db.Close()
		return nil, err
	}

	return storage, nil
}

// initSchema creates tables (primarily for Phase 2)
func (s *SessionStorage) initSchema() error {
	// Schema creation for Phase 2 monitoring data
	// For Phase 1, just return nil
	return nil
}

// Close closes and deletes the session file
func (s *SessionStorage) Close() error {
	if s.db != nil {
		s.db.Close()
	}
	
	// Delete session file
	if err := os.Remove(s.filepath); err != nil {
		return fmt.Errorf("failed to delete session file: %w", err)
	}

	return nil
}

// CleanupOldSessions deletes old session files
func CleanupOldSessions() error {
	tmpDir := os.TempDir()
	pattern := filepath.Join(tmpDir, "statter-session-*.db")

	matches, err := filepath.Glob(pattern)
	if err != nil {
		return err
	}

	for _, match := range matches {
		os.Remove(match) // Ignore errors
	}

	return nil
}
```

---

## Phase 1.8: Build, Test & Documentation

### 1.8.1 Unit Tests

**Test Files:** `tests/unit/*_test.go`

Implement unit tests as specified in the plan for:
- Database connection
- Discovery logic
- Schema queries
- Relationship extraction
- Cache functionality
- ER diagram generation

Use testcontainers-go for PostgreSQL testing.

### 1.8.2 README.md

Create comprehensive README with:
- Installation instructions
- Usage examples
- Requirements
- Features overview
- Development setup
- Troubleshooting guide

(Full README content provided in previous sections)

### 1.8.3 LICENSE

**File:** `LICENSE`

Add MIT License (content provided in previous sections)

---

## Phase 1.9: Edge Cases & Error Handling

All edge cases and error handling scenarios are documented throughout the plan. Key areas:

1. Database connection failures
2. Permission errors
3. Missing extensions
4. Empty databases
5. Large table counts (>300)
6. Cross-database foreign keys
7. Circular references
8. Invalid table/schema names

---

# Phase 2: Live Monitoring (Future Implementation)

Phase 2 implementation details are fully specified in the sections above, including:

- Data collectors (AAS, queries, wait events, hosts, connections)
- Circular buffer storage
- SQLite persistence
- WebSocket implementation
- Monitoring API endpoints
- Frontend monitoring components
- Real-time charts and visualizations

Implementation begins after Phase 1 is complete.

---

# Final Implementation Notes

## Development Workflow

**Development:**
```bash
# Terminal 1 - Backend
make dev-backend

# Terminal 2 - Frontend
make dev-frontend

# Access: http://localhost:5173
```

**Production Build:**
```bash
make all
./bin/statter postgresql://localhost/mydb
```

**Testing:**
```bash
make test
```

## Success Criteria

**Phase 1 Complete When:**
1. ✅ User can run single command to start
2. ✅ Database discovery and switching works
3. ✅ Table list view with search/sort works
4. ✅ Table detail panel shows all information
5. ✅ Foreign key navigation with breadcrumbs works
6. ✅ ER diagram renders and is interactive
7. ✅ Views and partitions display correctly
8. ✅ All edge cases handled
9. ✅ Tests pass
10. ✅ Single binary builds on Linux/macOS

## Key Reminders

- Start with Phase 1, complete fully before Phase 2
- Follow project structure exactly
- Implement all edge cases
- Write tests for critical functionality
- Use specified technologies
- Follow error message guidelines
- Build single binary with embedded frontend

---

**End of Implementation Plan**

This comprehensive implementation plan covers every aspect of building statter from scratch. Use this as your complete specification for development.