package schema

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Table represents table metadata
type Table struct {
	Schema           string  `json:"schema"`
	Name             string  `json:"name"`
	TotalSize        string  `json:"total_size"`
	TotalSizeBytes   int64   `json:"total_size_bytes"`
	TableSize        string  `json:"table_size"`
	TableSizeBytes   int64   `json:"table_size_bytes"`
	IndexesSize      string  `json:"indexes_size"`
	IndexesSizeBytes int64   `json:"indexes_size_bytes"`
	ToastSize        string  `json:"toast_size"`
	ToastSizeBytes   int64   `json:"toast_size_bytes"`
	EstimatedRows    int64   `json:"estimated_rows"`
	Type             string  `json:"type"` // "table", "view", "materialized_view", "partitioned_table"
	ParentTable      *string `json:"parent_table,omitempty"`
}

// TableStats represents table statistics
type TableStats struct {
	SeqScans         int64   `json:"seq_scans"`
	SeqTupRead       int64   `json:"seq_tup_read"`
	IdxScans         int64   `json:"idx_scans"`
	IdxTupFetch      int64   `json:"idx_tup_fetch"`
	Inserts          int64   `json:"inserts"`
	Updates          int64   `json:"updates"`
	Deletes          int64   `json:"deletes"`
	LiveTuples       int64   `json:"live_tuples"`
	DeadTuples       int64   `json:"dead_tuples"`
	DeadTuplePercent float64 `json:"dead_tuple_percent"`
	AvgRowSize       int64   `json:"avg_row_size"`
	LastVacuum       *string `json:"last_vacuum,omitempty"`
	LastAutovacuum   *string `json:"last_autovacuum,omitempty"`
	LastAnalyze      *string `json:"last_analyze,omitempty"`
	LastAutoanalyze  *string `json:"last_autoanalyze,omitempty"`
	VacuumCount      int64   `json:"vacuum_count"`
	AutovacuumCount  int64   `json:"autovacuum_count"`
	AnalyzeCount     int64   `json:"analyze_count"`
	AutoanalyzeCount int64   `json:"autoanalyze_count"`
}

// Dependency represents a table dependency
type Dependency struct {
	Type           string  `json:"type"` // "foreign_key_in", "foreign_key_out", "view"
	Schema         string  `json:"schema"`
	Name           string  `json:"name"`
	Details        string  `json:"details"`
	ConstraintName *string `json:"constraint_name,omitempty"`
}

// ListTables retrieves all tables
func ListTables(ctx context.Context, pool *pgxpool.Pool) ([]Table, error) {
	query := `
		SELECT
			schemaname,
			tablename,
			pg_size_pretty(pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename))) AS total_size,
			pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) AS total_size_bytes,
			pg_size_pretty(pg_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename))) AS table_size,
			pg_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) AS table_size_bytes,
			pg_size_pretty(pg_indexes_size(quote_ident(schemaname)||'.'||quote_ident(tablename))) AS indexes_size,
			pg_indexes_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) AS indexes_size_bytes,
			pg_size_pretty(
				GREATEST(0, pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) -
				pg_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) -
				pg_indexes_size(quote_ident(schemaname)||'.'||quote_ident(tablename)))
			) AS toast_size,
			GREATEST(0, pg_total_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) -
			 pg_relation_size(quote_ident(schemaname)||'.'||quote_ident(tablename)) -
			 pg_indexes_size(quote_ident(schemaname)||'.'||quote_ident(tablename))) AS toast_size_bytes,
			COALESCE((SELECT reltuples::bigint
			 FROM pg_class
			 WHERE oid = (quote_ident(schemaname)||'.'||quote_ident(tablename))::regclass), 0) AS estimated_rows,
			(SELECT
				CASE relkind
					WHEN 'r' THEN 'table'
					WHEN 'p' THEN 'partitioned_table'
					ELSE 'table'
				END
			 FROM pg_class
			 WHERE oid = (quote_ident(schemaname)||'.'||quote_ident(tablename))::regclass) AS type
		FROM pg_tables
		WHERE schemaname NOT IN ('pg_catalog', 'information_schema')
		ORDER BY total_size_bytes DESC
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []Table
	for rows.Next() {
		var t Table
		err := rows.Scan(
			&t.Schema, &t.Name,
			&t.TotalSize, &t.TotalSizeBytes,
			&t.TableSize, &t.TableSizeBytes,
			&t.IndexesSize, &t.IndexesSizeBytes,
			&t.ToastSize, &t.ToastSizeBytes,
			&t.EstimatedRows, &t.Type,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan table: %w", err)
		}
		tables = append(tables, t)
	}

	return tables, rows.Err()
}

// GetTableDetails retrieves detailed information about a table
func GetTableDetails(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) (*Table, error) {
	query := `
		SELECT
			$1::text AS schemaname,
			$2::text AS tablename,
			pg_size_pretty(pg_total_relation_size(quote_ident($1)||'.'||quote_ident($2))) AS total_size,
			pg_total_relation_size(quote_ident($1)||'.'||quote_ident($2)) AS total_size_bytes,
			pg_size_pretty(pg_relation_size(quote_ident($1)||'.'||quote_ident($2))) AS table_size,
			pg_relation_size(quote_ident($1)||'.'||quote_ident($2)) AS table_size_bytes,
			pg_size_pretty(pg_indexes_size(quote_ident($1)||'.'||quote_ident($2))) AS indexes_size,
			pg_indexes_size(quote_ident($1)||'.'||quote_ident($2)) AS indexes_size_bytes,
			pg_size_pretty(
				GREATEST(0, pg_total_relation_size(quote_ident($1)||'.'||quote_ident($2)) -
				pg_relation_size(quote_ident($1)||'.'||quote_ident($2)) -
				pg_indexes_size(quote_ident($1)||'.'||quote_ident($2)))
			) AS toast_size,
			GREATEST(0, pg_total_relation_size(quote_ident($1)||'.'||quote_ident($2)) -
			 pg_relation_size(quote_ident($1)||'.'||quote_ident($2)) -
			 pg_indexes_size(quote_ident($1)||'.'||quote_ident($2))) AS toast_size_bytes,
			COALESCE((SELECT reltuples::bigint
			 FROM pg_class
			 WHERE oid = (quote_ident($1)||'.'||quote_ident($2))::regclass), 0) AS estimated_rows,
			(SELECT
				CASE c.relkind
					WHEN 'r' THEN 'table'
					WHEN 'p' THEN 'partitioned_table'
					WHEN 'v' THEN 'view'
					WHEN 'm' THEN 'materialized_view'
					ELSE 'table'
				END
			 FROM pg_class c
			 JOIN pg_namespace n ON c.relnamespace = n.oid
			 WHERE c.relname = $2 AND n.nspname = $1) AS type
	`

	var t Table
	err := pool.QueryRow(ctx, query, schemaName, tableName).Scan(
		&t.Schema, &t.Name,
		&t.TotalSize, &t.TotalSizeBytes,
		&t.TableSize, &t.TableSizeBytes,
		&t.IndexesSize, &t.IndexesSizeBytes,
		&t.ToastSize, &t.ToastSizeBytes,
		&t.EstimatedRows, &t.Type,
	)
	if err != nil {
		return nil, fmt.Errorf("table not found or error: %w", err)
	}

	return &t, nil
}

// GetTableStats retrieves table statistics
func GetTableStats(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) (*TableStats, error) {
	query := `
		SELECT
			COALESCE(stat.seq_scan, 0),
			COALESCE(stat.seq_tup_read, 0),
			COALESCE(stat.idx_scan, 0),
			COALESCE(stat.idx_tup_fetch, 0),
			COALESCE(stat.n_tup_ins, 0),
			COALESCE(stat.n_tup_upd, 0),
			COALESCE(stat.n_tup_del, 0),
			COALESCE(stat.n_live_tup, 0),
			COALESCE(stat.n_dead_tup, 0),
			CASE
				WHEN (stat.n_live_tup + stat.n_dead_tup) > 0
				THEN ROUND(100.0 * stat.n_dead_tup / (stat.n_live_tup + stat.n_dead_tup), 2)
				ELSE 0
			END AS dead_tuple_percent,
			CASE
				WHEN stat.n_live_tup > 0
				THEN pg_relation_size(quote_ident($1)||'.'||quote_ident($2)) / stat.n_live_tup
				ELSE 0
			END AS avg_row_size,
			stat.last_vacuum,
			stat.last_autovacuum,
			stat.last_analyze,
			stat.last_autoanalyze,
			COALESCE(stat.vacuum_count, 0),
			COALESCE(stat.autovacuum_count, 0),
			COALESCE(stat.analyze_count, 0),
			COALESCE(stat.autoanalyze_count, 0)
		FROM pg_stat_user_tables stat
		WHERE stat.relname = $2
			AND stat.schemaname = $1
	`

	var stats TableStats
	var lastVacuum, lastAutovacuum, lastAnalyze, lastAutoanalyze *time.Time

	err := pool.QueryRow(ctx, query, schemaName, tableName).Scan(
		&stats.SeqScans, &stats.SeqTupRead,
		&stats.IdxScans, &stats.IdxTupFetch,
		&stats.Inserts, &stats.Updates, &stats.Deletes,
		&stats.LiveTuples, &stats.DeadTuples, &stats.DeadTuplePercent,
		&stats.AvgRowSize,
		&lastVacuum, &lastAutovacuum, &lastAnalyze, &lastAutoanalyze,
		&stats.VacuumCount, &stats.AutovacuumCount,
		&stats.AnalyzeCount, &stats.AutoanalyzeCount,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get table stats: %w", err)
	}

	if lastVacuum != nil {
		s := lastVacuum.Format(time.RFC3339)
		stats.LastVacuum = &s
	}
	if lastAutovacuum != nil {
		s := lastAutovacuum.Format(time.RFC3339)
		stats.LastAutovacuum = &s
	}
	if lastAnalyze != nil {
		s := lastAnalyze.Format(time.RFC3339)
		stats.LastAnalyze = &s
	}
	if lastAutoanalyze != nil {
		s := lastAutoanalyze.Format(time.RFC3339)
		stats.LastAutoanalyze = &s
	}

	return &stats, nil
}

// GetTableDependencies retrieves table dependencies
func GetTableDependencies(ctx context.Context, pool *pgxpool.Pool, schemaName, tableName string) ([]Dependency, error) {
	var dependencies []Dependency

	// Incoming foreign keys (tables that reference this table)
	incomingQuery := `
		SELECT
			'foreign_key_in' AS type,
			tc.table_schema AS schema,
			tc.table_name AS name,
			kcu.column_name || ' -> ' || $1 || '.' || $2 || '(' || ccu.column_name || ')' AS details,
			tc.constraint_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND ccu.table_name = $2
			AND ccu.table_schema = $1
		ORDER BY tc.table_schema, tc.table_name
	`

	rows, err := pool.Query(ctx, incomingQuery, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get incoming dependencies: %w", err)
	}

	for rows.Next() {
		var dep Dependency
		err := rows.Scan(&dep.Type, &dep.Schema, &dep.Name, &dep.Details, &dep.ConstraintName)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dependencies = append(dependencies, dep)
	}
	rows.Close()

	// Outgoing foreign keys (tables this table references)
	outgoingQuery := `
		SELECT
			'foreign_key_out' AS type,
			ccu.table_schema AS schema,
			ccu.table_name AS name,
			kcu.column_name || ' -> ' || ccu.table_schema || '.' || ccu.table_name || '(' || ccu.column_name || ')' AS details,
			tc.constraint_name
		FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage kcu
			ON tc.constraint_name = kcu.constraint_name
			AND tc.table_schema = kcu.table_schema
		JOIN information_schema.constraint_column_usage ccu
			ON ccu.constraint_name = tc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY'
			AND tc.table_name = $2
			AND tc.table_schema = $1
		ORDER BY ccu.table_schema, ccu.table_name
	`

	rows, err = pool.Query(ctx, outgoingQuery, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get outgoing dependencies: %w", err)
	}

	for rows.Next() {
		var dep Dependency
		err := rows.Scan(&dep.Type, &dep.Schema, &dep.Name, &dep.Details, &dep.ConstraintName)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dependencies = append(dependencies, dep)
	}
	rows.Close()

	// Dependent views
	viewQuery := `
		SELECT DISTINCT
			'view' AS type,
			v.table_schema AS schema,
			v.table_name AS name,
			'View using this table' AS details
		FROM information_schema.view_table_usage vtu
		JOIN information_schema.views v
			ON vtu.view_schema = v.table_schema
			AND vtu.view_name = v.table_name
		WHERE vtu.table_name = $2
			AND vtu.table_schema = $1
		ORDER BY v.table_schema, v.table_name
	`

	rows, err = pool.Query(ctx, viewQuery, schemaName, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get view dependencies: %w", err)
	}

	for rows.Next() {
		var dep Dependency
		err := rows.Scan(&dep.Type, &dep.Schema, &dep.Name, &dep.Details)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan dependency: %w", err)
		}
		dependencies = append(dependencies, dep)
	}
	rows.Close()

	return dependencies, nil
}
