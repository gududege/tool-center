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
	FontSize          int
	FontWeight        int
	PluginDirectory   string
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
	}
}
