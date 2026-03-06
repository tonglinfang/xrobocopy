package core

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"golang.org/x/term"
)

// Reporter tracks and reports progress of file copy operations
type Reporter struct {
	config *Config
	logger *Logger
	theme  *ColorTheme // Color theme for output

	// Statistics
	totalFiles           int
	totalSize            int64
	totalChunks          int
	processedSize        int64
	initialProcessedSize int64 // Track initial processed size for accurate speed calculation
	completedFiles       int
	failedFiles          int
	skippedFiles         int
	completedChunks      int
	lastProgressLineLen  int
	smoothedSpeed        float64

	// Timing
	startTime time.Time
	endTime   time.Time

	// Current operations (support multiple workers)
	activeFiles map[string]*ActiveFileInfo

	// Failed files tracking
	failedFilesList []string

	// Progress update control
	stopProgress chan bool
	progressDone chan struct{}

	// Worker count tracking (for adaptive mode)
	currentWorkers int
	isAdaptiveMode bool

	// Progress tracking to reduce log spam
	lastReportedProgress float64
	lastReportedStage    string

	// Verification progress tracking
	verifyingCount      int   // Current number of files in verification stage
	verifiedCount       int   // Total verified files count
	finalizingCount     int   // Current number of files in metadata finalization stage
	finalizedCount      int   // Total finalized files count
	verifyProcessedSize int64 // Bytes verified so far (for progress display)
	verifyTotalSize     int64 // Total bytes to verify (for progress display)

	// Cached TTY detection (constant for process lifetime)
	isTTY bool

	mu sync.Mutex
}

// ActiveFileInfo tracks information about a file being copied
type ActiveFileInfo struct {
	RelativePath string
	Size         int64
	StartTime    time.Time
	WorkerID     int
	Stage        string
}

const (
	stageCopying   = "copying"
	stageSyncing   = "syncing"
	stageVerifying = "verifying"
	stageMetadata  = "metadata"
)

// NewReporter creates a new reporter
func NewReporter(config *Config, logger *Logger) *Reporter {
	return &Reporter{
		config:       config,
		logger:       logger,
		theme:        DefaultTheme,
		activeFiles:  make(map[string]*ActiveFileInfo),
		stopProgress: make(chan bool),
		progressDone: make(chan struct{}),
		isTTY:        term.IsTerminal(int(os.Stdout.Fd())),
	}
}

// Start initializes the reporter with task information
func (r *Reporter) Start(tasks []*FileTask) {
	r.mu.Lock()
	r.totalFiles = len(tasks)
	r.totalSize = GetTotalSize(tasks)
	r.processedSize = r.calculateInitialProcessedSize(tasks)
	r.initialProcessedSize = r.processedSize // Save initial processed size for speed calculation
	r.totalChunks = GetTotalChunks(tasks)
	r.startTime = time.Now()
	r.currentWorkers = r.config.Workers
	r.isAdaptiveMode = r.config.AdaptiveMode
	r.mu.Unlock()

	// Show initial info before starting progress bar
	r.logger.Info("=== Copy Operation Started ===")
	r.logger.Info("Total files: %d", r.totalFiles)
	r.logger.Info("Total size: %s", FormatSize(r.totalSize))
	r.logger.Info("Total chunks: %d", r.totalChunks)

	// Enable progress bar mode in logger to suppress console logs
	if r.config.Progress == ProgressBar {
		r.logger.SetProgressBarMode(true)
		// Output initial progress bar immediately to establish baseline for \r updates
		r.printProgressBar()
		go r.progressUpdater()
	}
}

// FileStart marks the start of a file copy operation
func (r *Reporter) FileStart(task *FileTask, workerID int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.activeFiles[task.RelativePath] = &ActiveFileInfo{
		RelativePath: task.RelativePath,
		Size:         task.Size,
		StartTime:    time.Now(),
		WorkerID:     workerID,
		Stage:        stageCopying,
	}

	// Only log file start in debug mode to reduce log spam
	if r.config.LogLevel == LogLevelDebug {
		r.logger.Debug("Worker %s started: %s (%s)", r.theme.Count.Sprint(workerID), r.theme.Path.Sprint(task.RelativePath), r.theme.Size.Sprint(FormatSize(task.Size)))
	}
}

// FileComplete marks successful completion of a file copy
func (r *Reporter) FileComplete(task *FileTask) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Before removing, update stage counters if file is in a finishing stage
	if info, ok := r.activeFiles[task.RelativePath]; ok {
		if info.Stage == stageVerifying {
			r.verifyingCount--
			r.verifiedCount++
		} else if info.Stage == stageMetadata {
			r.finalizingCount--
			r.finalizedCount++
		}
	}

	// Remove from active files
	delete(r.activeFiles, task.RelativePath)

	r.completedFiles++

	if r.config.Progress == ProgressSummary {
		r.printProgress()
	}
}

// FileFailed marks a file copy failure
func (r *Reporter) FileFailed(task *FileTask, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Before removing, update stage counters if file is in a finishing stage
	if info, ok := r.activeFiles[task.RelativePath]; ok {
		if info.Stage == stageVerifying {
			r.verifyingCount--
			// Don't increment verifiedCount for failed files
		} else if info.Stage == stageMetadata {
			r.finalizingCount--
			// Don't increment finalizedCount for failed files
		}
	}

	// Remove from active files
	delete(r.activeFiles, task.RelativePath)

	r.failedFiles++
	r.failedFilesList = append(r.failedFilesList, fmt.Sprintf("%s: %v", task.RelativePath, err))

	// In progress bar mode, errors are logged to file only (console is suppressed by logger)
	if r.config.Progress != ProgressQuiet {
		r.logger.Error("%s: %s - %v", r.theme.StatusFail.Sprint("Failed"), r.theme.Path.Sprint(task.RelativePath), err)
	}
}

// FileSkipped marks a file as skipped
func (r *Reporter) FileSkipped(task *FileTask) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.skippedFiles++

	if r.config.LogLevel == LogLevelDebug {
		r.logger.Debug("%s: %s", r.theme.StatusSkip.Sprint("Skipped"), r.theme.Path.Sprint(task.RelativePath))
	}
}

// ChunkComplete marks completion of a chunk
func (r *Reporter) ChunkComplete(task *FileTask, chunk ChunkTask) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.completedChunks++
}

// AddProcessedBytes increments processed size for fine-grained progress updates
func (r *Reporter) AddProcessedBytes(bytes int64) {
	if bytes == 0 {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.processedSize += bytes
	if r.processedSize < 0 {
		r.processedSize = 0
	} else if r.processedSize > r.totalSize {
		r.processedSize = r.totalSize
	}

	// Progress bar updates are handled by progressUpdater() goroutine
	// which updates every 500ms to avoid excessive output at the start
}

// UpdateFileStage sets the current processing stage for an active file
func (r *Reporter) UpdateFileStage(task *FileTask, stage string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if info, ok := r.activeFiles[task.RelativePath]; ok {
		oldStage := info.Stage

		// Update stage-specific counters when transitioning between stages
		// Decrement old stage counter
		if oldStage == stageVerifying {
			r.verifyingCount--
			r.verifiedCount++
		} else if oldStage == stageMetadata {
			r.finalizingCount--
			r.finalizedCount++
		}

		// Increment new stage counter
		if stage == stageVerifying {
			r.verifyingCount++
			// When entering verify stage, add file size to total bytes to verify
			r.verifyTotalSize += task.Size
		} else if stage == stageMetadata {
			r.finalizingCount++
		}

		info.Stage = stage
	}
}

// AddVerifyProgress updates verification progress by bytes
func (r *Reporter) AddVerifyProgress(bytes int64) {
	if bytes == 0 {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.verifyProcessedSize += bytes
	// Ensure we don't exceed total
	if r.verifyProcessedSize > r.verifyTotalSize {
		r.verifyProcessedSize = r.verifyTotalSize
	}
}

// SetWorkerCount updates the current worker count (used in adaptive mode)
func (r *Reporter) SetWorkerCount(count int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.currentWorkers = count
}

// Complete marks the end of copy operation
func (r *Reporter) Complete() {
	r.mu.Lock()
	r.endTime = time.Now()
	r.mu.Unlock()

	// Stop progress updater and disable progress bar mode
	if r.config.Progress == ProgressBar {
		r.stopProgress <- true
		<-r.progressDone                   // Wait for final update to complete
		fmt.Println()                      // New line after progress bar
		r.logger.SetProgressBarMode(false) // Re-enable console logging for summary
	}
}

// PrintSummary prints the final summary report
func (r *Reporter) PrintSummary() {
	r.mu.Lock()
	defer r.mu.Unlock()

	duration := r.endTime.Sub(r.startTime)
	// Only count newly transferred bytes for average speed calculation
	actualTransferred := r.processedSize - r.initialProcessedSize
	if actualTransferred < 0 {
		actualTransferred = 0
	}
	avgSpeed := float64(actualTransferred) / duration.Seconds()

	r.logger.Info("\n%s", r.theme.Header.Sprint("=== Copy Operation Summary ==="))
	r.logger.Info("Duration: %s", r.theme.Highlight.Sprint(formatDuration(duration)))
	r.logger.Info("Total files: %s", r.theme.Count.Sprint(r.totalFiles))
	r.logger.Info("Completed: %s", r.theme.StatusOK.Sprint(r.completedFiles))
	r.logger.Info("Failed: %s", r.theme.StatusFail.Sprint(r.failedFiles))
	r.logger.Info("Skipped: %s", r.theme.StatusSkip.Sprint(r.skippedFiles))
	r.logger.Info("Total size: %s", r.theme.Size.Sprint(FormatSize(r.totalSize)))
	r.logger.Info("Processed: %s", r.theme.Size.Sprint(FormatSize(r.processedSize)))
	r.logger.Info("Average speed: %s/s", r.theme.Speed.Sprint(FormatSize(int64(avgSpeed))))

	if len(r.failedFilesList) > 0 {
		r.logger.Info("\n%s", r.theme.StatusFail.Sprint("=== Failed Files ==="))
		for _, failed := range r.failedFilesList {
			r.logger.Info("  - %s", r.theme.Path.Sprint(failed))
		}
	}
}

// PrintDryRun prints dry-run information
func (r *Reporter) PrintDryRun(tasks []*FileTask) {
	r.logger.Info("\n%s", r.theme.Header.Sprint("=== Dry Run - Files to be copied ==="))
	r.logger.Info("%s", FormatTaskSummary(tasks))

	if r.config.LogLevel == LogLevelDebug {
		r.logger.Info("\n%s", r.theme.Header.Sprint("=== File List ==="))
		for i, task := range tasks {
			resumeTag := ""
			if task.IsResume {
				resumeTag = r.theme.StatusPending.Sprint(" [RESUME]")
			}
			r.logger.Info("%4d. %s (%s)%s", i+1, r.theme.Path.Sprint(task.RelativePath), r.theme.Size.Sprint(FormatSize(task.Size)), resumeTag)
		}
	}
}

// printProgress prints current progress (only when progress changes significantly)
func (r *Reporter) printProgress() {
	if r.config.Progress == ProgressQuiet {
		return
	}

	if r.totalFiles == 0 {
		return
	}

	progress := float64(r.completedFiles) / float64(r.totalFiles) * 100

	// Only print if progress increased by at least 1% or if completed
	progressDiff := progress - r.lastReportedProgress
	if progressDiff >= 1.0 || r.completedFiles == r.totalFiles {
		r.logger.Info("Progress: %.1f%% (%d/%d files)", progress, r.completedFiles, r.totalFiles)
		r.lastReportedProgress = progress
	}
}

// progressUpdater updates progress bar in real-time
func (r *Reporter) progressUpdater() {
	ticker := time.NewTicker(500 * time.Millisecond) // Update every 500ms
	defer ticker.Stop()

	// Track if we've reached completion to reduce update frequency
	reachedCompletion := false
	completionUpdateCounter := 0

	defer close(r.progressDone)

	for {
		select {
		case <-ticker.C:
			// Check if we've reached 100%
			r.mu.Lock()
			isComplete := r.totalSize > 0 && float64(r.processedSize)/float64(r.totalSize)*100 >= 99.9
			r.mu.Unlock()

			if isComplete {
				if !reachedCompletion {
					// First time reaching 100%, always update
					r.printProgressBar()
					reachedCompletion = true
					completionUpdateCounter = 0
				} else {
					// Already at 100%, reduce update frequency dramatically
					// Only update every 10th tick (5 seconds) to show finishing stages
					completionUpdateCounter++
					if completionUpdateCounter >= 10 {
						r.printProgressBar()
						completionUpdateCounter = 0
					}
				}
			} else {
				// Normal progress updates
				r.printProgressBar()
				reachedCompletion = false
			}
		case <-r.stopProgress:
			r.printProgressBar() // Final update
			return
		}
	}
}

// printProgressBar prints an enhanced progress bar with detailed information
func (r *Reporter) printProgressBar() {
	if r.config.Progress != ProgressBar {
		return
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.printProgressBarLocked()
}

func (r *Reporter) printProgressBarLocked() {
	// Calculate progress percentage based on size (more accurate than file count)
	sizeProgress := 0.0
	if r.totalSize > 0 {
		sizeProgress = float64(r.processedSize) / float64(r.totalSize) * 100
	}

	// Use compact progress bar (20 chars) to ensure single-line display
	// This guarantees the entire progress line fits in 100 chars
	barWidth := 20
	filledWidth := int(sizeProgress / 100 * float64(barWidth))
	if filledWidth > barWidth {
		filledWidth = barWidth
	}
	// Create colored progress bar
	filled := strings.Repeat("█", filledWidth)
	empty := strings.Repeat("░", barWidth-filledWidth)
	bar := r.theme.ColoredProgressBar(filled, empty)

	// capture current stage counts for UX hints
	stageCounts := make(map[string]int)
	for _, info := range r.activeFiles {
		stageCounts[info.Stage]++
	}
	stageStatus := r.formatStageStatus(stageCounts, sizeProgress)

	// Only update if stage status changed or progress changed significantly
	// This reduces log spam when output is redirected (where \r doesn't work)
	// In non-TTY mode, require larger progress change (10% instead of 1%)
	progressThreshold := 1.0
	if !r.isTTY {
		progressThreshold = 10.0 // Require 10% change in non-TTY mode to reduce output lines
	}
	progressChanged := sizeProgress-r.lastReportedProgress >= progressThreshold
	stageChanged := stageStatus != r.lastReportedStage

	// In non-TTY mode (redirected output), only update when something significant changed
	// In TTY mode, always update for smooth progress bar animation
	if !r.isTTY {
		// When progress reaches 100%, stop updating to prevent spam (final update will be done in Complete())
		// Only exception: if this is the first time reaching 100%
		if sizeProgress >= 99.9 && r.lastReportedProgress >= 99.9 {
			return
		}

		// Skip update if nothing significant changed
		if !progressChanged && !stageChanged {
			return
		}
		r.lastReportedProgress = sizeProgress
		r.lastReportedStage = stageStatus
	}

	// Calculate speed and time
	elapsed := time.Since(r.startTime)
	speed := float64(0)
	if elapsed.Seconds() > 0 {
		// Only count newly transferred bytes (exclude initial resumed bytes)
		actualTransferred := r.processedSize - r.initialProcessedSize
		if actualTransferred < 0 {
			actualTransferred = 0
		}
		speed = float64(actualTransferred) / elapsed.Seconds()
	}

	if speed > 0 {
		const alpha = 0.2
		if r.smoothedSpeed == 0 {
			r.smoothedSpeed = speed
		} else {
			r.smoothedSpeed = alpha*speed + (1-alpha)*r.smoothedSpeed
		}
	}

	displaySpeed := r.smoothedSpeed
	if displaySpeed <= 0 {
		displaySpeed = speed
	}

	// Calculate ETA - use compact format
	eta := "calc..."
	if displaySpeed > 0 && r.processedSize > 0 && elapsed > 2*time.Second {
		remainingBytes := r.totalSize - r.processedSize
		if remainingBytes < 0 {
			remainingBytes = 0
		}
		remainingSeconds := float64(remainingBytes) / displaySpeed
		if remainingSeconds >= 0 {
			etaDuration := time.Duration(remainingSeconds * float64(time.Second))
			eta = formatDurationCompact(etaDuration)
		}
	}

	// Build compact progress line (target: <100 chars for 80-column terminals)
	// Format: [████████████████████] 45.94% 36.88/80.29GB 213MB/s W:27 ETA:3m28s
	var progressLine string
	if r.isAdaptiveMode {
		// Adaptive mode with worker count
		progressLine = fmt.Sprintf(
			"[%s] %s %s/%s %s/s W:%s ETA:%s",
			bar,
			r.theme.Progress.Sprintf("%5.1f%%", sizeProgress),
			r.theme.Size.Sprint(FormatSize(r.processedSize)),
			r.theme.Size.Sprint(FormatSize(r.totalSize)),
			r.theme.Speed.Sprint(FormatSize(int64(displaySpeed))),
			r.theme.Count.Sprint(r.currentWorkers),
			r.theme.Speed.Sprint(eta),
		)
	} else {
		// Non-adaptive mode without worker count
		progressLine = fmt.Sprintf(
			"[%s] %s %s/%s %s/s ETA:%s",
			bar,
			r.theme.Progress.Sprintf("%5.1f%%", sizeProgress),
			r.theme.Size.Sprint(FormatSize(r.processedSize)),
			r.theme.Size.Sprint(FormatSize(r.totalSize)),
			r.theme.Speed.Sprint(FormatSize(int64(displaySpeed))),
			r.theme.Speed.Sprint(eta),
		)
	}

	// Add stage status if present (only for finishing stages)
	if stageStatus != "" {
		progressLine += " " + stageStatus
	}

	// Ensure we overwrite any longer previous line to avoid visual artifacts
	currentLen := len(progressLine)
	if r.lastProgressLineLen > currentLen {
		padding := strings.Repeat(" ", r.lastProgressLineLen-currentLen)
		progressLine = progressLine + padding
	}

	// Print single-line progress similar to native Robocopy
	// TTY mode: Use \r to overwrite same line
	// Non-TTY mode: Use \n for each update to avoid garbled output
	if r.isTTY {
		// Use \r to move to beginning of line and overwrite
		fmt.Printf("\r%s", progressLine)
		// Flush stdout to ensure immediate display
		os.Stdout.Sync()
	} else {
		// Non-TTY mode (redirected output): always use newline
		fmt.Printf("%s\n", progressLine)
	}
	r.lastProgressLineLen = currentLen
}

func (r *Reporter) formatStageStatus(stageCounts map[string]int, sizeProgress float64) string {
	// Show detailed progress for finishing stages
	switch {
	case stageCounts[stageVerifying] > 0:
		// For verify stage: show percentage based on bytes verified (more meaningful than file count)
		if r.verifyTotalSize > 0 {
			verifyProgress := float64(r.verifyProcessedSize) / float64(r.verifyTotalSize) * 100
			if verifyProgress > 100 {
				verifyProgress = 100
			}
			return fmt.Sprintf("[verify:%5.1f%%]", verifyProgress)
		}
		// Fallback to file count if no byte info available
		return fmt.Sprintf("[verify:%d/%d]", r.verifiedCount+r.verifyingCount, r.totalFiles)

	case stageCounts[stageMetadata] > 0:
		return fmt.Sprintf("[final:%d/%d]", r.finalizedCount+r.finalizingCount, r.totalFiles)

	case stageCounts[stageSyncing] > 0 && sizeProgress >= 90:
		return fmt.Sprintf("[sync:%d]", stageCounts[stageSyncing])

	default:
		return ""
	}
}

// GetStats returns current statistics
func (r *Reporter) GetStats() map[string]interface{} {
	r.mu.Lock()
	defer r.mu.Unlock()

	elapsed := time.Since(r.startTime)
	// Only count newly transferred bytes for speed calculation
	actualTransferred := r.processedSize - r.initialProcessedSize
	if actualTransferred < 0 {
		actualTransferred = 0
	}
	speed := float64(actualTransferred) / elapsed.Seconds()

	// Get active files list
	activeFilesList := make([]string, 0, len(r.activeFiles))
	for path := range r.activeFiles {
		activeFilesList = append(activeFilesList, path)
	}

	return map[string]interface{}{
		"total_files":      r.totalFiles,
		"completed_files":  r.completedFiles,
		"failed_files":     r.failedFiles,
		"skipped_files":    r.skippedFiles,
		"total_size":       r.totalSize,
		"processed_size":   r.processedSize,
		"total_chunks":     r.totalChunks,
		"completed_chunks": r.completedChunks,
		"elapsed_seconds":  elapsed.Seconds(),
		"speed_bytes_sec":  int64(speed),
		"active_files":     activeFilesList,
	}
}

// durationParts extracts hours, minutes, and seconds from a duration
func durationParts(d time.Duration) (hours, minutes, seconds int) {
	hours = int(d.Hours())
	minutes = int(d.Minutes()) % 60
	seconds = int(d.Seconds()) % 60
	return
}

// formatDuration formats a duration into human-readable string
func formatDuration(d time.Duration) string {
	h, m, s := durationParts(d)
	switch {
	case h > 0:
		return fmt.Sprintf("%dh %dm %ds", h, m, s)
	case m > 0:
		return fmt.Sprintf("%dm %ds", m, s)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

// formatDurationCompact formats a duration into compact string (e.g., "3m28s" or "1h5m")
func formatDurationCompact(d time.Duration) string {
	h, m, s := durationParts(d)
	switch {
	case h > 0:
		return fmt.Sprintf("%dh%dm", h, m)
	case m > 0:
		return fmt.Sprintf("%dm%ds", m, s)
	default:
		return fmt.Sprintf("%ds", s)
	}
}

// calculateInitialProcessedSize preloads already copied bytes (e.g., resumed files)
func (r *Reporter) calculateInitialProcessedSize(tasks []*FileTask) int64 {
	var total int64
	for _, task := range tasks {
		remaining := totalChunkBytes(task.Chunks)
		completed := task.Size - remaining
		if completed < 0 {
			completed = 0
		}
		total += completed
	}

	if total < 0 {
		return 0
	}
	if total > r.totalSize {
		return r.totalSize
	}
	return total
}

func totalChunkBytes(chunks []ChunkTask) int64 {
	var total int64
	for _, chunk := range chunks {
		total += chunk.Size
	}
	return total
}
