package repositories

import (
	"fmt"
	"sync"

	"github.com/cli-tool-center/tool-center/internal/domain/plugin"
)

// MemoryPluginRepository is an in-memory plugin repository implementation
type MemoryPluginRepository struct {
	mu      sync.RWMutex
	plugins map[string]*plugin.Plugin
}

// NewMemoryPluginRepository creates an in-memory plugin repository
func NewMemoryPluginRepository() *MemoryPluginRepository {
	return &MemoryPluginRepository{
		plugins: make(map[string]*plugin.Plugin),
	}
}

// Get returns a plugin by ID
func (r *MemoryPluginRepository) Get(id string) (*plugin.Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	p, ok := r.plugins[id]
	if !ok {
		return nil, fmt.Errorf("plugin %s not found", id)
	}
	return p, nil
}

// List returns all plugins
func (r *MemoryPluginRepository) List() ([]*plugin.Plugin, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*plugin.Plugin, 0, len(r.plugins))
	for _, p := range r.plugins {
		result = append(result, p)
	}
	return result, nil
}

// Save saves a plugin
func (r *MemoryPluginRepository) Save(p *plugin.Plugin) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.plugins[p.Metadata.ID] = p
	return nil
}

// Delete deletes a plugin
func (r *MemoryPluginRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.plugins, id)
	return nil
}
