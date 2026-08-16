package monitoring

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Pranay-Narang/statter/internal/utils"
)

const (
	// DefaultSampleInterval is the default sampling interval (5 seconds)
	DefaultSampleInterval = 5 * time.Second

	// DefaultBufferCapacity is the default buffer capacity (60 snapshots = 5 minutes)
	DefaultBufferCapacity = 60
)

// CollectorManager orchestrates all monitoring collectors
type CollectorManager struct {
	activityCollector *ActivityCollector
	statsCollector    *StatsCollector
	pool              *pgxpool.Pool
	running           bool
	dbCPUCores        int // Cached database CPU cores
	mu                sync.RWMutex
	ctx               context.Context
	cancel            context.CancelFunc
}

// NewCollectorManager creates a new collector manager
func NewCollectorManager(pool *pgxpool.Pool) *CollectorManager {
	return &CollectorManager{
		activityCollector: NewActivityCollector(pool, DefaultBufferCapacity),
		statsCollector:    NewStatsCollector(pool),
		pool:              pool,
		running:           false,
	}
}

// Start begins collecting monitoring data
func (cm *CollectorManager) Start(ctx context.Context) error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if cm.running {
		return nil
	}

	cm.ctx, cm.cancel = context.WithCancel(ctx)

	// Query database CPU cores
	cm.queryDBCPUCores(ctx)

	// Start activity collector
	if err := cm.activityCollector.Start(cm.ctx, DefaultSampleInterval); err != nil {
		return err
	}

	// Start stats collector refresh loop
	go cm.runStatsRefresh()

	cm.running = true
	utils.Log.Info("Monitoring collectors started")

	return nil
}

// Stop stops all collectors
func (cm *CollectorManager) Stop() error {
	cm.mu.Lock()
	defer cm.mu.Unlock()

	if !cm.running {
		return nil
	}

	// Cancel context to stop all goroutines
	if cm.cancel != nil {
		cm.cancel()
	}

	// Stop activity collector
	if err := cm.activityCollector.Stop(); err != nil {
		utils.Log.Warn("Error stopping activity collector: %v", err)
	}

	cm.running = false
	utils.Log.Info("Monitoring collectors stopped")

	return nil
}

// runStatsRefresh periodically refreshes query statistics
func (cm *CollectorManager) runStatsRefresh() {
	// Refresh stats every 30 seconds (less frequent than activity snapshots)
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Initial refresh
	if err := cm.statsCollector.RefreshStats(cm.ctx); err != nil {
		utils.Log.Warn("Initial stats refresh failed: %v", err)
	}

	for {
		select {
		case <-cm.ctx.Done():
			return
		case <-ticker.C:
			if err := cm.statsCollector.RefreshStats(cm.ctx); err != nil {
				utils.Log.Warn("Stats refresh failed: %v", err)
			}
		}
	}
}

// IsRunning returns whether collectors are currently running
func (cm *CollectorManager) IsRunning() bool {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.running
}

// GetActivityCollector returns the activity collector
func (cm *CollectorManager) GetActivityCollector() *ActivityCollector {
	return cm.activityCollector
}

// GetStatsCollector returns the stats collector
func (cm *CollectorManager) GetStatsCollector() *StatsCollector {
	return cm.statsCollector
}

// GetDBCPUCores returns the cached database CPU cores count
func (cm *CollectorManager) GetDBCPUCores() int {
	cm.mu.RLock()
	defer cm.mu.RUnlock()
	return cm.dbCPUCores
}

// queryDBCPUCores queries PostgreSQL for the number of CPU cores
func (cm *CollectorManager) queryDBCPUCores(ctx context.Context) {
	// Use max_parallel_workers_per_gather as it's a better indicator of actual CPU capacity
	// This setting is typically configured based on the actual available CPUs
	var cpuCores int
	query := "SHOW max_parallel_workers_per_gather"

	err := cm.pool.QueryRow(ctx, query).Scan(&cpuCores)
	if err != nil {
		// Fallback: try to get from pg_settings
		query = "SELECT setting::int FROM pg_settings WHERE name = 'max_parallel_workers_per_gather'"
		err = cm.pool.QueryRow(ctx, query).Scan(&cpuCores)
		if err != nil {
			// Try max_parallel_workers as secondary fallback
			query = "SELECT setting::int FROM pg_settings WHERE name = 'max_parallel_workers'"
			err = cm.pool.QueryRow(ctx, query).Scan(&cpuCores)
			if err != nil {
				// Final fallback: use a conservative default
				cpuCores = 2
				utils.Log.Warn("Could not determine database CPU cores, defaulting to %d", cpuCores)
			}
		}
	}

	cm.dbCPUCores = cpuCores
	utils.Log.Info("Database max AAS capacity: %d (based on max_parallel_workers_per_gather)", cm.dbCPUCores)
}
