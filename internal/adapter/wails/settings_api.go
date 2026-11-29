package wails

import (
	"github.com/cli-tool-center/tool-center/internal/application/settings"
	domainSettings "github.com/cli-tool-center/tool-center/internal/domain/settings"
)

// SettingsApi provides settings-related APIs
type SettingsApi struct {
	service *settings.Service
}

// NewSettingsApi creates the settings API
func NewSettingsApi(service *settings.Service) *SettingsApi {
	return &SettingsApi{service: service}
}

// GetSettings returns the settings
func (a *SettingsApi) GetSettings() (*SettingsDto, error) {
	s, err := a.service.GetSettings()
	if err != nil {
		return nil, err
	}
	return &SettingsDto{
		Theme:            s.Theme,
		AccentColor:      s.AccentColor,
		FontFamily:       s.FontFamily,
		MonoFontFamily:   s.MonoFontFamily,
		FontSize:         s.FontSize,
		FontWeight:       s.FontWeight,
		PluginDirectory:  s.PluginDirectory,
		Language:         s.Language,
		SidebarCollapsed: s.SidebarCollapsed,
		SidebarSize:      s.SidebarSize,
		BottomPanelSize:  s.BottomPanelSize,
		BottomTab:        s.BottomTab,
		RunnerPaths:      s.RunnerPaths,
		RunnerOptions:    s.RunnerOptions,
	}, nil
}

// SaveSettings saves the settings
func (a *SettingsApi) SaveSettings(dto SettingsDto) error {
	current, err := a.service.GetSettings()
	if err != nil {
		current = domainSettings.DefaultSettings()
	}
	s := &domainSettings.Settings{
		Theme:             dto.Theme,
		AccentColor:       dto.AccentColor,
		FontFamily:        dto.FontFamily,
		MonoFontFamily:    dto.MonoFontFamily,
		FontSize:          dto.FontSize,
		FontWeight:        dto.FontWeight,
		PluginDirectory:   dto.PluginDirectory,
		MaxOutputLines:    current.MaxOutputLines,
		MaxTaskHistory:    current.MaxTaskHistory,
		AutoReloadPlugins: current.AutoReloadPlugins,
		Language:          dto.Language,
		SidebarCollapsed:  dto.SidebarCollapsed,
		SidebarSize:       dto.SidebarSize,
		BottomPanelSize:   dto.BottomPanelSize,
		BottomTab:         dto.BottomTab,
		RunnerPaths:       dto.RunnerPaths,
		RunnerOptions:     dto.RunnerOptions,
		// WindowWidth/WindowHeight are not part of the DTO (they are only stored directly
		// by main.go OnShutdown via SettingsSvc.SaveSettings). When the frontend saves through
		// this method it must carry over the current window size; otherwise values saved by
		// OnShutdown would be zeroed, causing the next launch to fall back to the default size.
		WindowWidth:  current.WindowWidth,
		WindowHeight: current.WindowHeight,
	}
	// Appearance fields that may be omitted from the DTO: fall back to current when omitted,
	// so older frontend calls do not zero out new fields.
	if s.AccentColor == "" {
		s.AccentColor = current.AccentColor
	}
	if s.FontFamily == "" {
		s.FontFamily = current.FontFamily
	}
	if s.MonoFontFamily == "" {
		s.MonoFontFamily = current.MonoFontFamily
	}
	if s.FontSize == 0 {
		s.FontSize = current.FontSize
	}
	if s.FontWeight == 0 {
		s.FontWeight = current.FontWeight
	}
	if s.Theme == "" {
		s.Theme = current.Theme
	}
	if s.Language == "" {
		s.Language = current.Language
	}
	if s.RunnerPaths == nil {
		s.RunnerPaths = current.RunnerPaths
	}
	if s.RunnerOptions == nil {
		s.RunnerOptions = current.RunnerOptions
	}
	return a.service.SaveSettings(s)
}
