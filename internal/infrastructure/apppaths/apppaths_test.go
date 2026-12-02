package apppaths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolve(t *testing.T) {
	base := t.TempDir()

	if got := Resolve(base, "./data"); got != filepath.Join(base, "data") {
		t.Errorf("relative dir = %q, want %q", got, filepath.Join(base, "data"))
	}
	if got := Resolve(base, ""); got != filepath.Clean(base) {
		t.Errorf("empty dir = %q, want %q", got, filepath.Clean(base))
	}
	abs := t.TempDir()
	if got := Resolve(base, abs); got != filepath.Clean(abs) {
		t.Errorf("absolute dir = %q, want %q", got, filepath.Clean(abs))
	}
}

func TestDataDirs(t *testing.T) {
	base := t.TempDir()
	data, plugins, registry, logs := DataDirs(base, "./data")

	if data != filepath.Join(base, "data") {
		t.Errorf("data = %q", data)
	}
	if plugins != filepath.Join(base, "data", "plugins") {
		t.Errorf("plugins = %q", plugins)
	}
	if registry != filepath.Join(base, "data", "registry") {
		t.Errorf("registry = %q", registry)
	}
	if logs != filepath.Join(base, "data", "log") {
		t.Errorf("log = %q", logs)
	}
}

func TestAppBundleParent(t *testing.T) {
	tests := []struct {
		name     string
		macOSDir string
		want     string
		ok       bool
	}{
		{
			name:     "inside app bundle",
			macOSDir: filepath.Join("Applications", "CLI Tool Center.app", "Contents", "MacOS"),
			want:     "Applications",
			ok:       true,
		},
		{
			name:     "plain binary",
			macOSDir: filepath.Join("Applications", "cli-tool-center"),
			ok:       false,
		},
		{
			name:     "Contents without .app suffix",
			macOSDir: filepath.Join("tmp", "build", "Contents", "MacOS"),
			ok:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := appBundleParent(tt.macOSDir)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v", ok, tt.ok)
			}
			if ok && got != tt.want {
				t.Fatalf("parent = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWritable(t *testing.T) {
	dir := t.TempDir()
	if err := Writable(dir); err != nil {
		t.Fatalf("Writable(%q) = %v, want nil", dir, err)
	}

	// The probe file must be removed again.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("probe file was not removed: %v", entries)
	}

	if err := Writable(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("Writable on a missing directory should fail")
	}
}
