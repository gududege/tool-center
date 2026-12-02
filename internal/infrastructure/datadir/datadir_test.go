package datadir

import (
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestInspect(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	writeFile(t, filepath.Join(oldDir, "plugins", "p1", "plugin.json"), "{}")

	state, err := Inspect(oldDir, newDir)
	if err != nil {
		t.Fatalf("Inspect: %v", err)
	}
	if state.Same || !state.OldHasData || state.NewHasData {
		t.Fatalf("state = %+v", state)
	}

	same, err := Inspect(oldDir, oldDir)
	if err != nil {
		t.Fatalf("Inspect same: %v", err)
	}
	if !same.Same {
		t.Fatalf("Same = false for identical directories")
	}
}

func TestMigrateCopy(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	writeFile(t, filepath.Join(oldDir, "plugins", "p1", "plugin.json"), "{}")
	writeFile(t, filepath.Join(oldDir, "registry", "r1", "registry.json"), "{}")
	writeFile(t, filepath.Join(oldDir, "log", "application.log"), "{}\n")

	result, err := Migrate(oldDir, newDir, ModeCopy)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if result.Migrated != 3 {
		t.Errorf("Migrated = %d, want 3", result.Migrated)
	}
	for _, path := range []string{
		filepath.Join(newDir, "plugins", "p1", "plugin.json"),
		filepath.Join(newDir, "registry", "r1", "registry.json"),
		filepath.Join(newDir, "log", "application.log"),
	} {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("missing %s: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(oldDir, "plugins")); err != nil {
		t.Errorf("copy must keep the old data: %v", err)
	}
}

func TestMigrateOverwriteClearsTarget(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	writeFile(t, filepath.Join(oldDir, "plugins", "p1", "plugin.json"), "{}")
	writeFile(t, filepath.Join(newDir, "plugins", "stale", "plugin.json"), "{}")

	result, err := Migrate(oldDir, newDir, ModeOverwrite)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if result.Deleted != 1 {
		t.Errorf("Deleted = %d, want 1", result.Deleted)
	}
	if _, err := os.Stat(filepath.Join(newDir, "plugins", "stale")); !os.IsNotExist(err) {
		t.Errorf("stale target data should be gone")
	}
	if _, err := os.Stat(filepath.Join(newDir, "plugins", "p1", "plugin.json")); err != nil {
		t.Errorf("old data should be copied: %v", err)
	}
}

func TestMigrateCopyDelete(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	writeFile(t, filepath.Join(oldDir, "plugins", "p1", "plugin.json"), "{}")

	result, err := Migrate(oldDir, newDir, ModeCopyDelete)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if result.Migrated != 1 || result.Deleted != 1 {
		t.Errorf("result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(oldDir, "plugins")); !os.IsNotExist(err) {
		t.Errorf("old managed directory should be gone")
	}
	if _, err := os.Stat(filepath.Join(newDir, "plugins", "p1", "plugin.json")); err != nil {
		t.Errorf("copied file missing: %v", err)
	}
}

func TestMigrateSkip(t *testing.T) {
	oldDir := t.TempDir()
	newDir := t.TempDir()
	writeFile(t, filepath.Join(oldDir, "plugins", "p1", "plugin.json"), "{}")

	result, err := Migrate(oldDir, newDir, ModeSkip)
	if err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if result != (Result{}) {
		t.Errorf("skip result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(newDir, "plugins")); !os.IsNotExist(err) {
		t.Errorf("skip must not copy anything")
	}
}

func TestMigrateRejectsNestedDirectories(t *testing.T) {
	oldDir := t.TempDir()
	newDir := filepath.Join(oldDir, "nested")
	if _, err := Migrate(oldDir, newDir, ModeCopy); err == nil {
		t.Fatal("expected an error for a target inside the source")
	}
}
