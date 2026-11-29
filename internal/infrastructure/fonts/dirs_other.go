//go:build !windows && !darwin && !linux

package fonts

// fontDirs: scanning is not yet supported on other platforms; returns an empty list.
func fontDirs() []string { return nil }
