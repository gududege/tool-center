package settings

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
	FontSize        int
	FontWeight      int
	PluginDirectory string
	// RegistryDirectory is scanned recursively for plugin registry.json files (the plugin
	// repository's generated index); installing a plugin from it writes into PluginDirectory.
	RegistryDirectory string
	MaxOutputLines    int
	MaxTaskHistory    int
	AutoReloadPlugins bool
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
}

// RuntimeState is the runtime state
type RuntimeState struct {
	StartedAt      string
	LoadedPlugins  int
	RunningTasks   int
	ActiveSessions int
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
		PluginDirectory:   "./plugins",
		RegistryDirectory: "./registry",
		MaxOutputLines:    10000,
		MaxTaskHistory:    100,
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
