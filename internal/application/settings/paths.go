package settings

import (
	"github.com/gududege/tool-center/internal/infrastructure/apppaths"
)

// DataPaths is the resolved data tree: <data> and its three fixed subdirectories.
type DataPaths struct {
	Data     string
	Plugins  string
	Registry string
	Log      string
}

// DataPathsProvider resolves the live data paths. Services that read or write the plugin,
// registry or log directories call it per operation, so a DataDirectory change takes effect
// without restarting the app.
type DataPathsProvider func() (DataPaths, error)

// NewDataPathsProvider builds a provider that resolves DataDirectory against baseDir. baseDir is
// the executable's directory (the directory containing the .app bundle on macOS).
func NewDataPathsProvider(baseDir string, provider SettingsProvider) DataPathsProvider {
	return func() (DataPaths, error) {
		cfg, err := provider()
		if err != nil {
			return DataPaths{}, err
		}
		dataDir := "./data"
		if cfg != nil && cfg.DataDirectory != "" {
			dataDir = cfg.DataDirectory
		}
		data, plugins, registry, logs := apppaths.DataDirs(baseDir, dataDir)
		return DataPaths{Data: data, Plugins: plugins, Registry: registry, Log: logs}, nil
	}
}
