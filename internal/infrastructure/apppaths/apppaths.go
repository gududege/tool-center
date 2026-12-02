// Package apppaths resolves the directory that holds settings.json and the data directory.
//
// The base directory is the directory of the running executable, not the process working
// directory: launching the app through a shortcut or from a different folder must still find the
// same settings and plugins. On macOS the executable lives inside "<Name>.app/Contents/MacOS", so
// the directory containing the .app bundle is used instead: writing inside the bundle would be
// wiped by an app update and can invalidate the ad-hoc signature.
package apppaths

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// BaseDir returns the directory that holds settings.json and the data directory.
func BaseDir() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("locate executable: %w", err)
	}
	// A Linux user may start the app through a symlink in ~/bin; resolve it so the data follows
	// the real installation.
	if resolved, evalErr := filepath.EvalSymlinks(exe); evalErr == nil {
		exe = resolved
	}

	dir := filepath.Dir(exe)
	if runtime.GOOS == "darwin" {
		if parent, ok := appBundleParent(dir); ok {
			return parent, nil
		}
	}
	return dir, nil
}

// appBundleParent walks up from "<Name>.app/Contents/MacOS" to the directory that contains the
// bundle. A plain executable outside a bundle keeps its own directory.
func appBundleParent(macOSDir string) (string, bool) {
	if filepath.Base(macOSDir) != "MacOS" {
		return "", false
	}
	contents := filepath.Dir(macOSDir)
	if filepath.Base(contents) != "Contents" {
		return "", false
	}
	bundle := filepath.Dir(contents)
	if !strings.HasSuffix(bundle, ".app") {
		return "", false
	}
	return filepath.Dir(bundle), true
}

// Writable verifies that dir accepts new files. It creates and removes a probe file so a
// read-only installation (Program Files, /usr/local/bin, a mounted .dmg) is detected at startup
// instead of failing silently on the first settings or log write.
func Writable(dir string) error {
	probe, err := os.CreateTemp(dir, ".tool-center-write-check-*")
	if err != nil {
		return fmt.Errorf("directory %s is not writable: %w", dir, err)
	}
	name := probe.Name()
	if closeErr := probe.Close(); closeErr != nil {
		_ = os.Remove(name)
		return fmt.Errorf("directory %s is not writable: %w", dir, closeErr)
	}
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("directory %s is not writable: %w", dir, err)
	}
	return nil
}

// Resolve resolves a configured directory against base when it is relative. An empty value falls
// back to base itself.
func Resolve(base, dir string) string {
	if strings.TrimSpace(dir) == "" {
		return filepath.Clean(base)
	}
	if filepath.IsAbs(dir) {
		return filepath.Clean(dir)
	}
	return filepath.Clean(filepath.Join(base, dir))
}

// DataDirs resolves the data root and its three fixed subdirectories.
func DataDirs(base, dataDirectory string) (data, plugins, registry, logs string) {
	data = Resolve(base, dataDirectory)
	plugins = filepath.Join(data, "plugins")
	registry = filepath.Join(data, "registry")
	logs = filepath.Join(data, "log")
	return data, plugins, registry, logs
}
