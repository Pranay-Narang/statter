package schema

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PartitionInfo represents partition information
type PartitionInfo struct {
	IsPartitioned bool             `json:"is_partitioned"`
	PartitionKey  *string          `json:"partition_key,omitempty"`
	Partitions    []ChildPartition `json:"partitions,omitempty"`
}

// ChildPartition represents a child partition
type ChildPartition struct {
	Name          string `json:"name"`
	Bound         string `json:"bound"`
	Size          string `json:"size"`
	SizeBytes     int64  `json:"size_bytes"`
	EstimatedRows int64  `json:"estimated_rows"`
}

// GetPartitionInfo retrieves partition information
func GetPartitionInfo(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) (*PartitionInfo, error) {
	// Check if partitioned
	checkQuery := `
		SELECT
			CASE c.relkind
				WHEN 'p' THEN true
				ELSE false
			END AS is_partitioned,
			pg_get_partkeydef(c.oid) AS partition_key
		FROM pg_class c
		JOIN pg_namespace n ON c.relnamespace = n.oid
		WHERE c.relname = $2
			AND n.nspname = $1
	`

	var info PartitionInfo
	err := pool.QueryRow(ctx, checkQuery, schemaName, tableName).Scan(&info.IsPartitioned, &info.PartitionKey)
	if err != nil {
		return nil, fmt.Errorf("failed to check partition status: %w", err)
	}

	if !info.IsPartitioned {
		return &info, nil
	}

	// Get child partitions
	partitionsQuery := `
		SELECT
			child.relname AS partition_name,
			pg_get_expr(child.relpartbound, child.oid) AS partition_bound,
			pg_size_pretty(pg_total_relation_size(child.oid)) AS size,
			pg_total_relation_size(child.oid) AS size_bytes,
			COALESCE((SELECT reltuples::bigint FROM pg_class WHERE oid = child.oid), 0) AS estimated_rows
		FROM pg_inherits i
		JOIN pg_class parent ON parent.oid = i.inhparent
		JOIN pg_class child ON child.oid = i.inhrelid
		JOIN pg_namespace pn ON parent.relnamespace = pn.oid
		WHERE parent.relname = $2
			AND pn.nspname = $1
		ORDER BY child.relname
	`

	rows, err := pool.Query(ctx, partitionsQuery, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get partitions: %w", err)
	}
	defer rows.Close()

	var partitions []ChildPartition
	for rows.Next() {
		var p ChildPartition
		err := rows.Scan(&p.Name, &p.Bound, &p.Size, &p.SizeBytes, &p.EstimatedRows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan partition: %w", err)
		}
		partitions = append(partitions, p)
	}

	info.Partitions = partitions
	return &info, rows.Err()
}
