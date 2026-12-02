package bootstrap

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gududege/tool-center/internal/adapter/wails"
	appPlugin "github.com/gududege/tool-center/internal/application/plugin"
	appRegistry "github.com/gududege/tool-center/internal/application/registry"
	appSettings "github.com/gududege/tool-center/internal/application/settings"
	appTask "github.com/gududege/tool-center/internal/application/task"
	"github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/apppaths"
	"github.com/gududege/tool-center/internal/infrastructure/events"
	"github.com/gududege/tool-center/internal/infrastructure/filesystem"
	"github.com/gududege/tool-center/internal/infrastructure/logging"
	infraSettings "github.com/gududege/tool-center/internal/infrastructure/persistence/settings"
	processInfra "github.com/gududege/tool-center/internal/infrastructure/process"
	"github.com/gududege/tool-center/internal/infrastructure/relayasset"
	"github.com/gududege/tool-center/internal/infrastructure/repositories"
	"github.com/gududege/tool-center/internal/infrastructure/terminal"
)

// WindowSizer abstracts window size reading (implemented by wails v3's application.Window,
// making it easy to substitute a fake implementation in tests).
type WindowSizer interface {
	Size() (width int, height int)
	IsMaximised() bool
}

// App is the application container holding all dependencies
type App struct {
	// Settings
	Settings     *settings.Settings
	SettingsRepo *infraSettings.Repository
	SettingsSvc  *appSettings.Service
	SettingsApi  *wails.SettingsApi

	// Paths resolved at startup. The base directory is the executable's directory (the directory
	// containing the .app bundle on macOS); settings.json and data/ live below it.
	BaseDir      string
	SettingsPath string
	DataPaths    RuntimePaths
	// StartupIssue is non-nil when the base directory is not writable or the data directories
	// cannot be created. The app still starts so the frontend can show a blocking dialog and quit.
	StartupIssue *StartupIssue
	RuntimeApi   *wails.RuntimeApi
	DataApi      *wails.DataApi
	// Logs owns the four log streams; nil when the log directory could not be created.
	Logs *logging.Manager

	// Window size persistence (event-driven, debounced)
	sizeMu           sync.Mutex
	sizeSaveTimer    *time.Timer
	LastWindowWidth  int
	LastWindowHeight int

	// Event
	EventBus    *events.InMemoryBus
	EventBridge *wails.EventBridge

	// Plugin
	PluginRepo *repositories.MemoryPluginRepository
	PluginSvc  *appPlugin.Service
	PluginApi  *wails.PluginApi

	// Plugin registry (browse/install from registry.json; installs into PluginDirectory)
	RegistrySvc *appRegistry.Service
	RegistryApi *wails.RegistryApi

	// Task
	TaskRepo *repositories.MemoryTaskRepository
	TaskSvc  *appTask.Service
	TaskApi  *wails.TaskApi

	// Process
	ProcessRunner    *processInfra.Runner
	ParameterBuilder *processInfra.ParameterBuilder

	// System
	SystemApi *wails.SystemApi

	// Font (data source for the font dropdown on the settings page)
	FontApi *wails.FontApi
}

// Initialize initializes all dependencies.
//
// pluginSchema is the embedded plugin.schema.json: the contract every plugin.json is
// validated against at load time, so it ships inside the binary instead of next to the plugins.
func Initialize(pluginSchema []byte) (*App, error) {
	// compile-time interface compliance check
	var _ appSettings.SettingsRepository = (*infraSettings.Repository)(nil)

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	slog.Info("initializing application...")

	// 1. Settings
	runtimePaths, startupIssue := prepareRuntimePaths()
	settingsRepo := infraSettings.NewRepository(runtimePaths.SettingsPath)
	if err := settingsRepo.Load(); err != nil {
		// A corrupt settings file falls back to defaults; the app keeps running. Only a directory
		// that cannot be written is fatal (reported through StartupIssue below).
		slog.Warn("load settings", "error", err)
	}
	settingsSvc := appSettings.NewService(settingsRepo)
	cfg, _ := settingsSvc.GetSettings()
	if startupIssue == nil {
		startupIssue = runtimePaths.applyDataDirectory(cfg)
	}

	// 2. Logs
	// The manager owns <data>/log. It replaces the temporary text handler once it exists; the app
	// keeps running without file logs when the directory could not be created (the startup dialog
	// reports that and quits).
	var logManager *logging.Manager
	if startupIssue == nil {
		logCfg := settings.LogSettings{}
		if cfg != nil {
			logCfg = cfg.Log
		}
		manager, logErr := logging.New(logging.Config{
			Dir:                  runtimePaths.LogDirectory,
			Level:                logging.ParseLevel(logCfg.Level),
			RetentionDays:        logCfg.RetentionDays,
			CompressThresholdMiB: logCfg.CompressThresholdMiB,
			MaxInlineMiB:         logCfg.MaxInlineMiB,
			AppVersion:           wails.AppVersion,
		})
		if logErr != nil {
			startupIssue = &StartupIssue{Path: runtimePaths.LogDirectory, Message: "create log manager: " + logErr.Error()}
		} else {
			logManager = manager
			slog.SetDefault(slog.New(logging.NewSlogHandler(logManager)))
			logManager.Start()
		}
	}

	// 2. Event Bus
	eventBus := events.NewInMemoryBus()

	// 3. Repositories
	pluginRepo := repositories.NewMemoryPluginRepository()
	taskRepo := repositories.NewMemoryTaskRepository()

	// 4. Infrastructure
	pluginLoader, err := filesystem.NewLoader(pluginSchema)
	if err != nil {
		return nil, err
	}
	paramBuilder := processInfra.NewParameterBuilder()
	processRunner := processInfra.NewRunner()

	// 5. Application Services
	dataPaths := appSettings.NewDataPathsProvider(runtimePaths.BaseDir, settingsSvc.GetSettings)
	pluginSvc := appPlugin.NewService(pluginRepo, pluginLoader, eventBus, settingsSvc.GetSettings, dataPaths)
	// The proxy is read live for every run: a change in Settings applies to the next task without a
	// restart. Running tasks keep the environment they were started with.
	proxyProvider := func() (settings.ProxySettings, error) {
		current, err := settingsSvc.GetSettings()
		if err != nil {
			return settings.ProxySettings{}, err
		}
		return current.Proxy, nil
	}
	// Interpreter paths/options follow the same rule: read per task, so the Interpreter tab takes
	// effect on the next run instead of requiring a restart.
	runnerConfigProvider := func() (map[string]string, map[string]string, error) {
		current, err := settingsSvc.GetSettings()
		if err != nil {
			return nil, nil, err
		}
		return current.RunnerPaths, current.RunnerOptions, nil
	}
	taskSvc := appTask.NewService(taskRepo, pluginRepo, processRunner, paramBuilder, eventBus, cfg.MaxOutputLines, runnerConfigProvider, proxyProvider, logManager)
	// Interactive runs use a relay extracted next to the data directory; the extraction happens on
	// the first interactive run (and again when the app version or relay payload changes).
	relayPath := func() (string, error) {
		paths, err := dataPaths()
		if err != nil {
			return "", err
		}
		return relayasset.Extract(filepath.Join(paths.Data, "bin"), wails.AppVersion)
	}
	taskSvc.SetTerminal(terminal.NewLauncher(), relayPath)
	// The registry service refuses to touch a plugin whose tasks are still running, so it reads the
	// live per-plugin count from the task service.
	registrySvc := appRegistry.NewService(settingsSvc.GetSettings, pluginSvc, taskSvc.CountActiveForPlugin, dataPaths)

	// 6. Wails APIs
	// The settings and registry APIs refuse directory changes while a task is still active (and the
	// settings API also while a plugin install or registry pull is in flight), so they read the live
	// state from those services instead of a snapshot.
	settingsApi := wails.NewSettingsApi(settingsSvc, taskSvc.CountActive, registrySvc.Busy)
	registryApi := wails.NewRegistryApi(registrySvc, taskSvc.CountActive)
	runtimeApi := wails.NewRuntimeApi(wails.RuntimePathsDto{
		BaseDir:           runtimePaths.BaseDir,
		SettingsPath:      runtimePaths.SettingsPath,
		DataDirectory:     runtimePaths.DataDirectory,
		PluginsDirectory:  runtimePaths.PluginsDirectory,
		RegistryDirectory: runtimePaths.RegistryDirectory,
		LogDirectory:      runtimePaths.LogDirectory,
		Writable:          runtimePaths.Writable,
		StartupError:      startupIssue.Error(),
	})
	if logManager != nil {
		runtimeApi.SetLogManager(logManager)
	}
	// The migration API activates the new location only after the files are in place (or after a
	// skip decision), so the logger never opens a current file that a copy would overwrite.
	dataApi := wails.NewDataApi(runtimePaths.BaseDir, taskSvc.CountActive, func() {
		if logManager != nil {
			// Windows refuses to rename/delete open files; close the old log files before moving.
			logManager.CloseFiles()
		}
	}, func(dataDir string) error {
		data, pluginsDir, registryDir, logsDir := apppaths.DataDirs(runtimePaths.BaseDir, dataDir)
		if logManager != nil {
			if err := logManager.SetDir(logsDir); err != nil {
				return err
			}
		}
		runtimeApi.UpdatePaths(wails.RuntimePathsDto{
			BaseDir:           runtimePaths.BaseDir,
			SettingsPath:      runtimePaths.SettingsPath,
			DataDirectory:     data,
			PluginsDirectory:  pluginsDir,
			RegistryDirectory: registryDir,
			LogDirectory:      logsDir,
			Writable:          runtimePaths.Writable,
		})
		return nil
	})
	if startupIssue != nil {
		slog.Error("startup path check failed", "path", startupIssue.Path, "error", startupIssue.Message)
	}
	if logManager != nil {
		settingsApi.SetLogPolicyListener(func(policy settings.LogSettings) {
			logManager.SetLogPolicy(
				logging.ParseLevel(policy.Level),
				policy.RetentionDays,
				policy.CompressThresholdMiB,
				policy.MaxInlineMiB,
			)
		})
		audit := func(rec logging.AppRecord) {
			if err := logManager.LogApp(rec); err != nil {
				slog.Warn("write audit log", "event", rec.Event, "error", err)
			}
		}
		settingsApi.SetAuditLogger(audit)
		registryApi.SetAuditLogger(audit)
	}
	pluginApi := wails.NewPluginApi(pluginSvc)
	taskApi := wails.NewTaskApi(taskSvc)
	systemApi := wails.NewSystemApi()
	fontApi := wails.NewFontApi()
	// Font enumeration reads hundreds of font files; warm it up in the background to avoid a stall on first opening the settings page.
	go fontApi.ListFonts()

	// 7. Event Bridge
	eventBridge := wails.NewEventBridge(eventBus)

	// 8. Load plugins
	slog.Info("loading plugins...")
	if err := pluginSvc.LoadPlugins(); err != nil {
		slog.Error("load plugins", "error", err)
	}

	slog.Info("application initialized")
	return &App{
		Settings:         cfg,
		SettingsRepo:     settingsRepo,
		SettingsSvc:      settingsSvc,
		SettingsApi:      settingsApi,
		BaseDir:          runtimePaths.BaseDir,
		SettingsPath:     runtimePaths.SettingsPath,
		DataPaths:        runtimePaths,
		StartupIssue:     startupIssue,
		RuntimeApi:       runtimeApi,
		DataApi:          dataApi,
		Logs:             logManager,
		EventBus:         eventBus,
		EventBridge:      eventBridge,
		PluginRepo:       pluginRepo,
		PluginSvc:        pluginSvc,
		PluginApi:        pluginApi,
		RegistrySvc:      registrySvc,
		RegistryApi:      registryApi,
		TaskRepo:         taskRepo,
		TaskSvc:          taskSvc,
		TaskApi:          taskApi,
		ProcessRunner:    processRunner,
		ParameterBuilder: paramBuilder,
		SystemApi:        systemApi,
		FontApi:          fontApi,
	}, nil
}

// sizeSaveDebounce is the window size debounce interval: no disk write during continuous drag-resizing; write once after it stops
const sizeSaveDebounce = 500 * time.Millisecond

// minSaveableWindowSize: windows smaller than this are treated as transient sizes during
// creation/hiding and are not persisted (to prevent intermediate states like 160x28 from being
// written to settings and restoring a tiny window on the next launch)
const minSaveableWindowWidth = 400
const minSaveableWindowHeight = 300

// ScheduleWindowSizeSave persists the window size with debouncing.
// Called from window resize/move event hooks (replacing the old 2-second polling goroutine,
// eliminating a resident periodic wakeup).
// Maximised windows are skipped, to avoid opening maximised on the next launch.
func (a *App) ScheduleWindowSizeSave(win WindowSizer) {
	a.sizeMu.Lock()
	defer a.sizeMu.Unlock()
	if a.sizeSaveTimer != nil {
		a.sizeSaveTimer.Stop()
	}
	a.sizeSaveTimer = time.AfterFunc(sizeSaveDebounce, func() {
		a.saveWindowSize(win)
	})
}

// SaveWindowSizeNow saves the window size immediately (cancelling any pending debounce timer), for persisting before exit.
func (a *App) SaveWindowSizeNow(win WindowSizer) {
	a.sizeMu.Lock()
	if a.sizeSaveTimer != nil {
		a.sizeSaveTimer.Stop()
		a.sizeSaveTimer = nil
	}
	a.sizeMu.Unlock()
	a.saveWindowSize(win)
}

func (a *App) saveWindowSize(win WindowSizer) {
	w, h := win.Size()
	if w < minSaveableWindowWidth || h < minSaveableWindowHeight {
		return
	}
	if win.IsMaximised() {
		return
	}

	a.sizeMu.Lock()
	unchanged := w == a.LastWindowWidth && h == a.LastWindowHeight
	a.sizeMu.Unlock()
	if unchanged {
		return
	}

	if err := a.SettingsSvc.UpdateWindowSize(w, h); err != nil {
		slog.Error("save window size", "error", err)
		return
	}

	a.sizeMu.Lock()
	a.LastWindowWidth = w
	a.LastWindowHeight = h
	a.sizeMu.Unlock()
	slog.Debug("window size saved", "width", w, "height", h)
}
