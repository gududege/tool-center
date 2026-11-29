package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	domainSettings "github.com/cli-tool-center/tool-center/internal/domain/settings"
)

// Repository is a file-based settings repository implementation
type Repository struct {
	mu       sync.RWMutex
	filePath string
	settings *domainSettings.Settings
}

// NewRepository creates a settings repository
func NewRepository(filePath string) *Repository {
	return &Repository{
		filePath: filePath,
		settings: domainSettings.DefaultSettings(),
	}
}

// Load loads the settings from a file
func (r *Repository) Load() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read settings file: %w", err)
	}

	// Start from defaults and then unmarshal: new fields missing from older settings.json
	// (accent color, fonts, etc.) automatically get default values instead of zero values.
	defaults := domainSettings.DefaultSettings()
	s := *defaults
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("parse settings: %w", err)
	}
	// An explicit null in JSON sets the map to nil; fall back to the default runner configuration here.
	if s.RunnerPaths == nil {
		s.RunnerPaths = defaults.RunnerPaths
	}
	if s.RunnerOptions == nil {
		s.RunnerOptions = defaults.RunnerOptions
	}
	r.settings = &s
	return nil
}

// Get returns the current settings (as a copy)
func (r *Repository) Get() (*domainSettings.Settings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	s := *r.settings
	return &s, nil
}

// Save saves the settings
func (r *Repository) Save(s *domainSettings.Settings) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	dir := filepath.Dir(r.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create settings dir: %w", err)
	}

	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("write settings file: %w", err)
	}

	copied := *s
	r.settings = &copied
	return nil
}
