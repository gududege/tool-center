package registry

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
)

// writeLocalRegistryRepo builds a registry.json + one plugin (plugin.json, payload, manifest).
func writeLocalRegistryRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	pluginRoot := filepath.Join(root, "plugins", "demo")
	pluginJSON := `{"schemaVersion":"2.0"}`
	payload := "echo hi"
	writeFile(t, filepath.Join(pluginRoot, "plugin.json"), pluginJSON)
	writeFile(t, filepath.Join(pluginRoot, "demo.sh"), payload)
	writeFile(t, filepath.Join(pluginRoot, "manifest.json"), fmt.Sprintf(`{
  "schemaVersion": "1.0",
  "id": "demo",
  "version": "1.0.0",
  "artifacts": [
    {"platforms": ["any"], "files": {
      "plugin.json": {"url": "plugin.json", "sha256": "%s"},
      "demo.sh": {"url": "demo.sh", "sha256": "%s"}
    }}
  ]
}`, checksum(pluginJSON), checksum(payload)))
	writeFile(t, filepath.Join(root, "registry.json"), `{
  "schemaVersion": 1,
  "plugins": [
    {"id": "demo", "name": "Demo", "version": "1.0.0", "platforms": ["any"], "manifest": "plugins/demo/manifest.json"}
  ]
}`)
	return root
}

func readRegistryDoc(t *testing.T, path string) registryFile {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc registryFile
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return doc
}

func TestPull_LocalRegistrySnapshotsManifestsAndInstalls(t *testing.T) {
	source := writeLocalRegistryRepo(t)
	registryDir := t.TempDir()

	result, err := NewPuller(nil).Pull(registryDir, domainRegistry.Registry{Name: "official", Address: filepath.Join(source, "registry.json")})
	if err != nil {
		t.Fatalf("pull: %v", err)
	}
	if result.Name != "official" || result.Plugins != 1 {
		t.Fatalf("result = %+v", result)
	}

	doc := readRegistryDoc(t, filepath.Join(registryDir, "official", "registry.json"))
	if got, want := doc.Plugins[0].Manifest, "plugins/demo/manifest.json"; got != want {
		t.Errorf("manifest reference = %q, want %q", got, want)
	}

	// The snapshot keeps the manifest locally but pins its files to the source directory.
	var manifest domainRegistry.Manifest
	data, err := os.ReadFile(filepath.Join(registryDir, "official", "plugins", "demo", "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest snapshot: %v", err)
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("parse manifest snapshot: %v", err)
	}
	wantURL := filepath.Join(source, "plugins", "demo", "demo.sh")
	if got := manifest.Artifacts[0].Files["demo.sh"].URL; got != wantURL {
		t.Errorf("file url = %q, want %q", got, wantURL)
	}

	entries, issues, err := NewLoader().Load(registryDir)
	if err != nil || len(issues) != 0 || len(entries) != 1 {
		t.Fatalf("load pulled registry: entries=%v issues=%v err=%v", entries, issues, err)
	}
	pluginDir := t.TempDir()
	record, err := NewInstaller(nil).Install(pluginDir, entries[0], "official")
	if err != nil {
		t.Fatalf("install from pulled registry: %v", err)
	}
	if record.RegistryName != "official" {
		t.Errorf("registry name = %q, want official", record.RegistryName)
	}
	if _, err := os.Stat(filepath.Join(pluginDir, "demo", "demo.sh")); err != nil {
		t.Errorf("installed payload missing: %v", err)
	}
}

func TestPull_RemoteRegistrySnapshotsManifestsAndInstalls(t *testing.T) {
	pluginJSON := `{"schemaVersion":"2.0"}`
	payload := "echo remote"
	manifest := fmt.Sprintf(`{"schemaVersion":"1.0","id":"demo","version":"2.0.0","artifacts":[{"platforms":["any"],"files":{
  "plugin.json":{"url":"plugin.json","sha256":"%s"},
  "demo.sh":{"url":"demo.sh","sha256":"%s"}}}]}`, checksum(pluginJSON), checksum(payload))

	mux := http.NewServeMux()
	mux.HandleFunc("/repo/registry.json", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"schemaVersion":1,"plugins":[{"id":"demo","version":"2.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"}]}`)
	})
	mux.HandleFunc("/repo/plugins/demo/manifest.json", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, manifest) })
	mux.HandleFunc("/repo/plugins/demo/plugin.json", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, pluginJSON) })
	mux.HandleFunc("/repo/plugins/demo/demo.sh", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, payload) })
	server := httptest.NewServer(mux)
	defer server.Close()

	registryDir := t.TempDir()
	if _, err := NewPuller(nil).Pull(registryDir, domainRegistry.Registry{Name: "remote", Address: server.URL + "/repo/registry.json"}); err != nil {
		t.Fatalf("pull: %v", err)
	}

	doc := readRegistryDoc(t, filepath.Join(registryDir, "remote", "registry.json"))
	if got, want := doc.Plugins[0].Manifest, "plugins/demo/manifest.json"; got != want {
		t.Errorf("manifest reference = %q, want %q", got, want)
	}

	var saved domainRegistry.Manifest
	data, err := os.ReadFile(filepath.Join(registryDir, "remote", "plugins", "demo", "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest snapshot: %v", err)
	}
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatalf("parse manifest snapshot: %v", err)
	}
	if got, want := saved.Artifacts[0].Files["demo.sh"].URL, server.URL+"/repo/plugins/demo/demo.sh"; got != want {
		t.Errorf("file url = %q, want %q", got, want)
	}

	entries, issues, err := NewLoader().Load(registryDir)
	if err != nil || len(issues) != 0 || len(entries) != 1 {
		t.Fatalf("load: entries=%v issues=%v err=%v", entries, issues, err)
	}
	pluginDir := t.TempDir()
	if _, err := NewInstaller(nil).Install(pluginDir, entries[0], "remote"); err != nil {
		t.Fatalf("install over http: %v", err)
	}
	installed, err := os.ReadFile(filepath.Join(pluginDir, "demo", "demo.sh"))
	if err != nil || string(installed) != payload {
		t.Errorf("installed payload = %q, err = %v", installed, err)
	}
}

func TestPull_RejectsSinglePluginAndUnknownAddresses(t *testing.T) {
	puller := NewPuller(nil)
	registryDir := t.TempDir()
	pluginJSON := filepath.Join(t.TempDir(), "plugin.json")
	writeFile(t, pluginJSON, `{"schemaVersion":"2.0"}`)

	for _, address := range []string{
		"",
		"https://example.com/index.json",
		"https://example.com/",
		pluginJSON,
	} {
		if _, err := puller.Pull(registryDir, domainRegistry.Registry{Name: "x", Address: address}); err == nil {
			t.Errorf("address %q should have been rejected", address)
		}
	}

	if _, err := puller.Pull(registryDir, domainRegistry.Registry{Name: "../escape", Address: filepath.Join(t.TempDir(), "registry.json")}); err == nil {
		t.Error("an invalid registry name should have been rejected")
	}
}

func TestPull_RejectsDuplicateIDs(t *testing.T) {
	source := t.TempDir()
	pluginJSON := `{"schemaVersion":"2.0"}`
	payload := "echo hi"
	pluginRoot := filepath.Join(source, "plugins", "demo")
	writeFile(t, filepath.Join(pluginRoot, "plugin.json"), pluginJSON)
	writeFile(t, filepath.Join(pluginRoot, "demo.sh"), payload)
	writeFile(t, filepath.Join(pluginRoot, "manifest.json"), fmt.Sprintf(`{"schemaVersion":"1.0","id":"demo","version":"1.0.0","artifacts":[{"platforms":["any"],"files":{
  "plugin.json":{"url":"plugin.json","sha256":"%s"},
  "demo.sh":{"url":"demo.sh","sha256":"%s"}}}]}`, checksum(pluginJSON), checksum(payload)))
	writeFile(t, filepath.Join(source, "registry.json"), `{"schemaVersion":1,"plugins":[
  {"id":"demo","version":"1.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"},
  {"id":"demo","version":"2.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"}]}`)

	registryDir := t.TempDir()
	_, err := NewPuller(nil).Pull(registryDir, domainRegistry.Registry{Name: "dup", Address: filepath.Join(source, "registry.json")})
	if err == nil || !strings.Contains(err.Error(), "more than once") {
		t.Fatalf("expected a duplicate id error, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(registryDir, "dup")); !os.IsNotExist(statErr) {
		t.Errorf("a rejected pull must not create a registry dir: %v", statErr)
	}
}

func TestPull_RejectsInvalidPluginIDs(t *testing.T) {
	source := writeLocalRegistryRepo(t)
	writeFile(t, filepath.Join(source, "registry.json"), `{"schemaVersion":1,"plugins":[
  {"id":"../escape","version":"1.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"}]}`)

	_, err := NewPuller(nil).Pull(t.TempDir(), domainRegistry.Registry{Name: "bad", Address: filepath.Join(source, "registry.json")})
	if err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("expected an invalid id error, got %v", err)
	}
}

func TestPull_RejectsManifestMismatch(t *testing.T) {
	source := writeLocalRegistryRepo(t)
	writeFile(t, filepath.Join(source, "registry.json"), `{"schemaVersion":1,"plugins":[
  {"id":"demo","version":"2.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"}]}`)

	_, err := NewPuller(nil).Pull(t.TempDir(), domainRegistry.Registry{Name: "bad", Address: filepath.Join(source, "registry.json")})
	if err == nil || !strings.Contains(err.Error(), "declares version") {
		t.Fatalf("expected a version mismatch error, got %v", err)
	}
}

func TestPull_FailedRefreshKeepsThePreviousSnapshot(t *testing.T) {
	source := writeLocalRegistryRepo(t)
	registryDir := t.TempDir()
	if _, err := NewPuller(nil).Pull(registryDir, domainRegistry.Registry{Name: "official", Address: filepath.Join(source, "registry.json")}); err != nil {
		t.Fatalf("initial pull: %v", err)
	}

	// Break the source: the second entry reuses the id, so the whole refresh is rejected.
	writeFile(t, filepath.Join(source, "registry.json"), `{"schemaVersion":1,"plugins":[
  {"id":"demo","version":"1.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"},
  {"id":"demo","version":"1.0.0","platforms":["any"],"manifest":"plugins/demo/manifest.json"}]}`)
	if _, err := NewPuller(nil).Pull(registryDir, domainRegistry.Registry{Name: "official", Address: filepath.Join(source, "registry.json")}); err == nil {
		t.Fatal("expected the refresh to be rejected")
	}

	doc := readRegistryDoc(t, filepath.Join(registryDir, "official", "registry.json"))
	if len(doc.Plugins) != 1 {
		t.Fatalf("previous snapshot was replaced: %+v", doc.Plugins)
	}
	if _, err := os.Stat(filepath.Join(registryDir, "official", "plugins", "demo", "manifest.json")); err != nil {
		t.Errorf("previous manifest snapshot is gone: %v", err)
	}
}

func TestNormalizeAddress_GitHubBlobToRaw(t *testing.T) {
	src, err := normalizeAddress("https://github.com/gududege/tool-center-plugins/blob/main/registry.json")
	if err != nil {
		t.Fatalf("normalize: %v", err)
	}
	if got, want := src.remote.String(), "https://raw.githubusercontent.com/gududege/tool-center-plugins/main/registry.json"; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}

	if _, err := normalizeAddress("https://github.com/gududege/tool-center-plugins/blob/main/plugins/tcping/manifest.json"); err == nil {
		t.Error("a manifest address must be rejected")
	}
}
