package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	domainPlugin "github.com/gududege/tool-center/internal/domain/plugin"
	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
	"github.com/gududege/tool-center/internal/domain/settings"
)

type fakeLister struct {
	plugins []*domainPlugin.Plugin
	err     error
}

func (f fakeLister) List() ([]*domainPlugin.Plugin, error) { return f.plugins, f.err }

// writeSourceRepo builds a registry source (registry.json + one plugin with manifest and files).
func writeSourceRepo(t *testing.T) string {
	return writeSourceRepoFor(t, "demo", "1.0.0", "Demo")
}

func writeSourceRepoFor(t *testing.T, id, version, name string) string {
	t.Helper()
	root := t.TempDir()
	pluginRoot := filepath.Join(root, "plugins", id)
	pluginJSON := `{"schemaVersion":"2.0"}`
	payload := "echo " + id
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(pluginRoot, "plugin.json"), pluginJSON)
	write(filepath.Join(pluginRoot, "demo.sh"), payload)
	write(filepath.Join(pluginRoot, "manifest.json"), fmt.Sprintf(`{"schemaVersion":"1.0","id":%q,"version":%q,"artifacts":[{"platforms":["any"],"files":{
  "plugin.json":{"url":"plugin.json","sha256":"%s"},
  "demo.sh":{"url":"demo.sh","sha256":"%s"}}}]}`, id, version, shaOf(pluginJSON), shaOf(payload)))
	write(filepath.Join(root, "registry.json"), fmt.Sprintf(`{"schemaVersion":1,"plugins":[
  {"id":%q,"name":%q,"version":%q,"platforms":["any"],"manifest":"plugins/%s/manifest.json"}]}`, id, name, version, id))
	return root
}

// writePulledRegistry builds a pulled registry directory by hand: index + manifest snapshot.
func writePulledRegistry(t *testing.T, registryDir, name, id, version string) {
	t.Helper()
	write := func(path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(registryDir, name, "registry.json"), fmt.Sprintf(`{"schemaVersion":1,"plugins":[
  {"id":%q,"name":%q,"version":%q,"platforms":["any"],"manifest":"plugins/%s/manifest.json"}]}`, id, id, version, id))
	write(filepath.Join(registryDir, name, "plugins", id, "manifest.json"),
		fmt.Sprintf(`{"schemaVersion":"1.0","id":%q,"version":%q,"artifacts":[]}`, id, version))
}

func TestService_AddListInstallAndRemove(t *testing.T) {
	source := writeSourceRepo(t)
	pluginDir := t.TempDir()
	registryDir := t.TempDir()
	cfg := &settings.Settings{PluginDirectory: pluginDir, RegistryDirectory: registryDir}

	// The fake lister reports the plugin that the install below writes, so Installed() can join it.
	installedDir := filepath.Join(pluginDir, "demo")
	lister := fakeLister{plugins: []*domainPlugin.Plugin{{
		Metadata:  domainPlugin.PluginMetadata{ID: "demo", Name: "Demo", Version: "1.0.0"},
		Directory: installedDir,
	}}}

	svc := NewService(staticSettings(cfg), lister, nil)

	result, err := svc.AddRegistry("official", filepath.Join(source, "registry.json"))
	if err != nil {
		t.Fatalf("add registry: %v", err)
	}
	if result.Name != "official" || result.Plugins != 1 {
		t.Fatalf("add result = %+v", result)
	}

	registries, err := svc.Registries()
	if err != nil || len(registries) != 1 || registries[0].Name != "official" {
		t.Fatalf("registries = %+v, err = %v", registries, err)
	}

	items, issues, err := svc.List()
	if err != nil || len(issues) != 0 || len(items) != 1 {
		t.Fatalf("list: items=%v issues=%v err=%v", items, issues, err)
	}
	wantManifest := filepath.Join(registryDir, "official", "plugins", "demo", "manifest.json")
	if items[0].Entry.Manifest != wantManifest {
		t.Errorf("manifest = %q, want %q", items[0].Entry.Manifest, wantManifest)
	}
	if items[0].RegistryName != "official" {
		t.Errorf("registry name = %q, want official", items[0].RegistryName)
	}

	installResult, err := svc.Install("demo", "official", false)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if installResult.Status != InstallStatusInstalled {
		t.Fatalf("install status = %q", installResult.Status)
	}

	installed, err := svc.Installed()
	if err != nil || len(installed) != 1 {
		t.Fatalf("installed: %v, err = %v", installed, err)
	}
	got := installed[0]
	if got.Version != "1.0.0" || got.Registry != "official" || len(got.Updates) != 0 {
		t.Errorf("installed item = %+v", got)
	}

	// Adding the same name again replaces the entry instead of duplicating it.
	if _, err := svc.AddRegistry("official", filepath.Join(source, "registry.json")); err != nil {
		t.Fatalf("re-add: %v", err)
	}
	if registries, err = svc.Registries(); err != nil || len(registries) != 1 {
		t.Fatalf("registries after re-add = %+v, err = %v", registries, err)
	}

	if err := svc.RemoveRegistry("official"); err != nil {
		t.Fatalf("remove registry: %v", err)
	}
	if _, err := os.Stat(filepath.Join(registryDir, "official")); !os.IsNotExist(err) {
		t.Errorf("registry dir still present: %v", err)
	}
	if registries, err = svc.Registries(); err != nil || len(registries) != 0 {
		t.Fatalf("registries after remove = %+v, err = %v", registries, err)
	}

	// The plugin stays installed but is reported as a local plugin once its registry is gone.
	installed, err = svc.Installed()
	if err != nil || len(installed) != 1 {
		t.Fatalf("installed after remove: %v, err = %v", installed, err)
	}
	if installed[0].Registry != "" || len(installed[0].Updates) != 0 {
		t.Errorf("installed item after registry removal = %+v", installed[0])
	}
}

func TestService_KeepsSameIDFromDifferentRegistries(t *testing.T) {
	pluginDir := t.TempDir()
	registryDir := t.TempDir()
	cfg := &settings.Settings{PluginDirectory: pluginDir, RegistryDirectory: registryDir}
	svc := NewService(staticSettings(cfg), nil, nil)

	// Two registries advertise the same id at different versions: both are usable and separate.
	writePulledRegistry(t, registryDir, "alpha", "demo", "1.0.0")
	writePulledRegistry(t, registryDir, "beta", "demo", "2.0.0")

	items, issues, err := svc.List()
	if err != nil || len(issues) != 0 {
		t.Fatalf("list: issues=%v err=%v", issues, err)
	}
	if len(items) != 2 {
		t.Fatalf("items = %+v, want one per registry", items)
	}
	byRegistry := make(map[string]string, len(items))
	for _, item := range items {
		byRegistry[item.RegistryName] = item.Entry.Version
	}
	if byRegistry["alpha"] != "1.0.0" || byRegistry["beta"] != "2.0.0" {
		t.Errorf("items = %+v", items)
	}

	if _, err := svc.Install("demo", "missing", false); err == nil {
		t.Error("installing from an unknown registry should fail")
	}
}

func TestService_InstallConflictsAndBusy(t *testing.T) {
	source := writeSourceRepo(t)
	cfg := &settings.Settings{PluginDirectory: t.TempDir(), RegistryDirectory: t.TempDir()}
	svc := NewService(staticSettings(cfg), nil, nil)
	if _, err := svc.AddRegistry("official", filepath.Join(source, "registry.json")); err != nil {
		t.Fatalf("add registry: %v", err)
	}

	if _, err := svc.Install("demo", "official", false); err != nil {
		t.Fatalf("install: %v", err)
	}
	conflict, err := svc.Install("demo", "official", false)
	if err != nil {
		t.Fatalf("second install: %v", err)
	}
	if conflict.Status != InstallStatusConflict {
		t.Errorf("status = %q, want conflict", conflict.Status)
	}
	overwrite, err := svc.Install("demo", "official", true)
	if err != nil || overwrite.Status != InstallStatusInstalled {
		t.Fatalf("overwrite: result=%+v err=%v", overwrite, err)
	}

	// A plugin with a non-terminal task refuses both installing and removing.
	busySvc := NewService(staticSettings(cfg), nil, func(pluginID string) (int, error) {
		if pluginID == "demo" {
			return 1, nil
		}
		return 0, nil
	})
	busy, err := busySvc.Install("demo", "official", true)
	if err != nil || busy.Status != InstallStatusBusy {
		t.Fatalf("busy install: result=%+v err=%v", busy, err)
	}
	if err := busySvc.Uninstall("demo"); err == nil {
		t.Fatal("removing a running plugin should fail")
	}
}

func TestService_InstalledReportsLocalPluginsAndUpdates(t *testing.T) {
	pluginDir := t.TempDir()
	registryDir := t.TempDir()
	cfg := &settings.Settings{PluginDirectory: pluginDir, RegistryDirectory: registryDir}
	writePulledRegistry(t, registryDir, "official", "managed", "2.0.0")
	writePulledRegistry(t, registryDir, "beta", "managed", "1.5.0")
	writePulledRegistry(t, registryDir, "gamma", "manual", "3.0.0")

	managedDir := filepath.Join(pluginDir, "managed")
	manualDir := filepath.Join(pluginDir, "manual")
	writeInstallRecord(t, managedDir, domainRegistry.InstallRecord{ID: "managed", Version: "1.0.0", RegistryName: "official"})
	if err := os.MkdirAll(manualDir, 0o755); err != nil {
		t.Fatal(err)
	}

	lister := fakeLister{plugins: []*domainPlugin.Plugin{
		{Metadata: domainPlugin.PluginMetadata{ID: "managed", Name: "Managed", Version: "1.0.0"}, Directory: managedDir},
		{Metadata: domainPlugin.PluginMetadata{ID: "manual", Name: "Manual", Version: "1.0.0"}, Directory: manualDir},
	}}
	svc := NewService(staticSettings(cfg), lister, nil)

	items, err := svc.Installed()
	if err != nil || len(items) != 2 {
		t.Fatalf("installed: %v, err = %v", items, err)
	}
	byID := make(map[string]InstalledItem, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}

	managed := byID["managed"]
	if managed.Registry != "official" {
		t.Errorf("managed registry = %q", managed.Registry)
	}
	if len(managed.Updates) != 2 || managed.Updates[0].RegistryName != "beta" || managed.Updates[1].RegistryName != "official" {
		t.Errorf("managed updates = %+v", managed.Updates)
	}

	manual := byID["manual"]
	if manual.Registry != "" {
		t.Errorf("manual registry = %q, want empty", manual.Registry)
	}
	if len(manual.Updates) != 1 || manual.Updates[0].Version != "3.0.0" {
		t.Errorf("manual updates = %+v", manual.Updates)
	}
}

func writeInstallRecord(t *testing.T, pluginDir string, record domainRegistry.InstallRecord) {
	t.Helper()
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pluginDir, domainRegistry.InstallRecordFile), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestService_InstalledUsesPluginJSONVersionAndGroup(t *testing.T) {
	pluginDir := t.TempDir()
	cfg := &settings.Settings{PluginDirectory: pluginDir, RegistryDirectory: t.TempDir()}
	installedDir := filepath.Join(pluginDir, "demo")
	// The install record is older than plugin.json: the UI must show plugin.json.
	writeInstallRecord(t, installedDir, domainRegistry.InstallRecord{ID: "demo", Version: "1.2.0", InstalledAt: "2026-01-01T00:00:00Z"})

	lister := fakeLister{plugins: []*domainPlugin.Plugin{{
		Metadata:   domainPlugin.PluginMetadata{ID: "demo", Name: "Demo", Version: "1.3.0"},
		Navigation: domainPlugin.Navigation{Group: []string{"Tools", "Demo"}},
		Directory:  installedDir,
	}}}
	svc := NewService(staticSettings(cfg), lister, nil)

	items, err := svc.Installed()
	if err != nil || len(items) != 1 {
		t.Fatalf("installed: %v, err = %v", items, err)
	}
	if items[0].Version != "1.3.0" {
		t.Errorf("version = %q, want the plugin.json version 1.3.0", items[0].Version)
	}
	if got := items[0].Group; len(got) != 2 || got[0] != "Tools" || got[1] != "Demo" {
		t.Errorf("group = %v", got)
	}

	// List() reports the same local version for the registry entry.
	writePulledRegistry(t, cfg.RegistryDirectory, "official", "demo", "2.0.0")
	items2, _, err := svc.List()
	if err != nil || len(items2) != 1 {
		t.Fatalf("list: %v, err = %v", items2, err)
	}
	if items2[0].InstalledVersion != "1.3.0" {
		t.Errorf("installed version = %q, want 1.3.0", items2[0].InstalledVersion)
	}
}

func TestService_UsesCurrentSettings(t *testing.T) {
	emptyDir := t.TempDir()
	filledDir := t.TempDir()
	writePulledRegistry(t, filledDir, "official", "demo", "2.0.0")

	cfg := &settings.Settings{PluginDirectory: t.TempDir(), RegistryDirectory: emptyDir}
	svc := NewService(staticSettings(cfg), nil, nil)

	items, _, err := svc.List()
	if err != nil || len(items) != 0 {
		t.Fatalf("list of empty dir: %v, err = %v", items, err)
	}

	// A saved settings change must be picked up without recreating the service.
	cfg.RegistryDirectory = filledDir
	items, _, err = svc.List()
	if err != nil || len(items) != 1 || items[0].Entry.Version != "2.0.0" {
		t.Fatalf("list after switch: %v, err = %v", items, err)
	}
}

func TestService_MigrateRegistryDirectory(t *testing.T) {
	source := writeSourceRepo(t)
	registryDir := t.TempDir()
	cfg := &settings.Settings{PluginDirectory: t.TempDir(), RegistryDirectory: registryDir}
	svc := NewService(staticSettings(cfg), nil, nil)

	state, err := svc.InspectRegistryDirectory(source, registryDir)
	if err != nil || !state.OldHasData || state.NewHasData {
		t.Fatalf("inspect: state = %+v, err = %v", state, err)
	}

	result, err := svc.MigrateRegistryDirectory(source, registryDir, string(domainRegistry.MigrationCopy))
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// registry.json at the root plus plugin.json, demo.sh and manifest.json of the plugin.
	if result.Migrated != 4 {
		t.Errorf("migrated = %d, want 4", result.Migrated)
	}
	if _, err := os.Stat(filepath.Join(registryDir, "plugins", "demo", "plugin.json")); err != nil {
		t.Errorf("plugin file not migrated: %v", err)
	}

	if _, err := svc.MigrateRegistryDirectory(source, t.TempDir(), "nope"); err == nil {
		t.Error("an unknown mode should be rejected")
	}
}

func TestService_ListMissingRegistryDirectoryIsEmpty(t *testing.T) {
	cfg := &settings.Settings{
		PluginDirectory:   t.TempDir(),
		RegistryDirectory: filepath.Join(t.TempDir(), "missing"),
	}
	svc := NewService(staticSettings(cfg), fakeLister{}, nil)

	// Before the first registry is added the directory does not exist yet; that is the normal
	// first-run state, not a scan failure the UI should report as an error.
	items, issues, err := svc.List()
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(items) != 0 || len(issues) != 0 {
		t.Fatalf("items = %v, issues = %v, want empty", items, issues)
	}
}

// staticSettings feeds a fixed settings snapshot to the service.
func staticSettings(cfg *settings.Settings) SettingsProvider {
	return func() (*settings.Settings, error) { return cfg, nil }
}

func shaOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}
