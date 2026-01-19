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
func GetTableIndexes(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) ([]Index, error) {
	// Set statement timeout to prevent hanging on large tables
	_, err := pool.Exec(ctx, "SET LOCAL statement_timeout = '30s'")
	if err != nil {
		return nil, fmt.Errorf("failed to set timeout: %w", err)
	}

	query := `
		SELECT
			i.indexname,
			i.indexdef,
			pg_size_pretty(pg_relation_size(quote_ident(i.schemaname)||'.'||quote_ident(i.indexname))) AS index_size,
			pg_relation_size(quote_ident(i.schemaname)||'.'||quote_ident(i.indexname)) AS index_size_bytes,
			am.amname AS index_type,
			ARRAY(
				SELECT a.attname
				FROM pg_attribute a
				JOIN pg_index idx ON idx.indexrelid = (quote_ident(i.schemaname)||'.'||quote_ident(i.indexname))::regclass
				WHERE a.attrelid = idx.indrelid
					AND a.attnum = ANY(idx.indkey)
					AND a.attnum > 0
				ORDER BY array_position(idx.indkey, a.attnum)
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
		ORDER BY pg_relation_size(quote_ident(i.schemaname)||'.'||quote_ident(i.indexname)) DESC
	`

	rows, err := pool.Query(ctx, query, schemaName, tableName)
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
		idx.IsUnused = (idx.Scans == 0 && !idx.IsPrimary)

		indexes = append(indexes, idx)
	}

	return indexes, rows.Err()
}
