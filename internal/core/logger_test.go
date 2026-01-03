package core

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

// TestLogger verifies the logging functionality
func TestLogger(t *testing.T) {
	// Use a buffer to capture log output
	var buf bytes.Buffer
	
	// Create a logger with DEBUG level
	// Note: Assuming LogLevel is compatible with string or defined constants
	// Using "debug" string cast as safe assumption based on codebase usage
	logger := NewLogger(LogLevel("debug"))

	// Replace internal loggers with buffer-backed loggers for testing
	// This avoids writing to actual stdout/stderr during tests
	logger.infoLog = log.New(&buf, "[INFO] ", 0)
	logger.debugLog = log.New(&buf, "[DEBUG] ", 0)
	logger.errorLog = log.New(&buf, "[ERROR] ", 0)

	tests := []struct {
		name     string
		logFunc  func(string, ...interface{})
		message  string
		expected string
	}{
		{
			name: "Info Logging",
			logFunc: logger.Info,
			message: "test info",
			expected: "[INFO] test info\n",
		},
		{
			name: "Debug Logging",
			logFunc: logger.Debug,
			message: "test debug",
			expected: "[DEBUG] test debug\n",
		},
		{
			name: "Error Logging",
			logFunc: logger.Error,
			message: "test error",
			expected: "[ERROR] test error\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf.Reset()
			tt.logFunc(tt.message)
			
			if got := buf.String(); got != tt.expected {
				t.Errorf("expected log output %q, got %q", tt.expected, got)
			}
		})
	}
}

func TestLoggerLevelFiltering(t *testing.T) {
	var buf bytes.Buffer
	
	// Create logger with INFO level (should suppress Debug)
	logger := NewLogger(LogLevel("info"))
	logger.debugLog = log.New(&buf, "[DEBUG] ", 0)

	logger.Debug("should not appear")
	
	if buf.Len() > 0 {
		t.Errorf("expected empty buffer for skipped debug log, got %q", buf.String())
	}
}
