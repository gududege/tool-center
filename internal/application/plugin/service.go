package plugin

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	appSettings "github.com/gududege/tool-center/internal/application/settings"
	"github.com/gududege/tool-center/internal/domain/events"
	"github.com/gududege/tool-center/internal/domain/plugin"
)

//go:generate mockgen -source=service.go -destination=mock_service_test.go -package=plugin

// PluginLoader is the plugin loader interface
type PluginLoader interface {
	Load(dir string) ([]*plugin.Plugin, []plugin.LoadIssue, error)
}

// SettingsProvider is the shared settings snapshot provider (see application/settings).
type SettingsProvider = appSettings.SettingsProvider

// ParameterBuilder is the parameter builder interface
type ParameterBuilder interface {
	Build(mappings []plugin.ParameterMapping, formData map[string]any) ([]string, error)
}

// Service is the plugin application service
type Service struct {
	repo             plugin.PluginRepository
	loader           PluginLoader
	eventBus         events.Bus
	settingsProvider SettingsProvider

	// loadIssues/loadError hold what happened during the last scan (skipped plugins, overwritten
	// ids, or a failed directory read) so the UI can report it — and so tab restore knows the
	// difference between "the plugin was removed" and "the scan failed".
	loadIssuesMu sync.RWMutex
	loadIssues   []plugin.LoadIssue
	loadError    string
}

// NewService creates the plugin service
func NewService(repo plugin.PluginRepository, loader PluginLoader, eventBus events.Bus, settingsProvider SettingsProvider) *Service {
	return &Service{
		repo:             repo,
		loader:           loader,
		eventBus:         eventBus,
		settingsProvider: settingsProvider,
	}
}

// LoadPlugins scans and loads all plugins
func (s *Service) LoadPlugins() error {
	cfg, err := s.settingsProvider()
	if err != nil {
		s.setLoadIssues(nil)
		s.setLoadError(fmt.Sprintf("read settings: %v", err))
		return fmt.Errorf("read settings: %w", err)
	}
	dir := cfg.PluginDirectory
	plugins, issues, err := s.loader.Load(dir)
	if err != nil {
		s.setLoadIssues(nil)
		s.setLoadError(fmt.Sprintf("load plugins from %s: %v", dir, err))
		return fmt.Errorf("load plugins from %s: %w", dir, err)
	}
	s.setLoadIssues(issues)
	s.setLoadError("")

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

func (s *Service) setLoadError(message string) {
	s.loadIssuesMu.Lock()
	defer s.loadIssuesMu.Unlock()
	s.loadError = message
}

// LoadError returns the error of the last scan (empty when it succeeded). Tab restore uses it to
// avoid treating a failed scan as "every plugin was removed".
func (s *Service) LoadError() string {
	s.loadIssuesMu.RLock()
	defer s.loadIssuesMu.RUnlock()
	return s.loadError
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
	TabName   string         `json:"tabName,omitempty"`
	FormData  map[string]any `json:"formData"`
}

const historyFileName = "history.json"
const maxHistoryEntries = 20

// SaveHistory saves the current form parameters to history.json in the plugin directory, keeping
// at most 20 entries. tabName identifies the workspace tab that triggered the run; it only affects
// the label (entries are not deduplicated by parameters).
func (s *Service) SaveHistory(pluginID, tabName string, formData map[string]any) error {
	p, err := s.repo.Get(pluginID)
	if err != nil {
		return fmt.Errorf("get plugin %s: %w", pluginID, err)
	}

	entries, err := s.readHistory(p.Directory)
	if err != nil {
		return err
	}

	now := time.Now()
	label := fmt.Sprintf("%s · %s", tabName, now.Format("2006-01-02 15:04:05"))
	if tabName == "" {
		label = fmt.Sprintf("%s %s", now.Format("2006-01-02 15:04:05"), filepath.Base(p.Execution.Target))
	}
	newEntry := HistoryEntry{
		Timestamp: now,
		Label:     label,
		TabName:   tabName,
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
