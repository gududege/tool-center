package wails

import (
	"fmt"

	appRegistry "github.com/gududege/tool-center/internal/application/registry"
	domainSettings "github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/logging"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
)

// RegistryApi exposes the plugin registry to the frontend.
type RegistryApi struct {
	service      *appRegistry.Service
	runningTasks func() (int, error)
	audit        func(logging.AppRecord)
}

// NewRegistryApi creates the registry API. runningTasks is used to refuse directory migration
// while tasks started from the old directory are still running; an error from it is treated as
// "unknown, therefore not safe".
func NewRegistryApi(service *appRegistry.Service, runningTasks func() (int, error)) *RegistryApi {
	if runningTasks == nil {
		runningTasks = func() (int, error) { return 0, nil }
	}
	return &RegistryApi{service: service, runningTasks: runningTasks}
}

// SetAuditLogger installs the application.log sink for registry and plugin actions.
func (a *RegistryApi) SetAuditLogger(fn func(logging.AppRecord)) {
	a.audit = fn
}

// GetRegistryPlugins lists the plugins the configured registries offer for the current platform,
// together with the installed versions and any issues met while scanning.
func (a *RegistryApi) GetRegistryPlugins() (*RegistryPluginListDto, error) {
	items, issues, err := a.service.List()
	if err != nil {
		return nil, fmt.Errorf("list registry plugins: %w", err)
	}

	plugins := make([]RegistryPluginDto, 0, len(items))
	for _, item := range items {
		plugins = append(plugins, registryItemToDto(item))
	}

	issueDtos := make([]RegistryIssueDto, 0, len(issues))
	for _, issue := range issues {
		issueDtos = append(issueDtos, RegistryIssueDto{
			Registry: issue.Registry,
			Plugin:   issue.Plugin,
			Code:     issue.Code,
			Reason:   issue.Reason,
		})
	}

	return &RegistryPluginListDto{Plugins: plugins, Issues: issueDtos}, nil
}

// InstallPlugin installs or updates one plugin from a named registry. overwrite confirms replacing
// an already installed plugin with the same id; without it the call reports a conflict so the UI
// can ask the user, and a running task always reports busy instead.
func (a *RegistryApi) InstallPlugin(pluginID, registryName string, overwrite bool) (*RegistryInstallResultDto, error) {
	result, err := a.service.Install(pluginID, registryName, overwrite)
	if err != nil {
		return nil, fmt.Errorf("install plugin %s: %w", pluginID, err)
	}
	dto := &RegistryInstallResultDto{Status: string(result.Status)}
	if result.Item != nil {
		plugin := registryItemToDto(*result.Item)
		dto.Plugin = &plugin
		if result.Status == appRegistry.InstallStatusInstalled {
			event := logging.EventPluginInstall
			msg := "plugin installed"
			if overwrite {
				event = logging.EventPluginUpdate
				msg = "plugin updated"
			}
			a.auditRecord(logging.AppRecord{
				Level:        logging.LevelInfo,
				Event:        event,
				Msg:          msg,
				PluginID:     pluginID,
				RegistryName: registryName,
			})
		}
	}
	return dto, nil
}

// UninstallPlugin removes an installed plugin from the plugin directory.
func (a *RegistryApi) UninstallPlugin(pluginID string) error {
	if err := a.service.Uninstall(pluginID); err != nil {
		return fmt.Errorf("uninstall plugin %s: %w", pluginID, err)
	}
	a.auditRecord(logging.AppRecord{
		Level:    logging.LevelInfo,
		Event:    logging.EventPluginRemove,
		Msg:      "plugin uninstalled",
		PluginID: pluginID,
	})
	return nil
}

// GetInstalledPlugins lists the locally installed plugins with their registry source and the
// version the registry currently offers.
func (a *RegistryApi) GetInstalledPlugins() (*InstalledPluginListDto, error) {
	items, err := a.service.Installed()
	if err != nil {
		return nil, fmt.Errorf("list installed plugins: %w", err)
	}
	dtos := make([]InstalledPluginDto, 0, len(items))
	for _, item := range items {
		updates := make([]PluginUpdateDto, 0, len(item.Updates))
		for _, update := range item.Updates {
			updates = append(updates, PluginUpdateDto{
				RegistryName: update.RegistryName,
				Version:      update.Version,
			})
		}
		dtos = append(dtos, InstalledPluginDto{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Group:       item.Group,
			Version:     item.Version,
			Registry:    item.Registry,
			Updates:     updates,
			InstalledAt: item.InstalledAt,
		})
	}
	return &InstalledPluginListDto{Plugins: dtos}, nil
}

// GetRegistries lists the configured plugin sources.
func (a *RegistryApi) GetRegistries() (*RegistryListDto, error) {
	registries, err := a.service.Registries()
	if err != nil {
		return nil, fmt.Errorf("list registries: %w", err)
	}
	dtos := make([]RegistryDto, 0, len(registries))
	for _, registry := range registries {
		dtos = append(dtos, RegistryDto{
			Name:    registry.Name,
			Address: registry.Address,
			AddedAt: registry.AddedAt,
		})
	}
	return &RegistryListDto{Registries: dtos}, nil
}

// AddRegistry fetches a registry address into the registry directory and remembers it.
func (a *RegistryApi) AddRegistry(name, address string) (*RegistryAddResultDto, error) {
	result, err := a.service.AddRegistry(name, address)
	if err != nil {
		return nil, fmt.Errorf("add registry %s: %w", name, err)
	}
	a.auditRecord(logging.AppRecord{
		Level:        logging.LevelInfo,
		Event:        logging.EventRegistryAdd,
		Msg:          "registry added",
		RegistryName: result.Name,
	})
	return &RegistryAddResultDto{
		Name:    result.Name,
		Plugins: result.Plugins,
		Path:    result.Path,
	}, nil
}

// RemoveRegistry forgets a registry and deletes its pulled files.
func (a *RegistryApi) RemoveRegistry(name string) error {
	if err := a.service.RemoveRegistry(name); err != nil {
		return fmt.Errorf("remove registry %s: %w", name, err)
	}
	a.auditRecord(logging.AppRecord{
		Level:        logging.LevelInfo,
		Event:        logging.EventRegistryRemove,
		Msg:          "registry removed",
		RegistryName: name,
	})
	return nil
}

func (a *RegistryApi) auditRecord(rec logging.AppRecord) {
	if a.audit != nil {
		a.audit(rec)
	}
}

// TestGitHubProxies probes each configured GitHub mirror prefix sequentially through a tiny GitHub
// file and reports the latency of every one. The prefix list is taken from the given settings, so
// the UI can test unsaved edits; the custom/system proxy fields are ignored because GitHub mode
// connects to the mirror hosts directly.
func (a *RegistryApi) TestGitHubProxies(cfg RegistryProxySettingsDto) ([]GitHubProxyProbeDto, error) {
	proxyCfg := domainSettings.RegistryProxySettings{
		Mode:           domainSettings.ProxyModeGitHub,
		GitHubPrefixes: cfg.GitHubPrefixes,
	}

	results := netproxy.ProbeGitHubPrefixes(proxyCfg)
	dtos := make([]GitHubProxyProbeDto, 0, len(results))
	for _, result := range results {
		dto := GitHubProxyProbeDto{
			Prefix:    result.Prefix,
			OK:        result.OK,
			Status:    result.Status,
			LatencyMs: result.Latency.Milliseconds(),
		}
		if result.Err != nil {
			dto.Error = result.Err.Error()
		}
		dtos = append(dtos, dto)
	}
	return dtos, nil
}

// InspectRegistryDirectory reports whether switching the registry directory would leave registry
// data behind and whether the target directory already holds some.
func (a *RegistryApi) InspectRegistryDirectory(oldDir, newDir string) (*RegistryDirectoryStateDto, error) {
	state, err := a.service.InspectRegistryDirectory(oldDir, newDir)
	if err != nil {
		return nil, fmt.Errorf("inspect registry directory: %w", err)
	}
	return &RegistryDirectoryStateDto{
		Same:       state.Same,
		OldHasData: state.OldHasData,
		NewHasData: state.NewHasData,
	}, nil
}

// MigrateRegistryDirectory applies the chosen handling (migrate/overwrite/delete) to the data of
// the old registry directory before the new directory is saved.
func (a *RegistryApi) MigrateRegistryDirectory(oldDir, newDir, mode string) (*RegistryMigrationResultDto, error) {
	count, err := a.runningTasks()
	if err != nil {
		return nil, fmt.Errorf("cannot verify running tasks: %w", err)
	}
	if count > 0 {
		return nil, fmt.Errorf("cannot change the registry directory while %d task(s) are still running; wait for them to finish before saving the directory settings", count)
	}
	result, err := a.service.MigrateRegistryDirectory(oldDir, newDir, mode)
	if err != nil {
		return nil, fmt.Errorf("migrate registry directory: %w", err)
	}
	return &RegistryMigrationResultDto{
		Migrated: result.Migrated,
		Skipped:  result.Skipped,
		Deleted:  result.Deleted,
	}, nil
}

func registryItemToDto(item appRegistry.Item) RegistryPluginDto {
	return RegistryPluginDto{
		ID:               item.Entry.ID,
		Name:             item.Entry.Name,
		Description:      item.Entry.Description,
		Group:            item.Entry.Group,
		Version:          item.Entry.Version,
		InstalledVersion: item.InstalledVersion,
		Platforms:        item.Entry.Platforms,
		RegistryName:     item.RegistryName,
	}
}
