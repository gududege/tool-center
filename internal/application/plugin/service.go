package plugin

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/cli-tool-center/tool-center/internal/domain/events"
	"github.com/cli-tool-center/tool-center/internal/domain/plugin"
	"github.com/cli-tool-center/tool-center/internal/domain/settings"
)

//go:generate mockgen -source=service.go -destination=mock_service_test.go -package=plugin

// PluginLoader is the plugin loader interface
type PluginLoader interface {
	Load(dir string) ([]*plugin.Plugin, []plugin.LoadIssue, error)
}

// ParameterBuilder is the parameter builder interface
type ParameterBuilder interface {
	Build(mappings []plugin.ParameterMapping, formData map[string]any) ([]string, error)
}

// Service is the plugin application service
type Service struct {
	repo     plugin.PluginRepository
	loader   PluginLoader
	eventBus events.Bus
	cfg      *settings.Settings

	// loadIssues holds what happened during the last scan (skipped plugins, overwritten ids) so the UI can report it.
	loadIssuesMu sync.RWMutex
	loadIssues   []plugin.LoadIssue
}

// NewService creates the plugin service
func NewService(repo plugin.PluginRepository, loader PluginLoader, eventBus events.Bus, cfg *settings.Settings) *Service {
	return &Service{
		repo:     repo,
		loader:   loader,
		eventBus: eventBus,
		cfg:      cfg,
	}
}

// LoadPlugins scans and loads all plugins
func (s *Service) LoadPlugins() error {
	dir := s.cfg.PluginDirectory
	plugins, issues, err := s.loader.Load(dir)
	if err != nil {
		s.setLoadIssues(nil)
		return fmt.Errorf("load plugins from %s: %w", dir, err)
	}
	s.setLoadIssues(issues)

	for _, p := range plugins {
		if err := s.repo.Save(p); err != nil {
			slog.Warn("save plugin failed", "id", p.Metadata.ID, "error", err)
			continue
		}
		s.eventBus.Publish(events.PluginLoaded{PluginID: p.Metadata.ID})
		slog.Info("plugin loaded", "id", p.Metadata.ID, "name", p.Metadata.Name)
	}

	slog.Info("plugins loaded", "count", len(plugins), "issues", len(issues))
	return nil
}

// LoadIssues returns what happened during the last plugin scan: skipped plugins and overwritten ids.
func (s *Service) LoadIssues() []plugin.LoadIssue {
	s.loadIssuesMu.RLock()
	defer s.loadIssuesMu.RUnlock()
	return append([]plugin.LoadIssue(nil), s.loadIssues...)
}

func (s *Service) setLoadIssues(issues []plugin.LoadIssue) {
	s.loadIssuesMu.Lock()
	defer s.loadIssuesMu.Unlock()
	s.loadIssues = issues
}

// Reload reloads all plugins
func (s *Service) Reload() (int, error) {
	// Clear existing plugins
	existing, err := s.repo.List()
	if err == nil {
		for _, p := range existing {
			_ = s.repo.Delete(p.Metadata.ID)
			s.eventBus.Publish(events.PluginUnloaded{PluginID: p.Metadata.ID})
		}
	}

	if err := s.LoadPlugins(); err != nil {
		return 0, err
	}

	all, _ := s.repo.List()
	for _, p := range all {
		s.eventBus.Publish(events.PluginReloaded{PluginID: p.Metadata.ID})
	}

	return len(all), nil
}

// Get returns a single plugin
func (s *Service) Get(id string) (*plugin.Plugin, error) {
	return s.repo.Get(id)
}

// List returns the list of all plugins
func (s *Service) List() ([]*plugin.Plugin, error) {
	return s.repo.List()
}

// HistoryEntry is an entry in the plugin parameter history.
type HistoryEntry struct {
	Timestamp time.Time      `json:"timestamp"`
	Label     string         `json:"label"`
	FormData  map[string]any `json:"formData"`
}

const historyFileName = "history.json"
const maxHistoryEntries = 5

// SaveHistory saves the current form parameters to history.json in the plugin directory, keeping at most 5 entries.
func (s *Service) SaveHistory(pluginID string, formData map[string]any) error {
	p, err := s.repo.Get(pluginID)
	if err != nil {
		return fmt.Errorf("get plugin %s: %w", pluginID, err)
	}

	entries, err := s.readHistory(p.Directory)
	if err != nil {
		return err
	}

	label := fmt.Sprintf("%s %s", time.Now().Format("2006-01-02 15:04:05"), filepath.Base(p.Execution.Target))
	newEntry := HistoryEntry{
		Timestamp: time.Now(),
		Label:     label,
		FormData:  formData,
	}

	// prepend the new entry
	entries = append([]HistoryEntry{newEntry}, entries...)
	if len(entries) > maxHistoryEntries {
		entries = entries[:maxHistoryEntries]
	}

	return s.writeHistory(p.Directory, entries)
}

// LoadHistory reads history.json from the plugin directory.
func (s *Service) LoadHistory(pluginID string) ([]HistoryEntry, error) {
	p, err := s.repo.Get(pluginID)
	if err != nil {
		return nil, fmt.Errorf("get plugin %s: %w", pluginID, err)
	}
	return s.readHistory(p.Directory)
}

func (s *Service) readHistory(dir string) ([]HistoryEntry, error) {
	path := filepath.Join(dir, historyFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []HistoryEntry{}, nil
		}
		return nil, fmt.Errorf("read history file %s: %w", path, err)
	}

	var entries []HistoryEntry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse history file %s: %w", path, err)
	}
	return entries, nil
}

func (s *Service) writeHistory(dir string, entries []HistoryEntry) error {
	path := filepath.Join(dir, historyFileName)
	data, err := json.MarshalIndent(entries, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal history: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write history file %s: %w", path, err)
	}
	return nil
}
