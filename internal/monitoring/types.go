package monitoring

import "time"

// ActivitySnapshot represents a point-in-time snapshot of database activity
type ActivitySnapshot struct {
	Timestamp      time.Time
	ActiveSessions []ActiveSession
}

// ActiveSession represents a single active database session
type ActiveSession struct {
	PID             int
	User            string
	Database        string
	ApplicationName string
	State           string
	WaitEventType   *string
	WaitEvent       *string
	Query           string
	QueryHash       string
	BackendStart    time.Time
	StateChange     time.Time
}

// QueryStats represents aggregated statistics for a query from pg_stat_statements
type QueryStats struct {
	QueryID   int64
	Query     string
	Calls     int64
	TotalTime float64
	MeanTime  float64
	Rows      int64
}

// AASDataPoint represents Average Active Sessions metrics at a point in time
type AASDataPoint struct {
	Timestamp   time.Time              `json:"timestamp"`
	TotalAAS    float64                `json:"total_aas"`
	ByWaitEvent map[string]float64     `json:"by_wait_event"`
	ByQuery     map[string]float64     `json:"by_query"`
	ByUser      map[string]float64     `json:"by_user"`
	ByDatabase  map[string]float64     `json:"by_database"`
}

// QueryAASData represents AAS breakdown for a specific query
type QueryAASData struct {
	QueryHash      string             `json:"query_hash"`
	QueryText      string             `json:"query_text"`
	QueryTruncated string             `json:"query_truncated"`
	AAS            float64            `json:"aas"`
	Calls          int64              `json:"calls"`
	AvgTime        float64            `json:"avg_time"`
	TotalTime      float64            `json:"total_time"`
	WaitEvents     map[string]float64 `json:"wait_events"`
}

// WaitEventData represents AAS breakdown by wait event type
type WaitEventData struct {
	EventType  string  `json:"event_type"`
	EventName  string  `json:"event_name"`
	AAS        float64 `json:"aas"`
	Percentage float64 `json:"percentage"`
}
