package settings

import "fmt"

// Settings holds the system configuration
type Settings struct {
	// Theme: system (follow the OS, default) | light | dark
	Theme string
	// AccentColor is the accent color id (neutral/red/rose/orange/..., see frontend lib/appearance.ts),
	// applied to buttons, Switch, Slider, focus rings, and the sidebar primary.
	AccentColor string
	// FontFamily is the UI font family name (Geist is bundled by default); MonoFontFamily is the monospace font,
	// whose allowed values are fonts installed on the system (see internal/infrastructure/fonts).
	FontFamily     string
	MonoFontFamily string
	// FontSize is the base font size (px); FontWeight is the font weight (300/400/600/700).
	FontSize   int
	FontWeight int
	// DataDirectory is the root that holds the three fixed subdirectories plugins/, registry/ and
	// log/. It replaces the former separate plugin/registry directory settings. A relative value is
	// resolved against the application base directory (the executable's directory), not the process
	// working directory.
	DataDirectory string
	// Log configures the four log files under <DataDirectory>/log.
	Log LogSettings
	// MaxOutputLines caps how many output lines the output panel renders in memory.
	MaxOutputLines    int
	AutoReloadPlugins bool

	// PluginDirectory and RegistryDirectory are the pre-DataDirectory fields. They are kept as
	// runtime-only values for legacy callers and tests: they are never persisted and the
	// application services resolve the real directories from DataDirectory through a
	// DataPathsProvider.
	PluginDirectory   string `json:"-"`
	RegistryDirectory string `json:"-"`
	Language          string
	SidebarCollapsed  bool
	SidebarSize       int
	BottomPanelSize   int
	BottomTab         string
	WindowWidth       int
	WindowHeight      int
	RunnerPaths       map[string]string
	RunnerOptions     map[string]string
	// Proxy is injected into plugin child processes as proxy environment variables.
	Proxy ProxySettings
	// RegistryProxy controls how registries, manifests and plugin binaries are downloaded.
	RegistryProxy RegistryProxySettings
	// OpenTabs holds the workspace form tabs that were open when the app last ran, in display
	// order, so a restart restores the user's tab layout, names and parameter values.
	OpenTabs []OpenTab
	// ActiveTabID is the id of the OpenTabs entry that was focused.
	ActiveTabID string
}

// OpenTab is one open plugin form tab. FormData is the raw RJSF form data (schema defaults are
// not persisted; they are applied again when the form renders).
type OpenTab struct {
	ID       string
	PluginID string
	Name     string
	FormData map[string]any
	// Interactive selects the run mode of this tab. Nil means the tab predates the field and
	// defaults to interactive (the UI switch is on by default).
	Interactive *bool
	// Preview shows the command preview block. Nil means the tab predates the field and defaults
	// to visible (preview is on by default).
	Preview *bool
}

// RuntimeState is the runtime state
type RuntimeState struct {
	StartedAt      string
	LoadedPlugins  int
	RunningTasks   int
	ActiveSessions int
}

// LogSettings configures the application log level and the log retention/compression policy.
// The zero value is valid and normalizes to the defaults, so an older settings.json without the
// nested Log object keeps working.
type LogSettings struct {
	// Level is one of debug/info/warn/error and filters application.log only; the task and output
	// logs are always written.
	Level string
	// RetentionDays is how many days date-suffixed log files are kept. Files without a date suffix
	// (the current files) are never deleted by retention.
	RetentionDays int
	// CompressThresholdMiB is the per-stream size above which the output is stored as
	// base64(zstd) instead of plain text.
	CompressThresholdMiB int
	// MaxInlineMiB caps the compressed, base64-encoded size stored in one output line. Larger
	// streams keep their tail and are marked as truncated.
	MaxInlineMiB int
}

const (
	LogLevelDebug = "debug"
	LogLevelInfo  = "info"
	LogLevelWarn  = "warn"
	LogLevelError = "error"

	DefaultRetentionDays        = 90
	DefaultCompressThresholdMiB = 1
	DefaultMaxInlineMiB         = 16

	MinRetentionDays        = 1
	MaxRetentionDays        = 3650
	MinCompressThresholdMiB = 1
	MaxCompressThresholdMiB = 1024
	MinMaxInlineMiB         = 1
	MaxMaxInlineMiB         = 1024

	DefaultMaxOutputLines = 10000
	MinMaxOutputLines     = 100
	MaxMaxOutputLines     = 1000000
)

// Validate rejects out-of-range log values. The frontend enforces the same ranges; this is the
// authoritative check.
func (l LogSettings) Validate() error {
	switch l.Level {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
	default:
		return fmt.Errorf("invalid log level %q", l.Level)
	}
	if l.RetentionDays < MinRetentionDays || l.RetentionDays > MaxRetentionDays {
		return fmt.Errorf("retention days must be between %d and %d", MinRetentionDays, MaxRetentionDays)
	}
	if l.CompressThresholdMiB < MinCompressThresholdMiB || l.CompressThresholdMiB > MaxCompressThresholdMiB {
		return fmt.Errorf("compression threshold must be between %d and %d MiB", MinCompressThresholdMiB, MaxCompressThresholdMiB)
	}
	if l.MaxInlineMiB < MinMaxInlineMiB || l.MaxInlineMiB > MaxMaxInlineMiB {
		return fmt.Errorf("inline cap must be between %d and %d MiB", MinMaxInlineMiB, MaxMaxInlineMiB)
	}
	if l.MaxInlineMiB < l.CompressThresholdMiB {
		return fmt.Errorf("inline cap (%d MiB) must not be smaller than the compression threshold (%d MiB)", l.MaxInlineMiB, l.CompressThresholdMiB)
	}
	return nil
}

// DefaultLogSettings returns the default log policy (info, 90 days, 1 MiB inline threshold,
// 16 MiB compressed cap).
func DefaultLogSettings() LogSettings {
	return LogSettings{
		Level:                LogLevelInfo,
		RetentionDays:        DefaultRetentionDays,
		CompressThresholdMiB: DefaultCompressThresholdMiB,
		MaxInlineMiB:         DefaultMaxInlineMiB,
	}
}

// Normalized repairs missing or out-of-range values. The inline cap is always kept at or above
// the compression threshold.
func (l LogSettings) Normalized() LogSettings {
	switch l.Level {
	case LogLevelDebug, LogLevelInfo, LogLevelWarn, LogLevelError:
	default:
		l.Level = LogLevelInfo
	}
	if l.RetentionDays == 0 {
		l.RetentionDays = DefaultRetentionDays
	}
	if l.CompressThresholdMiB == 0 {
		l.CompressThresholdMiB = DefaultCompressThresholdMiB
	}
	if l.MaxInlineMiB == 0 {
		l.MaxInlineMiB = DefaultMaxInlineMiB
	}

	l.RetentionDays = clamp(l.RetentionDays, MinRetentionDays, MaxRetentionDays)
	l.CompressThresholdMiB = clamp(l.CompressThresholdMiB, MinCompressThresholdMiB, MaxCompressThresholdMiB)
	l.MaxInlineMiB = clamp(l.MaxInlineMiB, MinMaxInlineMiB, MaxMaxInlineMiB)
	if l.MaxInlineMiB < l.CompressThresholdMiB {
		l.MaxInlineMiB = l.CompressThresholdMiB
	}
	return l
}

func clamp(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

// DefaultSettings returns the default configuration
func DefaultSettings() *Settings {
	return &Settings{
		Theme:             "system",
		AccentColor:       "neutral",
		FontFamily:        "Geist",
		MonoFontFamily:    "Geist Mono",
		FontSize:          14,
		FontWeight:        400,
		DataDirectory:     "./data",
		Log:               DefaultLogSettings(),
		PluginDirectory:   "./plugins",
		RegistryDirectory: "./registry",
		MaxOutputLines:    DefaultMaxOutputLines,
		AutoReloadPlugins: false,
		Language:          "en",
		SidebarCollapsed:  false,
		SidebarSize:       18,
		BottomPanelSize:   35,
		BottomTab:         "tasks",
		WindowWidth:       1200,
		WindowHeight:      800,
		RunnerPaths: map[string]string{
			"cmd":        "cmd",
			"bat":        "cmd",
			"powershell": "powershell",
			"sh":         "bash",
			"python":     "python",
			"nodejs":     "node",
		},
		RunnerOptions: map[string]string{
			"cmd":        "/C",
			"bat":        "/C",
			"powershell": "-ExecutionPolicy Bypass -File",
		},
		Proxy: ProxySettings{
			Mode:     ProxyModeNone,
			Protocol: ProxyProtocolHTTP,
			Port:     DefaultProxyPort,
		},
		RegistryProxy: RegistryProxySettings{
			Mode:           ProxyModeNone,
			GitHubPrefixes: DefaultGitHubPrefixes(),
			Protocol:       ProxyProtocolHTTP,
			Port:           DefaultProxyPort,
		},
	}
}
