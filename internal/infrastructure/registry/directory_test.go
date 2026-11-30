package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// makeRegistry writes a registry directory plus the registries.json that lists it: three files.
func makeRegistry(t *testing.T, dir, name string) {
	t.Helper()
	writeTestFile(t, filepath.Join(dir, name, "registry.json"), `{"schemaVersion":1,"plugins":[]}`)
	writeTestFile(t, filepath.Join(dir, name, "plugin.json"), `{"schemaVersion":"2.0"}`)
	writeTestFile(t, filepath.Join(dir, "registries.json"), `{"schemaVersion":1,"registries":[{"name":"`+name+`"}]}`)
}

func TestInspectDirectory(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")
	empty := t.TempDir()

	state, err := InspectDirectory(oldDir, empty)
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	if state.Same || !state.OldHasData || state.NewHasData {
		t.Errorf("state = %+v", state)
	}

	// The same directory is reported as unchanged.
	state, err = InspectDirectory(oldDir, oldDir)
	if err != nil {
		t.Fatalf("inspect same: %v", err)
	}
	if !state.Same {
		t.Errorf("expected same for %q, got %+v", oldDir, state)
	}

	// A target that already holds data is reported.
	other := t.TempDir()
	makeRegistry(t, other, "community")
	state, err = InspectDirectory(oldDir, other)
	if err != nil {
		t.Fatalf("inspect both: %v", err)
	}
	if !state.OldHasData || !state.NewHasData {
		t.Errorf("state = %+v", state)
	}

	// Missing and empty values hold no data.
	state, err = InspectDirectory(filepath.Join(oldDir, "missing"), empty)
	if err != nil || state.OldHasData {
		t.Errorf("missing old dir: state = %+v, err = %v", state, err)
	}
	state, err = InspectDirectory("", empty)
	if err != nil || state.OldHasData {
		t.Errorf("empty old dir: state = %+v, err = %v", state, err)
	}
}

func TestMigrateDirectory_CopyKeepsOldData(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")
	writeTestFile(t, filepath.Join(oldDir, "notes.txt"), "keep me")
	newDir := filepath.Join(t.TempDir(), "registry")

	result, err := MigrateDirectory(oldDir, newDir, domainRegistry.MigrationCopy)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if result.Migrated != 3 || result.Skipped != 0 || result.Deleted != 0 {
		t.Fatalf("result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(newDir, "official", "registry.json")); err != nil {
		t.Errorf("registry data not copied: %v", err)
	}
	if got := readTestFile(t, filepath.Join(newDir, "registries.json")); !strings.Contains(got, "official") {
		t.Errorf("registries.json = %q", got)
	}
	// Copy modes keep the old directory untouched, including unrelated files.
	if _, err := os.Stat(filepath.Join(oldDir, "official")); err != nil {
		t.Errorf("copy must keep the old data: %v", err)
	}
	if got := readTestFile(t, filepath.Join(oldDir, "notes.txt")); got != "keep me" {
		t.Errorf("unrelated file was touched: %q", got)
	}
	// Unrelated files are not copied.
	if _, err := os.Stat(filepath.Join(newDir, "notes.txt")); !os.IsNotExist(err) {
		t.Errorf("unrelated file was copied: %v", err)
	}
}

func TestMigrateDirectory_CopySkipAndOverwrite(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")
	newDir := t.TempDir()
	conflict := filepath.Join(newDir, "official", "plugin.json")
	writeTestFile(t, conflict, "existing")

	result, err := MigrateDirectory(oldDir, newDir, domainRegistry.MigrationCopySkip)
	if err != nil {
		t.Fatalf("migrate skip: %v", err)
	}
	if result.Skipped != 1 {
		t.Errorf("skipped = %d, want 1 (%+v)", result.Skipped, result)
	}
	if got := readTestFile(t, conflict); got != "existing" {
		t.Errorf("copy-skip replaced the existing file: %q", got)
	}
	if _, err := os.Stat(filepath.Join(newDir, "official", "registry.json")); err != nil {
		t.Errorf("missing file was not copied: %v", err)
	}

	result, err = MigrateDirectory(oldDir, newDir, domainRegistry.MigrationCopyOverwrite)
	if err != nil {
		t.Fatalf("migrate overwrite: %v", err)
	}
	if result.Skipped != 0 || result.Migrated != 3 {
		t.Errorf("result = %+v", result)
	}
	if got := readTestFile(t, conflict); !strings.Contains(got, "schemaVersion") {
		t.Errorf("copy-overwrite kept the existing file: %q", got)
	}
}

func TestMigrateDirectory_CopyDeleteRemovesTheOldDirectory(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")
	writeTestFile(t, filepath.Join(oldDir, "notes.txt"), "keep me")
	newDir := t.TempDir()

	result, err := MigrateDirectory(oldDir, newDir, domainRegistry.MigrationCopyDelete)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if result.Deleted != 4 {
		t.Errorf("deleted = %d, want 4 (%+v)", result.Deleted, result)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Errorf("the old directory should be gone, err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(newDir, "official", "plugin.json")); err != nil {
		t.Errorf("data was not copied before deleting: %v", err)
	}
}

func TestMigrateDirectory_DeleteOnlyRemovesTheOldDirectory(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")
	writeTestFile(t, filepath.Join(oldDir, "notes.txt"), "keep me")
	newDir := filepath.Join(t.TempDir(), "registry")

	result, err := MigrateDirectory(oldDir, newDir, domainRegistry.MigrationDeleteOnly)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if result.Migrated != 0 || result.Deleted != 4 {
		t.Errorf("result = %+v", result)
	}
	if _, err := os.Stat(newDir); !os.IsNotExist(err) {
		t.Errorf("delete-only must not create the target, err = %v", err)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Errorf("the old directory should be gone, err = %v", err)
	}
}

func TestMigrateDirectory_RefusesToDeleteTheWorkingDirectory(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")
	t.Chdir(oldDir)

	if _, err := MigrateDirectory(oldDir, filepath.Join(t.TempDir(), "target"), domainRegistry.MigrationDeleteOnly); err == nil {
		t.Fatal("deleting the working directory should be refused")
	}
	if _, err := os.Stat(filepath.Join(oldDir, "official")); err != nil {
		t.Errorf("a refused delete must not touch the directory: %v", err)
	}
}

func TestMigrateDirectory_RejectsInvalidInput(t *testing.T) {
	oldDir := t.TempDir()
	makeRegistry(t, oldDir, "official")

	if _, err := MigrateDirectory(oldDir, filepath.Join(oldDir, "nested"), domainRegistry.MigrationCopy); err == nil {
		t.Error("a target inside the source should be rejected")
	}
	parent := t.TempDir()
	inner := filepath.Join(parent, "registry")
	makeRegistry(t, inner, "official")
	if _, err := MigrateDirectory(inner, parent, domainRegistry.MigrationCopy); err == nil {
		t.Error("a source inside the target should be rejected")
	}
	if _, err := MigrateDirectory(oldDir, oldDir, domainRegistry.MigrationCopy); err == nil {
		t.Error("the same directory should be rejected")
	}
	if _, err := MigrateDirectory(oldDir, t.TempDir(), domainRegistry.MigrationMode("unknown")); err == nil {
		t.Error("an unknown mode should be rejected")
	}

	empty := t.TempDir()
	writeTestFile(t, filepath.Join(empty, "notes.txt"), "no registry here")
	if _, err := MigrateDirectory(empty, filepath.Join(t.TempDir(), "target"), domainRegistry.MigrationCopy); err == nil {
		t.Error("a directory without registry data should be rejected")
	}
}
