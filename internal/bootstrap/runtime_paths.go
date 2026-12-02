package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"

	domainSettings "github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/apppaths"
)

// RuntimePaths is the set of directories resolved at startup. The base directory is the
// executable's directory (the directory containing the .app bundle on macOS); settings.json and
// data/ live below it, unless the user configured an absolute DataDirectory.
type RuntimePaths struct {
	BaseDir           string
	SettingsPath      string
	DataDirectory     string
	PluginsDirectory  string
	RegistryDirectory string
	LogDirectory      string
	// Writable reports whether the base directory accepted a probe file at startup.
	Writable bool
}

// StartupIssue describes a startup problem that must be shown to the user before the app exits:
// the base directory is not writable, or one of the data directories cannot be created.
type StartupIssue struct {
	Path    string
	Message string
}

func (i *StartupIssue) Error() string {
	if i == nil {
		return ""
	}
	return fmt.Sprintf("%s: %s", i.Path, i.Message)
}

// prepareRuntimePaths resolves the base directory and settings path, and probes the base directory
// for writability. A failure is reported, not fatal: the app still starts so the frontend can show
// a blocking dialog and quit.
func prepareRuntimePaths() (RuntimePaths, *StartupIssue) {
	base, err := apppaths.BaseDir()
	if err != nil {
		// Fall back to the working directory so the app can start and report the problem.
		wd, wdErr := os.Getwd()
		if wdErr != nil {
			wd = "."
		}
		return RuntimePaths{
			BaseDir:      wd,
			SettingsPath: filepath.Join(wd, "settings.json"),
		}, &StartupIssue{Path: wd, Message: err.Error()}
	}

	paths := RuntimePaths{
		BaseDir:      base,
		SettingsPath: filepath.Join(base, "settings.json"),
	}
	if err := apppaths.Writable(base); err != nil {
		return paths, &StartupIssue{Path: base, Message: err.Error()}
	}
	paths.Writable = true
	return paths, nil
}

// applyDataDirectory resolves <DataDirectory>/plugins, registry and log, and creates them. It is
// called after settings are loaded, so a configured absolute directory is honored.
func (p *RuntimePaths) applyDataDirectory(cfg *domainSettings.Settings) *StartupIssue {
	dataDir := "./data"
	if cfg != nil && cfg.DataDirectory != "" {
		dataDir = cfg.DataDirectory
	}
	data, plugins, registry, logs := apppaths.DataDirs(p.BaseDir, dataDir)
	p.DataDirectory = data
	p.PluginsDirectory = plugins
	p.RegistryDirectory = registry
	p.LogDirectory = logs

	for _, dir := range []string{data, plugins, registry, logs} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return &StartupIssue{Path: dir, Message: fmt.Sprintf("create data directory: %v", err)}
		}
	}
	return nil
}
