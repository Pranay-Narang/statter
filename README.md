# Statter

A lightweight, single-binary CLI tool for PostgreSQL schema exploration and performance monitoring.

## Features

### Phase 1 - Schema Exploration (Current)
- **Database Discovery**: Browse and switch between databases
- **Table List View**: View all tables with size, row count, and type
- **Detailed Table Information**:
  - Column details with types, constraints, and foreign keys
  - Index information with usage statistics
  - Table statistics (scans, tuples, vacuum info)
  - Dependencies and relationships
  - Partition information
- **Interactive ER Diagram**: Visual representation of table relationships
- **Search and Sort**: Quickly find tables and sort by name, size, or rows

### Phase 2 - Live Monitoring (Planned)
- Real-time Active Session Statistics (AAS)
- Query performance monitoring
- Wait events analysis
- Connection pooling metrics

## Installation

### From Source

**Prerequisites**:
- Go 1.21+
- Node.js 18+
- PostgreSQL database (target)

**Build**:
```bash
# Clone the repository
git clone https://github.com/Pranay-Narang/statter.git
cd statter

# Install dependencies
make install-deps

# Build (includes frontend)
make build

# Binary will be at: bin/statter
```

## Usage

### Basic Usage

```bash
# Connect to a database
./bin/statter postgresql://user:pass@localhost:5432/mydb

# Using environment variable
export DATABASE_URL=postgresql://user:pass@localhost:5432/mydb
./bin/statter

# Custom port
./bin/statter postgresql://localhost/mydb --port 3000

# Disable auto-browser
./bin/statter postgresql://localhost/mydb --no-browser
```

### Command Options

```
statter [DATABASE_URL] [flags]

Flags:
  -p, --port int       Server port (default 8080)
      --host string    Server host (default "localhost")
  -n, --no-browser     Don't auto-open browser
      --version        Show version information
  -h, --help           Help for statter
```

## Development

### Run in Development Mode

```bash
# Terminal 1 - Backend
make dev-backend ARGS="postgresql://localhost/mydb"

# Terminal 2 - Frontend
make dev-frontend

# Access at: http://localhost:5173
```

### Project Structure

```
statter/
├── cmd/statter/           # CLI entry point
├── internal/
│   ├── api/              # ER diagram generation
│   ├── config/           # Configuration
│   ├── database/         # PostgreSQL connection
│   ├── schema/           # Schema queries
│   ├── server/           # HTTP server
│   ├── storage/          # Cache layer
│   └── utils/            # Utilities
├── web/                  # React frontend
│   ├── src/
│   │   ├── components/  # React components
│   │   ├── services/    # API client
│   │   ├── stores/      # Zustand state
│   │   └── types/       # TypeScript types
└── tests/                # Unit tests
```

### Build Commands

```bash
make help              # Show all commands
make install-deps      # Install Go and Node dependencies
make build            # Build production binary
make build-frontend   # Build frontend only
make dev-backend      # Run backend in dev mode
make dev-frontend     # Run frontend dev server
make test             # Run tests
make clean            # Remove build artifacts
```

## Requirements

### Database Requirements
- PostgreSQL 12+ (recommended)
- Database user needs `SELECT` access to:
  - `information_schema`
  - `pg_catalog` views
  - `pg_stat_*` views

### Optional PostgreSQL Extensions
- `pg_stat_statements` (for Phase 2 query monitoring)

## Architecture

Statter is built as a single-binary application with:
- **Backend**: Go with Gin web framework
- **Frontend**: React 18 + TypeScript + Tailwind CSS + React Flow
- **State Management**: Zustand
- **Database**: PostgreSQL via pgx/v5 driver

The frontend is embedded into the Go binary using `go:embed`, making deployment a single executable file.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Acknowledgments

- Built with [pgx](https://github.com/jackc/pgx) - PostgreSQL driver
- UI powered by [React](https://react.dev) and [Tailwind CSS](https://tailwindcss.com)
- ER diagrams with [React Flow](https://reactflow.dev)
