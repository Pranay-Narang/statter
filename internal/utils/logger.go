package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Logger provides simple stdout logging
type Logger struct {
	logger *log.Logger
}

// NewLogger creates a new logger
func NewLogger() *Logger {
	return &Logger{
		logger: log.New(os.Stdout, "", 0),
	}
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	l.logger.Printf("[INFO] %s %s", timestamp, message)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	l.logger.Printf("[ERROR] %s %s", timestamp, message)
}

// Warn logs a warning message
func (l *Logger) Warn(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	l.logger.Printf("[WARN] %s %s", timestamp, message)
}

// Log is the global logger instance
var Log = NewLogger()
