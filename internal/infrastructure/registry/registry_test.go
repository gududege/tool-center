package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func checksum(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

// localManifest writes a manifest snapshot and returns its path.
func localManifest(t *testing.T, base, id, version string) string {
	t.Helper()
	path := filepath.Join(base, "plugins", id, "manifest.json")
	writeFile(t, path, fmt.Sprintf(`{"schemaVersion":"1.0","id":%q,"version":%q,"artifacts":[]}`, id, version))
	return path
}

func TestLoader_KeepsRegistriesSeparateAndSkipsBrokenEntries(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "a", "registry.json"), `{
  "schemaVersion": 1,
  "plugins": [
    {"id": "foo", "name": "Foo A", "version": "1.0.0", "platforms": ["any"], "manifest": "plugins/foo/manifest.json"}
  ]
}`)
	localManifest(t, filepath.Join(root, "a"), "foo", "1.0.0")
	writeFile(t, filepath.Join(root, "b", "registry.json"), `{
  "schemaVersion": 1,
  "plugins": [
    {"id": "foo", "name": "Foo B", "version": "2.0.0", "platforms": ["any"], "manifest": "plugins/foo/manifest.json"},
    {"id": "bar", "version": "1.0.0", "platforms": ["any"], "manifest": "plugins/bar/manifest.json"},
    {"id": "no-platforms", "version": "1.0.0", "platforms": [], "manifest": "plugins/bar/manifest.json"}
  ]
}`)
	localManifest(t, filepath.Join(root, "b"), "foo", "2.0.0")
	localManifest(t, filepath.Join(root, "b"), "bar", "1.0.0")
	writeFile(t, filepath.Join(root, ".git", "registry.json"), `{"schemaVersion": 1, "plugins": [
  {"id": "ghost", "version": "1.0.0", "platforms": ["any"], "manifest": "m.json"}
]}`)
	writeFile(t, filepath.Join(root, "c", "registry.json"), `{"schemaVersion": 99, "plugins": []}`)

	entries, issues, err := NewLoader().Load(root)
	if err != nil {
		t.Fatalf("load: %v", err)
	}

	// The two "foo" entries are separate plugins from separate registries and must both appear.
	if len(entries) != 3 {
		t.Fatalf("entries = %+v, want foo from a, foo from b and bar", entries)
	}
	var versions []string
	for _, entry := range entries {
		if entry.ID == "foo" {
			versions = append(versions, entry.Version)
		}
		if !filepath.IsAbs(entry.Manifest) {
			t.Errorf("manifest %q is not absolute", entry.Manifest)
		}
	}
	if strings.Join(versions, ",") != "1.0.0,2.0.0" {
		t.Errorf("foo versions = %v, want both registries in walk order", versions)
	}
	for _, entry := range entries {
		if entry.ID == "foo" && entry.Version == "1.0.0" && entry.Name != "Foo A" {
			t.Errorf("name = %q, want Foo A", entry.Name)
		}
	}
	for _, entry := range entries {
		if entry.ID == "ghost" {
			t.Error("registry inside a hidden directory must be ignored")
		}
	}

	codes := make(map[string]int, len(issues))
	for _, issue := range issues {
		codes[issue.Code]++
	}
	if codes[domainRegistry.IssueInvalidEntry] != 1 {
		t.Errorf("invalid-entry issues = %d, want 1 (%v)", codes[domainRegistry.IssueInvalidEntry], issues)
	}
	if codes[domainRegistry.IssueInvalidRegistry] != 1 {
		t.Errorf("invalid-registry issues = %d, want 1 (%v)", codes[domainRegistry.IssueInvalidRegistry], issues)
	}
	if codes[domainRegistry.IssueDuplicateID] != 0 {
		t.Errorf("cross-registry ids must not count as duplicates: %v", issues)
	}
}

func TestLoader_ReportsDuplicateIDsInsideOneRegistry(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "one", "registry.json"), `{"schemaVersion": 1, "plugins": [
  {"id": "demo", "version": "1.0.0", "platforms": ["any"], "manifest": "plugins/demo/manifest.json"},
  {"id": "demo", "version": "2.0.0", "platforms": ["any"], "manifest": "plugins/demo/manifest.json"}
]}`)
	localManifest(t, filepath.Join(root, "one"), "demo", "1.0.0")

	entries, issues, err := NewLoader().Load(root)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(entries) != 1 || entries[0].Version != "1.0.0" {
		t.Fatalf("entries = %+v, want the first demo only", entries)
	}
	if len(issues) != 1 || issues[0].Code != domainRegistry.IssueDuplicateID {
		t.Fatalf("issues = %+v, want one duplicate_id issue", issues)
	}
}

func TestLoader_ReportsOutdatedManifestSnapshots(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "old", "registry.json"), `{"schemaVersion": 1, "plugins": [
  {"id": "remote", "version": "1.0.0", "platforms": ["any"], "manifest": "https://example.com/m.json"},
  {"id": "absolute", "version": "1.0.0", "platforms": ["any"], "manifest": "/tmp/m.json"},
  {"id": "missing", "version": "1.0.0", "platforms": ["any"], "manifest": "plugins/missing/manifest.json"}
]}`)

	entries, issues, err := NewLoader().Load(root)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("entries = %+v, want none", entries)
	}
	if len(issues) != 3 {
		t.Fatalf("issues = %+v, want 3 outdated entries", issues)
	}
	for _, issue := range issues {
		if issue.Code != domainRegistry.IssueOutdated {
			t.Errorf("issue %+v is not an outdated issue", issue)
		}
	}
}

func TestLoader_ErrorsWhenDirectoryIsMissing(t *testing.T) {
	if _, _, err := NewLoader().Load(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("expected an error for a missing registry directory")
	}
}

func installFixture(t *testing.T, pluginJSON, artifact string) (domainRegistry.Entry, string) {
	t.Helper()
	repo := t.TempDir()
	pluginDir := t.TempDir()
	pluginRoot := filepath.Join(repo, "plugins", "demo")
	writeFile(t, filepath.Join(pluginRoot, "plugin.json"), pluginJSON)
	writeFile(t, filepath.Join(pluginRoot, "demo.sh"), artifact)

	manifest := fmt.Sprintf(`{
  "schemaVersion": "1.0",
  "id": "demo",
  "version": "1.0.0",
  "artifacts": [
    {
      "platforms": ["any"],
      "files": {
        "plugin.json": {"url": "plugin.json", "sha256": "%s"},
        "demo.sh": {"url": "demo.sh", "sha256": "%s"}
      }
    }
  ]
}`, checksum(pluginJSON), checksum(artifact))
	manifestPath := filepath.Join(pluginRoot, "manifest.json")
	writeFile(t, manifestPath, manifest)

	entry := domainRegistry.Entry{
		ID:        "demo",
		Version:   "1.0.0",
		Platforms: []string{"any"},
		Manifest:  manifestPath,
		Source:    filepath.Join(repo, "registry.json"),
	}
	return entry, pluginDir
}

func TestInstaller_InstallsFilesAndWritesRecord(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	artifact := "#!/bin/sh\necho hello\n"
	entry, pluginDir := installFixture(t, pluginJSON, artifact)

	record, err := NewInstaller(nil).Install(pluginDir, entry, "official")
	if err != nil {
		t.Fatalf("install: %v", err)
	}

	if record.Version != "1.0.0" || record.ID != "demo" || record.RegistryName != "official" {
		t.Errorf("record = %+v", record)
	}
	if got := readFile(t, filepath.Join(pluginDir, "demo", "plugin.json")); got != pluginJSON {
		t.Errorf("installed plugin.json = %q", got)
	}
	if got := readFile(t, filepath.Join(pluginDir, "demo", "demo.sh")); got != artifact {
		t.Errorf("installed demo.sh = %q", got)
	}

	stored, err := ReadInstallRecord(filepath.Join(pluginDir, "demo"))
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	if stored.Files["demo.sh"] != checksum(artifact) {
		t.Errorf("record files = %v", stored.Files)
	}
	if stored.RegistryName != "official" {
		t.Errorf("stored registry name = %q", stored.RegistryName)
	}

	// No staging directory may survive a successful install.
	staging, err := filepath.Glob(filepath.Join(pluginDir, "demo", ".staging-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(staging) != 0 {
		t.Errorf("staging dirs left behind: %v", staging)
	}
}

func TestInstaller_CommitGuardBlocksReplacement(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	artifact := "#!/bin/sh\necho hello\n"
	entry, pluginDir := installFixture(t, pluginJSON, artifact)

	busyErr := errors.New("plugin demo is running")
	installer := NewInstaller(nil, WithCommitGuard(func(pluginID string) error {
		if pluginID != "demo" {
			t.Errorf("guard pluginID = %q, want demo", pluginID)
		}
		return busyErr
	}))

	if _, err := installer.Install(pluginDir, entry, "official"); !errors.Is(err, busyErr) {
		t.Fatalf("install error = %v, want the guard error", err)
	}

	// Nothing may be written: no plugin.json, no install record, no staging leftovers.
	if _, err := os.Stat(filepath.Join(pluginDir, "demo", "plugin.json")); !os.IsNotExist(err) {
		t.Errorf("plugin.json was written despite the guard: %v", err)
	}
	if _, err := ReadInstallRecord(filepath.Join(pluginDir, "demo")); err == nil {
		t.Error("install record was written despite the guard")
	}
	staging, err := filepath.Glob(filepath.Join(pluginDir, "demo", ".staging-*"))
	if err != nil {
		t.Fatal(err)
	}
	if len(staging) != 0 {
		t.Errorf("staging dirs left behind: %v", staging)
	}
}

func TestInstaller_RejectsChecksumMismatchAndKeepsPreviousInstall(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	entry, pluginDir := installFixture(t, pluginJSON, "v1")
	if _, err := NewInstaller(nil).Install(pluginDir, entry, "official"); err != nil {
		t.Fatalf("initial install: %v", err)
	}

	// Tamper with the artifact without updating the manifest: the installer must refuse.
	writeFile(t, filepath.Join(filepath.Dir(entry.Manifest), "demo.sh"), "tampered")
	if _, err := NewInstaller(nil).Install(pluginDir, entry, "official"); err == nil {
		t.Fatal("expected a checksum error")
	}
	if got := readFile(t, filepath.Join(pluginDir, "demo", "demo.sh")); got != "v1" {
		t.Errorf("previous install was modified: %q", got)
	}
}

func TestInstaller_RemovesFilesDroppedByAnUpdate(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	entry, pluginDir := installFixture(t, pluginJSON, "v1")
	if _, err := NewInstaller(nil).Install(pluginDir, entry, "official"); err != nil {
		t.Fatalf("initial install: %v", err)
	}
	entry.Version = "2.0.0"

	// v2 ships only plugin.json, dropping demo.sh.
	manifest := fmt.Sprintf(`{
  "schemaVersion": "1.0",
  "id": "demo",
  "version": "2.0.0",
  "artifacts": [
    {"platforms": ["any"], "files": {"plugin.json": {"url": "plugin.json", "sha256": "%s"}}}
  ]
}`, checksum(pluginJSON))
	writeFile(t, entry.Manifest, manifest)

	record, err := NewInstaller(nil).Install(pluginDir, entry, "official")
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if record.Version != "2.0.0" {
		t.Errorf("version = %q, want 2.0.0", record.Version)
	}
	if _, err := os.Stat(filepath.Join(pluginDir, "demo", "demo.sh")); !os.IsNotExist(err) {
		t.Errorf("demo.sh should have been removed, stat err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(pluginDir, "demo", "plugin.json")); err != nil {
		t.Errorf("plugin.json should still exist: %v", err)
	}
}

func TestInstaller_RejectsEscapingInstallPath(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	entry, pluginDir := installFixture(t, pluginJSON, "v1")

	manifest := fmt.Sprintf(`{
  "schemaVersion": "1.0",
  "id": "demo",
  "version": "1.0.0",
  "artifacts": [
    {"platforms": ["any"], "files": {"../evil.sh": {"url": "demo.sh", "sha256": "%s"}}}
  ]
}`, checksum("v1"))
	writeFile(t, entry.Manifest, manifest)

	if _, err := NewInstaller(nil).Install(pluginDir, entry, "official"); err == nil {
		t.Fatal("expected the install path to be rejected")
	}
}

func TestInstaller_RejectsInvalidPluginID(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	entry, pluginDir := installFixture(t, pluginJSON, "v1")
	entry.ID = "../escape"
	if _, err := NewInstaller(nil).Install(pluginDir, entry, "official"); err == nil {
		t.Fatal("expected the plugin id to be rejected")
	}
	if err := NewInstaller(nil).Uninstall(pluginDir, "../escape"); err == nil {
		t.Fatal("expected Uninstall to reject the plugin id")
	}
}

func TestInstaller_RejectsManifestVersionMismatch(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	entry, pluginDir := installFixture(t, pluginJSON, "v1")
	entry.Version = "9.9.9"
	if _, err := NewInstaller(nil).Install(pluginDir, entry, "official"); err == nil {
		t.Fatal("expected the version mismatch to be rejected")
	}
}
