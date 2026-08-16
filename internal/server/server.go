package server

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Pranay-Narang/statter/internal/api"
	"github.com/Pranay-Narang/statter/internal/config"
	"github.com/Pranay-Narang/statter/internal/database"
	"github.com/Pranay-Narang/statter/internal/monitoring"
	"github.com/Pranay-Narang/statter/internal/schema"
	"github.com/Pranay-Narang/statter/internal/storage"
	"github.com/Pranay-Narang/statter/internal/utils"
)

//go:embed web/dist
var webFS embed.FS

// Server represents the HTTP server
type Server struct {
	db            *database.Database
	config        *config.Config
	router        *gin.Engine
	cache         *storage.Cache
	monitoringMgr *monitoring.CollectorManager
	monitoringH   *monitoring.MonitoringHandler
}

// NewServer creates a new server instance
func NewServer(db *database.Database, cfg *config.Config) *Server {
	// Set Gin to release mode
	gin.SetMode(gin.ReleaseMode)

	// Initialize monitoring
	monitoringMgr := monitoring.NewCollectorManager(db.GetPool())
	monitoringH := monitoring.NewMonitoringHandler(monitoringMgr)

	s := &Server{
		db:            db,
		config:        cfg,
		router:        gin.New(),
		cache:         storage.NewCache(),
		monitoringMgr: monitoringMgr,
		monitoringH:   monitoringH,
	}

	s.setupMiddleware()
	s.setupRoutes()

	return s
}

// setupMiddleware configures middleware
func (s *Server) setupMiddleware() {
	// CORS
	s.router.Use(corsMiddleware())

	// Custom logger that's less verbose
	s.router.Use(gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		if param.StatusCode >= 400 {
			return fmt.Sprintf("[%s] %s %s %d %s\n",
				param.TimeStamp.Format("15:04:05"),
				param.Method,
				param.Path,
				param.StatusCode,
				param.Latency,
			)
		}
		return ""
	}))

	// Recovery
	s.router.Use(gin.Recovery())
}

// setupRoutes configures all routes
func (s *Server) setupRoutes() {
	// API routes
	apiGroup := s.router.Group("/api")
	{
		// Health check
		apiGroup.GET("/health", s.handleHealth)

		// Database endpoints
		apiGroup.GET("/databases", s.handleGetDatabases)
		apiGroup.POST("/databases/switch", s.handleSwitchDatabase)

		// Tables endpoints
		apiGroup.GET("/tables", s.handleGetTables)
		apiGroup.GET("/tables/:schema/:table", s.handleGetTableDetails)
		apiGroup.GET("/tables/:schema/:table/columns", s.handleGetTableColumns)
		apiGroup.GET("/tables/:schema/:table/indexes", s.handleGetTableIndexes)
		apiGroup.GET("/tables/:schema/:table/constraints", s.handleGetTableConstraints)
		apiGroup.GET("/tables/:schema/:table/stats", s.handleGetTableStats)
		apiGroup.GET("/tables/:schema/:table/dependencies", s.handleGetTableDependencies)
		apiGroup.GET("/tables/:schema/:table/partitions", s.handleGetTablePartitions)

		// ER Diagram
		apiGroup.GET("/er-diagram", s.handleGetERDiagram)
		apiGroup.POST("/er-diagram/refresh", s.handleRefreshERDiagram)

		// Monitoring endpoints
		apiGroup.GET("/monitoring/aas", s.monitoringH.HandleGetAAS)
		apiGroup.GET("/monitoring/queries", s.monitoringH.HandleGetTopQueries)
		apiGroup.GET("/monitoring/wait-events", s.monitoringH.HandleGetWaitEvents)
		apiGroup.GET("/monitoring/current", s.monitoringH.HandleGetCurrent)
		apiGroup.GET("/monitoring/status", s.monitoringH.HandleGetStatus)
	}

	// Serve embedded frontend
	distFS, err := fs.Sub(webFS, "web/dist")
	if err != nil {
		// Development mode - frontend not embedded yet
		s.router.GET("/*filepath", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Statter API Server",
				"status":  "running",
				"note":    "Frontend not embedded. Run 'make build-frontend' first or use 'make dev-frontend' for development.",
			})
		})
	} else {
		// Serve static assets (JS, CSS, images)
		assetsFS, err := fs.Sub(distFS, "assets")
		if err == nil {
			s.router.StaticFS("/assets", http.FS(assetsFS))
		}

		// Serve vite.svg
		s.router.GET("/vite.svg", func(c *gin.Context) {
			data, err := fs.ReadFile(distFS, "vite.svg")
			if err != nil {
				c.Status(http.StatusNotFound)
				return
			}
			c.Data(http.StatusOK, "image/svg+xml", data)
		})

		// Serve index.html for all other routes (SPA routing)
		s.router.NoRoute(func(c *gin.Context) {
			data, err := fs.ReadFile(distFS, "index.html")
			if err != nil {
				c.String(http.StatusNotFound, "Frontend not found")
				return
			}
			c.Data(http.StatusOK, "text/html; charset=utf-8", data)
		})
	}
}

// Start starts the HTTP server and returns the server instance
func (s *Server) Start() *http.Server {
	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	utils.Log.Info("Server starting on http://%s", addr)
	utils.Log.Info("Database: %s", s.db.GetDatabaseName())

	// Start monitoring
	if err := s.monitoringMgr.Start(context.Background()); err != nil {
		utils.Log.Warn("Failed to start monitoring: %v", err)
	}

	// Auto-open browser
	if s.config.Server.AutoOpenBrowser {
		go func() {
			time.Sleep(500 * time.Millisecond)
			url := fmt.Sprintf("http://%s", addr)
			if err := utils.OpenBrowser(url); err != nil {
				utils.Log.Warn("Could not open browser: %v", err)
			}
		}()
	}

	httpServer := &http.Server{
		Addr:    addr,
		Handler: s.router,
	}

	return httpServer
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	utils.Log.Info("Shutting down server...")

	// Stop monitoring
	if err := s.monitoringMgr.Stop(); err != nil {
		utils.Log.Warn("Error stopping monitoring: %v", err)
	}

	s.db.Close()
	return nil
}

// corsMiddleware adds CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// API Handlers

func (s *Server) handleHealth(c *gin.Context) {
	if err := s.db.Ping(c.Request.Context()); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "healthy",
		"database": s.db.GetDatabaseName(),
		"version":  utils.Version,
	})
}

func (s *Server) handleGetDatabases(c *gin.Context) {
	databases, err := s.db.DiscoverDatabases(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"databases": databases,
		"total":     len(databases),
		"limited":   len(databases) >= 50,
	})
}

func (s *Server) handleSwitchDatabase(c *gin.Context) {
	var req struct {
		Database string `json:"database" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "database name required"})
		return
	}

	err := s.db.SwitchDatabase(c.Request.Context(), req.Database)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Clear caches
	s.cache.Clear()

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"database": req.Database,
		"message":  fmt.Sprintf("Switched to database: %s", req.Database),
	})
}

func (s *Server) handleGetTables(c *gin.Context) {
	cacheKey := fmt.Sprintf("tables:%s", s.db.GetDatabaseName())
	if cached, found := s.cache.Get(cacheKey); found {
		c.JSON(http.StatusOK, cached)
		return
	}

	tables, err := schema.ListTables(c.Request.Context(), s.db.GetPool())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Get views if requested
	includeViews := c.DefaultQuery("include_views", "true") == "true"
	if includeViews {
		views, err := schema.GetViews(c.Request.Context(), s.db.GetPool())
		if err == nil {
			tables = append(tables, views...)
		}
	}

	response := gin.H{
		"tables": tables,
		"total":  len(tables),
	}

	// Cache for 30 seconds
	s.cache.Set(cacheKey, response, 30*time.Second)

	c.JSON(http.StatusOK, response)
}

func (s *Server) handleGetTableDetails(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	details, err := schema.GetTableDetails(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "table not found"})
		return
	}

	c.JSON(http.StatusOK, details)
}

func (s *Server) handleGetTableColumns(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	columns, err := schema.GetTableColumns(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"columns": columns})
}

func (s *Server) handleGetTableIndexes(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	indexes, err := schema.GetTableIndexes(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"indexes": indexes})
}

func (s *Server) handleGetTableConstraints(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	constraints, err := schema.GetTableConstraints(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"constraints": constraints})
}

func (s *Server) handleGetTableStats(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	stats, err := schema.GetTableStats(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, stats)
}

func (s *Server) handleGetTableDependencies(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	dependencies, err := schema.GetTableDependencies(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"dependencies": dependencies})
}

func (s *Server) handleGetTablePartitions(c *gin.Context) {
	schemaName := c.Param("schema")
	tableName := c.Param("table")

	partitions, err := schema.GetPartitionInfo(c.Request.Context(), s.db.GetPool(), schemaName, tableName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, partitions)
}

func (s *Server) handleGetERDiagram(c *gin.Context) {
	// Get pagination parameters
	offset := 0
	limit := 50 // Default batch size

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if n, err := strconv.Atoi(offsetStr); err == nil && n >= 0 {
			offset = n
		}
	}
	if limitStr := c.Query("limit"); limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil && n > 0 && n <= 100 {
			limit = n
		}
	}

	diagram, err := api.GenerateERDiagramPaginated(c.Request.Context(), s.db.GetPool(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, diagram)
}

func (s *Server) handleRefreshERDiagram(c *gin.Context) {
	cacheKey := fmt.Sprintf("er_diagram:%s", s.db.GetDatabaseName())
	s.cache.Delete(cacheKey)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "ER diagram cache cleared",
	})
}
