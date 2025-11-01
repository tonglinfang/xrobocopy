package main

import (
	"fmt"
	"os"
)

func main() {
	// Parse command line arguments in Robocopy style
	config, err := ParseRobocopyArgs()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger := NewLogger(config.LogLevel)
	logger.Info("Starting %s v%s", AppName, Version)

	// Initialize resume store
	resumeStore, err := NewResumeStore(config.ResumeDB, logger)
	if err != nil {
		logger.Error("Failed to initialize resume store: %v", err)
		os.Exit(1)
	}
	defer resumeStore.Close()

	// Reset resume state if requested
	if config.ResumeReset {
		logger.Info("Resetting resume state...")
		if err := resumeStore.Reset(); err != nil {
			logger.Error("Failed to reset resume store: %v", err)
			os.Exit(1)
		}
		logger.Info("Resume state reset complete")
		return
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
		logger.Error("Planning failed: %v", err)
		os.Exit(1)
	}

	// Display dry-run information if requested
	if config.DryRun {
		reporter.PrintDryRun(tasks)
		return
	}

	// Initialize worker pool
	workerPool := NewWorkerPool(config, resumeStore, reporter, netMonitor, diskMonitor, scaler, logger)

	// Execute file copy operations
	if err := workerPool.Execute(tasks); err != nil {
		logger.Error("Execution failed: %v", err)
		os.Exit(1)
	}

	// Print final report
	reporter.PrintSummary()

	logger.Info("Operation completed successfully")
}
