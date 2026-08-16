package monitoring

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Pranay-Narang/statter/internal/utils"
)

// StatsCollector collects query statistics from pg_stat_statements
type StatsCollector struct {
	pool                *pgxpool.Pool
	stats               map[int64]*QueryStats
	mu                  sync.RWMutex
	extensionAvailable  bool
	extensionCheckDone  bool
}

// NewStatsCollector creates a new stats collector
func NewStatsCollector(pool *pgxpool.Pool) *StatsCollector {
	return &StatsCollector{
		pool:               pool,
		stats:              make(map[int64]*QueryStats),
		extensionAvailable: false,
		extensionCheckDone: false,
	}
}

// checkExtension verifies if pg_stat_statements extension is available
func (sc *StatsCollector) checkExtension(ctx context.Context) bool {
	if sc.extensionCheckDone {
		return sc.extensionAvailable
	}

	query := `
		SELECT COUNT(*) > 0
		FROM pg_extension
		WHERE extname = 'pg_stat_statements'
	`

	var available bool
	err := sc.pool.QueryRow(ctx, query).Scan(&available)
	if err != nil {
		utils.Log.Warn("Failed to check pg_stat_statements extension: %v", err)
		sc.extensionAvailable = false
	} else {
		sc.extensionAvailable = available
		if !available {
			utils.Log.Warn("pg_stat_statements extension not installed - query statistics will be limited")
		}
	}

	sc.extensionCheckDone = true
	return sc.extensionAvailable
}

// RefreshStats queries pg_stat_statements and updates the stats map
func (sc *StatsCollector) RefreshStats(ctx context.Context) error {
	// Check if extension is available
	if !sc.checkExtension(ctx) {
		return fmt.Errorf("pg_stat_statements extension not available")
	}

	query := `
		SELECT
			queryid,
			COALESCE(query, '') as query,
			calls,
			COALESCE(total_exec_time, 0) as total_exec_time,
			COALESCE(mean_exec_time, 0) as mean_exec_time,
			COALESCE(rows, 0) as rows
		FROM pg_stat_statements
		WHERE query NOT LIKE '%pg_stat_%'
			AND query NOT LIKE '%pg_catalog%'
			AND queryid IS NOT NULL
		ORDER BY total_exec_time DESC
		LIMIT 100
	`

	rows, err := sc.pool.Query(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to query pg_stat_statements: %w", err)
	}
	defer rows.Close()

	newStats := make(map[int64]*QueryStats)

	for rows.Next() {
		var stat QueryStats

		err := rows.Scan(
			&stat.QueryID,
			&stat.Query,
			&stat.Calls,
			&stat.TotalTime,
			&stat.MeanTime,
			&stat.Rows,
		)
		if err != nil {
			utils.Log.Warn("Failed to scan stats row: %v", err)
			continue
		}

		newStats[stat.QueryID] = &stat
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating stats rows: %w", err)
	}

	// Update the stats map
	sc.mu.Lock()
	sc.stats = newStats
	sc.mu.Unlock()

	return nil
}

// GetStats retrieves statistics for a specific query ID
func (sc *StatsCollector) GetStats(queryID int64) *QueryStats {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	if stat, ok := sc.stats[queryID]; ok {
		// Return a copy to avoid race conditions
		statCopy := *stat
		return &statCopy
	}

	return nil
}

// GetAllStats returns a copy of all query statistics
func (sc *StatsCollector) GetAllStats() map[int64]*QueryStats {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	// Return a copy of the map
	statsCopy := make(map[int64]*QueryStats, len(sc.stats))
	for id, stat := range sc.stats {
		statCopy := *stat
		statsCopy[id] = &statCopy
	}

	return statsCopy
}

// IsAvailable returns whether pg_stat_statements is available
func (sc *StatsCollector) IsAvailable() bool {
	return sc.extensionAvailable
}

// GetStatsByQuery attempts to find stats by matching query text
// This is a fallback when queryid is not available
func (sc *StatsCollector) GetStatsByQuery(query string) *QueryStats {
	sc.mu.RLock()
	defer sc.mu.RUnlock()

	// Try to find a matching query (simple substring match)
	for _, stat := range sc.stats {
		if stat.Query == query {
			statCopy := *stat
			return &statCopy
		}
	}

	return nil
}
