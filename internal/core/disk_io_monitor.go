package core

import (
	"sync"
	"time"
)

// DiskIOMetrics holds disk I/O performance metrics
type DiskIOMetrics struct {
	ReadThroughput  int64         // Read bytes per second
	WriteThroughput int64         // Write bytes per second
	ReadLatency     time.Duration // Average read latency
	WriteLatency    time.Duration // Average write latency
	IOPSRead        int64         // Read operations per second
	IOPSWrite       int64         // Write operations per second
	QueueDepth      int           // Current I/O queue depth
	LastUpdate      time.Time

	// Counters
	TotalReadBytes  int64
	TotalWriteBytes int64
	TotalReadOps    int64
	TotalWriteOps   int64
}

// DiskIOMonitor monitors disk I/O performance
type DiskIOMonitor struct {
	logger  *Logger
	metrics DiskIOMetrics

	// For tracking operations
	activeOperations int
	lastResetTime    time.Time

	running bool
	stopCh  chan struct{}
	mu      sync.RWMutex
}

// NewDiskIOMonitor creates a new disk I/O monitor
func NewDiskIOMonitor(logger *Logger) *DiskIOMonitor {
	return &DiskIOMonitor{
		logger:        logger,
		lastResetTime: time.Now(),
		stopCh:        make(chan struct{}),
	}
}

// Start starts the disk I/O monitor
func (dm *DiskIOMonitor) Start() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if dm.running {
		return
	}

	dm.running = true
	dm.metrics.LastUpdate = time.Now()
	dm.lastResetTime = time.Now()

	go dm.monitorLoop()

	dm.logger.Debug("Disk I/O monitor started")
}

// Stop stops the disk I/O monitor
func (dm *DiskIOMonitor) Stop() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if !dm.running {
		return
	}

	dm.running = false
	close(dm.stopCh)

	dm.logger.Debug("Disk I/O monitor stopped")
}

// monitorLoop runs the monitoring loop
func (dm *DiskIOMonitor) monitorLoop() {
	// Add panic recovery for monitoring loop
	defer func() {
		if r := recover(); r != nil {
			dm.logger.Error("Disk I/O monitor loop panic recovered: %v", r)
		}
	}()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			dm.calculateMetrics()
		case <-dm.stopCh:
			return
		}
	}
}

// RecordRead records a read operation
func (dm *DiskIOMonitor) RecordRead(bytes int64, duration time.Duration) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dm.metrics.TotalReadBytes += bytes
	dm.metrics.TotalReadOps++

	// Update read latency (exponential moving average)
	if dm.metrics.ReadLatency == 0 {
		dm.metrics.ReadLatency = duration
	} else {
		dm.metrics.ReadLatency = (dm.metrics.ReadLatency*9 + duration) / 10
	}
}

// RecordWrite records a write operation
func (dm *DiskIOMonitor) RecordWrite(bytes int64, duration time.Duration) {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dm.metrics.TotalWriteBytes += bytes
	dm.metrics.TotalWriteOps++

	// Update write latency (exponential moving average)
	if dm.metrics.WriteLatency == 0 {
		dm.metrics.WriteLatency = duration
	} else {
		dm.metrics.WriteLatency = (dm.metrics.WriteLatency*9 + duration) / 10
	}
}

// OperationStart records the start of an I/O operation
func (dm *DiskIOMonitor) OperationStart() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	dm.activeOperations++
	dm.metrics.QueueDepth = dm.activeOperations
}

// OperationEnd records the end of an I/O operation
func (dm *DiskIOMonitor) OperationEnd() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if dm.activeOperations > 0 {
		dm.activeOperations--
	}
	dm.metrics.QueueDepth = dm.activeOperations
}

// calculateMetrics calculates throughput and IOPS metrics
func (dm *DiskIOMonitor) calculateMetrics() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(dm.lastResetTime)

	if elapsed > 0 {
		// Calculate throughput (bytes per second)
		dm.metrics.ReadThroughput = dm.metrics.TotalReadBytes * int64(time.Second) / int64(elapsed)
		dm.metrics.WriteThroughput = dm.metrics.TotalWriteBytes * int64(time.Second) / int64(elapsed)

		// Calculate IOPS (operations per second)
		dm.metrics.IOPSRead = dm.metrics.TotalReadOps * int64(time.Second) / int64(elapsed)
		dm.metrics.IOPSWrite = dm.metrics.TotalWriteOps * int64(time.Second) / int64(elapsed)
	}

	dm.metrics.LastUpdate = now

	// Reset counters periodically (every 30 seconds)
	if elapsed > 30*time.Second {
		dm.metrics.TotalReadBytes = 0
		dm.metrics.TotalWriteBytes = 0
		dm.metrics.TotalReadOps = 0
		dm.metrics.TotalWriteOps = 0
		dm.lastResetTime = now
	}
}

// GetMetrics returns current disk I/O metrics
func (dm *DiskIOMonitor) GetMetrics() DiskIOMetrics {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	return dm.metrics
}

// IsHealthy returns whether disk I/O is healthy
func (dm *DiskIOMonitor) IsHealthy() bool {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	// Consider disk I/O healthy if:
	// - Read latency < 100ms
	// - Write latency < 100ms
	// - Queue depth < 32
	return dm.metrics.ReadLatency < 100*time.Millisecond &&
		dm.metrics.WriteLatency < 100*time.Millisecond &&
		dm.metrics.QueueDepth < 32
}

// GetUtilization returns disk I/O utilization percentage (0-100)
func (dm *DiskIOMonitor) GetUtilization() float64 {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	// Estimate utilization based on queue depth and latency
	// Higher queue depth and latency indicate higher utilization
	queueScore := float64(dm.metrics.QueueDepth) / 32.0 // Normalize to 0-1
	if queueScore > 1.0 {
		queueScore = 1.0
	}

	latencyScore := 0.0
	avgLatency := (dm.metrics.ReadLatency + dm.metrics.WriteLatency) / 2
	if avgLatency > 0 {
		// 100ms+ is considered high utilization
		latencyScore = float64(avgLatency) / float64(100*time.Millisecond)
		if latencyScore > 1.0 {
			latencyScore = 1.0
		}
	}

	// Combine both scores
	utilization := (queueScore + latencyScore) / 2.0 * 100.0
	return utilization
}

// GetStats returns statistics in map format
func (dm *DiskIOMonitor) GetStats() map[string]interface{} {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	return map[string]interface{}{
		"read_throughput_bytes":  dm.metrics.ReadThroughput,
		"write_throughput_bytes": dm.metrics.WriteThroughput,
		"read_latency_ms":        dm.metrics.ReadLatency.Milliseconds(),
		"write_latency_ms":       dm.metrics.WriteLatency.Milliseconds(),
		"iops_read":              dm.metrics.IOPSRead,
		"iops_write":             dm.metrics.IOPSWrite,
		"queue_depth":            dm.metrics.QueueDepth,
		"is_healthy":             dm.IsHealthy(),
		"utilization_percent":    dm.GetUtilization(),
	}
}
