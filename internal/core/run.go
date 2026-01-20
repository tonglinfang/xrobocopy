package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// RunCopy executes the file copy operation with the given configuration
func RunCopy(ctx context.Context, config *Config) error {
	// Initialize logger
	logger := NewLogger(config.LogLevel)
	logger.Info("Starting %s", AppName)

	// Log configuration for debugging
	if len(config.Include) > 0 {
		logger.Info("Configuration - Include patterns: %v", config.Include)
	}
	if len(config.Exclude) > 0 {
		logger.Info("Configuration - Exclude patterns: %v", config.Exclude)
	}

	// Initialize resume store
	resumeStore, err := NewResumeStore(config.ResumeDB, logger)
	if err != nil {
		return fmt.Errorf("failed to initialize resume store: %w", err)
	}
	defer resumeStore.Close()

	// Reset resume state if requested
	if config.ResumeReset {
		logger.Info("Resetting resume state...")
		if err := resumeStore.Reset(); err != nil {
			return fmt.Errorf("failed to reset resume store: %w", err)
		}
		logger.Info("Resume state reset complete")
		return nil
	}

	// Initialize reporter
	reporter := NewReporter(config, logger)

	// Initialize network monitor
	netMonitor := NewNetworkMonitor(config, logger)
	netMonitor.Start()
	defer netMonitor.Stop()

	// Initialize disk I/O monitor
	diskMonitor := NewDiskIOMonitor(logger)
	diskMonitor.Start()
	defer diskMonitor.Stop()

	// Initialize adaptive scaler if adaptive mode is enabled
	var scaler *AdaptiveScaler
	if config.AdaptiveMode {
		scaler = NewAdaptiveScaler(config, netMonitor, diskMonitor, logger)
		scaler.Start()
		defer scaler.Stop()
	}

	// Initialize planner
	planner := NewPlanner(config, resumeStore, logger)

	// Plan file operations
	tasks, err := planner.Plan()
	if err != nil {
		return fmt.Errorf("planning failed: %w", err)
	}

	// If no files to copy, exit early with friendly message
	if len(tasks) == 0 {
		if len(config.Include) > 0 {
			// Print friendly warning for include pattern mismatch
			logger.Info("")
			logger.Error("═════════════════════════════════════════════════════════════")
			logger.Error("  WARNING: No files matched the specified pattern(s)")
			logger.Error("═════════════════════════════════════════════════════════════")
			logger.Error("")
			logger.Error("  Pattern(s): %v", config.Include)
			logger.Error("  Source:     %s", config.Source)
			logger.Error("")
			logger.Error("  Possible reasons:")
			logger.Error("    • The file does not exist in the source directory")
			logger.Error("    • The filename or pattern is incorrect")
			logger.Error("    • The file may be in a subdirectory")
			logger.Error("")

			// List some files in the source directory as suggestions
			if files, err := listSourceFiles(config.Source, 5); err == nil && len(files) > 0 {
				logger.Error("  Files found in source directory:")
				for _, file := range files {
					logger.Error("    - %s", file)
				}
				if len(files) == 5 {
					logger.Error("    ... (and more)")
				}
				logger.Error("")
			}
			logger.Error("═════════════════════════════════════════════════════════════")
			logger.Info("")
			return nil
		}
		logger.Info("No files to copy (all files are up-to-date or excluded).")
		return nil
	}

	// Display dry-run information if requested
	if config.DryRun {
		reporter.PrintDryRun(tasks)
		return nil
	}

	// Initialize worker pool
	workerPool := NewWorkerPool(config, resumeStore, reporter, netMonitor, diskMonitor, scaler, logger)

	// Execute file copy operations
	if err := workerPool.Execute(ctx, tasks); err != nil {
		return fmt.Errorf("execution failed: %w", err)
	}

	// Print final report
	reporter.PrintSummary()

	logger.Info("Operation completed successfully")
	return nil
}

// listSourceFiles lists up to maxFiles files in the source directory for suggestion purposes
func listSourceFiles(sourcePath string, maxFiles int) ([]string, error) {
	sourceInfo, err := os.Stat(sourcePath)
	if err != nil {
		return nil, err
	}

	var files []string

	if sourceInfo.IsDir() {
		// List files in directory
		entries, err := os.ReadDir(sourcePath)
		if err != nil {
			return nil, err
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				files = append(files, entry.Name())
				if len(files) >= maxFiles {
					break
				}
			}
		}
	} else {
		// Source is a single file
		files = append(files, filepath.Base(sourcePath))
	}

	return files, nil
}
