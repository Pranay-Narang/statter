package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Relationship represents a foreign key relationship
type Relationship struct {
	ConstraintName string `json:"constraint_name"`
	FromSchema     string `json:"from_schema"`
	FromTable      string `json:"from_table"`
	FromColumn     string `json:"from_column"`
	ToSchema       string `json:"to_schema"`
	ToTable        string `json:"to_table"`
	ToColumn       string `json:"to_column"`
	Cardinality    string `json:"cardinality"` // "1:1", "N:1"
	OnDelete       string `json:"on_delete"`
	OnUpdate       string `json:"on_update"`
}

// GetAllRelationships retrieves all FK relationships
func GetAllRelationships(ctx context.Context, pool *pgxpool.Pool) ([]Relationship, error) {
	// Set statement timeout to prevent hanging
	_, err := pool.Exec(ctx, "SET LOCAL statement_timeout = '30s'")
	if err != nil {
		return nil, fmt.Errorf("failed to set timeout: %w", err)
	}

	query := `
		SELECT
			tc.constraint_name,
			tc.table_schema AS from_schema,
			tc.table_name AS from_table,
			kcu.column_name AS from_column,
			ccu.table_schema AS to_schema,
			ccu.table_name AS to_table,
			ccu.column_name AS to_column,
			rc.delete_rule AS on_delete,
			rc.update_rule AS on_update,
			EXISTS (
				SELECT 1
				FROM pg_index i
				JOIN pg_attribute a ON a.attrelid = i.indrelid
					AND a.attnum = ANY(i.indkey)
				WHERE i.indrelid = (quote_ident(tc.table_schema)||'.'||quote_ident(tc.table_name))::regclass
					AND a.attname = kcu.column_name
					AND i.indisunique = true
			) AS is_unique_fk
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name
		JOIN information_schema.referential_constraints rc
			ON tc.constraint_name = rc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND tc.table_schema NOT IN ('pg_catalog', 'information_schema')
		ORDER BY tc.table_schema, tc.table_name
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get relationships: %w", err)
	}
	defer rows.Close()

	var relationships []Relationship
	for rows.Next() {
		var r Relationship
		var isUniqueFk bool

		err := rows.Scan(
			&r.ConstraintName,
			&r.FromSchema, &r.FromTable, &r.FromColumn,
			&r.ToSchema, &r.ToTable, &r.ToColumn,
			&r.OnDelete, &r.OnUpdate,
			&isUniqueFk,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan relationship: %w", err)
		}

		// Determine cardinality
		if isUniqueFk {
			r.Cardinality = "1:1"
		} else {
			r.Cardinality = "N:1"
		}

		relationships = append(relationships, r)
	}

	return relationships, rows.Err()
}
