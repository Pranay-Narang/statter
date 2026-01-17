package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Column represents table column metadata
type Column struct {
	Name             string               `json:"name"`
	Position         int                  `json:"position"`
	DataType         string               `json:"data_type"`
	CharMaxLength    *int                 `json:"char_max_length,omitempty"`
	NumericPrecision *int                 `json:"numeric_precision,omitempty"`
	NumericScale     *int                 `json:"numeric_scale,omitempty"`
	IsNullable       bool                 `json:"is_nullable"`
	Default          *string              `json:"default,omitempty"`
	Description      *string              `json:"description,omitempty"`
	IsPrimaryKey     bool                 `json:"is_primary_key"`
	IsForeignKey     bool                 `json:"is_foreign_key"`
	ForeignKeyRef    *ForeignKeyReference `json:"foreign_key_ref,omitempty"`
	IsIndexed        bool                 `json:"is_indexed"`
	IsUnique         bool                 `json:"is_unique"`
}

// ForeignKeyReference represents FK details
type ForeignKeyReference struct {
	Schema         string `json:"schema"`
	Table          string `json:"table"`
	Column         string `json:"column"`
	ConstraintName string `json:"constraint_name"`
	OnDelete       string `json:"on_delete"`
	OnUpdate       string `json:"on_update"`
}

// GetTableColumns retrieves columns for a table
func GetTableColumns(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) ([]Column, error) {
	query := `
		SELECT
			c.column_name,
			c.ordinal_position,
			c.data_type,
			c.character_maximum_length,
			c.numeric_precision,
			c.numeric_scale,
			CASE WHEN c.is_nullable = 'YES' THEN true ELSE false END AS is_nullable,
			c.column_default,
			pgd.description,
			COALESCE(pk.is_pk, false) AS is_primary_key,
			COALESCE(fk.is_fk, false) AS is_foreign_key,
			fk.foreign_table_schema,
			fk.foreign_table_name,
			fk.foreign_column_name,
			fk.constraint_name AS fk_constraint_name,
			fk.on_delete,
			fk.on_update,
			COALESCE(idx.is_indexed, false) AS is_indexed,
			COALESCE(uq.is_unique, false) AS is_unique
		FROM information_schema.columns c
		LEFT JOIN pg_catalog.pg_statio_all_tables st
			ON c.table_schema = st.schemaname
			AND c.table_name = st.relname
		LEFT JOIN pg_catalog.pg_description pgd
			ON pgd.objoid = st.relid
			AND pgd.objsubid = c.ordinal_position
		LEFT JOIN LATERAL (
			SELECT true AS is_pk
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage ku
				ON tc.constraint_name = ku.constraint_name
				AND tc.table_schema = ku.table_schema
			WHERE tc.constraint_type = 'PRIMARY KEY'
				AND tc.table_name = c.table_name
				AND tc.table_schema = c.table_schema
				AND ku.column_name = c.column_name
		) pk ON true
		LEFT JOIN LATERAL (
			SELECT
				true AS is_fk,
				ccu.table_schema AS foreign_table_schema,
				ccu.table_name AS foreign_table_name,
				ccu.column_name AS foreign_column_name,
				tc.constraint_name,
				rc.delete_rule AS on_delete,
				rc.update_rule AS on_update
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON tc.constraint_name = kcu.constraint_name
				AND tc.table_schema = kcu.table_schema
			JOIN information_schema.constraint_column_usage ccu
				ON ccu.constraint_name = tc.constraint_name
			JOIN information_schema.referential_constraints rc
				ON tc.constraint_name = rc.constraint_name
			WHERE tc.constraint_type = 'FOREIGN KEY'
				AND tc.table_name = c.table_name
				AND tc.table_schema = c.table_schema
				AND kcu.column_name = c.column_name
			LIMIT 1
		) fk ON true
		LEFT JOIN LATERAL (
			SELECT true AS is_indexed
			FROM pg_index i
			JOIN pg_attribute a
				ON a.attrelid = i.indrelid
				AND a.attnum = ANY(i.indkey)
			WHERE i.indrelid = (c.table_schema||'.'||c.table_name)::regclass
				AND a.attname = c.column_name
			LIMIT 1
		) idx ON true
		LEFT JOIN LATERAL (
			SELECT true AS is_unique
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage ku
				ON tc.constraint_name = ku.constraint_name
				AND tc.table_schema = ku.table_schema
			WHERE tc.constraint_type = 'UNIQUE'
				AND tc.table_name = c.table_name
				AND tc.table_schema = c.table_schema
				AND ku.column_name = c.column_name
			LIMIT 1
		) uq ON true
		WHERE c.table_name = $2
			AND c.table_schema = $1
		ORDER BY c.ordinal_position
	`

	rows, err := pool.Query(ctx, query, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}
	defer rows.Close()

	var columns []Column
	for rows.Next() {
		var col Column
		var fkSchema, fkTable, fkColumn, fkConstraintName, fkOnDelete, fkOnUpdate *string

		err := rows.Scan(
			&col.Name, &col.Position, &col.DataType,
			&col.CharMaxLength, &col.NumericPrecision, &col.NumericScale,
			&col.IsNullable, &col.Default, &col.Description,
			&col.IsPrimaryKey, &col.IsForeignKey,
			&fkSchema, &fkTable, &fkColumn, &fkConstraintName, &fkOnDelete, &fkOnUpdate,
			&col.IsIndexed, &col.IsUnique,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan column: %w", err)
		}

		// Build FK reference if exists
		if col.IsForeignKey && fkSchema != nil {
			col.ForeignKeyRef = &ForeignKeyReference{
				Schema:         *fkSchema,
				Table:          *fkTable,
				Column:         *fkColumn,
				ConstraintName: *fkConstraintName,
				OnDelete:       *fkOnDelete,
				OnUpdate:       *fkOnUpdate,
			}
		}

		columns = append(columns, col)
	}

	return columns, rows.Err()
}
