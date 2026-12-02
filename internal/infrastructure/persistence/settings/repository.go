package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	domainSettings "github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/secret"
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
	if s.RegistryProxy.GitHubPrefixes == nil {
		s.RegistryProxy.GitHubPrefixes = domainSettings.DefaultGitHubPrefixes()
	}
	// The nested log policy may be missing from an older settings.json, or carry only some of its
	// fields; a zero value there means "use the default", never "disabled".
	s.Log = s.Log.Normalized()
	if strings.TrimSpace(s.DataDirectory) == "" {
		s.DataDirectory = defaults.DataDirectory
	}
	// Proxy credentials are stored obfuscated; the in-memory settings (and therefore the DTO sent to
	// the settings form) always carry plain text.
	s.Proxy = s.Proxy.Normalized()
	s.Proxy.Password = secret.Open(s.Proxy.Password)
	s.RegistryProxy = s.RegistryProxy.Normalized()
	s.RegistryProxy.Password = secret.Open(s.RegistryProxy.Password)
	r.settings = &s
	return nil
}

// Get returns the current settings (as a copy)
func (r *Repository) Get() (*domainSettings.Settings, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return cloneSettings(r.settings), nil
}

// Update applies mutate to a copy of the current settings and saves the result, all under the
// repository lock. Callers that only own a few fields (open tabs, window size) must use Update
// instead of Get+Save: otherwise a save built from a stale snapshot can silently revert fields
// written by another caller in between. When mutate returns an error nothing is written.
func (r *Repository) Update(mutate func(*domainSettings.Settings) error) error {
	if mutate == nil {
		return fmt.Errorf("update settings: mutate func is nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	next := cloneSettings(r.settings)
	if err := mutate(next); err != nil {
		return err
	}
	return r.saveLocked(next)
}

// Save saves the settings
func (r *Repository) Save(s *domainSettings.Settings) error {
	if s == nil {
		return fmt.Errorf("save settings: settings is nil")
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.saveLocked(cloneSettings(s))
}

func (r *Repository) saveLocked(s *domainSettings.Settings) error {
	dir := filepath.Dir(r.filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create settings dir: %w", err)
	}

	// Seal the credentials on a copy: the repository cache keeps plain text so the settings form can
	// show the existing value again.
	persisted := cloneSettings(s)
	persisted.Log = persisted.Log.Normalized()
	if strings.TrimSpace(persisted.DataDirectory) == "" {
		persisted.DataDirectory = domainSettings.DefaultSettings().DataDirectory
	}
	persisted.Proxy.Password = secret.Seal(persisted.Proxy.Password)
	persisted.RegistryProxy.Password = secret.Seal(persisted.RegistryProxy.Password)

	data, err := json.MarshalIndent(persisted, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal settings: %w", err)
	}

	if err := os.WriteFile(r.filePath, data, 0644); err != nil {
		return fmt.Errorf("write settings file: %w", err)
	}

	// Keep the cache consistent with what was written (normalized log values, non-empty data dir).
	s.Log = persisted.Log
	s.DataDirectory = persisted.DataDirectory
	r.settings = s
	return nil
}

// cloneSettings makes a copy that does not share the mutable maps/slices with the stored value,
// so a caller can modify the result without touching the repository cache.
func cloneSettings(s *domainSettings.Settings) *domainSettings.Settings {
	if s == nil {
		return domainSettings.DefaultSettings()
	}
	copied := *s
	if s.RunnerPaths != nil {
		copied.RunnerPaths = make(map[string]string, len(s.RunnerPaths))
		for k, v := range s.RunnerPaths {
			copied.RunnerPaths[k] = v
		}
	}
	if s.RunnerOptions != nil {
		copied.RunnerOptions = make(map[string]string, len(s.RunnerOptions))
		for k, v := range s.RunnerOptions {
			copied.RunnerOptions[k] = v
		}
	}
	if s.OpenTabs != nil {
		copied.OpenTabs = make([]domainSettings.OpenTab, len(s.OpenTabs))
		for i, tab := range s.OpenTabs {
			copied.OpenTabs[i] = tab
			copied.OpenTabs[i].FormData = cloneFormData(tab.FormData)
		}
	}
	if s.RegistryProxy.GitHubPrefixes != nil {
		copied.RegistryProxy.GitHubPrefixes = append([]string(nil), s.RegistryProxy.GitHubPrefixes...)
	}
	return &copied
}

// cloneFormData deep-copies the raw RJSF form values. Nested objects/slices are cloned as well,
// otherwise a caller could mutate the repository cache through a nested value.
func cloneFormData(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(v any) any {
	switch value := v.(type) {
	case map[string]any:
		return cloneFormData(value)
	case []any:
		out := make([]any, len(value))
		for i, item := range value {
			out[i] = cloneValue(item)
		}
		return out
	default:
		return v
	}
}
