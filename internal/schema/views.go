package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// GetViews retrieves all views and materialized views
func GetViews(ctx context.Context, pool *pgxpool.Pool) ([]Table, error) {
	// Set statement timeout to prevent hanging
	_, err := pool.Exec(ctx, "SET LOCAL statement_timeout = '30s'")
	if err != nil {
		return nil, fmt.Errorf("failed to set timeout: %w", err)
	}

	var views []Table

	// Regular views
	viewQuery := `
		SELECT
			table_schema AS schema,
			table_name AS name,
			'view' AS type,
			'0 bytes' AS size,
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
		// Initialize empty strings for size fields
		v.TableSize = "0 bytes"
		v.IndexesSize = "0 bytes"
		v.ToastSize = "0 bytes"
		err := rows.Scan(&v.Schema, &v.Name, &v.Type, &v.TotalSize, &v.TotalSizeBytes, &v.EstimatedRows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan view: %w", err)
		}
		views = append(views, v)
	}
	rows.Close()

	// Materialized views
	matviewQuery := `
		SELECT
			schemaname AS schema,
			matviewname AS name,
			'materialized_view' AS type,
			pg_size_pretty(pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(matviewname))) AS size,
			pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(matviewname)) AS size_bytes,
			COALESCE((SELECT reltuples::bigint
			 FROM pg_class
			 WHERE oid = (quote_ident(schemaname)||'.'||quote_ident(matviewname))::regclass), 0) AS estimated_rows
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
		v.TableSize = "0 bytes"
		v.IndexesSize = "0 bytes"
		v.ToastSize = "0 bytes"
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
