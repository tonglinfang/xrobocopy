package core

import (
	"sync"
	"time"
)

// NetworkMetrics holds network performance metrics
type NetworkMetrics struct {
	RTT              time.Duration // Round-trip time
	Throughput       int64         // Bytes per second
	ErrorRate        float64       // Error rate (0-1)
	LastUpdate       time.Time
	TotalBytes       int64
	TotalErrors      int64
	TotalOperations  int64
	FailedOperations int64
}

// NetworkMonitor monitors network performance and adjusts parameters
type NetworkMonitor struct {
	config  *Config
	logger  *Logger
	metrics NetworkMetrics

	// Adaptive parameters
	suggestedWorkers    int
	suggestedChunkSize  int64
	suggestedRetryDelay time.Duration

	running bool
	stopCh  chan struct{}
	mu      sync.RWMutex
}

// NewNetworkMonitor creates a new network monitor
func NewNetworkMonitor(config *Config, logger *Logger) *NetworkMonitor {
	return &NetworkMonitor{
		config:              config,
		logger:              logger,
		suggestedWorkers:    config.Workers,
		suggestedChunkSize:  config.ChunkSize,
		suggestedRetryDelay: config.RetryInterval,
		stopCh:              make(chan struct{}),
	}
}

// Start starts the network monitor
func (nm *NetworkMonitor) Start() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if nm.running {
		return
	}

	nm.running = true
	nm.metrics.LastUpdate = time.Now()

	go nm.monitorLoop()

	nm.logger.Debug("Network monitor started")
}

// Stop stops the network monitor
func (nm *NetworkMonitor) Stop() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	if !nm.running {
		return
	}

	nm.running = false
	close(nm.stopCh)

	nm.logger.Debug("Network monitor stopped")
}

// monitorLoop runs the monitoring loop
func (nm *NetworkMonitor) monitorLoop() {
	// Add panic recovery for monitoring loop
	defer func() {
		if r := recover(); r != nil {
			nm.logger.Error("Network monitor loop panic recovered: %v", r)
		}
	}()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			nm.analyze()
		case <-nm.stopCh:
			return
		}
	}
}

// RecordOperation records a network operation
func (nm *NetworkMonitor) RecordOperation(bytes int64, duration time.Duration, success bool) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	nm.metrics.TotalBytes += bytes
	nm.metrics.TotalOperations++

	if !success {
		nm.metrics.TotalErrors++
		nm.metrics.FailedOperations++
	}

	// Update RTT using exponential moving average
	nm.metrics.RTT = updateRTT(nm.metrics.RTT, duration)

	// Calculate throughput and error rate
	nm.updateDerivedMetrics()
}

// updateRTT updates RTT using exponential moving average
func updateRTT(current, newVal time.Duration) time.Duration {
	if current == 0 {
		return newVal
	}
	return (current*9 + newVal) / 10
}

// updateDerivedMetrics calculates throughput and error rate
func (nm *NetworkMonitor) updateDerivedMetrics() {
	elapsed := time.Since(nm.metrics.LastUpdate)
	if elapsed > 0 {
		nm.metrics.Throughput = nm.metrics.TotalBytes * int64(time.Second) / int64(elapsed)
	}
	if nm.metrics.TotalOperations > 0 {
		nm.metrics.ErrorRate = float64(nm.metrics.FailedOperations) / float64(nm.metrics.TotalOperations)
	}
}

// analyze analyzes current metrics and adjusts parameters
func (nm *NetworkMonitor) analyze() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	// High latency detection (> 500ms)
	if nm.metrics.RTT > 500*time.Millisecond {
		nm.logger.Debug("High latency detected (%v), adjusting parameters", nm.metrics.RTT)

		// Reduce workers for high latency
		if nm.suggestedWorkers > 2 {
			nm.suggestedWorkers = nm.config.Workers / 2
		}

		// Increase chunk size for high latency
		if nm.suggestedChunkSize < 32*1024*1024 { // Max 32MB
			nm.suggestedChunkSize = nm.config.ChunkSize * 2
		}

		// Increase retry delay for high latency
		nm.suggestedRetryDelay = nm.config.RetryInterval * 2
		if nm.suggestedRetryDelay > nm.config.RetryBackoffMax {
			nm.suggestedRetryDelay = nm.config.RetryBackoffMax
		}
	}

	// High error rate detection (> 10%)
	if nm.metrics.ErrorRate > 0.1 {
		nm.logger.Debug("High error rate detected (%.2f%%), adjusting parameters", nm.metrics.ErrorRate*100)

		// Reduce workers for high error rate
		if nm.suggestedWorkers > 1 {
			nm.suggestedWorkers--
		}

		// Reduce chunk size for high error rate
		if nm.suggestedChunkSize > 1024*1024 { // Min 1MB
			nm.suggestedChunkSize = nm.config.ChunkSize / 2
		}
	}

	// Low latency and low error rate - can increase performance
	if nm.metrics.RTT < 100*time.Millisecond && nm.metrics.ErrorRate < 0.01 {
		// Can safely increase workers
		if nm.suggestedWorkers < nm.config.Workers*2 {
			nm.suggestedWorkers++
		}
	}

	// Log current metrics in debug mode
	if nm.config.LogLevel == LogLevelDebug && nm.metrics.TotalOperations > 0 {
		nm.logger.Debug("Network metrics - RTT: %v, Throughput: %s/s, Error rate: %.2f%%",
			nm.metrics.RTT,
			FormatSize(nm.metrics.Throughput),
			nm.metrics.ErrorRate*100)
	}
}

// GetMetrics returns current network metrics
func (nm *NetworkMonitor) GetMetrics() NetworkMetrics {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	return nm.metrics
}

// GetSuggestedWorkers returns the suggested number of workers
func (nm *NetworkMonitor) GetSuggestedWorkers() int {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	return nm.suggestedWorkers
}

// GetSuggestedChunkSize returns the suggested chunk size
func (nm *NetworkMonitor) GetSuggestedChunkSize() int64 {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	return nm.suggestedChunkSize
}

// GetSuggestedRetryDelay returns the suggested retry delay
func (nm *NetworkMonitor) GetSuggestedRetryDelay() time.Duration {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	return nm.suggestedRetryDelay
}

// IsHealthy returns whether the network is healthy
func (nm *NetworkMonitor) IsHealthy() bool {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	// Consider network healthy if error rate < 5% and RTT < 1s
	return nm.metrics.ErrorRate < 0.05 && nm.metrics.RTT < time.Second
}

// GetStats returns statistics in map format
func (nm *NetworkMonitor) GetStats() map[string]interface{} {
	nm.mu.RLock()
	defer nm.mu.RUnlock()

	return map[string]interface{}{
		"rtt_ms":             nm.metrics.RTT.Milliseconds(),
		"throughput_bytes":   nm.metrics.Throughput,
		"error_rate":         nm.metrics.ErrorRate,
		"total_bytes":        nm.metrics.TotalBytes,
		"total_errors":       nm.metrics.TotalErrors,
		"total_operations":   nm.metrics.TotalOperations,
		"failed_operations":  nm.metrics.FailedOperations,
		"suggested_workers":  nm.suggestedWorkers,
		"suggested_chunk_mb": nm.suggestedChunkSize / (1024 * 1024),
		"is_healthy":         nm.IsHealthy(),
	}
}

// ResetMetrics resets all metrics
func (nm *NetworkMonitor) ResetMetrics() {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	nm.metrics = NetworkMetrics{
		LastUpdate: time.Now(),
	}

	nm.suggestedWorkers = nm.config.Workers
	nm.suggestedChunkSize = nm.config.ChunkSize
	nm.suggestedRetryDelay = nm.config.RetryInterval

	nm.logger.Debug("Network metrics reset")
}
