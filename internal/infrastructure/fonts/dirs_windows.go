//go:build windows

package fonts

import (
	"os"
	"path/filepath"
)

// fontDirs returns the Windows font directories: system-level Fonts + fonts installed for the current user.
func fontDirs() []string {
	var dirs []string
	if winDir := os.Getenv("WINDIR"); winDir != "" {
		dirs = append(dirs, filepath.Join(winDir, "Fonts"))
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		dirs = append(dirs, filepath.Join(localAppData, "Microsoft", "Windows", "Fonts"))
	}
	return dirs
}
