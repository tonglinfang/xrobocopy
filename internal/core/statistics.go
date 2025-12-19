package core

// Statistics defines a common interface for components that provide statistics
// This interface promotes extensibility by allowing components to expose metrics
// in a consistent way that can be collected and aggregated
type Statistics interface {
	// GetStats returns a map of statistic name to value
	GetStats() map[string]interface{}
}

// StatsCollector aggregates statistics from multiple components
type StatsCollector struct {
	components map[string]Statistics
}

// NewStatsCollector creates a new statistics collector
func NewStatsCollector() *StatsCollector {
	return &StatsCollector{
		components: make(map[string]Statistics),
	}
}

// Register registers a component with the collector
func (sc *StatsCollector) Register(name string, component Statistics) {
	sc.components[name] = component
}

// CollectAll collects statistics from all registered components
func (sc *StatsCollector) CollectAll() map[string]map[string]interface{} {
	result := make(map[string]map[string]interface{})
	for name, component := range sc.components {
		result[name] = component.GetStats()
	}
	return result
}
