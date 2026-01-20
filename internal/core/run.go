package core

import (
	"context"
	"fmt"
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
