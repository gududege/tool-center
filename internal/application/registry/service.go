// Package registry is the application service for browsing, pulling and installing plugins from
// the plugin registry.
package registry

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	appSettings "github.com/gududege/tool-center/internal/application/settings"
	domainPlugin "github.com/gududege/tool-center/internal/domain/plugin"
	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
	"github.com/gududege/tool-center/internal/domain/settings"
	infraRegistry "github.com/gududege/tool-center/internal/infrastructure/registry"
)

// InstalledLister lists the plugins currently loaded from the plugin directory.
type InstalledLister interface {
	List() ([]*domainPlugin.Plugin, error)
}

// SettingsProvider is the shared settings snapshot provider (see application/settings). Both the
// plugin and the registry directory can change while the app runs, so the service must not cache
// the values read at startup.
type SettingsProvider = appSettings.SettingsProvider

// DataPathsProvider resolves the live plugin and registry directories from DataDirectory.
type DataPathsProvider = appSettings.DataPathsProvider

// Item is a registry entry together with the locally installed version (empty when not installed).
// RegistryName is the configured name of the registry that advertises the entry.
type Item struct {
	Entry            domainRegistry.Entry
	RegistryName     string
	InstalledVersion string
}

// Update is one registry that offers a version of an installed plugin other than the local one.
type Update struct {
	RegistryName string
	Version      string
}

// InstalledItem is one locally installed plugin joined with every registry offer for its id.
// Registry is the registry the plugin was installed from, empty when the plugin was dropped into
// the plugin directory by hand or its registry is no longer configured.
type InstalledItem struct {
	ID          string
	Name        string
	Description string
	Group       []string
	// Version is the version the installed plugin.json declares.
	Version     string
	Registry    string
	Updates     []Update
	InstalledAt string
}

// InstallStatus reports the outcome of Install: installed, an existing plugin with the same id was
// found and needs explicit confirmation, or one of its tasks is still running.
type InstallStatus string

const (
	// InstallStatusInstalled means the files were written.
	InstallStatusInstalled InstallStatus = "installed"
	// InstallStatusConflict means an installed plugin with the same id exists and overwrite was false.
	InstallStatusConflict InstallStatus = "conflict"
	// InstallStatusBusy means the plugin has a task that has not finished yet.
	InstallStatusBusy InstallStatus = "busy"
)

// InstallResult is what Install reports back to the UI.
type InstallResult struct {
	Status InstallStatus
	Item   *Item
}

// Service browses the registry and installs plugins into the plugin directory.
type Service struct {
	loader      *infraRegistry.Loader
	installer   *infraRegistry.Installer
	puller      *infraRegistry.Puller
	settings    SettingsProvider
	paths       DataPathsProvider
	installed   InstalledLister
	activeTasks func(pluginID string) (int, error)
	goos        string
	goarch      string

	// installMu serializes installs/pulls so two clicks cannot interleave their staging directories.
	installMu sync.Mutex
	// ops counts the write operations that keep the installer/puller busy (an install can download
	// for minutes). Directory settings are refused while it is non-zero, because those operations
	// captured the old paths when they started.
	ops atomic.Int32
}

// NewService creates the registry service. activeTasks reports how many tasks of one plugin have
// not reached a terminal state; installs and removals of that plugin are refused while it is
// non-zero. A nil function means "nothing is ever running".
func NewService(settingsProvider SettingsProvider, installed InstalledLister, activeTasks func(string) (int, error), paths ...DataPathsProvider) *Service {
	if activeTasks == nil {
		activeTasks = func(string) (int, error) { return 0, nil }
	}
	// The puller/installer read the proxy on every request instead of caching the startup value, so
	// a change in Plugins Manager applies immediately (and never reverts a concurrent settings save).
	proxyProvider := func() (settings.RegistryProxySettings, error) {
		cfg, err := settingsProvider()
		if err != nil {
			return settings.RegistryProxySettings{}, err
		}
		return cfg.RegistryProxy, nil
	}
	// The commit guard re-checks the running tasks right before the downloaded files replace the
	// installed ones: the download can take minutes, and a task started in the meantime must not be
	// left running from files that were just replaced.
	commitGuard := func(pluginID string) error {
		count, err := activeTasks(pluginID)
		if err != nil {
			return fmt.Errorf("cannot verify running tasks: %w", err)
		}
		if count > 0 {
			return fmt.Errorf("plugin %s is running; stop its tasks before replacing it", pluginID)
		}
		return nil
	}
	return &Service{
		loader:      infraRegistry.NewLoader(),
		installer:   infraRegistry.NewInstaller(proxyProvider, infraRegistry.WithCommitGuard(commitGuard)),
		puller:      infraRegistry.NewPuller(proxyProvider),
		settings:    settingsProvider,
		paths:       firstPathProvider(paths),
		installed:   installed,
		activeTasks: activeTasks,
		goos:        runtime.GOOS,
		goarch:      runtime.GOARCH,
	}
}

func firstPathProvider(paths []DataPathsProvider) DataPathsProvider {
	if len(paths) > 0 {
		return paths[0]
	}
	return nil
}

// directories resolves the live plugin and registry directories. The legacy settings fields are
// only a fallback for callers that do not configure a provider (tests).
func (s *Service) directories(cfg *settings.Settings) (pluginsDir, registryDir string, err error) {
	if s.paths != nil {
		paths, pathErr := s.paths()
		if pathErr != nil {
			return "", "", pathErr
		}
		return paths.Plugins, paths.Registry, nil
	}
	return cfg.PluginDirectory, cfg.RegistryDirectory, nil
}

// Busy reports whether an install, uninstall, registry pull or removal is in flight. These
// operations can run for minutes (downloads) and captured the configured directories when they
// started, so the settings save refuses directory changes while one of them is active.
func (s *Service) Busy() bool { return s.ops.Load() > 0 }

func (s *Service) beginOp() { s.ops.Add(1) }
func (s *Service) endOp()   { s.ops.Add(-1) }

// List returns every registry plugin that supports the current platform, together with the issues
// met while scanning (broken registries, duplicate ids, outdated snapshots). Registries are
// separate namespaces: the same id from two registries yields two items.
func (s *Service) List() ([]Item, []domainRegistry.Issue, error) {
	cfg, err := s.currentSettings()
	if err != nil {
		return nil, nil, err
	}
	_, registryDir, dirErr := s.directories(cfg)
	if dirErr != nil {
		return nil, nil, dirErr
	}
	entries, issues, err := s.loader.Load(registryDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// The registry directory does not exist until the first registry is added; that is the
			// normal first-run state, not a scan failure.
			return nil, nil, nil
		}
		return nil, issues, err
	}

	installedVersions := s.pluginVersions()
	items := make([]Item, 0, len(entries))
	for _, entry := range entries {
		if !domainRegistry.PlatformMatches(entry.Platforms, s.goos, s.goarch) {
			continue
		}
		items = append(items, Item{
			Entry:            entry,
			RegistryName:     s.registryName(registryDir, entry.Source),
			InstalledVersion: installedVersions[entry.ID],
		})
	}
	return items, issues, nil
}

// Install installs (or updates) one plugin from a named registry. An existing plugin with the same
// id is only replaced when overwrite is true; without it the call reports a conflict so the UI can
// ask first. A task of the same plugin that is still running always wins over both.
func (s *Service) Install(id, registryName string, overwrite bool) (*InstallResult, error) {
	cfg, err := s.currentSettings()
	if err != nil {
		return nil, err
	}
	pluginsDir, registryDir, dirErr := s.directories(cfg)
	if dirErr != nil {
		return nil, dirErr
	}
	if strings.TrimSpace(registryName) == "" {
		return nil, fmt.Errorf("no registry selected for plugin %s", id)
	}

	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.beginOp()
	defer s.endOp()

	entry, err := s.findEntry(registryDir, id, registryName)
	if err != nil {
		return nil, err
	}

	count, err := s.activeTasks(id)
	if err != nil {
		return nil, fmt.Errorf("cannot verify running tasks: %w", err)
	}
	if count > 0 {
		return &InstallResult{Status: InstallStatusBusy}, nil
	}

	if _, statErr := os.Stat(filepath.Join(pluginsDir, id)); statErr == nil && !overwrite {
		return &InstallResult{Status: InstallStatusConflict}, nil
	}

	record, err := s.installer.Install(pluginsDir, *entry, registryName)
	if err != nil {
		return nil, err
	}
	return &InstallResult{
		Status: InstallStatusInstalled,
		Item: &Item{
			Entry:            *entry,
			RegistryName:     registryName,
			InstalledVersion: record.Version,
		},
	}, nil
}

// Uninstall removes an installed plugin, unless one of its tasks is still running.
func (s *Service) Uninstall(id string) error {
	cfg, err := s.currentSettings()
	if err != nil {
		return err
	}
	pluginsDir, _, dirErr := s.directories(cfg)
	if dirErr != nil {
		return dirErr
	}

	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.beginOp()
	defer s.endOp()

	count, err := s.activeTasks(id)
	if err != nil {
		return fmt.Errorf("cannot verify running tasks: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("plugin %s is running; stop its tasks before removing it", id)
	}
	return s.installer.Uninstall(pluginsDir, id)
}

// Registries returns the configured plugin sources.
func (s *Service) Registries() ([]domainRegistry.Registry, error) {
	cfg, err := s.currentSettings()
	if err != nil {
		return nil, err
	}
	_, registryDir, dirErr := s.directories(cfg)
	if dirErr != nil {
		return nil, dirErr
	}
	return infraRegistry.LoadRegistries(registryDir)
}

// AddRegistry fetches a registry address, stores it below the registry directory and remembers it.
func (s *Service) AddRegistry(name, address string) (*domainRegistry.AddResult, error) {
	cfg, err := s.currentSettings()
	if err != nil {
		return nil, err
	}
	_, registryDir, dirErr := s.directories(cfg)
	if dirErr != nil {
		return nil, dirErr
	}

	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.beginOp()
	defer s.endOp()

	registries, err := infraRegistry.LoadRegistries(registryDir)
	if err != nil {
		return nil, err
	}

	result, err := s.puller.Pull(registryDir, domainRegistry.Registry{
		Name:    name,
		Address: strings.TrimSpace(address),
	})
	if err != nil {
		return nil, err
	}

	addedAt := time.Now().UTC().Format(time.RFC3339)
	updated := false
	for i := range registries {
		if registries[i].Name == result.Name {
			registries[i].Address = strings.TrimSpace(address)
			registries[i].AddedAt = addedAt
			updated = true
			break
		}
	}
	if !updated {
		registries = append(registries, domainRegistry.Registry{
			Name:    result.Name,
			Address: strings.TrimSpace(address),
			AddedAt: addedAt,
		})
	}
	if err := infraRegistry.SaveRegistries(registryDir, registries); err != nil {
		return nil, err
	}
	return result, nil
}

// RemoveRegistry forgets a registry and deletes its pulled files.
func (s *Service) RemoveRegistry(name string) error {
	cfg, err := s.currentSettings()
	if err != nil {
		return err
	}
	_, registryDir, dirErr := s.directories(cfg)
	if dirErr != nil {
		return dirErr
	}

	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.beginOp()
	defer s.endOp()

	trimmed := strings.TrimSpace(name)
	if trimmed == "" || trimmed == "." || trimmed == ".." || strings.ContainsAny(trimmed, `/\`) {
		return fmt.Errorf("invalid registry name %q", name)
	}

	registries, err := infraRegistry.LoadRegistries(registryDir)
	if err != nil {
		return err
	}
	kept := make([]domainRegistry.Registry, 0, len(registries))
	for _, registry := range registries {
		if registry.Name != trimmed {
			kept = append(kept, registry)
		}
	}
	if err := infraRegistry.SaveRegistries(registryDir, kept); err != nil {
		return err
	}
	return infraRegistry.RemoveRegistryDir(registryDir, trimmed)
}

// InspectRegistryDirectory reports whether switching the registry directory would leave registry
// data behind and whether the target directory already holds some.
func (s *Service) InspectRegistryDirectory(oldDir, newDir string) (domainRegistry.DirectoryState, error) {
	return infraRegistry.InspectDirectory(oldDir, newDir)
}

// MigrateRegistryDirectory applies the chosen migration mode to the old registry directory. It
// runs before the new directory is saved, so the files are in place when the scan switches over.
func (s *Service) MigrateRegistryDirectory(oldDir, newDir, mode string) (domainRegistry.MigrationResult, error) {
	parsed, err := domainRegistry.ParseMigrationMode(mode)
	if err != nil {
		return domainRegistry.MigrationResult{}, err
	}

	s.installMu.Lock()
	defer s.installMu.Unlock()
	s.beginOp()
	defer s.endOp()

	return infraRegistry.MigrateDirectory(oldDir, newDir, parsed)
}

// Installed joins the loaded plugins with their install records and every registry that offers the
// same id, so the UI can list several update sources side by side. A plugin without a usable
// record, or whose registry is gone, is reported as a local plugin (Registry empty).
func (s *Service) Installed() ([]InstalledItem, error) {
	if s.installed == nil {
		return nil, nil
	}
	cfg, err := s.currentSettings()
	if err != nil {
		return nil, err
	}
	_, registryDir, dirErr := s.directories(cfg)
	if dirErr != nil {
		return nil, dirErr
	}
	plugins, err := s.installed.List()
	if err != nil {
		return nil, err
	}

	// A missing or broken registry directory only means "no updates known"; the installed list
	// itself must still render.
	offers := make(map[string][]Update)
	if entries, _, loadErr := s.loader.Load(registryDir); loadErr == nil {
		for _, entry := range entries {
			if !domainRegistry.PlatformMatches(entry.Platforms, s.goos, s.goarch) {
				continue
			}
			offers[entry.ID] = append(offers[entry.ID], Update{
				RegistryName: s.registryName(registryDir, entry.Source),
				Version:      entry.Version,
			})
		}
		for id := range offers {
			sort.Slice(offers[id], func(i, j int) bool {
				return offers[id][i].RegistryName < offers[id][j].RegistryName
			})
		}
	}

	items := make([]InstalledItem, 0, len(plugins))
	for _, p := range plugins {
		item := InstalledItem{
			ID:          p.Metadata.ID,
			Name:        p.Metadata.Name,
			Description: p.Metadata.Description,
			Group:       p.Navigation.Group,
			// The installed plugin.json is the local version the user sees; the install record only
			// says which files were written.
			Version: p.Metadata.Version,
		}
		if record, err := infraRegistry.ReadInstallRecord(p.Directory); err == nil {
			item.InstalledAt = record.InstalledAt
			if item.Version == "" {
				item.Version = record.Version
			}
			if record.RegistryName != "" && registryExists(registryDir, record.RegistryName) {
				item.Registry = record.RegistryName
			}
		}
		for _, offer := range offers[item.ID] {
			if offer.Version == "" || offer.Version == item.Version {
				continue
			}
			item.Updates = append(item.Updates, offer)
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})
	return items, nil
}

// currentSettings reads the settings for one operation, so a directory change saved in the UI is
// picked up by the next call.
func (s *Service) currentSettings() (*settings.Settings, error) {
	if s.settings == nil {
		return nil, fmt.Errorf("settings provider is not configured")
	}
	cfg, err := s.settings()
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	if cfg == nil {
		return nil, fmt.Errorf("settings are not available")
	}
	return cfg, nil
}

// findEntry looks the plugin up in one registry; the registry is rescanned so installs always use
// the current manifest snapshot rather than a list cached by the UI.
func (s *Service) findEntry(registryDir, id, registryName string) (*domainRegistry.Entry, error) {
	entries, _, err := s.loader.Load(registryDir)
	if err != nil {
		return nil, err
	}
	for i := range entries {
		if entries[i].ID != id {
			continue
		}
		if s.registryName(registryDir, entries[i].Source) == registryName {
			return &entries[i], nil
		}
	}
	return nil, fmt.Errorf("plugin %s is not available in registry %s", id, registryName)
}

// pluginVersions maps each loaded plugin id to the version its plugin.json declares. The install
// record is only a fallback for plugins whose plugin.json carries no version.
func (s *Service) pluginVersions() map[string]string {
	if s.installed == nil {
		return nil
	}
	plugins, err := s.installed.List()
	if err != nil {
		return nil
	}
	versions := make(map[string]string, len(plugins))
	for _, p := range plugins {
		version := p.Metadata.Version
		if version == "" {
			if record, err := infraRegistry.ReadInstallRecord(p.Directory); err == nil {
				version = record.Version
			}
		}
		versions[p.Metadata.ID] = version
	}
	return versions
}

// registryName derives the configured registry name from a registry.json path.
func (s *Service) registryName(registryDir, source string) string {
	if source == "" {
		return ""
	}
	dir := filepath.Dir(source)
	rel, err := filepath.Rel(registryDir, dir)
	if err != nil || strings.HasPrefix(rel, "..") {
		return filepath.Base(dir)
	}
	if first := strings.Split(rel, string(filepath.Separator))[0]; first != "" && first != "." {
		return first
	}
	return filepath.Base(dir)
}

// registryExists reports whether a configured registry still has a local index.
func registryExists(registryDir, name string) bool {
	if name == "" || strings.ContainsAny(name, `/\`) {
		return false
	}
	_, err := os.Stat(filepath.Join(registryDir, name, "registry.json"))
	return err == nil
}
