package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// GetTableColumnsSimple retrieves columns with minimal detail (for ER diagram)
func GetTableColumnsSimple(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) ([]Column, error) {
	// Set statement timeout to prevent hanging
	_, err := pool.Exec(ctx, "SET LOCAL statement_timeout = '10s'")
	if err != nil {
		return nil, fmt.Errorf("failed to set timeout: %w", err)
	}

	query := `
		WITH table_oid AS (
			SELECT (quote_ident($1)||'.'||quote_ident($2))::regclass AS oid
		),
		pk_cols AS (
			SELECT a.attname
			FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = (SELECT oid FROM table_oid)
				AND i.indisprimary
		),
		fk_cols AS (
			SELECT kcu.column_name
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON tc.constraint_name = kcu.constraint_name
				AND tc.table_schema = kcu.table_schema
			WHERE tc.constraint_type = 'FOREIGN KEY'
				AND tc.table_name = $2
				AND tc.table_schema = $1
		),
		idx_cols AS (
			SELECT DISTINCT a.attname
			FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = (SELECT oid FROM table_oid)
		),
		uniq_cols AS (
			SELECT a.attname
			FROM pg_index i
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = (SELECT oid FROM table_oid)
				AND i.indisunique
		)
		SELECT
			a.attname AS column_name,
			a.attnum AS ordinal_position,
			pg_catalog.format_type(a.atttypid, a.atttypmod) AS data_type,
			NOT a.attnotnull AS is_nullable,
			EXISTS(SELECT 1 FROM pk_cols WHERE attname = a.attname) AS is_primary_key,
			EXISTS(SELECT 1 FROM fk_cols WHERE column_name = a.attname) AS is_foreign_key,
			EXISTS(SELECT 1 FROM idx_cols WHERE attname = a.attname) AS is_indexed,
			EXISTS(SELECT 1 FROM uniq_cols WHERE attname = a.attname) AS is_unique
		FROM pg_attribute a
		WHERE a.attrelid = (SELECT oid FROM table_oid)
			AND a.attnum > 0
			AND NOT a.attisdropped
		ORDER BY a.attnum
	`

	rows, err := pool.Query(ctx, query, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}
	defer rows.Close()

	var columns []Column
	for rows.Next() {
		var col Column
		err := rows.Scan(
			&col.Name,
			&col.Position,
			&col.DataType,
			&col.IsNullable,
			&col.IsPrimaryKey,
			&col.IsForeignKey,
			&col.IsIndexed,
			&col.IsUnique,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan column: %w", err)
		}
		columns = append(columns, col)
	}

	return columns, rows.Err()
}
