package settings

import (
	"os"
	"path/filepath"
	"testing"

	domainSettings "github.com/cli-tool-center/tool-center/internal/domain/settings"
)

func TestRepository_DefaultSettings(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := NewRepository(tmpFile)

	if err := repo.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	s, err := repo.Get()
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if s.Theme != "system" {
		t.Errorf("expected default theme 'system', got '%s'", s.Theme)
	}
	if s.PluginDirectory != "./plugins" {
		t.Errorf("expected default plugin directory './plugins', got '%s'", s.PluginDirectory)
	}
}

func TestRepository_SaveAndLoad(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := NewRepository(tmpFile)

	s := &domainSettings.Settings{
		Theme:           "light",
		PluginDirectory: "./my-plugins",
		MaxOutputLines:  5000,
		MaxTaskHistory:  50,
	}

	if err := repo.Save(s); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	repo2 := NewRepository(tmpFile)
	if err := repo2.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	loaded, err := repo2.Get()
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if loaded.Theme != "light" {
		t.Errorf("Theme = %s, want light", loaded.Theme)
	}
	if loaded.PluginDirectory != "./my-plugins" {
		t.Errorf("PluginDirectory = %s, want ./my-plugins", loaded.PluginDirectory)
	}
	if loaded.MaxOutputLines != 5000 {
		t.Errorf("MaxOutputLines = %d, want 5000", loaded.MaxOutputLines)
	}
}

func TestRepository_Persistence(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := NewRepository(tmpFile)

	s := &domainSettings.Settings{
		Theme:            "system",
		PluginDirectory:  "./plugins",
		MaxOutputLines:   10000,
		MaxTaskHistory:   100,
		AutoReloadPlugins: true,
	}
	repo.Save(s)

	data, err := os.ReadFile(tmpFile)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("settings file is empty")
	}
}

// When an older settings.json lacks appearance fields (accentColor/fonts, etc.), Load should fall back to defaults
// rather than zero values; the same applies to Runner config explicitly set to null.
func TestRepository_LoadMergesDefaults(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	legacy := `{
  "Theme": "light",
  "PluginDirectory": "./my-plugins",
  "RunnerPaths": null,
  "RunnerOptions": null
}`
	if err := os.WriteFile(tmpFile, []byte(legacy), 0644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	repo := NewRepository(tmpFile)
	if err := repo.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	s, err := repo.Get()
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	if s.Theme != "light" {
		t.Errorf("Theme = %s, want light (from file)", s.Theme)
	}
	if s.AccentColor != "neutral" {
		t.Errorf("AccentColor = %s, want default neutral", s.AccentColor)
	}
	if s.FontFamily != "Geist" || s.MonoFontFamily != "Geist Mono" {
		t.Errorf("FontFamily/MonoFontFamily = %s/%s, want defaults", s.FontFamily, s.MonoFontFamily)
	}
	if s.FontSize != 14 || s.FontWeight != 400 {
		t.Errorf("FontSize/FontWeight = %d/%d, want 14/400", s.FontSize, s.FontWeight)
	}
	if s.RunnerPaths["powershell"] != "powershell" {
		t.Errorf("RunnerPaths not restored to defaults: %#v", s.RunnerPaths)
	}
	if s.RunnerOptions["powershell"] != "-ExecutionPolicy Bypass -File" {
		t.Errorf("RunnerOptions not restored to defaults: %#v", s.RunnerOptions)
	}
}

func TestRepository_ConcurrentAccess(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := NewRepository(tmpFile)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			s, _ := repo.Get()
			s.MaxTaskHistory++
			repo.Save(s)
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}
