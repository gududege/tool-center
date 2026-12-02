package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	domainSettings "github.com/gududege/tool-center/internal/domain/settings"
)

func TestPrepareRuntimePaths(t *testing.T) {
	paths, issue := prepareRuntimePaths()
	if issue != nil {
		t.Fatalf("prepareRuntimePaths() issue = %v", issue)
	}
	if paths.BaseDir == "" {
		t.Fatal("BaseDir is empty")
	}
	if paths.SettingsPath != filepath.Join(paths.BaseDir, "settings.json") {
		t.Errorf("SettingsPath = %q, want it below BaseDir", paths.SettingsPath)
	}
	if !paths.Writable {
		t.Error("Writable = false, want true for the test binary directory")
	}
}

func TestApplyDataDirectoryCreatesTree(t *testing.T) {
	base := t.TempDir()
	paths := RuntimePaths{BaseDir: base}
	cfg := domainSettings.DefaultSettings()
	cfg.DataDirectory = "./mydata"

	if issue := paths.applyDataDirectory(cfg); issue != nil {
		t.Fatalf("applyDataDirectory() issue = %v", issue)
	}

	wantData := filepath.Join(base, "mydata")
	if paths.DataDirectory != wantData {
		t.Errorf("DataDirectory = %q, want %q", paths.DataDirectory, wantData)
	}
	for _, dir := range []string{
		wantData,
		filepath.Join(wantData, "plugins"),
		filepath.Join(wantData, "registry"),
		filepath.Join(wantData, "log"),
	} {
		info, err := os.Stat(dir)
		if err != nil {
			t.Fatalf("stat %s: %v", dir, err)
		}
		if !info.IsDir() {
			t.Fatalf("%s is not a directory", dir)
		}
	}
}

func TestApplyDataDirectoryAbsolute(t *testing.T) {
	base := t.TempDir()
	abs := t.TempDir()
	paths := RuntimePaths{BaseDir: base}
	cfg := domainSettings.DefaultSettings()
	cfg.DataDirectory = abs

	if issue := paths.applyDataDirectory(cfg); issue != nil {
		t.Fatalf("applyDataDirectory() issue = %v", issue)
	}
	if paths.DataDirectory != abs {
		t.Errorf("DataDirectory = %q, want %q", paths.DataDirectory, abs)
	}
}

func TestApplyDataDirectoryReportsFailure(t *testing.T) {
	base := t.TempDir()
	// A regular file where the data directory should go makes MkdirAll fail.
	if err := os.WriteFile(filepath.Join(base, "data"), []byte("x"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	paths := RuntimePaths{BaseDir: base}
	cfg := domainSettings.DefaultSettings()

	if issue := paths.applyDataDirectory(cfg); issue == nil {
		t.Fatal("expected an issue when the data directory cannot be created")
	}
}
