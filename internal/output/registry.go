package output

import (
	"fmt"
	"sync"
)

var (
	factories = make(map[string]Factory)
	mu        sync.RWMutex
)

// Register registers a format factory
func Register(name string, factory Factory) {
	mu.Lock()
	defer mu.Unlock()
	if factory == nil {
		panic("output: Register factory is nil")
	}
	if _, dup := factories[name]; dup {
		panic("output: Register called twice for factory " + name)
	}
	factories[name] = factory
}

// GetFactory returns the factory for the given format
func GetFactory(name string) (Factory, error) {
	mu.RLock()
	defer mu.RUnlock()
	factory, ok := factories[name]
	if !ok {
		return nil, fmt.Errorf("unknown output format: %s", name)
	}
	return factory, nil
}

// ListFormats returns all registered format names
func ListFormats() []string {
	mu.RLock()
	defer mu.RUnlock()
	formats := make([]string, 0, len(factories))
	for name := range factories {
		formats = append(formats, name)
	}
	return formats
}
