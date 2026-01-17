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

// GetVersionInfo returns version as a map
func GetVersionInfo() map[string]string {
	return map[string]string{
		"version":    Version,
		"commit":     Commit,
		"build_time": BuildTime,
	}
}
