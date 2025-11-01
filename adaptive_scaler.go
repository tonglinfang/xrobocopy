package main

import (
	"runtime"
	"sync"
	"time"
)

// AdaptiveScaler manages dynamic worker scaling based on system performance
type AdaptiveScaler struct {
	config         *Config
	logger         *Logger
	netMonitor     *NetworkMonitor
	diskMonitor    *DiskIOMonitor

	// Current and target worker counts
	currentWorkers int
	targetWorkers  int
	minWorkers     int
	maxWorkers     int

	// Scaling history to prevent oscillation
	lastScaleTime  time.Time
	scaleHistory   []int

	running        bool
	stopCh         chan struct{}
	mu             sync.RWMutex
}

// NewAdaptiveScaler creates a new adaptive scaler
func NewAdaptiveScaler(config *Config, netMonitor *NetworkMonitor, diskMonitor *DiskIOMonitor, logger *Logger) *AdaptiveScaler {
	maxWorkers := config.Workers * 2
	if maxWorkers > 128 {
		maxWorkers = 128
	}

	minWorkers := 1
	if config.Workers > 4 {
		minWorkers = config.Workers / 4
	}

	return &AdaptiveScaler{
		config:         config,
		logger:         logger,
		netMonitor:     netMonitor,
		diskMonitor:    diskMonitor,
		currentWorkers: config.Workers,
		targetWorkers:  config.Workers,
		minWorkers:     minWorkers,
		maxWorkers:     maxWorkers,
		lastScaleTime:  time.Now(),
		scaleHistory:   make([]int, 0, 10),
		stopCh:         make(chan struct{}),
	}
}

// Start starts the adaptive scaler
func (as *AdaptiveScaler) Start() {
	as.mu.Lock()
	defer as.mu.Unlock()

	if as.running {
		return
	}

	as.running = true
	go as.scalingLoop()

	as.logger.Info("Adaptive scaling enabled: min=%d, max=%d, initial=%d",
		as.minWorkers, as.maxWorkers, as.currentWorkers)
}

// Stop stops the adaptive scaler
func (as *AdaptiveScaler) Stop() {
	as.mu.Lock()
	defer as.mu.Unlock()

	if !as.running {
		return
	}

	as.running = false
	close(as.stopCh)

	as.logger.Debug("Adaptive scaler stopped")
}

// scalingLoop runs the scaling decision loop
func (as *AdaptiveScaler) scalingLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			as.evaluateAndScale()
		case <-as.stopCh:
			return
		}
	}
}

// evaluateAndScale evaluates system metrics and decides whether to scale workers
func (as *AdaptiveScaler) evaluateAndScale() {
	as.mu.Lock()
	defer as.mu.Unlock()

	// Don't scale too frequently (minimum 30 seconds between scales)
	if time.Since(as.lastScaleTime) < 30*time.Second {
		return
	}

	// Get metrics
	netMetrics := as.netMonitor.GetMetrics()
	diskMetrics := as.diskMonitor.GetMetrics()
	diskUtil := as.diskMonitor.GetUtilization()

	// Calculate suggested workers based on multiple factors
	newTarget := as.currentWorkers

	// Factor 1: Network performance
	networkScore := as.evaluateNetworkScore(netMetrics)

	// Factor 2: Disk I/O performance
	diskScore := as.evaluateDiskScore(diskMetrics, diskUtil)

	// Factor 3: CPU availability
	cpuScore := as.evaluateCPUScore()

	// Combine scores to make scaling decision
	// Network and Disk are most important (40% each), CPU is 20%
	overallScore := networkScore*0.4 + diskScore*0.4 + cpuScore*0.2

	as.logger.Debug("Adaptive scaling scores - Network: %.2f, Disk: %.2f, CPU: %.2f, Overall: %.2f",
		networkScore, diskScore, cpuScore, overallScore)

	// Decide on scaling action
	if overallScore > 0.7 {
		// System is performing well, can increase workers
		newTarget = as.currentWorkers + 1
		as.logger.Debug("System performing well (score: %.2f), considering scale up", overallScore)
	} else if overallScore < 0.3 {
		// System is struggling, reduce workers
		decrease := 1
		if overallScore < 0.15 {
			decrease = 2 // More aggressive decrease if really struggling
		}
		newTarget = as.currentWorkers - decrease
		as.logger.Debug("System struggling (score: %.2f), considering scale down by %d", overallScore, decrease)
	} else {
		// System is balanced, no change needed
		as.logger.Debug("System balanced (score: %.2f), maintaining %d workers", overallScore, as.currentWorkers)
		return
	}

	// Apply bounds
	if newTarget < as.minWorkers {
		newTarget = as.minWorkers
	}
	if newTarget > as.maxWorkers {
		newTarget = as.maxWorkers
	}

	// Check if change is needed
	if newTarget != as.currentWorkers {
		as.targetWorkers = newTarget
		as.lastScaleTime = time.Now()

		// Record in history
		as.scaleHistory = append(as.scaleHistory, newTarget)
		if len(as.scaleHistory) > 10 {
			as.scaleHistory = as.scaleHistory[1:]
		}

		as.logger.Info("Adaptive scaling: %d -> %d workers (Network: %.2f, Disk: %.2f, CPU: %.2f)",
			as.currentWorkers, newTarget, networkScore, diskScore, cpuScore)

		// Note: actual worker adjustment happens in WorkerPool
	}
}

// evaluateNetworkScore evaluates network performance (0.0 = poor, 1.0 = excellent)
func (as *AdaptiveScaler) evaluateNetworkScore(metrics NetworkMetrics) float64 {
	score := 1.0

	// High RTT reduces score
	if metrics.RTT > 1*time.Second {
		score -= 0.5
	} else if metrics.RTT > 500*time.Millisecond {
		score -= 0.3
	} else if metrics.RTT > 200*time.Millisecond {
		score -= 0.1
	}

	// High error rate reduces score significantly
	if metrics.ErrorRate > 0.2 {
		score -= 0.6
	} else if metrics.ErrorRate > 0.1 {
		score -= 0.4
	} else if metrics.ErrorRate > 0.05 {
		score -= 0.2
	}

	// Low throughput reduces score
	if metrics.Throughput > 0 {
		// If throughput is very low, reduce score
		if metrics.Throughput < 1024*1024 { // < 1 MB/s
			score -= 0.3
		} else if metrics.Throughput < 5*1024*1024 { // < 5 MB/s
			score -= 0.1
		}
	}

	if score < 0 {
		score = 0
	}

	return score
}

// evaluateDiskScore evaluates disk I/O performance (0.0 = poor, 1.0 = excellent)
func (as *AdaptiveScaler) evaluateDiskScore(metrics DiskIOMetrics, utilization float64) float64 {
	score := 1.0

	// High latency reduces score
	avgLatency := (metrics.ReadLatency + metrics.WriteLatency) / 2
	if avgLatency > 200*time.Millisecond {
		score -= 0.5
	} else if avgLatency > 100*time.Millisecond {
		score -= 0.3
	} else if avgLatency > 50*time.Millisecond {
		score -= 0.1
	}

	// High queue depth reduces score
	if metrics.QueueDepth > 64 {
		score -= 0.5
	} else if metrics.QueueDepth > 32 {
		score -= 0.3
	} else if metrics.QueueDepth > 16 {
		score -= 0.1
	}

	// High utilization reduces score
	if utilization > 90 {
		score -= 0.4
	} else if utilization > 75 {
		score -= 0.2
	} else if utilization > 60 {
		score -= 0.1
	}

	if score < 0 {
		score = 0
	}

	return score
}

// evaluateCPUScore evaluates CPU availability (0.0 = overloaded, 1.0 = plenty available)
func (as *AdaptiveScaler) evaluateCPUScore() float64 {
	// Get number of CPUs
	numCPU := runtime.NumCPU()

	// If we're using more workers than CPUs, reduce score
	ratio := float64(as.currentWorkers) / float64(numCPU)

	if ratio > 4.0 {
		return 0.2
	} else if ratio > 3.0 {
		return 0.4
	} else if ratio > 2.0 {
		return 0.6
	} else if ratio > 1.5 {
		return 0.8
	}

	return 1.0
}

// GetTargetWorkers returns the target number of workers
func (as *AdaptiveScaler) GetTargetWorkers() int {
	as.mu.RLock()
	defer as.mu.RUnlock()

	return as.targetWorkers
}

// SetCurrentWorkers updates the current worker count
func (as *AdaptiveScaler) SetCurrentWorkers(count int) {
	as.mu.Lock()
	defer as.mu.Unlock()

	as.currentWorkers = count
}

// GetScalingStats returns scaling statistics
func (as *AdaptiveScaler) GetScalingStats() map[string]interface{} {
	as.mu.RLock()
	defer as.mu.RUnlock()

	return map[string]interface{}{
		"current_workers":    as.currentWorkers,
		"target_workers":     as.targetWorkers,
		"min_workers":        as.minWorkers,
		"max_workers":        as.maxWorkers,
		"last_scale_time":    as.lastScaleTime.Format(time.RFC3339),
		"scale_history":      as.scaleHistory,
		"time_since_scale":   time.Since(as.lastScaleTime).Seconds(),
	}
}
