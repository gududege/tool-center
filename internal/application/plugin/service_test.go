package plugin

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gududege/tool-center/internal/domain/events"
	"github.com/gududege/tool-center/internal/domain/plugin"
	"github.com/gududege/tool-center/internal/domain/settings"
)

// --- Stubs ---

type stubPluginRepo struct {
	plugins map[string]*plugin.Plugin
}

func (s *stubPluginRepo) Get(id string) (*plugin.Plugin, error) {
	p, ok := s.plugins[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return p, nil
}
func (s *stubPluginRepo) List() ([]*plugin.Plugin, error) {
	result := make([]*plugin.Plugin, 0, len(s.plugins))
	for _, p := range s.plugins {
		result = append(result, p)
	}
	return result, nil
}
func (s *stubPluginRepo) Save(p *plugin.Plugin) error {
	s.plugins[p.Metadata.ID] = p
	return nil
}
func (s *stubPluginRepo) Delete(id string) error {
	delete(s.plugins, id)
	return nil
}

type stubLoader struct {
	plugins []*plugin.Plugin
	issues  []plugin.LoadIssue
	err     error
	dirs    []string
}

func (s *stubLoader) Load(dir string) ([]*plugin.Plugin, []plugin.LoadIssue, error) {
	s.dirs = append(s.dirs, dir)
	return s.plugins, s.issues, s.err
}

type testBus struct {
	published []events.DomainEvent
}

func (b *testBus) Publish(event events.DomainEvent) {
	b.published = append(b.published, event)
}
func (b *testBus) Subscribe(topic string, handler events.Handler) func() { return func() {} }
func (b *testBus) PublishAsync(event events.DomainEvent)                 { b.Publish(event) }

// defaultSettingsProvider returns a provider that always yields the default settings.
func defaultSettingsProvider() SettingsProvider {
	return func() (*settings.Settings, error) { return settings.DefaultSettings(), nil }
}

// --- Tests ---

func TestService_LoadPlugins(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	bus := &testBus{}

	svc := NewService(repo, &stubLoader{
		plugins: []*plugin.Plugin{
			{Metadata: plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"}},
			{Metadata: plugin.PluginMetadata{ID: "p2", Name: "Plugin 2"}},
		},
	}, bus, defaultSettingsProvider())

	if err := svc.LoadPlugins(); err != nil {
		t.Fatalf("LoadPlugins failed: %v", err)
	}

	plugins, _ := svc.List()
	if len(plugins) != 2 {
		t.Fatalf("expected 2 plugins, got %d", len(plugins))
	}

	// Verify events
	found := false
	for _, e := range bus.published {
		if e.Topic() == "plugin.loaded" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected plugin.loaded events")
	}
}

func TestService_LoadPlugins_UsesCurrentSettings(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	loader := &stubLoader{}
	dir := "./first"
	provider := func() (*settings.Settings, error) {
		cfg := settings.DefaultSettings()
		cfg.PluginDirectory = dir
		return cfg, nil
	}
	svc := NewService(repo, loader, &testBus{}, provider)

	if err := svc.LoadPlugins(); err != nil {
		t.Fatalf("LoadPlugins failed: %v", err)
	}

	// The directory is read through the provider, so a settings change applies without a restart.
	dir = "./second"
	if _, err := svc.Reload(); err != nil {
		t.Fatalf("Reload failed: %v", err)
	}

	if len(loader.dirs) != 2 || loader.dirs[0] != "./first" || loader.dirs[1] != "./second" {
		t.Fatalf("loader dirs = %v, want [./first ./second]", loader.dirs)
	}
}

func TestService_LoadPlugins_ExposesLoadIssues(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	svc := NewService(repo, &stubLoader{
		plugins: []*plugin.Plugin{{Metadata: plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"}}},
		issues:  []plugin.LoadIssue{{Plugin: "broken", Severity: plugin.LoadIssueError, Reason: "/form/schema: got string, want object"}},
	}, &testBus{}, defaultSettingsProvider())

	if err := svc.LoadPlugins(); err != nil {
		t.Fatalf("LoadPlugins failed: %v", err)
	}

	issues := svc.LoadIssues()
	if len(issues) != 1 || issues[0].Plugin != "broken" {
		t.Fatalf("LoadIssues = %v, want one entry for broken", issues)
	}
	// Callers must not be able to mutate the service's copy.
	issues[0].Plugin = "mutated"
	if got := svc.LoadIssues(); got[0].Plugin != "broken" {
		t.Errorf("LoadIssues leaked internal state: %v", got)
	}
}

func TestService_GetPlugin(t *testing.T) {
	repo := &stubPluginRepo{plugins: map[string]*plugin.Plugin{
		"p1": {Metadata: plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"}},
	}}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	p, err := svc.Get("p1")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if p.Metadata.Name != "Plugin 1" {
		t.Errorf("Name = %s, want 'Plugin 1'", p.Metadata.Name)
	}
}

func TestService_GetPlugin_NotFound(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	_, err := svc.Get("nonexistent")
	if err == nil {
		t.Error("expected error for nonexistent plugin")
	}
}

func TestService_ListPlugins(t *testing.T) {
	repo := &stubPluginRepo{plugins: map[string]*plugin.Plugin{
		"p1": {Metadata: plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"}},
		"p2": {Metadata: plugin.PluginMetadata{ID: "p2", Name: "Plugin 2"}},
		"p3": {Metadata: plugin.PluginMetadata{ID: "p3", Name: "Plugin 3"}},
	}}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	plugins, err := svc.List()
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(plugins) != 3 {
		t.Errorf("expected 3 plugins, got %d", len(plugins))
	}
}

func TestService_Reload(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	bus := &testBus{}

	svc := NewService(repo, &stubLoader{
		plugins: []*plugin.Plugin{
			{Metadata: plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"}},
		},
	}, bus, defaultSettingsProvider())

	// Initial load
	svc.LoadPlugins()

	// Reload should clear existing plugins and load them again
	count, err := svc.Reload()
	if err != nil {
		t.Fatalf("Reload failed: %v", err)
	}
	if count != 1 {
		t.Errorf("expected reload count 1, got %d", count)
	}

	plugins, _ := svc.List()
	if len(plugins) != 1 {
		t.Errorf("expected 1 plugin after reload, got %d", len(plugins))
	}
}

func TestService_LoadPlugins_LoaderError(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	svc := NewService(repo, &stubLoader{
		err: errors.New("load error"),
	}, &testBus{}, defaultSettingsProvider())

	err := svc.LoadPlugins()
	if err == nil {
		t.Error("expected error when loader fails")
	}
}

func TestService_LoadPlugins_SettingsError(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	svc := NewService(repo, &stubLoader{}, &testBus{}, func() (*settings.Settings, error) {
		return nil, errors.New("settings unavailable")
	})

	if err := svc.LoadPlugins(); err == nil {
		t.Error("expected error when settings cannot be read")
	}
}

func TestService_EmptyList(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	plugins, _ := svc.List()
	if len(plugins) != 0 {
		t.Errorf("expected empty list, got %d", len(plugins))
	}
}

func TestService_SaveAndLoadHistory(t *testing.T) {
	dir := t.TempDir()
	repo := &stubPluginRepo{plugins: map[string]*plugin.Plugin{
		"p1": {
			Metadata:  plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"},
			Directory: dir,
			Execution: plugin.ExecutionDefinition{Target: filepath.Join(dir, "tool.exe")},
		},
	}}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	for i := 1; i <= 3; i++ {
		if err := svc.SaveHistory("p1", "p1_1", map[string]any{"n": i}); err != nil {
			t.Fatalf("SaveHistory failed: %v", err)
		}
	}

	entries, err := svc.LoadHistory("p1")
	if err != nil {
		t.Fatalf("LoadHistory failed: %v", err)
	}
	if len(entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(entries))
	}

	// The newest entry comes first (JSON numbers deserialize as float64)
	if entries[0].FormData["n"].(float64) != 3 {
		t.Errorf("expected newest entry n=3, got %v", entries[0].FormData["n"])
	}
	// The tab name is stored and used in the label.
	if entries[0].TabName != "p1_1" {
		t.Errorf("TabName = %q, want p1_1", entries[0].TabName)
	}
	if !strings.HasPrefix(entries[0].Label, "p1_1 · ") {
		t.Errorf("Label = %q, want prefix %q", entries[0].Label, "p1_1 · ")
	}

	// Verify the file was written
	path := filepath.Join(dir, "history.json")
	if _, err := os.Stat(path); err != nil {
		t.Errorf("history file not created: %v", err)
	}
}

func TestService_SaveHistory_KeepsDuplicateEntries(t *testing.T) {
	dir := t.TempDir()
	repo := &stubPluginRepo{plugins: map[string]*plugin.Plugin{
		"p1": {
			Metadata:  plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"},
			Directory: dir,
			Execution: plugin.ExecutionDefinition{Target: filepath.Join(dir, "tool.exe")},
		},
	}}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	// history.json does not deduplicate: running the same parameters twice keeps both entries.
	for i := 0; i < 2; i++ {
		if err := svc.SaveHistory("p1", "p1_1", map[string]any{"same": true}); err != nil {
			t.Fatalf("SaveHistory failed: %v", err)
		}
	}

	entries, err := svc.LoadHistory("p1")
	if err != nil {
		t.Fatalf("LoadHistory failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
}

func TestService_SaveHistory_RollingMax20(t *testing.T) {
	dir := t.TempDir()
	repo := &stubPluginRepo{plugins: map[string]*plugin.Plugin{
		"p1": {
			Metadata:  plugin.PluginMetadata{ID: "p1", Name: "Plugin 1"},
			Directory: dir,
			Execution: plugin.ExecutionDefinition{Target: filepath.Join(dir, "tool.exe")},
		},
	}}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	for i := 1; i <= 22; i++ {
		if err := svc.SaveHistory("p1", "p1_1", map[string]any{"n": i}); err != nil {
			t.Fatalf("SaveHistory failed: %v", err)
		}
	}

	entries, err := svc.LoadHistory("p1")
	if err != nil {
		t.Fatalf("LoadHistory failed: %v", err)
	}
	if len(entries) != 20 {
		t.Errorf("expected 20 entries, got %d", len(entries))
	}
	if entries[0].FormData["n"].(float64) != 22 {
		t.Errorf("expected newest entry n=22, got %v", entries[0].FormData["n"])
	}
	if entries[19].FormData["n"].(float64) != 3 {
		t.Errorf("expected oldest kept entry n=3, got %v", entries[19].FormData["n"])
	}
}

func TestService_SaveHistory_PluginNotFound(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	svc := NewService(repo, nil, &testBus{}, defaultSettingsProvider())

	err := svc.SaveHistory("missing", "missing_1", map[string]any{})
	if err == nil {
		t.Error("expected error when plugin not found")
	}
}

func TestService_LoadError_TracksScanFailure(t *testing.T) {
	repo := &stubPluginRepo{plugins: make(map[string]*plugin.Plugin)}
	loader := &stubLoader{err: errors.New("permission denied")}
	svc := NewService(repo, loader, &testBus{}, defaultSettingsProvider())

	if err := svc.LoadPlugins(); err == nil {
		t.Fatal("expected LoadPlugins error")
	}
	if svc.LoadError() == "" {
		t.Error("LoadError should describe the failed scan")
	}

	loader.err = nil
	if err := svc.LoadPlugins(); err != nil {
		t.Fatalf("LoadPlugins failed: %v", err)
	}
	if got := svc.LoadError(); got != "" {
		t.Errorf("LoadError = %q after a successful scan", got)
	}
}
