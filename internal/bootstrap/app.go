package bootstrap

import (
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/gududege/tool-center/internal/adapter/wails"
	appPlugin "github.com/gududege/tool-center/internal/application/plugin"
	appRegistry "github.com/gududege/tool-center/internal/application/registry"
	appSettings "github.com/gududege/tool-center/internal/application/settings"
	appTask "github.com/gududege/tool-center/internal/application/task"
	"github.com/gududege/tool-center/internal/domain/settings"
	"github.com/gududege/tool-center/internal/infrastructure/events"
	"github.com/gududege/tool-center/internal/infrastructure/filesystem"
	infraSettings "github.com/gududege/tool-center/internal/infrastructure/persistence/settings"
	processInfra "github.com/gududege/tool-center/internal/infrastructure/process"
	"github.com/gududege/tool-center/internal/infrastructure/repositories"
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
	settingsPath := "settings.json"
	settingsRepo := infraSettings.NewRepository(settingsPath)
	if err := settingsRepo.Load(); err != nil {
		slog.Warn("load settings", "error", err)
	}
	settingsSvc := appSettings.NewService(settingsRepo)
	cfg, _ := settingsSvc.GetSettings()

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
	pluginSvc := appPlugin.NewService(pluginRepo, pluginLoader, eventBus, settingsSvc.GetSettings)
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
	taskSvc := appTask.NewService(taskRepo, pluginRepo, processRunner, paramBuilder, eventBus, cfg.MaxOutputLines, runnerConfigProvider, proxyProvider)
	// The registry service refuses to touch a plugin whose tasks are still running, so it reads the
	// live per-plugin count from the task service.
	registrySvc := appRegistry.NewService(settingsSvc.GetSettings, pluginSvc, taskSvc.CountActiveForPlugin)

	// 6. Wails APIs
	// The settings and registry APIs refuse directory changes while a task is still active (and the
	// settings API also while a plugin install or registry pull is in flight), so they read the live
	// state from those services instead of a snapshot.
	settingsApi := wails.NewSettingsApi(settingsSvc, taskSvc.CountActive, registrySvc.Busy)
	pluginApi := wails.NewPluginApi(pluginSvc)
	registryApi := wails.NewRegistryApi(registrySvc, taskSvc.CountActive)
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
