package bootstrap

import (
	"testing"
	"time"

	appSettings "github.com/cli-tool-center/tool-center/internal/application/settings"
	infraSettings "github.com/cli-tool-center/tool-center/internal/infrastructure/persistence/settings"
)

// fakeWindow is a controllable fake WindowSizer implementation
type fakeWindow struct {
	w, h      int
	maximised bool
}

func (f *fakeWindow) Size() (int, int)  { return f.w, f.h }
func (f *fakeWindow) IsMaximised() bool { return f.maximised }

// newTestApp constructs an App container whose settings.json lands in a temporary directory
func newTestApp(t *testing.T) *App {
	t.Helper()
	t.Chdir(t.TempDir())
	repo := infraSettings.NewRepository("settings.json")
	if err := repo.Load(); err != nil {
		t.Fatalf("load settings: %v", err)
	}
	return &App{SettingsSvc: appSettings.NewService(repo)}
}

func TestScheduleWindowSizeSave_PersistsAfterDebounce(t *testing.T) {
	app := newTestApp(t)

	app.ScheduleWindowSizeSave(&fakeWindow{w: 1280, h: 720})
	// No disk write within the debounce window
	if app.LastWindowWidth != 0 {
		t.Fatalf("settings written before debounce elapsed")
	}

	time.Sleep(sizeSaveDebounce + 200*time.Millisecond)

	settings, err := app.SettingsSvc.GetSettings()
	if err != nil {
		t.Fatalf("get settings: %v", err)
	}
	if settings.WindowWidth != 1280 || settings.WindowHeight != 720 {
		t.Fatalf("want 1280x720, got %dx%d", settings.WindowWidth, settings.WindowHeight)
	}
}

func TestScheduleWindowSizeSave_SkipsMaximised(t *testing.T) {
	app := newTestApp(t)

	app.ScheduleWindowSizeSave(&fakeWindow{w: 1920, h: 1080, maximised: true})
	time.Sleep(sizeSaveDebounce + 200*time.Millisecond)

	settings, _ := app.SettingsSvc.GetSettings()
	if settings.WindowWidth == 1920 || settings.WindowHeight == 1080 {
		t.Fatalf("maximised window must not be persisted, got %dx%d", settings.WindowWidth, settings.WindowHeight)
	}
}

func TestScheduleWindowSizeSave_DebounceCoalescesBurst(t *testing.T) {
	app := newTestApp(t)

	// Simulate a stream of consecutive resize events: only the last one takes effect
	app.ScheduleWindowSizeSave(&fakeWindow{w: 800, h: 600})
	app.ScheduleWindowSizeSave(&fakeWindow{w: 1000, h: 700})
	app.ScheduleWindowSizeSave(&fakeWindow{w: 1200, h: 800})
	time.Sleep(sizeSaveDebounce + 200*time.Millisecond)

	settings, _ := app.SettingsSvc.GetSettings()
	if settings.WindowWidth != 1200 || settings.WindowHeight != 800 {
		t.Fatalf("want final 1200x800, got %dx%d", settings.WindowWidth, settings.WindowHeight)
	}
}

func TestScheduleWindowSizeSave_SkipsTransientTinySize(t *testing.T) {
	app := newTestApp(t)

	// Transient small sizes during window creation/hiding must not be persisted (160x28 was observed in practice)
	app.SaveWindowSizeNow(&fakeWindow{w: 160, h: 28})

	settings, _ := app.SettingsSvc.GetSettings()
	if settings.WindowWidth == 160 || settings.WindowHeight == 28 {
		t.Fatalf("transient tiny size must not be persisted, got %dx%d", settings.WindowWidth, settings.WindowHeight)
	}
}

func TestSaveWindowSizeNow_FlushesImmediately(t *testing.T) {
	app := newTestApp(t)

	app.ScheduleWindowSizeSave(&fakeWindow{w: 1440, h: 900})
	app.SaveWindowSizeNow(&fakeWindow{w: 1440, h: 900})

	settings, _ := app.SettingsSvc.GetSettings()
	if settings.WindowWidth != 1440 || settings.WindowHeight != 900 {
		t.Fatalf("want 1440x900 immediately, got %dx%d", settings.WindowWidth, settings.WindowHeight)
	}
}

func TestSaveWindowSizeNow_SkipsUnchanged(t *testing.T) {
	app := newTestApp(t)

	app.SaveWindowSizeNow(&fakeWindow{w: 800, h: 600})
	first, _ := app.SettingsSvc.GetSettings()

	// Saving the same size again: takes the unchanged short-circuit
	app.SaveWindowSizeNow(&fakeWindow{w: 800, h: 600})
	second, _ := app.SettingsSvc.GetSettings()

	if first.WindowWidth != 800 || second.WindowWidth != 800 {
		t.Fatalf("unexpected sizes: %dx%d then %dx%d",
			first.WindowWidth, first.WindowHeight, second.WindowWidth, second.WindowHeight)
	}
	if app.LastWindowWidth != 800 {
		t.Fatalf("LastWindowWidth tracking broken: %d", app.LastWindowWidth)
	}
}
