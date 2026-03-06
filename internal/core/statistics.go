package core

// Statistics defines a common interface for components that provide statistics
type Statistics interface {
	GetStats() map[string]interface{}
}
