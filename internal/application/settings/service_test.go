package settings

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gududege/tool-center/internal/domain/settings"
	infraSettings "github.com/gududege/tool-center/internal/infrastructure/persistence/settings"
)

func TestService_GetSettings(t *testing.T) {
	repo := infraSettings.NewRepository(filepath.Join(t.TempDir(), "settings.json"))
	svc := NewService(repo)

	s, err := svc.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if s == nil {
		t.Fatal("expected non-nil settings")
	}
	if s.Theme != "system" {
		t.Errorf("Theme = %s, want system", s.Theme)
	}
}

func TestService_SaveSettings(t *testing.T) {
	repo := infraSettings.NewRepository(filepath.Join(t.TempDir(), "settings.json"))
	svc := NewService(repo)

	s := &settings.Settings{
		Theme:           "light",
		PluginDirectory: "./custom-plugins",
		MaxOutputLines:  5000,
		MaxTaskHistory:  50,
	}

	if err := svc.SaveSettings(s); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	got, _ := svc.GetSettings()
	if got.Theme != "light" {
		t.Errorf("Theme = %s, want light", got.Theme)
	}
	if got.PluginDirectory != "./custom-plugins" {
		t.Errorf("PluginDirectory = %s, want ./custom-plugins", got.PluginDirectory)
	}
}

func TestService_RoundTrip(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := infraSettings.NewRepository(tmpFile)
	svc := NewService(repo)

	s1, _ := svc.GetSettings()
	s1.Theme = "light"
	s1.MaxOutputLines = 2000
	svc.SaveSettings(s1)

	s2, _ := svc.GetSettings()
	if s2.Theme != "light" {
		t.Errorf("Theme = %s, want light", s2.Theme)
	}
	if s2.MaxOutputLines != 2000 {
		t.Errorf("MaxOutputLines = %d, want 2000", s2.MaxOutputLines)
	}
}

func TestService_FilePersistence(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")

	repo1 := infraSettings.NewRepository(tmpFile)
	svc1 := NewService(repo1)
	svc1.SaveSettings(&settings.Settings{
		Theme:           "light",
		PluginDirectory: "./my-plugins",
	})
	data1, _ := os.ReadFile(tmpFile)
	if len(data1) == 0 {
		t.Fatal("settings file should not be empty after save")
	}

	repo2 := infraSettings.NewRepository(tmpFile)
	repo2.Load()
	svc2 := NewService(repo2)
	loaded, _ := svc2.GetSettings()
	if loaded.Theme != "light" {
		t.Errorf("Theme = %s, want light", loaded.Theme)
	}
	if loaded.PluginDirectory != "./my-plugins" {
		t.Errorf("PluginDirectory = %s, want ./my-plugins", loaded.PluginDirectory)
	}
}

func TestService_UpdateOpenTabs_LeavesOtherFieldsAlone(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := infraSettings.NewRepository(tmpFile)
	svc := NewService(repo)

	if err := svc.SaveSettings(&settings.Settings{
		Theme:             "dark",
		AccentColor:       "violet",
		PluginDirectory:   "./plugins",
		RegistryDirectory: "./registry",
		Language:          "zh",
	}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	tabs := []settings.OpenTab{
		{ID: "tab-1", PluginID: "tcping", Name: "tcping_1", FormData: map[string]any{"host": "example.com"}},
		{ID: "tab-2", PluginID: "tcping", Name: "tcping_2", FormData: map[string]any{"host": "localhost"}},
	}
	if err := svc.UpdateOpenTabs(tabs, "tab-2"); err != nil {
		t.Fatalf("UpdateOpenTabs failed: %v", err)
	}

	got, _ := svc.GetSettings()
	if got.Theme != "dark" || got.AccentColor != "violet" || got.Language != "zh" {
		t.Errorf("UpdateOpenTabs changed unrelated settings: %+v", got)
	}
	if len(got.OpenTabs) != 2 || got.ActiveTabID != "tab-2" {
		t.Fatalf("OpenTabs = %+v, ActiveTabID = %q", got.OpenTabs, got.ActiveTabID)
	}
	if got.OpenTabs[0].Name != "tcping_1" || got.OpenTabs[0].FormData["host"] != "example.com" {
		t.Errorf("OpenTabs[0] = %+v", got.OpenTabs[0])
	}

	// A later generic save (appearance change) must keep the tabs.
	got.Theme = "light"
	if err := svc.SaveSettings(got); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}
	after, _ := svc.GetSettings()
	if len(after.OpenTabs) != 2 || after.ActiveTabID != "tab-2" {
		t.Errorf("generic save dropped open tabs: %+v", after.OpenTabs)
	}

	// Tabs survive a reload from disk.
	reloaded := infraSettings.NewRepository(tmpFile)
	if err := reloaded.Load(); err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	fromDisk, _ := reloaded.Get()
	if len(fromDisk.OpenTabs) != 2 || fromDisk.OpenTabs[1].Name != "tcping_2" {
		t.Errorf("tabs not persisted: %+v", fromDisk.OpenTabs)
	}
}

func TestService_UpdateWindowSize_LeavesTabsAlone(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	repo := infraSettings.NewRepository(tmpFile)
	svc := NewService(repo)

	if err := svc.UpdateOpenTabs([]settings.OpenTab{
		{ID: "tab-1", PluginID: "p1", Name: "p1_1", FormData: map[string]any{"a": 1}},
	}, "tab-1"); err != nil {
		t.Fatalf("UpdateOpenTabs failed: %v", err)
	}
	if err := svc.UpdateWindowSize(1440, 900); err != nil {
		t.Fatalf("UpdateWindowSize failed: %v", err)
	}

	got, _ := svc.GetSettings()
	if got.WindowWidth != 1440 || got.WindowHeight != 900 {
		t.Errorf("window size = %dx%d", got.WindowWidth, got.WindowHeight)
	}
	if len(got.OpenTabs) != 1 || got.ActiveTabID != "tab-1" {
		t.Errorf("window size save dropped tabs: %+v", got.OpenTabs)
	}
}

func TestService_UpdateOpenTabs_SanitizesInput(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	svc := NewService(infraSettings.NewRepository(tmpFile))

	longName := strings.Repeat("名", 80)
	tabs := []settings.OpenTab{
		{ID: "tab-1", PluginID: "p1", Name: "p1_1", FormData: map[string]any{"a": 1}},
		{ID: "tab-1", PluginID: "p1", Name: "duplicate id", FormData: map[string]any{"a": 2}},
		{ID: "", PluginID: " p2 ", Name: "  ", FormData: map[string]any{"b": 1}},
		{ID: "tab-9", PluginID: "   ", Name: "orphan", FormData: map[string]any{}},
		{ID: "tab-10", PluginID: "p3", Name: longName, FormData: nil},
	}
	if err := svc.UpdateOpenTabs(tabs, "tab-1"); err != nil {
		t.Fatalf("UpdateOpenTabs failed: %v", err)
	}

	got, _ := svc.GetSettings()
	if len(got.OpenTabs) != 4 {
		t.Fatalf("expected 4 tabs (orphan dropped), got %d: %+v", len(got.OpenTabs), got.OpenTabs)
	}
	ids := map[string]bool{}
	for _, tab := range got.OpenTabs {
		if tab.PluginID == "" {
			t.Errorf("empty plugin id survived: %+v", tab)
		}
		if ids[tab.ID] {
			t.Errorf("duplicate id survived: %q", tab.ID)
		}
		ids[tab.ID] = true
	}
	if got.OpenTabs[0].Name != "p1_1" || got.OpenTabs[0].ID != "tab-1" {
		t.Errorf("first tab changed: %+v", got.OpenTabs[0])
	}
	if got.OpenTabs[1].ID == "tab-1" {
		t.Errorf("duplicate id was not repaired: %+v", got.OpenTabs[1])
	}
	if got.OpenTabs[2].PluginID != "p2" || got.OpenTabs[2].Name != "p2_1" {
		t.Errorf("trimmed/generated tab = %+v", got.OpenTabs[2])
	}
	if utf8.RuneCountInString(got.OpenTabs[3].Name) != 64 {
		t.Errorf("long name not clipped: %d runes", utf8.RuneCountInString(got.OpenTabs[3].Name))
	}
	if got.ActiveTabID != "tab-1" {
		t.Errorf("ActiveTabID = %q", got.ActiveTabID)
	}
}

func TestService_UpdateSettings_DiscardsOnError(t *testing.T) {
	tmpFile := filepath.Join(t.TempDir(), "settings.json")
	svc := NewService(infraSettings.NewRepository(tmpFile))

	if err := svc.UpdateSettings(func(cfg *settings.Settings) error {
		cfg.Theme = "dark"
		return errors.New("rejected")
	}); err == nil {
		t.Fatal("expected mutate error")
	}

	got, _ := svc.GetSettings()
	if got.Theme != "system" {
		t.Errorf("failed update was persisted: Theme = %q", got.Theme)
	}
}
