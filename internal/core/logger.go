package core

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

// Logger provides structured logging with different levels
type Logger struct {
	level           LogLevel
	infoLog         *log.Logger // Writes to console (and file if configured)
	debugLog        *log.Logger // Writes to console (and file if configured)
	errorLog        *log.Logger // Writes to console (and file if configured)
	fileInfoLog     *log.Logger // Writes to file only (nil if no file)
	fileDebugLog    *log.Logger // Writes to file only (nil if no file)
	fileErrorLog    *log.Logger // Writes to file only (nil if no file)
	mu              sync.Mutex
	outputFile      *os.File
	progressBarMode bool
	theme           *ColorTheme // Color theme for console output
}

// NewLogger creates a new logger with the specified level
func NewLogger(level LogLevel) *Logger {
	theme := DefaultTheme
	return &Logger{
		level:    level,
		infoLog:  log.New(os.Stdout, theme.FormatLogLevel("INFO"), log.LstdFlags),
		debugLog: log.New(os.Stdout, theme.FormatLogLevel("DEBUG"), log.LstdFlags),
		errorLog: log.New(os.Stderr, theme.FormatLogLevel("ERROR"), log.LstdFlags),
		theme:    theme,
	}
}

// NewLoggerWithFile creates a logger that also writes to a file
func NewLoggerWithFile(level LogLevel, filename string) (*Logger, error) {
	logger := NewLogger(level)

	// Create log file
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	logger.outputFile = file

	// Create multi-writers for both stdout/stderr and file
	infoWriter := io.MultiWriter(os.Stdout, file)
	debugWriter := io.MultiWriter(os.Stdout, file)
	errorWriter := io.MultiWriter(os.Stderr, file)

	// Console output uses colored prefixes, file output uses plain text
	logger.infoLog = log.New(infoWriter, logger.theme.FormatLogLevel("INFO"), log.LstdFlags)
	logger.debugLog = log.New(debugWriter, logger.theme.FormatLogLevel("DEBUG"), log.LstdFlags)
	logger.errorLog = log.New(errorWriter, logger.theme.FormatLogLevel("ERROR"), log.LstdFlags)

	// Create file-only loggers for progress bar mode (plain text)
	logger.fileInfoLog = log.New(file, "[INFO]  ", log.LstdFlags)
	logger.fileDebugLog = log.New(file, "[DEBUG] ", log.LstdFlags)
	logger.fileErrorLog = log.New(file, "[ERROR] ", log.LstdFlags)

	return logger, nil
}

// Close closes the logger and any associated resources
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.outputFile != nil {
		return l.outputFile.Close()
	}
	return nil
}

// SetProgressBarMode enables or disables progress bar mode
// When enabled, console output is suppressed (only file output if configured)
func (l *Logger) SetProgressBarMode(enabled bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.progressBarMode = enabled
}

// logMessage is a helper method that handles the common logging logic
// It writes to the appropriate logger based on progress bar mode
func (l *Logger) logMessage(message string, consoleLogger *log.Logger, fileLogger *log.Logger) {
	if l.progressBarMode {
		// In progress bar mode, only write to file (not console)
		if fileLogger != nil {
			fileLogger.Println(message)
		}
		// If no file configured, suppress output completely
	} else {
		// Normal mode - write to console (and file if configured)
		consoleLogger.Println(message)
	}
}

// Info logs an informational message
func (l *Logger) Info(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	message := fmt.Sprintf(format, args...)
	l.logMessage(message, l.infoLog, l.fileInfoLog)
}

// Debug logs a debug message (only if log level is debug)
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.level != LogLevelDebug {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	message := fmt.Sprintf(format, args...)
	l.logMessage(message, l.debugLog, l.fileDebugLog)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	message := fmt.Sprintf(format, args...)
	l.logMessage(message, l.errorLog, l.fileErrorLog)
}

// LogEvent logs a structured event (useful for observability)
type LogEvent struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     string                 `json:"level"`
	Message   string                 `json:"message"`
	EventType string                 `json:"event_type,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// LogStructuredEvent logs a structured event (for JSON output)
func (l *Logger) LogStructuredEvent(level, message, eventType string, data map[string]interface{}) {
	// For now, just log as formatted text
	// In future, could add JSON output option with LogEvent struct
	l.mu.Lock()
	defer l.mu.Unlock()

	var logger *log.Logger
	switch level {
	case "debug":
		if l.level != LogLevelDebug {
			return
		}
		logger = l.debugLog
	case "error":
		logger = l.errorLog
	default:
		logger = l.infoLog
	}

	if eventType != "" {
		logger.Printf("[%s] %s (data: %v)", eventType, message, data)
	} else {
		logger.Printf("%s (data: %v)", message, data)
	}
}
