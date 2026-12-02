package wails

import (
	"reflect"

	"github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/logging"
)

// diffSettings reports the user-visible settings that changed. UI-only state (window size, panel
// sizes, open tabs) is intentionally omitted, and proxy passwords are masked.
func diffSettings(before, after *settings.Settings) map[string]logging.FieldChange {
	changed := make(map[string]logging.FieldChange)
	add := func(key string, oldValue, newValue any) {
		if reflect.DeepEqual(oldValue, newValue) {
			return
		}
		changed[key] = logging.FieldChange{Old: oldValue, New: newValue}
	}
	addMasked := func(key string, oldValue, newValue string) {
		if oldValue == newValue {
			return
		}
		changed[key] = logging.FieldChange{Old: "***", New: "***"}
	}

	add("theme", before.Theme, after.Theme)
	add("accentColor", before.AccentColor, after.AccentColor)
	add("fontFamily", before.FontFamily, after.FontFamily)
	add("monoFontFamily", before.MonoFontFamily, after.MonoFontFamily)
	add("fontSize", before.FontSize, after.FontSize)
	add("fontWeight", before.FontWeight, after.FontWeight)
	add("language", before.Language, after.Language)
	add("dataDirectory", before.DataDirectory, after.DataDirectory)
	add("maxOutputLines", before.MaxOutputLines, after.MaxOutputLines)
	add("log.level", before.Log.Level, after.Log.Level)
	add("log.retentionDays", before.Log.RetentionDays, after.Log.RetentionDays)
	add("log.compressThresholdMiB", before.Log.CompressThresholdMiB, after.Log.CompressThresholdMiB)
	add("log.maxInlineMiB", before.Log.MaxInlineMiB, after.Log.MaxInlineMiB)
	add("runnerPaths", before.RunnerPaths, after.RunnerPaths)
	add("runnerOptions", before.RunnerOptions, after.RunnerOptions)

	add("proxy.mode", before.Proxy.Mode, after.Proxy.Mode)
	add("proxy.protocol", before.Proxy.Protocol, after.Proxy.Protocol)
	add("proxy.host", before.Proxy.Host, after.Proxy.Host)
	add("proxy.port", before.Proxy.Port, after.Proxy.Port)
	add("proxy.username", before.Proxy.Username, after.Proxy.Username)
	addMasked("proxy.password", before.Proxy.Password, after.Proxy.Password)

	add("registryProxy.mode", before.RegistryProxy.Mode, after.RegistryProxy.Mode)
	add("registryProxy.githubPrefixes", before.RegistryProxy.GitHubPrefixes, after.RegistryProxy.GitHubPrefixes)
	add("registryProxy.protocol", before.RegistryProxy.Protocol, after.RegistryProxy.Protocol)
	add("registryProxy.host", before.RegistryProxy.Host, after.RegistryProxy.Host)
	add("registryProxy.port", before.RegistryProxy.Port, after.RegistryProxy.Port)
	add("registryProxy.username", before.RegistryProxy.Username, after.RegistryProxy.Username)
	addMasked("registryProxy.password", before.RegistryProxy.Password, after.RegistryProxy.Password)

	return changed
}
