// Package core implements the core functionality for xrobocopy file copying operations.
// This includes configuration management, file planning, worker pool execution,
// adaptive scaling, progress reporting, and resume state management.
package core

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// Version is the application version
	Version = "1.3.4"
	// Author is the application author
	Author = "Cani"
	// AppName is the application name
	AppName = "xrobocopy"
)

// SecureChannelType defines the type of secure channel
type SecureChannelType string

const (
	SecureChannelNone SecureChannelType = "none"
	SecureChannelTLS  SecureChannelType = "tls"
	SecureChannelSSH  SecureChannelType = "ssh"
)

// VerifyMode defines the verification mode for file integrity
type VerifyMode string

const (
	VerifyNone VerifyMode = "none"
	VerifySize VerifyMode = "size"
	VerifyHash VerifyMode = "hash"
)

// ProgressMode defines the progress display mode
type ProgressMode string

const (
	ProgressBar     ProgressMode = "bar"
	ProgressSummary ProgressMode = "summary"
	ProgressQuiet   ProgressMode = "quiet"
)

// LogLevel defines the logging level
type LogLevel string

const (
	LogLevelInfo  LogLevel = "info"
	LogLevelDebug LogLevel = "debug"
)

// Config holds all configuration parameters
type Config struct {
	// Required parameters
	Source string
	Dest   string

	// Performance parameters
	Workers      int
	ChunkSize    int64
	AdaptiveMode bool // Enable adaptive worker scaling based on system performance

	// Resume parameters
	ResumeDB    string
	ResumeReset bool

	// Filter parameters
	Include []string
	Exclude []string

	// Retry parameters
	Retry           int
	RetryInterval   time.Duration
	RetryBackoffMax time.Duration

	// Network parameters
	BandwidthLimit int64
	SecureChannel  SecureChannelType

	// Verification parameters
	Verify VerifyMode

	// Output parameters
	DryRun   bool
	LogLevel LogLevel
	Progress ProgressMode
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() *Config {
	return &Config{
		Workers:         0,               // 0 means auto-detect and enable adaptive mode
		ChunkSize:       8 * 1024 * 1024, // 8 MB
		AdaptiveMode:    true,            // Enable by default, disabled when /MT is specified
		ResumeDB:        ".xrobocopy/state.db",
		Retry:           3,
		RetryInterval:   2 * time.Second,
		RetryBackoffMax: 30 * time.Second,
		SecureChannel:   SecureChannelNone,
		Verify:          VerifyHash,
		LogLevel:        LogLevelInfo,
		Progress:        ProgressBar,
	}
}

// generateResumeDBPath generates a unique resume database path based on source and destination
func generateResumeDBPath(source, dest string) (string, error) {
	// Get absolute paths
	absSource, err := filepath.Abs(source)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute source path: %w", err)
	}
	absDest, err := filepath.Abs(dest)
	if err != nil {
		return "", fmt.Errorf("failed to get absolute destination path: %w", err)
	}

	// Generate hash from source and destination paths
	// Use MD5 for simple and fast hash generation
	hash := md5.Sum([]byte(absSource + "|" + absDest))
	hashStr := hex.EncodeToString(hash[:])[:8] // Use first 8 characters

	// Generate unique database filename
	dbPath := filepath.Join(".xrobocopy", fmt.Sprintf("state-%s.db", hashStr))
	return dbPath, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check required parameters
	if c.Source == "" {
		return errors.New("source path is required")
	}
	if c.Dest == "" {
		return errors.New("destination path is required")
	}

	// Check if source exists
	if _, err := os.Stat(c.Source); os.IsNotExist(err) {
		return fmt.Errorf("source path does not exist: %s", c.Source)
	}

	// Validate SecureChannelType
	switch c.SecureChannel {
	case SecureChannelNone, SecureChannelTLS, SecureChannelSSH:
		// Valid
	default:
		return fmt.Errorf("invalid secure channel type: %s (must be none, tls, or ssh)", c.SecureChannel)
	}

	// Validate VerifyMode
	switch c.Verify {
	case VerifyNone, VerifySize, VerifyHash:
		// Valid
	default:
		return fmt.Errorf("invalid verify mode: %s (must be none, size, or hash)", c.Verify)
	}

	// Validate LogLevel
	switch c.LogLevel {
	case LogLevelInfo, LogLevelDebug:
		// Valid
	default:
		return fmt.Errorf("invalid log level: %s (must be info or debug)", c.LogLevel)
	}

	// Validate ProgressMode
	switch c.Progress {
	case ProgressBar, ProgressSummary, ProgressQuiet:
		// Valid
	default:
		return fmt.Errorf("invalid progress mode: %s (must be bar, summary, or quiet)", c.Progress)
	}

	// Generate unique resume DB path if using default
	// This allows multiple concurrent xrobocopy instances with different source/dest pairs
	if c.ResumeDB == ".xrobocopy/state.db" {
		uniquePath, err := generateResumeDBPath(c.Source, c.Dest)
		if err != nil {
			return fmt.Errorf("failed to generate resume DB path: %w", err)
		}
		c.ResumeDB = uniquePath
	}

	// Check workers count
	// Workers = 0 means adaptive mode, will be set to NumCPU() initially
	if c.Workers < 0 {
		return fmt.Errorf("workers must be non-negative, got: %d", c.Workers)
	}
	if c.Workers == 0 {
		// Adaptive mode - set initial workers to NumCPU
		c.Workers = runtime.NumCPU()
		c.AdaptiveMode = true
	}
	// Sanity check: ensure workers don't exceed reasonable limits
	if c.Workers > 1024 {
		return fmt.Errorf("workers count too high: %d (maximum: 1024)", c.Workers)
	}

	// Check chunk size
	if c.ChunkSize <= 0 {
		return fmt.Errorf("chunk size must be positive, got: %d", c.ChunkSize)
	}

	// Minimum chunk size (64 KB)
	if c.ChunkSize < 64*1024 {
		return fmt.Errorf("chunk size must be at least 64KB, got: %d", c.ChunkSize)
	}

	// Maximum chunk size (1 GB) to prevent excessive memory usage
	if c.ChunkSize > 1024*1024*1024 {
		return fmt.Errorf("chunk size too large: %d (maximum: 1GB)", c.ChunkSize)
	}

	// Check retry parameters
	if c.Retry < 0 {
		return fmt.Errorf("retry count must be non-negative, got: %d", c.Retry)
	}
	// Reasonable retry limit
	if c.Retry > 100 {
		return fmt.Errorf("retry count too high: %d (maximum: 100)", c.Retry)
	}

	if c.RetryInterval < 0 {
		return fmt.Errorf("retry interval must be non-negative, got: %v", c.RetryInterval)
	}
	if c.RetryBackoffMax < c.RetryInterval {
		return fmt.Errorf("retry backoff max (%v) must be >= retry interval (%v)",
			c.RetryBackoffMax, c.RetryInterval)
	}

	// Check bandwidth limit
	if c.BandwidthLimit < 0 {
		return fmt.Errorf("bandwidth limit must be non-negative, got: %d", c.BandwidthLimit)
	}

	// Validate include/exclude patterns
	for _, pattern := range c.Include {
		if _, err := filepath.Match(pattern, "test"); err != nil {
			return fmt.Errorf("invalid include pattern %s: %w", pattern, err)
		}
	}
	for _, pattern := range c.Exclude {
		if _, err := filepath.Match(pattern, "test"); err != nil {
			return fmt.Errorf("invalid exclude pattern %s: %w", pattern, err)
		}
	}

	// Ensure resume DB directory exists
	if !c.DryRun && !c.ResumeReset {
		resumeDir := filepath.Dir(c.ResumeDB)
		if err := os.MkdirAll(resumeDir, 0755); err != nil {
			return fmt.Errorf("failed to create resume DB directory: %w", err)
		}
	}

	return nil
}

// ParseSize parses a size string like "8MB", "16KB", "1GB" into bytes
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" {
		return 0, errors.New("empty size string")
	}

	// Define suffix multipliers (order matters: check longer suffixes first)
	suffixes := []struct {
		suffix     string
		multiplier int64
	}{
		{"GB", 1024 * 1024 * 1024},
		{"MB", 1024 * 1024},
		{"KB", 1024},
		{"G", 1024 * 1024 * 1024},
		{"M", 1024 * 1024},
		{"K", 1024},
		{"B", 1},
	}

	multiplier := int64(1)
	numStr := s

	for _, sfx := range suffixes {
		if strings.HasSuffix(s, sfx.suffix) {
			multiplier = sfx.multiplier
			numStr = s[:len(s)-len(sfx.suffix)]
			break
		}
	}

	numStr = strings.TrimSpace(numStr)
	num, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid size format: %s", s)
	}

	const (
		maxInt64 = int64(1<<63 - 1)
		minInt64 = -maxInt64 - 1
	)
	if (num > 0 && num > maxInt64/multiplier) ||
		(num < 0 && num < minInt64/multiplier) {
		return 0, fmt.Errorf("size is out of range: %s", s)
	}

	return num * multiplier, nil
}

// FormatSize formats bytes into human-readable size string
func FormatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
