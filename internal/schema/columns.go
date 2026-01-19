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
	// Set statement timeout to prevent hanging on large tables
	_, err := pool.Exec(ctx, "SET LOCAL statement_timeout = '30s'")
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
			SELECT
				kcu.column_name,
				ccu.table_schema AS foreign_table_schema,
				ccu.table_name AS foreign_table_name,
				ccu.column_name AS foreign_column_name,
				tc.constraint_name,
				rc.delete_rule AS on_delete,
				rc.update_rule AS on_update,
				ROW_NUMBER() OVER (PARTITION BY kcu.column_name ORDER BY tc.constraint_name) AS rn
			FROM information_schema.table_constraints tc
			JOIN information_schema.key_column_usage kcu
				ON tc.constraint_name = kcu.constraint_name
				AND tc.table_schema = kcu.table_schema
			JOIN information_schema.constraint_column_usage ccu
				ON ccu.constraint_name = tc.constraint_name
			JOIN information_schema.referential_constraints rc
				ON tc.constraint_name = rc.constraint_name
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
			CASE
				WHEN a.atttypid = ANY ('{bpchar,varchar,text}'::regtype[])
				THEN a.atttypmod - 4
				ELSE NULL
			END AS character_maximum_length,
			CASE
				WHEN a.atttypid = ANY ('{int2,int4,int8,numeric,decimal,float4,float8}'::regtype[])
				THEN (a.atttypmod - 4) >> 16
				ELSE NULL
			END AS numeric_precision,
			CASE
				WHEN a.atttypid = ANY ('{numeric,decimal}'::regtype[])
				THEN (a.atttypmod - 4) & 65535
				ELSE NULL
			END AS numeric_scale,
			NOT a.attnotnull AS is_nullable,
			pg_get_expr(ad.adbin, ad.adrelid) AS column_default,
			d.description,
			EXISTS(SELECT 1 FROM pk_cols WHERE attname = a.attname) AS is_primary_key,
			EXISTS(SELECT 1 FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS is_foreign_key,
			(SELECT foreign_table_schema FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS foreign_table_schema,
			(SELECT foreign_table_name FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS foreign_table_name,
			(SELECT foreign_column_name FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS foreign_column_name,
			(SELECT constraint_name FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS fk_constraint_name,
			(SELECT on_delete FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS on_delete,
			(SELECT on_update FROM fk_cols WHERE column_name = a.attname AND rn = 1) AS on_update,
			EXISTS(SELECT 1 FROM idx_cols WHERE attname = a.attname) AS is_indexed,
			EXISTS(SELECT 1 FROM uniq_cols WHERE attname = a.attname) AS is_unique
		FROM pg_attribute a
		LEFT JOIN pg_attrdef ad ON ad.adrelid = a.attrelid AND ad.adnum = a.attnum
		LEFT JOIN pg_description d ON d.objoid = a.attrelid AND d.objsubid = a.attnum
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
