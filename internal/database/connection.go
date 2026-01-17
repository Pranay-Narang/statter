package database

import (
	"context"
	"fmt"
	"net/url"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Pranay-Narang/statter/internal/config"
)

// Database represents a PostgreSQL database connection
type Database struct {
	pool    *pgxpool.Pool
	config  config.DatabaseConfig
	name    string
	host    string
	port    string
	version string
	mu      sync.RWMutex
}

// NewDatabase creates a new database connection
func NewDatabase(cfg config.DatabaseConfig) (*Database, error) {
	parsedURL, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("invalid connection string: %w", err)
	}

	dbName := parsedURL.Path
	if len(dbName) > 0 && dbName[0] == '/' {
		dbName = dbName[1:]
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	poolConfig.MaxConns = int32(cfg.MaxConnections)
	poolConfig.MinConns = int32(cfg.MinConnections)
	poolConfig.MaxConnIdleTime = cfg.MaxIdleTime
	poolConfig.MaxConnLifetime = cfg.MaxConnLifetime
	poolConfig.ConnConfig.ConnectTimeout = cfg.ConnectTimeout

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

	if err := db.Ping(context.Background()); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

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
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.pool.Ping(ctx)
}

// GetServerVersion retrieves PostgreSQL version
func (db *Database) GetServerVersion(ctx context.Context) (string, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()

	var version string
	err := db.pool.QueryRow(ctx, "SELECT version()").Scan(&version)
	return version, err
}

// Close closes the connection pool
func (db *Database) Close() {
	db.mu.Lock()
	defer db.mu.Unlock()

	if db.pool != nil {
		db.pool.Close()
	}
}

// GetDatabaseName returns the current database name
func (db *Database) GetDatabaseName() string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.name
}

// GetPool returns the underlying connection pool
func (db *Database) GetPool() *pgxpool.Pool {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.pool
}

// GetHost returns the database host
func (db *Database) GetHost() string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.host
}

// GetVersion returns the PostgreSQL version
func (db *Database) GetVersion() string {
	db.mu.RLock()
	defer db.mu.RUnlock()
	return db.version
}

// SwitchDatabase closes current connection and opens new one
func (db *Database) SwitchDatabase(ctx context.Context, newDBName string) error {
	db.mu.Lock()
	defer db.mu.Unlock()

	parsedURL, err := url.Parse(db.config.URL)
	if err != nil {
		return fmt.Errorf("failed to parse connection string: %w", err)
	}

	parsedURL.Path = "/" + newDBName
	newURL := parsedURL.String()

	newConfig := db.config
	newConfig.URL = newURL

	poolConfig, err := pgxpool.ParseConfig(newURL)
	if err != nil {
		return fmt.Errorf("failed to parse new config: %w", err)
	}

	poolConfig.MaxConns = int32(newConfig.MaxConnections)
	poolConfig.MinConns = int32(newConfig.MinConnections)
	poolConfig.MaxConnIdleTime = newConfig.MaxIdleTime
	poolConfig.MaxConnLifetime = newConfig.MaxConnLifetime
	poolConfig.ConnConfig.ConnectTimeout = newConfig.ConnectTimeout

	newPool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to database '%s': %w", newDBName, err)
	}

	if err := newPool.Ping(ctx); err != nil {
		newPool.Close()
		return fmt.Errorf("failed to ping database '%s': %w", newDBName, err)
	}

	var version string
	if err := newPool.QueryRow(ctx, "SELECT version()").Scan(&version); err != nil {
		newPool.Close()
		return fmt.Errorf("failed to get version for '%s': %w", newDBName, err)
	}

	// Close old pool and switch
	db.pool.Close()
	db.pool = newPool
	db.name = newDBName
	db.version = version
	db.config = newConfig

	return nil
}
