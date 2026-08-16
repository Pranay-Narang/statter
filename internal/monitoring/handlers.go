package monitoring

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MonitoringHandler handles HTTP requests for monitoring data
type MonitoringHandler struct {
	calculator *AASCalculator
	manager    *CollectorManager
}

// NewMonitoringHandler creates a new monitoring handler
func NewMonitoringHandler(manager *CollectorManager) *MonitoringHandler {
	calculator := NewAASCalculator(
		manager.GetActivityCollector(),
		manager.GetStatsCollector(),
	)

	return &MonitoringHandler{
		calculator: calculator,
		manager:    manager,
	}
}

// HandleGetAAS returns AAS time-series data
func (h *MonitoringHandler) HandleGetAAS(c *gin.Context) {
	if !h.manager.IsRunning() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "monitoring not running",
		})
		return
	}

	dataPoints := h.calculator.GetAASTimeSeries()

	c.JSON(http.StatusOK, gin.H{
		"dataPoints": dataPoints,
		"total":      len(dataPoints),
	})
}

// HandleGetTopQueries returns top queries by AAS
func (h *MonitoringHandler) HandleGetTopQueries(c *gin.Context) {
	if !h.manager.IsRunning() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "monitoring not running",
		})
		return
	}

	// Get limit parameter (default 20)
	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	queries := h.calculator.GetTopQueries(limit)

	c.JSON(http.StatusOK, gin.H{
		"queries": queries,
		"total":   len(queries),
		"limited": len(queries) >= limit,
	})
}

// HandleGetWaitEvents returns wait event breakdown
func (h *MonitoringHandler) HandleGetWaitEvents(c *gin.Context) {
	if !h.manager.IsRunning() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "monitoring not running",
		})
		return
	}

	waitEvents := h.calculator.GetWaitEvents()

	c.JSON(http.StatusOK, gin.H{
		"waitEvents": waitEvents,
		"total":      len(waitEvents),
	})
}

// HandleGetCurrent returns the latest activity snapshot
func (h *MonitoringHandler) HandleGetCurrent(c *gin.Context) {
	if !h.manager.IsRunning() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "monitoring not running",
		})
		return
	}

	snapshot := h.calculator.GetLatestSnapshot()
	if snapshot == nil {
		c.JSON(http.StatusOK, gin.H{
			"snapshot":       nil,
			"activeSessions": 0,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"snapshot":       snapshot,
		"activeSessions": len(snapshot.ActiveSessions),
		"timestamp":      snapshot.Timestamp,
	})
}

// HandleGetStatus returns monitoring status
func (h *MonitoringHandler) HandleGetStatus(c *gin.Context) {
	// Get database CPU cores for max AAS reference line
	dbCPUCores := h.manager.GetDBCPUCores()

	status := gin.H{
		"running":      h.manager.IsRunning(),
		"bufferSize":   h.manager.GetActivityCollector().GetBuffer().Size(),
		"statsEnabled": h.manager.GetStatsCollector().IsAvailable(),
		"maxAAS":       dbCPUCores,
	}

	c.JSON(http.StatusOK, status)
}
