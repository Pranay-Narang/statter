package monitoring

import (
	"context"
	"crypto/md5"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Pranay-Narang/statter/internal/utils"
)

// ActivityCollector collects active session data from pg_stat_activity
type ActivityCollector struct {
	pool   *pgxpool.Pool
	buffer *CircularBuffer
	ticker *time.Ticker
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
}

// NewActivityCollector creates a new activity collector
func NewActivityCollector(pool *pgxpool.Pool, bufferCapacity int) *ActivityCollector {
	return &ActivityCollector{
		pool:   pool,
		buffer: NewCircularBuffer(bufferCapacity),
		done:   make(chan struct{}),
	}
}

// Start begins collecting activity data at the specified interval
func (ac *ActivityCollector) Start(ctx context.Context, interval time.Duration) error {
	ac.ctx, ac.cancel = context.WithCancel(ctx)
	ac.ticker = time.NewTicker(interval)

	// Collect immediately on start
	if err := ac.collect(); err != nil {
		utils.Log.Warn("Initial activity collection failed: %v", err)
	}

	// Start background collection
	go ac.run()

	utils.Log.Info("Activity collector started (interval: %v)", interval)
	return nil
}

// Stop stops the collector
func (ac *ActivityCollector) Stop() error {
	if ac.cancel != nil {
		ac.cancel()
	}
	if ac.ticker != nil {
		ac.ticker.Stop()
	}

	// Wait for goroutine to finish
	<-ac.done

	utils.Log.Info("Activity collector stopped")
	return nil
}

// run is the main collection loop
func (ac *ActivityCollector) run() {
	defer close(ac.done)

	for {
		select {
		case <-ac.ctx.Done():
			return
		case <-ac.ticker.C:
			startTime := time.Now()
			if err := ac.collect(); err != nil {
				utils.Log.Warn("Activity collection failed: %v", err)
			}

			// Warn if collection took too long
			elapsed := time.Since(startTime)
			if elapsed > 3*time.Second {
				utils.Log.Warn("Activity collection took %v (>3s)", elapsed)
			}
		}
	}
}

// collect samples pg_stat_activity and stores the snapshot
func (ac *ActivityCollector) collect() error {
	query := `
		SELECT
			pid,
			COALESCE(usename, '') as usename,
			COALESCE(datname, '') as datname,
			COALESCE(application_name, '') as application_name,
			COALESCE(state, '') as state,
			wait_event_type,
			wait_event,
			COALESCE(query, '') as query,
			backend_start,
			state_change
		FROM pg_stat_activity
		WHERE state = 'active'
			AND pid != pg_backend_pid()
		ORDER BY backend_start
	`

	rows, err := ac.pool.Query(ac.ctx, query)
	if err != nil {
		return fmt.Errorf("failed to query pg_stat_activity: %w", err)
	}
	defer rows.Close()

	var sessions []ActiveSession

	for rows.Next() {
		var session ActiveSession
		var backendStart, stateChange time.Time

		err := rows.Scan(
			&session.PID,
			&session.User,
			&session.Database,
			&session.ApplicationName,
			&session.State,
			&session.WaitEventType,
			&session.WaitEvent,
			&session.Query,
			&backendStart,
			&stateChange,
		)
		if err != nil {
			utils.Log.Warn("Failed to scan activity row: %v", err)
			continue
		}

		session.BackendStart = backendStart
		session.StateChange = stateChange

		// Generate hash for query (simple MD5 of normalized query)
		session.QueryHash = generateQueryHash(session.Query)

		sessions = append(sessions, session)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("error iterating activity rows: %w", err)
	}

	// Create snapshot and add to buffer
	snapshot := ActivitySnapshot{
		Timestamp:      time.Now(),
		ActiveSessions: sessions,
	}

	ac.buffer.Push(snapshot)

	return nil
}

// GetBuffer returns the underlying circular buffer
func (ac *ActivityCollector) GetBuffer() *CircularBuffer {
	return ac.buffer
}

// GetSnapshots returns all snapshots in chronological order
func (ac *ActivityCollector) GetSnapshots() []ActivitySnapshot {
	items := ac.buffer.GetAll()
	snapshots := make([]ActivitySnapshot, len(items))

	for i, item := range items {
		if snapshot, ok := item.(ActivitySnapshot); ok {
			snapshots[i] = snapshot
		}
	}

	return snapshots
}

// generateQueryHash creates a simple hash of the query for grouping
func generateQueryHash(query string) string {
	// Truncate very long queries before hashing
	if len(query) > 1000 {
		query = query[:1000]
	}

	hash := md5.Sum([]byte(query))
	return fmt.Sprintf("%x", hash[:8]) // Use first 8 bytes for shorter hash
}
