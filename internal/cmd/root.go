// Package cmd implements the command-line interface for xrobocopy.
// It uses Cobra for command parsing and provides the root command
// with all flags and subcommands for the application.
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/tonglinfang/scripttools/xrobocopy/internal/core"
)

var (
	// Version information (set by main package)
	version string
	commit  string
	date    string

	// Signature information (set by main package)
	appAuthor  string
	appLicense string

	// quietMode suppresses the application signature banner
	quietMode bool
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "xrobocopy <source> <destination> [file [file]...] [flags]",
	Short: "A high-performance file copy tool with resume support",
	Long: `xrobocopy is a robust, high-performance file copy utility inspired by robocopy,
with advanced features like resume support, adaptive worker scaling, and intelligent
network/disk I/O monitoring.

Features:
  - Adaptive worker scaling based on system performance
  - Resume interrupted transfers
  - Bandwidth throttling and network monitoring
  - File verification (hash/size)
  - Progress tracking with color output
  - Robocopy-compatible command syntax (supports file patterns as positional args)`,
	Args: cobra.MinimumNArgs(2),
	RunE: runCopy,
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		// Display concise signature if not in quiet mode and not running the banner/version command
		if !quietMode && cmd.Name() != "banner" && cmd.Name() != "version" {
			fmt.Printf("%s v%s | Author: %s | License: %s\n", cmd.Root().Name(), version, appAuthor, appLicense)
		}
	},
	// Disable default completion command
	CompletionOptions: cobra.CompletionOptions{
		DisableDefaultCmd: true,
	},
}

// SetVersionInfo sets the version information from build-time variables
func SetVersionInfo(ver, commitHash, buildDate, author, license string) {
	version = ver
	commit = commitHash
	date = buildDate
	appAuthor = author
	appLicense = license
	rootCmd.Version = fmt.Sprintf("%s %s (commit %s, built %s, by %s, license %s)",
		rootCmd.Name(), version, commit, date, appAuthor, appLicense)
}

// Getter functions for version and signature info
func GetVersion() string   { return version }
func GetCommit() string    { return commit }
func GetBuildDate() string { return date }
func GetAuthor() string    { return appAuthor }
func GetLicense() string   { return appLicense }

// Execute runs the root command
func Execute() error {
	// Create context with signal handling for graceful shutdown
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	rootCmd.SetArgs(normalizeRobocopyArgs(os.Args[1:]))

	// Set custom version template
	rootCmd.SetVersionTemplate("{{.Version}}\n")

	return rootCmd.ExecuteContext(ctx)
}

func normalizeRobocopyArgs(args []string) []string {
	normalized := make([]string, 0, len(args))
	for _, arg := range args {
		upper := strings.ToUpper(arg)
		switch {
		case upper == "/MT":
			normalized = append(normalized, "--mt=8")
		case strings.HasPrefix(upper, "/MT:"):
			normalized = append(normalized, "--mt="+arg[len("/MT:"):])
		case upper == "/L":
			normalized = append(normalized, "--l")
		default:
			normalized = append(normalized, arg)
		}
	}
	return normalized
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&quietMode, "quiet", "q", false, "Suppress signature output")

	// Performance flags
	rootCmd.Flags().IntP("workers", "w", 0, "Number of concurrent workers (0 = auto-detect, enables adaptive mode)")
	rootCmd.Flags().StringP("chunk-size", "c", "8MB", "Chunk size for file operations (e.g., 8MB, 16KB)")
	rootCmd.Flags().BoolP("adaptive", "a", true, "Enable adaptive worker scaling")

	// Resume flags
	rootCmd.Flags().String("resume-db", ".xrobocopy/state.db", "Resume state database path")
	rootCmd.Flags().Bool("resume-reset", false, "Reset resume state and exit")

	// Filter flags
	rootCmd.Flags().StringSliceP("include", "i", nil, "Include file patterns (e.g., *.txt)")
	rootCmd.Flags().StringSliceP("exclude", "e", nil, "Exclude file patterns (e.g., *.tmp)")

	// Retry flags
	rootCmd.Flags().Int("retry", 3, "Number of retry attempts")
	rootCmd.Flags().Duration("retry-interval", 2*time.Second, "Initial retry interval (e.g., 2s)")
	rootCmd.Flags().Duration("retry-backoff-max", 30*time.Second, "Maximum retry backoff interval (e.g., 30s)")

	// Network flags
	rootCmd.Flags().Int64P("bandwidth-limit", "b", 0, "Bandwidth limit in bytes/sec (0 = unlimited)")
	rootCmd.Flags().String("secure-channel", "none", "Secure channel type: none, tls, ssh")

	// Verification flags
	rootCmd.Flags().String("verify", "hash", "Verification mode: none, size, hash")

	// Output flags
	rootCmd.Flags().Bool("dry-run", false, "Show what would be copied without actually copying")
	rootCmd.Flags().String("log-level", "info", "Log level: info, debug")
	rootCmd.Flags().StringP("progress", "p", "bar", "Progress mode: bar, summary, quiet")

	// Robocopy compatibility flags (aliases)
	rootCmd.Flags().IntP("mt", "", 0, "Multi-threaded copy (same as --workers)")
	rootCmd.Flags().BoolP("l", "", false, "List only - don't copy (same as --dry-run)")
}

// runCopy is the main execution function for the copy command
func runCopy(cmd *cobra.Command, args []string) error {
	// Validate arguments
	if len(args) < 2 {
		return fmt.Errorf("requires source and destination paths")
	}

	// Parse configuration from flags
	config, err := parseConfig(cmd, args)
	if err != nil {
		return fmt.Errorf("failed to parse configuration: %w", err)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	// Execute copy operation using core package
	return core.RunCopy(cmd.Context(), config)
}

// parseConfig creates a Config from command flags and arguments
func parseConfig(cmd *cobra.Command, args []string) (*core.Config, error) {
	config := core.DefaultConfig()

	// Required parameters
	config.Source = args[0]
	config.Dest = args[1]

	// Robocopy-style file patterns: additional positional arguments are treated as include patterns
	// Example: xrobocopy source dest file1.txt file2.dmp
	if len(args) > 2 {
		filePatterns := args[2:]
		config.Include = append(config.Include, filePatterns...)
	}

	// Performance parameters
	applyWorkerConfig(cmd, config)

	chunkSizeStr, _ := cmd.Flags().GetString("chunk-size")
	chunkSize, err := core.ParseSize(chunkSizeStr)
	if err != nil {
		return nil, fmt.Errorf("invalid chunk size: %w", err)
	}
	config.ChunkSize = chunkSize

	// Resume parameters
	config.ResumeDB, _ = cmd.Flags().GetString("resume-db")
	config.ResumeReset, _ = cmd.Flags().GetBool("resume-reset")

	// Filter parameters
	// Append flag-based patterns to positional arg patterns (don't overwrite)
	if flagInclude, _ := cmd.Flags().GetStringSlice("include"); len(flagInclude) > 0 {
		config.Include = append(config.Include, flagInclude...)
	}
	config.Exclude, _ = cmd.Flags().GetStringSlice("exclude")

	// Retry parameters
	config.Retry, _ = cmd.Flags().GetInt("retry")
	config.RetryInterval, _ = cmd.Flags().GetDuration("retry-interval")
	config.RetryBackoffMax, _ = cmd.Flags().GetDuration("retry-backoff-max")

	// Network parameters
	config.BandwidthLimit, _ = cmd.Flags().GetInt64("bandwidth-limit")
	secureChannel, _ := cmd.Flags().GetString("secure-channel")
	config.SecureChannel = core.SecureChannelType(secureChannel)

	// Verification parameters
	verify, _ := cmd.Flags().GetString("verify")
	config.Verify = core.VerifyMode(verify)

	// Output parameters
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	// Check -l flag for Robocopy compatibility
	if l, _ := cmd.Flags().GetBool("l"); l {
		dryRun = true
	}
	config.DryRun = dryRun

	logLevel, _ := cmd.Flags().GetString("log-level")
	config.LogLevel = core.LogLevel(logLevel)

	progress, _ := cmd.Flags().GetString("progress")
	config.Progress = core.ProgressMode(progress)

	return config, nil
}

func applyWorkerConfig(cmd *cobra.Command, config *core.Config) {
	workers, _ := cmd.Flags().GetInt("workers")
	mt, _ := cmd.Flags().GetInt("mt")
	adaptive, _ := cmd.Flags().GetBool("adaptive")

	if mt > 0 {
		config.Workers = mt
		config.AdaptiveMode = false
		return
	}

	config.Workers = workers
	config.AdaptiveMode = adaptive
	if workers > 0 && !cmd.Flags().Changed("adaptive") {
		config.AdaptiveMode = false
	}
}
