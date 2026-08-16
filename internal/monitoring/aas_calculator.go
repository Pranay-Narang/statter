package monitoring

import (
	"sort"
	"strings"
	"time"
)

// AASCalculator calculates Average Active Sessions metrics from collected data
type AASCalculator struct {
	activityCollector *ActivityCollector
	statsCollector    *StatsCollector
}

// NewAASCalculator creates a new AAS calculator
func NewAASCalculator(activityCollector *ActivityCollector, statsCollector *StatsCollector) *AASCalculator {
	return &AASCalculator{
		activityCollector: activityCollector,
		statsCollector:    statsCollector,
	}
}

// GetAASTimeSeries returns AAS data points aggregated into 30-second buckets
func (calc *AASCalculator) GetAASTimeSeries() []AASDataPoint {
	snapshots := calc.activityCollector.GetSnapshots()
	if len(snapshots) == 0 {
		return []AASDataPoint{}
	}

	// Aggregate into 30-second buckets
	const bucketSize = 30 * time.Second
	buckets := make(map[int64]*bucketAggregator)

	for _, snapshot := range snapshots {
		// Determine which bucket this snapshot belongs to
		bucketKey := snapshot.Timestamp.Unix() / int64(bucketSize.Seconds())

		if _, exists := buckets[bucketKey]; !exists {
			buckets[bucketKey] = &bucketAggregator{
				bucketTime:  time.Unix(bucketKey*int64(bucketSize.Seconds()), 0),
				count:       0,
				totalSessions: 0,
				byWaitEvent: make(map[string]int),
				byQuery:     make(map[string]int),
				byUser:      make(map[string]int),
				byDatabase:  make(map[string]int),
			}
		}

		bucket := buckets[bucketKey]
		bucket.count++
		bucket.totalSessions += len(snapshot.ActiveSessions)

		// Aggregate by dimensions
		for _, session := range snapshot.ActiveSessions {
			// By wait event
			waitEventKey := getWaitEventKey(session.WaitEventType, session.WaitEvent)
			bucket.byWaitEvent[waitEventKey]++

			// By query hash
			bucket.byQuery[session.QueryHash]++

			// By user
			bucket.byUser[session.User]++

			// By database
			bucket.byDatabase[session.Database]++
		}
	}

	// Convert buckets to data points
	dataPoints := make([]AASDataPoint, 0, len(buckets))

	for _, bucket := range buckets {
		// Calculate average AAS for this bucket
		avgAAS := 0.0
		if bucket.count > 0 {
			avgAAS = float64(bucket.totalSessions) / float64(bucket.count)
		}

		dataPoint := AASDataPoint{
			Timestamp:   bucket.bucketTime,
			TotalAAS:    avgAAS,
			ByWaitEvent: make(map[string]float64),
			ByQuery:     make(map[string]float64),
			ByUser:      make(map[string]float64),
			ByDatabase:  make(map[string]float64),
		}

		// Convert counts to average AAS per dimension
		if bucket.count > 0 {
			for event, count := range bucket.byWaitEvent {
				dataPoint.ByWaitEvent[event] = float64(count) / float64(bucket.count)
			}
			for query, count := range bucket.byQuery {
				dataPoint.ByQuery[query] = float64(count) / float64(bucket.count)
			}
			for user, count := range bucket.byUser {
				dataPoint.ByUser[user] = float64(count) / float64(bucket.count)
			}
			for db, count := range bucket.byDatabase {
				dataPoint.ByDatabase[db] = float64(count) / float64(bucket.count)
			}
		}

		dataPoints = append(dataPoints, dataPoint)
	}

	// Sort by timestamp
	sort.Slice(dataPoints, func(i, j int) bool {
		return dataPoints[i].Timestamp.Before(dataPoints[j].Timestamp)
	})

	return dataPoints
}

// GetTopQueries returns the top queries by AAS over the entire time range
func (calc *AASCalculator) GetTopQueries(limit int) []QueryAASData {
	snapshots := calc.activityCollector.GetSnapshots()
	if len(snapshots) == 0 {
		return []QueryAASData{}
	}

	// Aggregate query data across all snapshots
	queryMap := make(map[string]*queryAggregator)

	for _, snapshot := range snapshots {
		for _, session := range snapshot.ActiveSessions {
			if session.QueryHash == "" {
				continue
			}

			if _, exists := queryMap[session.QueryHash]; !exists {
				queryMap[session.QueryHash] = &queryAggregator{
					queryHash:  session.QueryHash,
					queryText:  session.Query,
					count:      0,
					waitEvents: make(map[string]int),
				}
			}

			agg := queryMap[session.QueryHash]
			agg.count++

			// Track wait events for this query
			waitEventKey := getWaitEventKey(session.WaitEventType, session.WaitEvent)
			agg.waitEvents[waitEventKey]++
		}
	}

	// Convert to QueryAASData and calculate AAS
	totalSnapshots := float64(len(snapshots))
	queries := make([]QueryAASData, 0, len(queryMap))

	for _, agg := range queryMap {
		// Calculate AAS (average active sessions across all snapshots)
		aas := float64(agg.count) / totalSnapshots

		// Get query stats if available
		var calls int64
		var avgTime, totalTime float64

		// Try to find matching stats
		stats := calc.statsCollector.GetStatsByQuery(agg.queryText)
		if stats != nil {
			calls = stats.Calls
			avgTime = stats.MeanTime
			totalTime = stats.TotalTime
		}

		// Convert wait events count to AAS
		waitEventsAAS := make(map[string]float64)
		for event, count := range agg.waitEvents {
			waitEventsAAS[event] = float64(count) / totalSnapshots
		}

		queries = append(queries, QueryAASData{
			QueryHash:      agg.queryHash,
			QueryText:      agg.queryText,
			QueryTruncated: truncateQuery(agg.queryText, 200),
			AAS:            aas,
			Calls:          calls,
			AvgTime:        avgTime,
			TotalTime:      totalTime,
			WaitEvents:     waitEventsAAS,
		})
	}

	// Sort by AAS descending
	sort.Slice(queries, func(i, j int) bool {
		return queries[i].AAS > queries[j].AAS
	})

	// Limit results
	if len(queries) > limit {
		queries = queries[:limit]
	}

	return queries
}

// GetWaitEvents returns wait event breakdown by AAS
func (calc *AASCalculator) GetWaitEvents() []WaitEventData {
	snapshots := calc.activityCollector.GetSnapshots()
	if len(snapshots) == 0 {
		return []WaitEventData{}
	}

	// Aggregate wait events across all snapshots
	waitEventCounts := make(map[string]int)
	totalSessions := 0

	for _, snapshot := range snapshots {
		for _, session := range snapshot.ActiveSessions {
			waitEventKey := getWaitEventKey(session.WaitEventType, session.WaitEvent)
			waitEventCounts[waitEventKey]++
			totalSessions++
		}
	}

	// Convert to WaitEventData
	totalSnapshots := float64(len(snapshots))
	waitEvents := make([]WaitEventData, 0, len(waitEventCounts))

	for eventKey, count := range waitEventCounts {
		aas := float64(count) / totalSnapshots
		percentage := 0.0
		if totalSessions > 0 {
			percentage = (float64(count) / float64(totalSessions)) * 100
		}

		// Parse event key back to type and name
		eventType, eventName := parseWaitEventKey(eventKey)

		waitEvents = append(waitEvents, WaitEventData{
			EventType:  eventType,
			EventName:  eventName,
			AAS:        aas,
			Percentage: percentage,
		})
	}

	// Sort by AAS descending
	sort.Slice(waitEvents, func(i, j int) bool {
		return waitEvents[i].AAS > waitEvents[j].AAS
	})

	return waitEvents
}

// GetLatestSnapshot returns the most recent activity snapshot
func (calc *AASCalculator) GetLatestSnapshot() *ActivitySnapshot {
	latest := calc.activityCollector.GetBuffer().GetLatest()
	if latest == nil {
		return nil
	}

	if snapshot, ok := latest.(ActivitySnapshot); ok {
		return &snapshot
	}

	return nil
}

// Helper types and functions

type bucketAggregator struct {
	bucketTime    time.Time
	count         int            // Number of snapshots in this bucket
	totalSessions int            // Total active sessions across all snapshots
	byWaitEvent   map[string]int
	byQuery       map[string]int
	byUser        map[string]int
	byDatabase    map[string]int
}

type queryAggregator struct {
	queryHash  string
	queryText  string
	count      int
	waitEvents map[string]int
}

// getWaitEventKey creates a unique key for wait event type and event
func getWaitEventKey(eventType *string, event *string) string {
	if eventType == nil || *eventType == "" {
		return "CPU"
	}

	if event == nil || *event == "" {
		return *eventType
	}

	return *eventType + ":" + *event
}

// parseWaitEventKey splits a wait event key back into type and name
func parseWaitEventKey(key string) (string, string) {
	if key == "CPU" {
		return "CPU", "CPU"
	}

	parts := strings.SplitN(key, ":", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}

	return parts[0], parts[0]
}

// truncateQuery truncates a query to the specified length
func truncateQuery(query string, maxLen int) string {
	// Remove extra whitespace
	query = strings.TrimSpace(query)
	query = strings.Join(strings.Fields(query), " ")

	if len(query) <= maxLen {
		return query
	}

	return query[:maxLen] + "..."
}
