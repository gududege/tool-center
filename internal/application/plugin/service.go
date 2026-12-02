package plugin

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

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

// DataPathsProvider resolves the live plugin directory from the data directory.
type DataPathsProvider = appSettings.DataPathsProvider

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
	paths            DataPathsProvider

	// loadIssues/loadError hold what happened during the last scan (skipped plugins, overwritten
	// ids, or a failed directory read) so the UI can report it — and so tab restore knows the
	// difference between "the plugin was removed" and "the scan failed".
	loadIssuesMu sync.RWMutex
	loadIssues   []plugin.LoadIssue
	loadError    string

	// presetMu serialises read-modify-write cycles on a plugin's presets.json.
	presetMu sync.Mutex
}

// NewService creates the plugin service. The optional data paths provider resolves the plugin
// directory from DataDirectory; without it the legacy PluginDirectory field is used (tests).
func NewService(repo plugin.PluginRepository, loader PluginLoader, eventBus events.Bus, settingsProvider SettingsProvider, paths ...DataPathsProvider) *Service {
	s := &Service{
		repo:             repo,
		loader:           loader,
		eventBus:         eventBus,
		settingsProvider: settingsProvider,
	}
	if len(paths) > 0 {
		s.paths = paths[0]
	}
	return s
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
	if s.paths != nil {
		paths, pathErr := s.paths()
		if pathErr != nil {
			s.setLoadIssues(nil)
			s.setLoadError(fmt.Sprintf("resolve data directory: %v", pathErr))
			return fmt.Errorf("resolve data directory: %w", pathErr)
		}
		dir = paths.Plugins
	}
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
			slog.Info("plugin unloaded", "id", p.Metadata.ID)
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

// Preset is one named parameter snapshot stored in the plugin directory.
type Preset struct {
	Name     string
	FormData map[string]any
}

const (
	presetFileName      = "presets.json"
	presetNameMaxLength = 64
)

// ErrPresetExists reports that saving would overwrite an existing alias without permission.
var ErrPresetExists = errors.New("preset already exists")

// ListPresets returns the presets stored next to the plugin manifest, sorted by alias
// (case-insensitive). A plugin without presets.json yields an empty list.
func (s *Service) ListPresets(pluginID string) ([]Preset, error) {
	p, err := s.repo.Get(pluginID)
	if err != nil {
		return nil, fmt.Errorf("get plugin %s: %w", pluginID, err)
	}
	presets, err := s.readPresets(p.Directory)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(presets))
	for name := range presets {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		return strings.ToLower(names[i]) < strings.ToLower(names[j])
	})
	out := make([]Preset, 0, len(names))
	for _, name := range names {
		out = append(out, Preset{Name: name, FormData: presets[name]})
	}
	return out, nil
}

// SavePreset stores one named snapshot. Aliases are trimmed and compared case-insensitively
// within a plugin. An existing alias is only replaced when overwrite is true.
func (s *Service) SavePreset(pluginID, name string, formData map[string]any, overwrite bool) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("preset name is required")
	}
	if utf8.RuneCountInString(name) > presetNameMaxLength {
		return fmt.Errorf("preset name is too long (max %d characters)", presetNameMaxLength)
	}
	p, err := s.repo.Get(pluginID)
	if err != nil {
		return fmt.Errorf("get plugin %s: %w", pluginID, err)
	}
	if formData == nil {
		formData = map[string]any{}
	}

	s.presetMu.Lock()
	defer s.presetMu.Unlock()

	presets := map[string]map[string]any{}
	if err := s.readPresetsInto(p.Directory, &presets); err != nil {
		return err
	}
	if existing, ok := presetKey(presets, name); ok {
		if !overwrite {
			return ErrPresetExists
		}
		delete(presets, existing)
	}
	presets[name] = formData
	return s.writePresets(p.Directory, presets)
}

// DeletePreset removes one alias (case-insensitive). Deleting a missing preset succeeds.
func (s *Service) DeletePreset(pluginID, name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	p, err := s.repo.Get(pluginID)
	if err != nil {
		return fmt.Errorf("get plugin %s: %w", pluginID, err)
	}

	s.presetMu.Lock()
	defer s.presetMu.Unlock()

	presets := map[string]map[string]any{}
	if err := s.readPresetsInto(p.Directory, &presets); err != nil {
		return err
	}
	existing, ok := presetKey(presets, name)
	if !ok {
		return nil
	}
	delete(presets, existing)
	return s.writePresets(p.Directory, presets)
}

func presetKey(presets map[string]map[string]any, name string) (string, bool) {
	for key := range presets {
		if strings.EqualFold(strings.TrimSpace(key), name) {
			return key, true
		}
	}
	return "", false
}

func (s *Service) readPresets(dir string) (map[string]map[string]any, error) {
	presets := map[string]map[string]any{}
	if err := s.readPresetsInto(dir, &presets); err != nil {
		return nil, err
	}
	return presets, nil
}

func (s *Service) readPresetsInto(dir string, presets *map[string]map[string]any) error {
	path := filepath.Join(dir, presetFileName)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read presets file %s: %w", path, err)
	}
	var stored map[string]map[string]any
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("parse presets file %s: %w", path, err)
	}
	if stored != nil {
		*presets = stored
	}
	return nil
}

func (s *Service) writePresets(dir string, presets map[string]map[string]any) error {
	path := filepath.Join(dir, presetFileName)
	data, err := json.MarshalIndent(presets, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal presets: %w", err)
	}
	// Write through a temp file in the same directory so a crash cannot leave a truncated
	// presets.json behind.
	tmp, err := os.CreateTemp(dir, ".presets-*.tmp")
	if err != nil {
		return fmt.Errorf("create presets temp file: %w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("write presets temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("close presets temp file: %w", err)
	}
	if err := os.Chmod(tmpName, 0644); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("chmod presets temp file: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("replace presets file %s: %w", path, err)
	}
	return nil
}
