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
	db.mu.RLock()
	defer db.mu.RUnlock()

	query := `
		SELECT
			datname AS name,
			pg_size_pretty(pg_database_size(datname)) AS size,
			pg_database_size(datname) AS size_bytes,
			pg_catalog.pg_get_userbyid(datdba) AS owner
		FROM pg_database
		WHERE datistemplate = false
		  AND datname NOT IN ('template0', 'template1')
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
	currentDB := db.name

	for rows.Next() {
		var dbInfo DatabaseInfo
		err := rows.Scan(&dbInfo.Name, &dbInfo.Size, &dbInfo.SizeBytes, &dbInfo.Owner)
		if err != nil {
			return nil, fmt.Errorf("failed to scan database info: %w", err)
		}

		dbInfo.IsCurrent = (dbInfo.Name == currentDB)
		databases = append(databases, dbInfo)
	}

	return databases, rows.Err()
}
