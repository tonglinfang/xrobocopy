package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	// Buffer and channel configuration
	progressBufferSize = 512 * 1024 // 512KB per progress update
	taskChannelBuffer  = 100        // Buffer size for task channel
	errorChannelBuffer = 100        // Buffer size for error channel

	// Worker scaling configuration
	workerBatchSize      = 10               // Number of workers to start per batch
	workerBatchDelay     = 5 * time.Second  // Delay between worker batches
	scalingCheckInterval = 10 * time.Second // Interval for adaptive scaling checks
	smallWorkerThreshold = 10               // Threshold for small worker count (no batching)

	// Directory mutex cache configuration
	dirMutexMaxSize = 1000 // Maximum number of directory mutexes to cache
)

// dirMutexEntry holds a mutex and its last access time for LRU cleanup
type dirMutexEntry struct {
	mutex      *sync.Mutex
	lastAccess int
}

// WorkerPool manages parallel file copy operations
type WorkerPool struct {
	config      *Config
	resumeStore *ResumeStore
	reporter    *Reporter
	netMonitor  *NetworkMonitor
	diskMonitor *DiskIOMonitor
	scaler      *AdaptiveScaler
	logger      *Logger

	// Bandwidth limiter
	bandwidthLimiter *BandwidthLimiter

	// File lock manager
	fileLockManager *FileLockManager

	// Buffer pool for efficient memory reuse
	bufferPool *sync.Pool

	// Directory creation synchronization
	dirMutexes        map[string]*dirMutexEntry
	dirMutexLock      sync.Mutex
	dirMutexAccessSeq int

	// Dynamic worker management
	workerCount      int
	workerCountLock  sync.RWMutex
	workerStopChans  []chan struct{}
	workersWg        sync.WaitGroup
	maxUsefulWorkers int
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(config *Config, resumeStore *ResumeStore, reporter *Reporter, netMonitor *NetworkMonitor, diskMonitor *DiskIOMonitor, scaler *AdaptiveScaler, logger *Logger) *WorkerPool {
	wp := &WorkerPool{
		config:            config,
		resumeStore:       resumeStore,
		reporter:          reporter,
		netMonitor:        netMonitor,
		diskMonitor:       diskMonitor,
		scaler:            scaler,
		logger:            logger,
		workerCount:       config.Workers,
		workerStopChans:   make([]chan struct{}, 0),
		dirMutexes:        make(map[string]*dirMutexEntry),
		dirMutexAccessSeq: 0,
	}

	// Initialize file lock manager
	wp.fileLockManager = NewFileLockManager(logger)

	// Initialize buffer pool for efficient memory reuse
	wp.bufferPool = &sync.Pool{
		New: func() interface{} {
			buffer := make([]byte, progressBufferSize)
			return &buffer
		},
	}

	// Initialize bandwidth limiter if needed
	if config.BandwidthLimit > 0 {
		wp.bandwidthLimiter = NewBandwidthLimiter(config.BandwidthLimit)
		logger.Info("Bandwidth limit enabled: %s/s", FormatSize(config.BandwidthLimit))
	}

	return wp
}

// getOrCreateDirMutex safely retrieves or creates a mutex for a directory path
// Uses LRU eviction to prevent unbounded memory growth
func (wp *WorkerPool) getOrCreateDirMutex(dirPath string) *sync.Mutex {
	wp.dirMutexLock.Lock()
	defer wp.dirMutexLock.Unlock()

	// Increment access sequence
	wp.dirMutexAccessSeq++

	entry, exists := wp.dirMutexes[dirPath]
	if exists {
		// Update last access time
		entry.lastAccess = wp.dirMutexAccessSeq
		return entry.mutex
	}

	// Create new mutex entry
	mutex := &sync.Mutex{}
	wp.dirMutexes[dirPath] = &dirMutexEntry{
		mutex:      mutex,
		lastAccess: wp.dirMutexAccessSeq,
	}

	// Perform LRU cleanup if cache is too large
	if len(wp.dirMutexes) > dirMutexMaxSize {
		wp.cleanupOldDirMutexes()
	}

	return mutex
}

// cleanupOldDirMutexes removes least recently used directory mutexes
// Must be called with dirMutexLock held
func (wp *WorkerPool) cleanupOldDirMutexes() {
	toRemove := dirMutexMaxSize / 5

	type entry struct {
		path       string
		lastAccess int
	}
	entries := make([]entry, 0, len(wp.dirMutexes))
	for path, mutexEntry := range wp.dirMutexes {
		entries = append(entries, entry{path: path, lastAccess: mutexEntry.lastAccess})
	}

	if len(entries) <= toRemove {
		return
	}

	// Partial selection sort: move the toRemove oldest entries to the front
	for i := 0; i < toRemove; i++ {
		minIdx := i
		for j := i + 1; j < len(entries); j++ {
			if entries[j].lastAccess < entries[minIdx].lastAccess {
				minIdx = j
			}
		}
		entries[i], entries[minIdx] = entries[minIdx], entries[i]
	}

	for i := 0; i < toRemove; i++ {
		delete(wp.dirMutexes, entries[i].path)
	}
	wp.logger.Debug("Cleaned up %d old directory mutexes", toRemove)
}

// ensureDirExists creates a directory if it doesn't exist, with proper synchronization
func (wp *WorkerPool) ensureDirExists(dirPath string) error {
	// Get or create a mutex for this directory
	dirMutex := wp.getOrCreateDirMutex(dirPath)

	// Lock the directory mutex to prevent concurrent MkdirAll calls
	dirMutex.Lock()
	defer dirMutex.Unlock()

	// Create the directory
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	return nil
}

// Execute executes all file copy tasks
func (wp *WorkerPool) Execute(ctx context.Context, tasks []*FileTask) error {
	if len(tasks) == 0 {
		wp.logger.Info("No files to copy")
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	workerCount := wp.config.Workers
	if wp.config.AdaptiveMode && wp.scaler != nil {
		if target := wp.scaler.GetTargetWorkers(); workerCount > target {
			workerCount = target
		}
	}
	if workerCount > len(tasks) {
		workerCount = len(tasks)
	}
	wp.workerCountLock.Lock()
	wp.workerCount = workerCount
	wp.maxUsefulWorkers = len(tasks)
	wp.workerCountLock.Unlock()
	if wp.scaler != nil {
		wp.scaler.SetCurrentWorkers(workerCount)
	}

	if wp.config.AdaptiveMode {
		wp.logger.Info("Starting copy with adaptive mode (initial: %d workers)", wp.config.Workers)
	} else {
		wp.logger.Info("Starting copy with %d fixed workers", wp.config.Workers)
	}

	wp.reporter.Start(tasks)
	wp.reporter.SetWorkerCount(workerCount)

	// Create task channel (buffered to avoid blocking)
	taskChan := make(chan *FileTask, taskChannelBuffer)

	// Create error channel
	errChan := make(chan error, errorChannelBuffer)

	// Track if task channel is closed to prevent double-close panic
	taskChanClosed := false
	var taskChanMutex sync.Mutex

	// Start task feeder goroutine with panic recovery
	go func() {
		defer func() {
			if r := recover(); r != nil {
				wp.logger.Error("Task feeder panic recovered: %v", r)
			}
			taskChanMutex.Lock()
			if !taskChanClosed {
				close(taskChan)
				taskChanClosed = true
			}
			taskChanMutex.Unlock()
		}()

		for _, task := range tasks {
			select {
			case taskChan <- task:
			case <-ctx.Done():
				return
			}
		}
	}()

	// Start initial workers with gradual warm-up to avoid connection burst
	wp.startWorkersGradually(ctx, workerCount, taskChan, errChan)

	// If adaptive mode is enabled, start the scaling monitor
	scalingDone := make(chan struct{})
	if wp.config.AdaptiveMode && wp.scaler != nil {
		go wp.monitorAndScale(ctx, taskChan, errChan, scalingDone)
	}

	// Wait for all workers to complete or context cancellation
	done := make(chan struct{})
	go func() {
		wp.workersWg.Wait()
		close(done)
	}()

	var executionErr error
	select {
	case <-done:
		// Workers completed normally
	case <-ctx.Done():
		// Context cancelled, signal workers to stop
		wp.logger.Info("Copy operation cancelled")
		executionErr = ctx.Err()
	}

	// Stop scaling monitor first to prevent it from starting new workers
	if wp.config.AdaptiveMode {
		close(scalingDone)
	}

	// Now wait for all workers (including any late-started ones) to finish
	wp.workersWg.Wait()

	// Ensure task channel is closed
	taskChanMutex.Lock()
	if !taskChanClosed {
		close(taskChan)
		taskChanClosed = true
	}
	taskChanMutex.Unlock()

	close(errChan)

	// Collect errors
	var errors []error
	for err := range errChan {
		if err != nil {
			errors = append(errors, err)
		}
	}

	// Release all file locks
	wp.fileLockManager.UnlockAll()

	wp.reporter.Complete()

	// Return detailed error information
	if len(errors) > 0 {
		// Return first error with count for context
		if len(errors) == 1 {
			return fmt.Errorf("copy failed: %w", errors[0])
		}
		// For multiple errors, return the first error with total count
		return fmt.Errorf("encountered %d errors during copy, first error: %w", len(errors), errors[0])
	}
	if executionErr != nil {
		return executionErr
	}

	return nil
}

// startWorkersGradually starts workers in batches to avoid connection burst
func (wp *WorkerPool) startWorkersGradually(ctx context.Context, targetWorkers int, taskChan <-chan *FileTask, errChan chan<- error) {
	if targetWorkers <= 0 {
		return
	}

	// For small number of workers, start all at once
	if targetWorkers <= smallWorkerThreshold {
		for i := 0; i < targetWorkers; i++ {
			wp.startWorker(ctx, i, taskChan, errChan)
		}
		wp.logger.Info("Started %d workers", targetWorkers)
		return
	}

	// For larger deployments, use gradual warm-up
	wp.logger.Info("Starting %d workers in batches of %d (warm-up mode)", targetWorkers, workerBatchSize)

	for started := 0; started < targetWorkers; started += workerBatchSize {
		if ctx.Err() != nil {
			return
		}

		end := started + workerBatchSize
		if end > targetWorkers {
			end = targetWorkers
		}

		// Start this batch
		for i := started; i < end; i++ {
			wp.startWorker(ctx, i, taskChan, errChan)
		}

		currentBatch := end - started
		wp.logger.Debug("Started batch of %d workers (%d/%d total)", currentBatch, end, targetWorkers)

		// Wait before starting next batch (except for the last batch)
		if end < targetWorkers {
			timer := time.NewTimer(workerBatchDelay)
			select {
			case <-timer.C:
			case <-ctx.Done():
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				return
			}
		}
	}

	wp.logger.Info("All %d workers started (warm-up complete)", targetWorkers)
}

// startWorker starts a new worker
func (wp *WorkerPool) startWorker(ctx context.Context, workerID int, taskChan <-chan *FileTask, errChan chan<- error) {
	stopCh := make(chan struct{})

	wp.workerCountLock.Lock()
	wp.workerStopChans = append(wp.workerStopChans, stopCh)
	wp.workerCountLock.Unlock()

	wp.workersWg.Add(1)
	go func() {
		defer wp.workersWg.Done()
		wp.worker(ctx, workerID, taskChan, errChan, stopCh)
	}()
}

// monitorAndScale monitors system performance and adjusts worker count
func (wp *WorkerPool) monitorAndScale(ctx context.Context, taskChan <-chan *FileTask, errChan chan<- error, done <-chan struct{}) {
	// Add panic recovery for monitoring goroutine
	defer func() {
		if r := recover(); r != nil {
			wp.logger.Error("Monitor and scale panic recovered: %v", r)
		}
	}()

	ticker := time.NewTicker(scalingCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			targetWorkers := wp.scaler.GetTargetWorkers()

			wp.workerCountLock.Lock()
			currentWorkers := wp.workerCount
			if targetWorkers > wp.maxUsefulWorkers {
				targetWorkers = wp.maxUsefulWorkers
			}
			wp.workerCountLock.Unlock()

			if targetWorkers > currentWorkers {
				// Scale up - add new workers
				toAdd := targetWorkers - currentWorkers
				wp.logger.Info("Scaling up: adding %d workers (%d -> %d)", toAdd, currentWorkers, targetWorkers)

				for i := 0; i < toAdd; i++ {
					newWorkerID := currentWorkers + i
					wp.startWorker(ctx, newWorkerID, taskChan, errChan)
				}

				wp.workerCountLock.Lock()
				wp.workerCount = targetWorkers
				wp.workerCountLock.Unlock()

				wp.scaler.SetCurrentWorkers(targetWorkers)
				wp.reporter.SetWorkerCount(targetWorkers)

			} else if targetWorkers < currentWorkers {
				// Scale down - signal workers to stop (they will stop after finishing current task)
				toRemove := currentWorkers - targetWorkers
				wp.logger.Info("Scaling down: removing %d workers (%d -> %d)", toRemove, currentWorkers, targetWorkers)

				wp.workerCountLock.Lock()
				// Close channels safely from the end of the slice
				chansToClose := make([]chan struct{}, 0, toRemove)
				if toRemove < len(wp.workerStopChans) {
					chansToClose = wp.workerStopChans[len(wp.workerStopChans)-toRemove:]
					wp.workerStopChans = wp.workerStopChans[:len(wp.workerStopChans)-toRemove]
				} else {
					chansToClose = wp.workerStopChans
					wp.workerStopChans = make([]chan struct{}, 0)
				}
				wp.workerCount = targetWorkers
				wp.workerCountLock.Unlock()

				// Close channels outside the lock to avoid holding lock during channel operations
				// Use safe channel close to prevent panic
				for _, ch := range chansToClose {
					wp.safeCloseStopChan(ch)
				}

				wp.scaler.SetCurrentWorkers(targetWorkers)
				wp.reporter.SetWorkerCount(targetWorkers)
			}

		case <-done:
			return
		case <-ctx.Done():
			return
		}
	}
}

// safeCloseStopChan safely closes a stop channel without panicking
func (wp *WorkerPool) safeCloseStopChan(ch chan struct{}) {
	defer func() {
		if r := recover(); r != nil {
			wp.logger.Debug("Recovered from panic while closing stop channel: %v", r)
		}
	}()
	close(ch)
}

// worker processes file tasks
func (wp *WorkerPool) worker(ctx context.Context, workerID int, taskChan <-chan *FileTask, errChan chan<- error, stopCh <-chan struct{}) {
	// Add panic recovery to prevent worker crashes from affecting other workers
	defer func() {
		if r := recover(); r != nil {
			wp.logger.Error("Worker %d panic recovered: %v", workerID, r)
			// Try to send error to error channel if possible
			select {
			case errChan <- fmt.Errorf("worker %d panic: %v", workerID, r):
			default:
				// Error channel full, log only
			}
		}
	}()

	wp.logger.Debug("Worker %d started", workerID)

	for {
		select {
		case task, ok := <-taskChan:
			if !ok {
				// Task channel closed, exit
				wp.logger.Debug("Worker %d finished (no more tasks)", workerID)
				return
			}

			wp.logger.Debug("Worker %d processing: %s", workerID, task.RelativePath)
			wp.reporter.FileStart(task, workerID)

			if err := wp.copyFile(task); err != nil {
				wp.logger.Error("Worker %d failed to copy %s: %v", workerID, task.RelativePath, err)
				wp.reporter.FileFailed(task, err)
				// Try to send error, but don't block if channel is full
				select {
				case errChan <- err:
				default:
					wp.logger.Error("Error channel full, dropping error for %s", task.RelativePath)
				}
			} else {
				wp.logger.Debug("Worker %d completed: %s", workerID, task.RelativePath)
				wp.reporter.FileComplete(task)
			}

		case <-stopCh:
			// Graceful shutdown requested
			wp.logger.Debug("Worker %d stopping (scale down)", workerID)
			return

		case <-ctx.Done():
			// Context cancelled
			wp.logger.Debug("Worker %d stopping (context cancelled)", workerID)
			return
		}
	}
}

// copyFile copies a single file with chunking and retry logic
func (wp *WorkerPool) copyFile(task *FileTask) error {
	// Acquire file lock to prevent concurrent writes
	if err := wp.fileLockManager.Lock(task.DestPath); err != nil {
		return fmt.Errorf("failed to acquire file lock: %w", err)
	}
	defer wp.fileLockManager.Unlock(task.DestPath)

	// Ensure destination directory exists (with proper synchronization)
	destDir := filepath.Dir(task.DestPath)
	if err := wp.ensureDirExists(destDir); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	// Open source file
	srcFile, err := os.Open(task.SourcePath)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	// Track if files are closed to avoid double-close in defer
	var srcClosed, destClosed bool
	defer func() {
		if !srcClosed && srcFile != nil {
			srcFile.Close()
		}
	}()

	// Open or create destination file
	destFile, err := os.OpenFile(task.DestPath, os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open destination file: %w", err)
	}
	defer func() {
		if !destClosed && destFile != nil {
			destFile.Close()
		}
	}()

	// Set file size
	if err := destFile.Truncate(task.Size); err != nil {
		return fmt.Errorf("failed to set file size: %w", err)
	}

	// Copy each chunk
	for _, chunk := range task.Chunks {
		if err := wp.copyChunkWithRetry(task, srcFile, destFile, chunk); err != nil {
			return fmt.Errorf("failed to copy chunk %d: %w", chunk.Index, err)
		}

		// Update resume store - critical operation, fail if it fails
		if err := wp.resumeStore.UpdateChunkCompletion(task.RelativePath, chunk.Index); err != nil {
			return fmt.Errorf("failed to update resume state for chunk %d: %w", chunk.Index, err)
		}

		wp.reporter.ChunkComplete(task, chunk)
	}

	// Sync to ensure data is written to disk
	wp.reporter.UpdateFileStage(task, stageSyncing)
	if err := destFile.Sync(); err != nil {
		return fmt.Errorf("failed to sync file: %w", err)
	}

	// Close files before verification to ensure all data is flushed
	if err := srcFile.Close(); err != nil {
		wp.logger.Error("Failed to close source file %s: %v", task.SourcePath, err)
	}
	srcClosed = true

	if err := destFile.Close(); err != nil {
		return fmt.Errorf("failed to close destination file: %w", err)
	}
	destClosed = true

	// Verify file if needed
	if wp.config.Verify != VerifyNone {
		wp.reporter.UpdateFileStage(task, stageVerifying)
		if err := wp.verifyFile(task); err != nil {
			return fmt.Errorf("verification failed: %w", err)
		}
	}

	// Copy file metadata (modification time, permissions)
	wp.reporter.UpdateFileStage(task, stageMetadata)
	if err := wp.copyMetadata(task); err != nil {
		wp.logger.Error("Failed to copy metadata for %s: %v", task.RelativePath, err)
		// Don't fail the entire copy for metadata errors
	}

	return nil
}

// copyChunkWithRetry copies a chunk with retry logic
func (wp *WorkerPool) copyChunkWithRetry(task *FileTask, srcFile, destFile *os.File, chunk ChunkTask) error {
	var lastErr error
	retryInterval := wp.config.RetryInterval

	for attempt := 0; attempt <= wp.config.Retry; attempt++ {
		if attempt > 0 {
			wp.logger.Debug("Retrying chunk %d of %s (attempt %d/%d)",
				chunk.Index, task.RelativePath, attempt, wp.config.Retry)
			time.Sleep(retryInterval)

			// Exponential backoff
			retryInterval *= 2
			if retryInterval > wp.config.RetryBackoffMax {
				retryInterval = wp.config.RetryBackoffMax
			}
		}

		err := wp.copyChunk(srcFile, destFile, chunk)
		if err == nil {
			return nil
		}

		lastErr = err
		wp.logger.Error("Chunk %d copy failed (attempt %d): %v", chunk.Index, attempt+1, err)
	}

	return fmt.Errorf("chunk copy failed after %d attempts: %w", wp.config.Retry+1, lastErr)
}

// timedRead performs a read operation with disk I/O tracking
func (wp *WorkerPool) timedRead(srcFile *os.File, buf []byte, offset int64) (int, error) {
	if wp.diskMonitor != nil {
		wp.diskMonitor.OperationStart()
		defer wp.diskMonitor.OperationEnd()
	}

	start := time.Now()
	n, err := srcFile.ReadAt(buf, offset)
	duration := time.Since(start)

	if wp.diskMonitor != nil {
		wp.diskMonitor.RecordRead(int64(n), duration)
	}
	return n, err
}

// timedWrite performs a write operation with disk I/O tracking
func (wp *WorkerPool) timedWrite(destFile *os.File, buf []byte, offset int64) (int, error) {
	if wp.diskMonitor != nil {
		wp.diskMonitor.OperationStart()
		defer wp.diskMonitor.OperationEnd()
	}

	start := time.Now()
	n, err := destFile.WriteAt(buf, offset)
	duration := time.Since(start)

	if wp.diskMonitor != nil {
		wp.diskMonitor.RecordWrite(int64(n), duration)
	}
	return n, err
}

// copyChunk copies a single chunk
func (wp *WorkerPool) copyChunk(srcFile, destFile *os.File, chunk ChunkTask) error {
	if chunk.Size == 0 {
		return nil
	}

	// Get buffer from pool
	bufferPtr := wp.bufferPool.Get().(*[]byte)
	defer wp.bufferPool.Put(bufferPtr)
	buffer := *bufferPtr

	bufferSize := chunk.Size
	if bufferSize > progressBufferSize {
		bufferSize = progressBufferSize
	}
	bytesRemaining := chunk.Size
	offset := chunk.Offset
	var reportedBytes int64
	success := false
	defer func() {
		if !success && reportedBytes > 0 {
			wp.reporter.AddProcessedBytes(-reportedBytes)
		}
	}()

	for bytesRemaining > 0 {
		currentSize := bufferSize
		if bytesRemaining < currentSize {
			currentSize = bytesRemaining
		}

		buf := buffer[:int(currentSize)]

		// Read operation with disk I/O tracking
		n, err := wp.timedRead(srcFile, buf, offset)
		if err != nil && err != io.EOF {
			return fmt.Errorf("failed to read chunk: %w", err)
		}
		if int64(n) != currentSize {
			return fmt.Errorf("read size mismatch: expected %d, got %d", currentSize, n)
		}

		if wp.bandwidthLimiter != nil {
			wp.bandwidthLimiter.Wait(int64(n))
		}

		// Write operation with disk I/O tracking
		written, err := wp.timedWrite(destFile, buf[:n], offset)
		if err != nil {
			return fmt.Errorf("failed to write chunk: %w", err)
		}
		if written != n {
			return fmt.Errorf("write size mismatch: expected %d, got %d", n, written)
		}

		wp.reporter.AddProcessedBytes(int64(n))
		reportedBytes += int64(n)

		bytesRemaining -= int64(n)
		offset += int64(n)
	}

	success = true
	return nil
}

// verifyFile verifies the integrity of copied file
func (wp *WorkerPool) verifyFile(task *FileTask) error {
	if wp.config.Verify == VerifySize {
		// Size verification only
		srcInfo, err := os.Stat(task.SourcePath)
		if err != nil {
			return fmt.Errorf("failed to stat source: %w", err)
		}
		destInfo, err := os.Stat(task.DestPath)
		if err != nil {
			return fmt.Errorf("failed to stat destination: %w", err)
		}

		if srcInfo.Size() != destInfo.Size() {
			return fmt.Errorf("size mismatch: source=%d, dest=%d", srcInfo.Size(), destInfo.Size())
		}

		wp.logger.Debug("Size verification passed for %s", task.RelativePath)
		return nil
	}

	if wp.config.Verify == VerifyHash {
		// Hash verification (SHA256)
		// Open source file for reading
		srcFile, err := os.Open(task.SourcePath)
		if err != nil {
			return fmt.Errorf("failed to open source for verification: %w", err)
		}
		defer srcFile.Close()

		// Open destination file for reading
		destFile, err := os.Open(task.DestPath)
		if err != nil {
			return fmt.Errorf("failed to open destination for verification: %w", err)
		}
		defer destFile.Close()

		// Calculate source hash (with progress reporting)
		srcHash, err := calculateFileHash(srcFile, wp.reporter)
		if err != nil {
			return fmt.Errorf("failed to calculate source hash: %w", err)
		}

		// Calculate destination hash (with progress reporting)
		destHash, err := calculateFileHash(destFile, wp.reporter)
		if err != nil {
			return fmt.Errorf("failed to calculate destination hash: %w", err)
		}

		if srcHash != destHash {
			return fmt.Errorf("hash mismatch: source=%s, dest=%s", srcHash, destHash)
		}

		wp.logger.Debug("Hash verification passed for %s", task.RelativePath)
		return nil
	}

	return nil
}

// calculateFileHash calculates SHA256 hash of a file with progress reporting
func calculateFileHash(file *os.File, reporter *Reporter) (string, error) {
	// Seek to beginning
	if _, err := file.Seek(0, 0); err != nil {
		return "", err
	}

	hasher := sha256.New()

	// Use a buffer for reading and progress reporting
	buffer := make([]byte, progressBufferSize)
	for {
		n, err := file.Read(buffer)
		if n > 0 {
			hasher.Write(buffer[:n])
			// Report progress to show verification percentage
			if reporter != nil {
				reporter.AddVerifyProgress(int64(n))
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// copyMetadata copies file metadata (timestamps, permissions)
func (wp *WorkerPool) copyMetadata(task *FileTask) error {
	// Get source file info
	srcInfo, err := os.Stat(task.SourcePath)
	if err != nil {
		return fmt.Errorf("failed to stat source: %w", err)
	}

	// Set modification time
	modTime := srcInfo.ModTime()
	if err := os.Chtimes(task.DestPath, modTime, modTime); err != nil {
		return fmt.Errorf("failed to set modification time: %w", err)
	}

	// Set permissions
	if err := os.Chmod(task.DestPath, srcInfo.Mode()); err != nil {
		return fmt.Errorf("failed to set permissions: %w", err)
	}

	return nil
}

// BandwidthLimiter limits the bandwidth usage
type BandwidthLimiter struct {
	bytesPerSecond int64
	lastUpdate     time.Time
	bytesThisSec   int64
	mu             sync.Mutex
}

// NewBandwidthLimiter creates a new bandwidth limiter
func NewBandwidthLimiter(bytesPerSecond int64) *BandwidthLimiter {
	return &BandwidthLimiter{
		bytesPerSecond: bytesPerSecond,
		lastUpdate:     time.Now(),
	}
}

// Wait waits if necessary to respect bandwidth limit
func (bl *BandwidthLimiter) Wait(bytes int64) {
	bl.mu.Lock()
	defer bl.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(bl.lastUpdate)

	// Reset counter every second
	if elapsed >= time.Second {
		bl.bytesThisSec = 0
		bl.lastUpdate = now
	}

	bl.bytesThisSec += bytes

	// If exceeded limit, sleep
	if bl.bytesThisSec > bl.bytesPerSecond {
		sleepDuration := time.Second - elapsed
		if sleepDuration > 0 {
			time.Sleep(sleepDuration)
		}
		bl.bytesThisSec = 0
		bl.lastUpdate = time.Now()
	}
}
