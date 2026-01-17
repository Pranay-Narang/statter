package database

import (
	"context"
	"fmt"
)

// ValidationResult contains validation status
type ValidationResult struct {
	Valid    bool     `json:"valid"`
	Warnings []string `json:"warnings,omitempty"`
	Errors   []string `json:"errors,omitempty"`
}

// ValidatePrerequisites checks required extensions and permissions
func (db *Database) ValidatePrerequisites(ctx context.Context) *ValidationResult {
	db.mu.RLock()
	defer db.mu.RUnlock()

	result := &ValidationResult{
		Valid:    true,
		Warnings: []string{},
		Errors:   []string{},
	}

	// Check information_schema access (required)
	if err := db.checkInformationSchemaAccess(ctx); err != nil {
		result.Valid = false
		result.Errors = append(result.Errors, err.Error())
	}

	// Check pg_stat_statements extension (optional, for Phase 2)
	if err := db.checkExtension(ctx, "pg_stat_statements"); err != nil {
		result.Warnings = append(result.Warnings,
			"pg_stat_statements extension not installed (required for query monitoring in Phase 2)")
	}

	// Check pg_stat_activity access (optional, for monitoring)
	if err := db.checkSystemViewAccess(ctx); err != nil {
		result.Warnings = append(result.Warnings, err.Error())
	}

	return result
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

// checkInformationSchemaAccess verifies access to information_schema
func (db *Database) checkInformationSchemaAccess(ctx context.Context) error {
	query := "SELECT 1 FROM information_schema.tables LIMIT 1"
	var result int
	err := db.pool.QueryRow(ctx, query).Scan(&result)
	if err != nil {
		return fmt.Errorf("user does not have access to information_schema")
	}
	return nil
}

// checkSystemViewAccess verifies required view access
func (db *Database) checkSystemViewAccess(ctx context.Context) error {
	query := "SELECT 1 FROM pg_stat_activity LIMIT 1"
	var result int
	err := db.pool.QueryRow(ctx, query).Scan(&result)
	if err != nil {
		return fmt.Errorf("limited access to pg_stat_activity (some monitoring features may be unavailable)")
	}
	return nil
}
