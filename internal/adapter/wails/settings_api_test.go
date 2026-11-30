package wails

import (
	"errors"
	"path/filepath"
	"testing"

	appSettings "github.com/gududege/tool-center/internal/application/settings"
	infraSettings "github.com/gududege/tool-center/internal/infrastructure/persistence/settings"
)

func newTestSettingsApi(t *testing.T, running int) (*SettingsApi, *appSettings.Service) {
	return newTestSettingsApiWith(t, func() (int, error) { return running, nil }, func() bool { return false })
}

func newTestSettingsApiWith(t *testing.T, runningTasks func() (int, error), registryBusy func() bool) (*SettingsApi, *appSettings.Service) {
	t.Helper()
	repo := infraSettings.NewRepository(filepath.Join(t.TempDir(), "settings.json"))
	svc := appSettings.NewService(repo)
	api := NewSettingsApi(svc, runningTasks, registryBusy)
	return api, svc
}

func TestSaveSettings_RefusesDirectoryChangeWhileTaskActive(t *testing.T) {
	api, svc := newTestSettingsApi(t, 2)

	dto := SettingsDto{
		Theme:             "dark",
		PluginDirectory:   "./other-plugins",
		RegistryDirectory: "./registry",
	}
	err := api.SaveSettings(dto)
	if err == nil {
		t.Fatal("expected error while a task is running")
	}

	stored, _ := svc.GetSettings()
	if stored.PluginDirectory != "./plugins" {
		t.Errorf("PluginDirectory = %q, want the old value", stored.PluginDirectory)
	}
	if stored.Theme != "system" {
		t.Errorf("Theme = %q, directory change should have been rejected entirely", stored.Theme)
	}
}

func TestSaveSettings_RefusesRegistryDirectoryChangeWhileTaskActive(t *testing.T) {
	api, _ := newTestSettingsApi(t, 1)

	dto := SettingsDto{
		Theme:             "dark",
		PluginDirectory:   "./plugins",
		RegistryDirectory: "./other-registry",
	}
	if err := api.SaveSettings(dto); err == nil {
		t.Fatal("expected error while a task is running")
	}
}

func TestSaveSettings_AllowsNonDirectoryChangeWhileTaskActive(t *testing.T) {
	api, svc := newTestSettingsApi(t, 3)

	if err := api.SaveSettings(SettingsDto{
		Theme:             "dark",
		PluginDirectory:   "./plugins",
		RegistryDirectory: "./registry",
	}); err != nil {
		t.Fatalf("appearance change should be allowed while a task runs: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.Theme != "dark" {
		t.Errorf("Theme = %q, want dark", stored.Theme)
	}
}

func TestSaveSettings_AllowsDirectoryChangeWithoutActiveTasks(t *testing.T) {
	api, svc := newTestSettingsApi(t, 0)

	if err := api.SaveSettings(SettingsDto{
		Theme:             "system",
		PluginDirectory:   "./other-plugins",
		RegistryDirectory: "./registry",
	}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.PluginDirectory != "./other-plugins" {
		t.Errorf("PluginDirectory = %q, want ./other-plugins", stored.PluginDirectory)
	}
}

func TestSaveSettings_EmptyDirectoriesMeanUnchanged(t *testing.T) {
	api, svc := newTestSettingsApi(t, 1)

	// Older frontend payloads may omit the directories; that must not look like a change.
	if err := api.SaveSettings(SettingsDto{Theme: "light"}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.PluginDirectory != "./plugins" || stored.RegistryDirectory != "./registry" {
		t.Errorf("directories = %q/%q, want defaults", stored.PluginDirectory, stored.RegistryDirectory)
	}
}

func TestSaveSettings_KeepsOpenTabsWrittenSeparately(t *testing.T) {
	api, svc := newTestSettingsApi(t, 0)

	tabs := []OpenTabDto{
		{ID: "tab-1", PluginID: "p1", Name: "p1_1", FormData: map[string]any{"a": 1}},
		{ID: "tab-2", PluginID: "p1", Name: "p1_2", FormData: map[string]any{"a": 2}},
	}
	if err := api.SaveOpenTabs(tabs, "tab-2"); err != nil {
		t.Fatalf("SaveOpenTabs failed: %v", err)
	}

	// A settings save built from a frontend copy that does not know about the tabs must not drop them.
	if err := api.SaveSettings(SettingsDto{Theme: "light"}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	stored, _ := svc.GetSettings()
	if len(stored.OpenTabs) != 2 || stored.ActiveTabID != "tab-2" {
		t.Fatalf("tabs = %+v, active = %q", stored.OpenTabs, stored.ActiveTabID)
	}

	dto, err := api.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if len(dto.OpenTabs) != 2 || dto.OpenTabs[1].Name != "p1_2" || dto.ActiveTabID != "tab-2" {
		t.Errorf("GetSettings tabs = %+v, active = %q", dto.OpenTabs, dto.ActiveTabID)
	}
}

func TestSaveSettings_KeepsTabsAndWindowSizeWrittenSeparately(t *testing.T) {
	api, svc := newTestSettingsApi(t, 0)

	if err := svc.UpdateWindowSize(1440, 900); err != nil {
		t.Fatalf("UpdateWindowSize failed: %v", err)
	}
	if err := api.SaveOpenTabs([]OpenTabDto{{ID: "tab-1", PluginID: "p1", Name: "p1_1"}}, "tab-1"); err != nil {
		t.Fatalf("SaveOpenTabs failed: %v", err)
	}

	// The DTO carries neither tabs nor window size; the atomic update must leave both untouched.
	if err := api.SaveSettings(SettingsDto{Theme: "light", PluginDirectory: "./plugins", RegistryDirectory: "./registry"}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.WindowWidth != 1440 || stored.WindowHeight != 900 {
		t.Errorf("window size = %dx%d, want 1440x900", stored.WindowWidth, stored.WindowHeight)
	}
	if len(stored.OpenTabs) != 1 || stored.ActiveTabID != "tab-1" {
		t.Errorf("tabs = %+v, active = %q", stored.OpenTabs, stored.ActiveTabID)
	}
}

func TestSaveSettings_RefusesWhenTaskCountFails(t *testing.T) {
	repo := infraSettings.NewRepository(filepath.Join(t.TempDir(), "settings.json"))
	svc := appSettings.NewService(repo)
	api := NewSettingsApi(svc, func() (int, error) { return 0, errors.New("task repository unavailable") }, nil)

	err := api.SaveSettings(SettingsDto{PluginDirectory: "./other", RegistryDirectory: "./registry"})
	if err == nil {
		t.Fatal("expected error when the task count cannot be determined")
	}

	stored, _ := svc.GetSettings()
	if stored.PluginDirectory != "./plugins" {
		t.Errorf("directory changed despite unknown task count: %q", stored.PluginDirectory)
	}
}

func TestSaveSettings_RefusesDirectoryChangeWhileRegistryOperationBusy(t *testing.T) {
	api, svc := newTestSettingsApiWith(t, func() (int, error) { return 0, nil }, func() bool { return true })

	err := api.SaveSettings(SettingsDto{PluginDirectory: "./other", RegistryDirectory: "./registry"})
	if err == nil {
		t.Fatal("expected error while an install or pull is in flight")
	}

	stored, _ := svc.GetSettings()
	if stored.PluginDirectory != "./plugins" {
		t.Errorf("PluginDirectory = %q, want the old value", stored.PluginDirectory)
	}
}

func TestSaveSettings_AllowsNonDirectoryChangeWhileRegistryOperationBusy(t *testing.T) {
	api, svc := newTestSettingsApiWith(t, func() (int, error) { return 0, nil }, func() bool { return true })

	if err := api.SaveSettings(SettingsDto{
		Theme:             "dark",
		PluginDirectory:   "./plugins",
		RegistryDirectory: "./registry",
	}); err != nil {
		t.Fatalf("appearance change should be allowed while an install runs: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.Theme != "dark" {
		t.Errorf("Theme = %q, want dark", stored.Theme)
	}
}
