package wails

import (
	"fmt"

	"github.com/gududege/tool-center/internal/application/settings"
	domainSettings "github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/logging"
)

// SettingsApi provides settings-related APIs
type SettingsApi struct {
	service      *settings.Service
	runningTasks func() (int, error)
	// registryBusy reports whether an install or registry pull is in flight. Those operations can
	// run for minutes and captured the configured directories when they started, so a directory
	// change is refused while one of them is active.
	registryBusy func() bool
	// logPolicy receives the stored log policy after a save, so level/retention changes apply
	// without a restart.
	logPolicy func(domainSettings.LogSettings)
	// audit receives user-action records for application.log.
	audit func(logging.AppRecord)
}

// NewSettingsApi creates the settings API. runningTasks reports how many tasks are still active;
// it is used to refuse directory changes while a task started from the old directory is running.
// registryBusy reports whether a registry write operation is in flight; it is used for the same
// refusal. An error from runningTasks is treated as "unknown, therefore not safe", and nil
// callbacks mean "nothing is ever running".
func NewSettingsApi(service *settings.Service, runningTasks func() (int, error), registryBusy func() bool) *SettingsApi {
	if runningTasks == nil {
		runningTasks = func() (int, error) { return 0, nil }
	}
	if registryBusy == nil {
		registryBusy = func() bool { return false }
	}
	return &SettingsApi{service: service, runningTasks: runningTasks, registryBusy: registryBusy}
}

// SetLogPolicyListener installs the sink that applies log policy changes immediately.
func (a *SettingsApi) SetLogPolicyListener(fn func(domainSettings.LogSettings)) {
	a.logPolicy = fn
}

// SetAuditLogger installs the application.log sink for user actions.
func (a *SettingsApi) SetAuditLogger(fn func(logging.AppRecord)) {
	a.audit = fn
}

// GetSettings returns the settings
func (a *SettingsApi) GetSettings() (*SettingsDto, error) {
	s, err := a.service.GetSettings()
	if err != nil {
		return nil, err
	}
	openTabs := make([]OpenTabDto, len(s.OpenTabs))
	for i, tab := range s.OpenTabs {
		openTabs[i] = OpenTabDto{
			ID:          tab.ID,
			PluginID:    tab.PluginID,
			Name:        tab.Name,
			FormData:    tab.FormData,
			Interactive: tab.Interactive,
			Preview:     tab.Preview,
		}
	}
	return &SettingsDto{
		Theme:          s.Theme,
		AccentColor:    s.AccentColor,
		FontFamily:     s.FontFamily,
		MonoFontFamily: s.MonoFontFamily,
		FontSize:       s.FontSize,
		FontWeight:     s.FontWeight,
		DataDirectory:  s.DataDirectory,
		Log: &LogSettingsDto{
			Level:                s.Log.Level,
			RetentionDays:        s.Log.RetentionDays,
			CompressThresholdMiB: s.Log.CompressThresholdMiB,
			MaxInlineMiB:         s.Log.MaxInlineMiB,
		},
		MaxOutputLines:   s.MaxOutputLines,
		Language:         s.Language,
		SidebarCollapsed: s.SidebarCollapsed,
		SidebarSize:      s.SidebarSize,
		BottomPanelSize:  s.BottomPanelSize,
		BottomTab:        s.BottomTab,
		RunnerPaths:      s.RunnerPaths,
		RunnerOptions:    s.RunnerOptions,
		Proxy: &ProxySettingsDto{
			Mode:     s.Proxy.Mode,
			Protocol: s.Proxy.Protocol,
			Host:     s.Proxy.Host,
			Port:     s.Proxy.Port,
			Username: s.Proxy.Username,
			Password: s.Proxy.Password,
		},
		RegistryProxy: &RegistryProxySettingsDto{
			Mode:           s.RegistryProxy.Mode,
			GitHubPrefixes: s.RegistryProxy.GitHubPrefixes,
			Protocol:       s.RegistryProxy.Protocol,
			Host:           s.RegistryProxy.Host,
			Port:           s.RegistryProxy.Port,
			Username:       s.RegistryProxy.Username,
			Password:       s.RegistryProxy.Password,
		},
		OpenTabs:    openTabs,
		ActiveTabID: s.ActiveTabID,
	}, nil
}

// SaveSettings saves the settings.
//
// Everything runs inside the settings repository lock (UpdateSettings) and only the fields the
// DTO owns are assigned. OpenTabs/ActiveTabID, WindowWidth/Height and the Max* limits belong to
// other writers: reading them first and writing the whole object back would let a concurrent
// SaveOpenTabs/UpdateWindowSize write be silently reverted.
func (a *SettingsApi) SaveSettings(dto SettingsDto) error {
	return a.service.UpdateSettings(func(s *domainSettings.Settings) error {
		before := *s
		dataDirectory := dto.DataDirectory
		if dataDirectory == "" {
			dataDirectory = s.DataDirectory
		}

		// A running process was started from the old directory, and the plugin scan is about to be
		// pointed elsewhere. Refuse the change until every task has finished (the frontend shows the
		// same rule as a dialog; this is the authoritative check).
		if dataDirectory != s.DataDirectory {
			// An install or registry pull can run for minutes and already captured its destination
			// path, so switching a directory underneath it would write to the abandoned location.
			if a.registryBusy() {
				return fmt.Errorf("cannot change the data directory while a plugin install or registry update is in progress; wait for it to finish before saving the directory settings")
			}
			count, err := a.runningTasks()
			if err != nil {
				return fmt.Errorf("cannot verify running tasks: %w", err)
			}
			if count > 0 {
				return fmt.Errorf("cannot change the data directory while %d task(s) are still running; wait for them to finish before saving the directory settings", count)
			}
		}

		// Appearance fields may be omitted from a DTO: keep the stored value in that case.
		if dto.Theme != "" {
			s.Theme = dto.Theme
		}
		if dto.AccentColor != "" {
			s.AccentColor = dto.AccentColor
		}
		if dto.FontFamily != "" {
			s.FontFamily = dto.FontFamily
		}
		if dto.MonoFontFamily != "" {
			s.MonoFontFamily = dto.MonoFontFamily
		}
		if dto.FontSize != 0 {
			s.FontSize = dto.FontSize
		}
		if dto.FontWeight != 0 {
			s.FontWeight = dto.FontWeight
		}
		if dto.Language != "" {
			s.Language = dto.Language
		}
		if dto.RunnerPaths != nil {
			s.RunnerPaths = dto.RunnerPaths
		}
		if dto.RunnerOptions != nil {
			s.RunnerOptions = dto.RunnerOptions
		}
		if dto.Proxy != nil {
			proxy := domainSettings.ProxySettings{
				Mode:     dto.Proxy.Mode,
				Protocol: dto.Proxy.Protocol,
				Host:     dto.Proxy.Host,
				Port:     dto.Proxy.Port,
				Username: dto.Proxy.Username,
				Password: dto.Proxy.Password,
			}
			if err := proxy.Validate(); err != nil {
				return fmt.Errorf("invalid proxy settings: %w", err)
			}
			s.Proxy = proxy.Normalized()
		}
		if dto.RegistryProxy != nil {
			proxy := domainSettings.RegistryProxySettings{
				Mode:           dto.RegistryProxy.Mode,
				GitHubPrefixes: dto.RegistryProxy.GitHubPrefixes,
				Protocol:       dto.RegistryProxy.Protocol,
				Host:           dto.RegistryProxy.Host,
				Port:           dto.RegistryProxy.Port,
				Username:       dto.RegistryProxy.Username,
				Password:       dto.RegistryProxy.Password,
			}
			if err := proxy.Validate(); err != nil {
				return fmt.Errorf("invalid registry proxy settings: %w", err)
			}
			s.RegistryProxy = proxy.Normalized()
		}

		s.DataDirectory = dataDirectory
		if dto.Log != nil {
			logSettings := domainSettings.LogSettings{
				Level:                dto.Log.Level,
				RetentionDays:        dto.Log.RetentionDays,
				CompressThresholdMiB: dto.Log.CompressThresholdMiB,
				MaxInlineMiB:         dto.Log.MaxInlineMiB,
			}
			if err := logSettings.Validate(); err != nil {
				return fmt.Errorf("invalid log settings: %w", err)
			}
			s.Log = logSettings.Normalized()
		}
		if dto.MaxOutputLines != 0 {
			if dto.MaxOutputLines < domainSettings.MinMaxOutputLines || dto.MaxOutputLines > domainSettings.MaxMaxOutputLines {
				return fmt.Errorf("max output lines must be between %d and %d", domainSettings.MinMaxOutputLines, domainSettings.MaxMaxOutputLines)
			}
			s.MaxOutputLines = dto.MaxOutputLines
		}
		s.SidebarCollapsed = dto.SidebarCollapsed
		s.SidebarSize = dto.SidebarSize
		s.BottomPanelSize = dto.BottomPanelSize
		s.BottomTab = dto.BottomTab

		if a.logPolicy != nil {
			a.logPolicy(s.Log)
		}
		if a.audit != nil {
			changed := diffSettings(&before, s)
			if len(changed) > 0 {
				a.audit(logging.AppRecord{
					Level:   logging.LevelInfo,
					Event:   logging.EventSettingsSave,
					Msg:     "settings saved",
					DataDir: s.DataDirectory,
					Changed: changed,
				})
			}
		}

		return nil
	})
}

// SaveOpenTabs persists the workspace tab layout (names, order, parameter values and the active
// tab). It is the only writer of these fields.
func (a *SettingsApi) SaveOpenTabs(tabs []OpenTabDto, activeTabID string) error {
	openTabs := make([]domainSettings.OpenTab, len(tabs))
	for i, tab := range tabs {
		openTabs[i] = domainSettings.OpenTab{
			ID:          tab.ID,
			PluginID:    tab.PluginID,
			Name:        tab.Name,
			FormData:    tab.FormData,
			Interactive: tab.Interactive,
			Preview:     tab.Preview,
		}
	}
	if err := a.service.UpdateOpenTabs(openTabs, activeTabID); err != nil {
		return fmt.Errorf("save open tabs: %w", err)
	}
	return nil
}
