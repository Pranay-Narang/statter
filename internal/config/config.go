package config

import (
	"time"
)

// Config holds all configuration
type Config struct {
	Database DatabaseConfig
	Server   ServerConfig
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
	}
}
