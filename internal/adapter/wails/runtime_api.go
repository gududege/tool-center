package wails

import (
	"fmt"
	"os"
	"sync"

	"github.com/gududege/tool-center/internal/infrastructure/logging"
	"github.com/gududege/tool-center/internal/infrastructure/relayasset"
	"github.com/gududege/tool-center/internal/infrastructure/terminal"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// RuntimePathsDto is the resolved startup directory set plus the startup problem (empty when the
// app is healthy). The frontend shows a blocking dialog and quits when StartupError is set.
type RuntimePathsDto struct {
	BaseDir           string `json:"baseDir"`
	SettingsPath      string `json:"settingsPath"`
	DataDirectory     string `json:"dataDirectory"`
	PluginsDirectory  string `json:"pluginsDirectory"`
	RegistryDirectory string `json:"registryDirectory"`
	LogDirectory      string `json:"logDirectory"`
	Writable          bool   `json:"writable"`
	StartupError      string `json:"startupError,omitempty"`
}

// TerminalSupportDto reports whether interactive runs can be launched in this build/platform.
type TerminalSupportDto struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// RuntimeApi exposes startup paths, directory actions and the quit action used by the startup
// error dialog. The paths are mutable: changing DataDirectory updates them without a restart.
type RuntimeApi struct {
	mu         sync.RWMutex
	paths      RuntimePathsDto
	logManager *logging.Manager
}

// NewRuntimeApi creates the runtime API from the values resolved by bootstrap.
func NewRuntimeApi(paths RuntimePathsDto) *RuntimeApi {
	return &RuntimeApi{paths: paths}
}

// SetLogManager attaches the live log manager (log size and form event auditing).
//wails:ignore
func (a *RuntimeApi) SetLogManager(manager *logging.Manager) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.logManager = manager
}

// GetRuntimePaths returns the directories resolved at startup (or after a DataDirectory change).
func (a *RuntimeApi) GetRuntimePaths() RuntimePathsDto {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.paths
}

// UpdatePaths replaces the resolved paths after a DataDirectory change.
//wails:ignore
func (a *RuntimeApi) UpdatePaths(paths RuntimePathsDto) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.paths = paths
}

// GetTerminalSupport reports whether the Run button may open a native terminal. The frontend
// disables interactive runs (and explains why) when this is false; silent runs keep working.
func (a *RuntimeApi) GetTerminalSupport() TerminalSupportDto {
	if !relayasset.HasEmbedded() {
		return TerminalSupportDto{Available: false, Reason: "the terminal relay is not embedded in this build"}
	}
	if ok, reason := terminal.Available(); !ok {
		return TerminalSupportDto{Available: false, Reason: reason}
	}
	return TerminalSupportDto{Available: true}
}

// GetLogSize returns the total size of the log directory.
func (a *RuntimeApi) GetLogSize() (int64, error) {
	a.mu.RLock()
	manager := a.logManager
	a.mu.RUnlock()
	if manager == nil {
		return 0, fmt.Errorf("log manager is not available")
	}
	return manager.LogSize()
}

// OpenDirectory opens one of the data directories in the system file manager, creating it first
// when missing. kind is data, plugins, registry or log.
func (a *RuntimeApi) OpenDirectory(kind string) error {
	paths := a.GetRuntimePaths()
	var dir string
	switch kind {
	case "data":
		dir = paths.DataDirectory
	case "plugins":
		dir = paths.PluginsDirectory
	case "registry":
		dir = paths.RegistryDirectory
	case "log":
		dir = paths.LogDirectory
	default:
		return fmt.Errorf("unknown data directory %q", kind)
	}
	if dir == "" {
		return fmt.Errorf("directory %q is not available", kind)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}
	app := application.Get()
	if app == nil {
		return fmt.Errorf("application is not running")
	}
	return app.Env.OpenFileManager(dir, false)
}

// LogFormEvent records a form import/export action in application.log.
func (a *RuntimeApi) LogFormEvent(kind, pluginID, tabName string) error {
	var event string
	switch kind {
	case "import":
		event = logging.EventFormImport
	case "export":
		event = logging.EventFormExport
	default:
		return fmt.Errorf("unknown form event %q", kind)
	}
	a.mu.RLock()
	manager := a.logManager
	a.mu.RUnlock()
	if manager == nil {
		return nil
	}
	return manager.LogApp(logging.AppRecord{
		Level:    logging.LevelInfo,
		Event:    event,
		Msg:      "form " + kind,
		PluginID: pluginID,
		TabName:  tabName,
	})
}

// Quit terminates the app (the startup error dialog calls this after the user confirms).
func (a *RuntimeApi) Quit() error {
	app := application.Get()
	if app == nil {
		return fmt.Errorf("quit: application is not running")
	}
	app.Quit()
	return nil
}
