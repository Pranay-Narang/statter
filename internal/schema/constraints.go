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
func GetTableConstraints(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) ([]Constraint, error) {
	// Set statement timeout to prevent hanging on large tables
	_, err := pool.Exec(ctx, "SET LOCAL statement_timeout = '30s'")
	if err != nil {
		return nil, fmt.Errorf("failed to set timeout: %w", err)
	}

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
					SELECT kcu.column_name || ' -> ' ||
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

	rows, err := pool.Query(ctx, query, schemaName, tableName)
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
