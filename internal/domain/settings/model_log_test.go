package settings

import "testing"

func TestLogSettingsNormalizedDefaults(t *testing.T) {
	got := (LogSettings{}).Normalized()
	want := DefaultLogSettings()
	if got != want {
		t.Fatalf("Normalized() = %+v, want %+v", got, want)
	}
}

func TestLogSettingsNormalizedClamps(t *testing.T) {
	got := LogSettings{
		Level:                "verbose",
		RetentionDays:        -5,
		CompressThresholdMiB: 99999,
		MaxInlineMiB:         2,
	}.Normalized()

	if got.Level != LogLevelInfo {
		t.Errorf("Level = %q, want info", got.Level)
	}
	if got.RetentionDays != MinRetentionDays {
		t.Errorf("RetentionDays = %d, want %d", got.RetentionDays, MinRetentionDays)
	}
	if got.CompressThresholdMiB != MaxCompressThresholdMiB {
		t.Errorf("CompressThresholdMiB = %d, want %d", got.CompressThresholdMiB, MaxCompressThresholdMiB)
	}
	// The cap must never be smaller than the threshold.
	if got.MaxInlineMiB != got.CompressThresholdMiB {
		t.Errorf("MaxInlineMiB = %d, want it raised to %d", got.MaxInlineMiB, got.CompressThresholdMiB)
	}
}

func TestLogSettingsValidate(t *testing.T) {
	if err := DefaultLogSettings().Validate(); err != nil {
		t.Fatalf("default settings must validate: %v", err)
	}

	cases := []LogSettings{
		{Level: "verbose", RetentionDays: 90, CompressThresholdMiB: 1, MaxInlineMiB: 16},
		{Level: "info", RetentionDays: 0, CompressThresholdMiB: 1, MaxInlineMiB: 16},
		{Level: "info", RetentionDays: 90, CompressThresholdMiB: 0, MaxInlineMiB: 16},
		{Level: "info", RetentionDays: 90, CompressThresholdMiB: 8, MaxInlineMiB: 4},
	}
	for i, c := range cases {
		if err := c.Validate(); err == nil {
			t.Errorf("case %d: expected validation error for %+v", i, c)
		}
	}
}
