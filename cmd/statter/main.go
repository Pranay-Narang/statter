package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/Pranay-Narang/statter/internal/config"
	"github.com/Pranay-Narang/statter/internal/database"
	"github.com/Pranay-Narang/statter/internal/server"
	"github.com/Pranay-Narang/statter/internal/utils"
)

var (
	port      int
	host      string
	noBrowser bool
	version   bool
)

var rootCmd = &cobra.Command{
	Use:   "statter [DATABASE_URL]",
	Short: "PostgreSQL schema explorer and performance monitor",
	Long: `Statter is a lightweight, single-binary CLI tool for PostgreSQL database
schema exploration and performance monitoring.

Examples:
  statter postgresql://user:pass@localhost:5432/mydb
  statter postgresql://localhost/mydb --port 3000
  DATABASE_URL=postgresql://localhost/mydb statter`,
	Args: cobra.MaximumNArgs(1),
	Run:  run,
}

func init() {
	rootCmd.Flags().IntVarP(&port, "port", "p", 8080, "Server port")
	rootCmd.Flags().StringVar(&host, "host", "localhost", "Server host")
	rootCmd.Flags().BoolVarP(&noBrowser, "no-browser", "n", false, "Don't auto-open browser")
	rootCmd.Flags().BoolVar(&version, "version", false, "Show version information")
}

func run(cmd *cobra.Command, args []string) {
	if version {
		utils.PrintVersion()
		return
	}

	// Get database URL from args or environment
	dbURL := ""
	if len(args) > 0 {
		dbURL = args[0]
	} else {
		dbURL = os.Getenv("DATABASE_URL")
	}

	if dbURL == "" {
		utils.Log.Error("Database URL required")
		fmt.Println("\nUsage:")
		fmt.Println("  statter postgresql://user:pass@host:port/dbname")
		fmt.Println("  DATABASE_URL=postgresql://... statter")
		fmt.Println("\nRun 'statter --help' for more information")
		os.Exit(1)
	}

	// Create config
	cfg := config.NewDefaultConfig()
	cfg.Database.URL = dbURL
	cfg.Server.Port = port
	cfg.Server.Host = host
	cfg.Server.AutoOpenBrowser = !noBrowser

	// Run application
	if err := runApp(cfg); err != nil {
		utils.Log.Error("Application error: %v", err)
		os.Exit(1)
	}
}

func runApp(cfg *config.Config) error {
	utils.Log.Info("Starting statter %s", utils.Version)

	// Connect to database
	utils.Log.Info("Connecting to PostgreSQL...")
	db, err := database.NewDatabase(cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	utils.Log.Info("Connected to database: %s", db.GetDatabaseName())
	utils.Log.Info("PostgreSQL version: %s", db.GetVersion())

	// Validate prerequisites
	utils.Log.Info("Validating prerequisites...")
	validation := db.ValidatePrerequisites(context.Background())
	if !validation.Valid {
		for _, err := range validation.Errors {
			utils.Log.Error("Validation error: %s", err)
		}
		return fmt.Errorf("prerequisite validation failed")
	}
	for _, warn := range validation.Warnings {
		utils.Log.Warn("%s", warn)
	}

	// Create server
	srv := server.NewServer(db, cfg)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	// Start server in a goroutine
	httpServer := srv.Start()

	serverErr := make(chan error, 1)
	go func() {
		utils.Log.Info("Press Ctrl+C to stop")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			utils.Log.Error("Server error: %v", err)
			serverErr <- err
		}
	}()

	// Wait for interrupt signal or server error
	select {
	case <-sigChan:
		utils.Log.Info("Received shutdown signal, shutting down gracefully...")
	case err := <-serverErr:
		utils.Log.Error("Server failed: %v", err)
		return err
	}

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Shutdown HTTP server
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		utils.Log.Error("Server shutdown error: %v", err)
	}

	// Shutdown application resources
	srv.Shutdown(shutdownCtx)

	utils.Log.Info("Server stopped successfully")
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
