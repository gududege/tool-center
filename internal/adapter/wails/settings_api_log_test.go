package wails

import "testing"

func TestSaveSettings_LogSettingsRoundTrip(t *testing.T) {
	api, _ := newTestSettingsApi(t, 0)

	err := api.SaveSettings(SettingsDto{
		Theme: "system",
		Log: &LogSettingsDto{
			Level:                "debug",
			RetentionDays:        30,
			CompressThresholdMiB: 2,
			MaxInlineMiB:         32,
		},
		MaxOutputLines: 2000,
	})
	if err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	dto, err := api.GetSettings()
	if err != nil {
		t.Fatalf("GetSettings failed: %v", err)
	}
	if dto.Log == nil {
		t.Fatal("GetSettings returned nil Log")
	}
	if dto.Log.Level != "debug" || dto.Log.RetentionDays != 30 ||
		dto.Log.CompressThresholdMiB != 2 || dto.Log.MaxInlineMiB != 32 {
		t.Errorf("Log = %+v", dto.Log)
	}
	if dto.MaxOutputLines != 2000 {
		t.Errorf("MaxOutputLines = %d, want 2000", dto.MaxOutputLines)
	}
}

func TestSaveSettings_RejectsInvalidLogSettings(t *testing.T) {
	api, svc := newTestSettingsApi(t, 0)

	err := api.SaveSettings(SettingsDto{
		Theme: "system",
		Log:   &LogSettingsDto{Level: "verbose", RetentionDays: 90, CompressThresholdMiB: 1, MaxInlineMiB: 16},
	})
	if err == nil {
		t.Fatal("expected an error for an invalid log level")
	}

	stored, _ := svc.GetSettings()
	if stored.Log.Level != "info" {
		t.Errorf("stored level = %q, invalid input must not be applied", stored.Log.Level)
	}
}

func TestSaveSettings_RejectsOutOfRangeMaxOutputLines(t *testing.T) {
	api, _ := newTestSettingsApi(t, 0)

	if err := api.SaveSettings(SettingsDto{Theme: "system", MaxOutputLines: 5}); err == nil {
		t.Fatal("expected an error for MaxOutputLines below the minimum")
	}
}

func TestSaveSettings_EmptyLogKeepsStoredValue(t *testing.T) {
	api, svc := newTestSettingsApi(t, 0)

	if err := api.SaveSettings(SettingsDto{
		Theme: "system",
		Log:   &LogSettingsDto{Level: "warn", RetentionDays: 10, CompressThresholdMiB: 1, MaxInlineMiB: 16},
	}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}
	// A payload from a form that does not own the log fields must keep them.
	if err := api.SaveSettings(SettingsDto{Theme: "light"}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.Log.Level != "warn" || stored.Log.RetentionDays != 10 {
		t.Errorf("log settings = %+v, want the stored values", stored.Log)
	}
}

func TestSaveSettings_DataDirectoryChangeBlockedWhileTaskActive(t *testing.T) {
	api, svc := newTestSettingsApi(t, 1)

	err := api.SaveSettings(SettingsDto{Theme: "system", DataDirectory: "./other-data"})
	if err == nil {
		t.Fatal("expected an error while a task is running")
	}

	stored, _ := svc.GetSettings()
	if stored.DataDirectory != "./data" {
		t.Errorf("DataDirectory = %q, want the old value", stored.DataDirectory)
	}
}

func TestSaveSettings_DataDirectoryChangeWithoutTasks(t *testing.T) {
	api, svc := newTestSettingsApi(t, 0)

	if err := api.SaveSettings(SettingsDto{Theme: "system", DataDirectory: "./other-data"}); err != nil {
		t.Fatalf("SaveSettings failed: %v", err)
	}

	stored, _ := svc.GetSettings()
	if stored.DataDirectory != "./other-data" {
		t.Errorf("DataDirectory = %q, want ./other-data", stored.DataDirectory)
	}
}
