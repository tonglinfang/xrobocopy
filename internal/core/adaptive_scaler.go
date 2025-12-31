package core

import (
	"runtime"
	"sync"
	"time"
)

const (
	// Adaptive scaling configuration
	maxWorkerLimit          = 128             // Absolute maximum workers allowed
	minWorkerDivisor        = 4               // Divisor for calculating minimum workers
	scalingEvaluationPeriod = 10 * time.Second // How often to evaluate scaling decisions
	scaleHistorySize        = 10              // Number of scaling events to remember
)

// AdaptiveScaler manages dynamic worker scaling based on system performance
type AdaptiveScaler struct {
	config      *Config
	logger      *Logger
	netMonitor  *NetworkMonitor
	diskMonitor *DiskIOMonitor

	// Current and target worker counts
	currentWorkers int
	targetWorkers  int
	minWorkers     int
	maxWorkers     int

	// Scaling history to prevent oscillation
	lastScaleTime time.Time
	scaleHistory  []int

	// Backoff strategy for handling consecutive failures
	consecutiveFailures int
	backoffMultiplier   float64

	running bool
	stopCh  chan struct{}
	mu      sync.RWMutex
}

// NewAdaptiveScaler creates a new adaptive scaler
func NewAdaptiveScaler(config *Config, netMonitor *NetworkMonitor, diskMonitor *DiskIOMonitor, logger *Logger) *AdaptiveScaler {
	maxWorkers := config.Workers * 2
	if maxWorkers > maxWorkerLimit {
		maxWorkers = maxWorkerLimit
	}

	minWorkers := 1
	if config.Workers > minWorkerDivisor {
		minWorkers = config.Workers / minWorkerDivisor
	}

	as := &AdaptiveScaler{
		config:              config,
		logger:              logger,
		netMonitor:          netMonitor,
		diskMonitor:         diskMonitor,
		currentWorkers:      config.Workers,
		targetWorkers:       config.Workers,
		minWorkers:          minWorkers,
		maxWorkers:          maxWorkers,
		lastScaleTime:       time.Now(),
		scaleHistory:        make([]int, 0, scaleHistorySize),
		consecutiveFailures: 0,
		backoffMultiplier:   1.0,
		stopCh:              make(chan struct{}),
	}

	// Apply protocol-specific limits to avoid overwhelming servers
	as.applyProtocolLimits()

	return as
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
	// Add panic recovery for scaling loop
	defer func() {
		if r := recover(); r != nil {
			as.logger.Error("Scaling loop panic recovered: %v", r)
		}
	}()

	ticker := time.NewTicker(scalingEvaluationPeriod)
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

	// Get metrics first to check error conditions
	netMetrics := as.netMonitor.GetMetrics()

	// Update backoff based on error rate
	if netMetrics.ErrorRate > 0.1 {
		// High error rate - increase backoff
		as.consecutiveFailures++
		if as.backoffMultiplier < 5.0 {
			as.backoffMultiplier *= 1.5
		}
		as.logger.Debug("High error rate detected (%.1f%%), backoff multiplier: %.2f",
			netMetrics.ErrorRate*100, as.backoffMultiplier)
	} else if netMetrics.ErrorRate < 0.01 {
		// Low error rate - reset backoff
		if as.consecutiveFailures > 0 {
			as.logger.Debug("Error rate normalized, resetting backoff")
		}
		as.consecutiveFailures = 0
		as.backoffMultiplier = 1.0
	}

	// Apply adaptive evaluation interval based on backoff
	minInterval := time.Duration(float64(30*time.Second) * as.backoffMultiplier)
	if time.Since(as.lastScaleTime) < minInterval {
		return
	}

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

	// Check bandwidth limit before deciding to scale up
	if as.config.BandwidthLimit > 0 && overallScore > 0.7 {
		currentThroughput := netMetrics.Throughput
		if currentThroughput > 0 {
			utilizationPct := float64(currentThroughput) / float64(as.config.BandwidthLimit)

			if utilizationPct > 0.9 {
				as.logger.Debug("Bandwidth limit nearly reached (%.0f%%), preventing scale up despite good score",
					utilizationPct*100)
				return
			} else if utilizationPct > 0.8 {
				as.logger.Debug("Bandwidth utilization high (%.0f%%), scale up with caution",
					utilizationPct*100)
			}
		}
	}

	// Decide on scaling action with progressive scale step
	scaleStep := as.calculateScaleStep(overallScore)

	if scaleStep > 0 {
		// Scale up
		newTarget = as.currentWorkers + scaleStep
		as.logger.Debug("System performing well (score: %.2f), scaling up by %d workers", overallScore, scaleStep)
	} else if scaleStep < 0 {
		// Scale down
		newTarget = as.currentWorkers + scaleStep // scaleStep is negative
		as.logger.Debug("System struggling (score: %.2f), scaling down by %d workers", overallScore, -scaleStep)
	} else {
		// No change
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
		if len(as.scaleHistory) > scaleHistorySize {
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
		"current_workers":      as.currentWorkers,
		"target_workers":       as.targetWorkers,
		"min_workers":          as.minWorkers,
		"max_workers":          as.maxWorkers,
		"last_scale_time":      as.lastScaleTime.Format(time.RFC3339),
		"scale_history":        as.scaleHistory,
		"time_since_scale":     time.Since(as.lastScaleTime).Seconds(),
		"consecutive_failures": as.consecutiveFailures,
		"backoff_multiplier":   as.backoffMultiplier,
	}
}

// calculateScaleStep determines how many workers to add/remove based on score and utilization
func (as *AdaptiveScaler) calculateScaleStep(overallScore float64) int {
	// Calculate current capacity utilization
	utilizationPct := float64(as.currentWorkers) / float64(as.maxWorkers)

	if overallScore > 0.7 {
		// System is performing well - scale up with progressive strategy
		switch {
		case utilizationPct < 0.5:
			// Plenty of headroom - can scale aggressively
			return 2
		case utilizationPct < 0.75:
			// Moderate utilization - normal scaling
			return 1
		case utilizationPct < 0.9:
			// High utilization - slow down scaling
			// Only scale if we haven't scaled recently (extra time beyond normal 30s)
			if time.Since(as.lastScaleTime) < 60*time.Second {
				return 0 // Wait longer before scaling near capacity
			}
			return 1
		default:
			// Very high utilization (>90%) - stop scaling
			return 0
		}
	} else if overallScore < 0.3 {
		// System is struggling - scale down
		if overallScore < 0.15 {
			// Severe issues - aggressive scale down
			return -2
		}
		// Moderate issues - normal scale down
		return -1
	}

	// Balanced - no change
	return 0
}

// applyProtocolLimits applies protocol-specific worker limits to avoid connection issues
func (as *AdaptiveScaler) applyProtocolLimits() {
	originalMax := as.maxWorkers

	switch as.config.SecureChannel {
	case SecureChannelSSH:
		// SFTP/SSH servers typically have MaxStartups limit (default 10:30:100 in OpenSSH)
		// Conservative limit to avoid connection rejections
		if as.maxWorkers > 10 {
			as.maxWorkers = 10
			as.logger.Info("Applied SSH protocol limit: max workers reduced to 10 (SSH connection limits)")
		}
		// Also reduce initial workers if needed
		if as.currentWorkers > 10 {
			as.currentWorkers = 10
			as.targetWorkers = 10
		}

	case SecureChannelTLS:
		// HTTPS/TLS can typically handle more connections
		// But still apply reasonable limit for file servers
		if as.maxWorkers > 64 {
			as.maxWorkers = 64
			as.logger.Info("Applied TLS protocol limit: max workers reduced to 64")
		}

	case SecureChannelNone:
		// SMB/CIFS/NFS protocols
		// These can handle moderate concurrency but shouldn't be overloaded
		if as.maxWorkers > 64 {
			as.maxWorkers = 64
			as.logger.Info("Applied file share protocol limit: max workers reduced to 64")
		}
	}

	// Ensure current/target workers don't exceed new max
	if as.currentWorkers > as.maxWorkers {
		as.currentWorkers = as.maxWorkers
		as.targetWorkers = as.maxWorkers
		as.logger.Info("Adjusted initial workers from %d to %d due to protocol limits",
			originalMax, as.maxWorkers)
	}

	// Adjust min workers if needed
	if as.minWorkers > as.maxWorkers {
		as.minWorkers = 1
	}
}
