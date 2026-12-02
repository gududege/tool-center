// Package datadir moves the three managed data subdirectories (plugins, registry, log) when the
// user changes DataDirectory. The current data directory is the source and the new one the target.
package datadir

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// managedDirs are the only subdirectories touched by a data directory change.
var managedDirs = []string{"plugins", "registry", "log"}

// State describes what a directory change would affect.
type State struct {
	Same       bool
	OldHasData bool
	NewHasData bool
}

// Mode is how the old data is handled.
type Mode string

const (
	// ModeCopy copies everything into an empty target.
	ModeCopy Mode = "copy"
	// ModeOverwrite clears the target's managed directories before copying.
	ModeOverwrite Mode = "overwrite"
	// ModeCopyDelete copies and then removes the old managed directories.
	ModeCopyDelete Mode = "copy-delete"
	// ModeOverwriteDelete clears the target, copies, then removes the old data.
	ModeOverwriteDelete Mode = "overwrite-delete"
	// ModeSkip only switches the setting; no files are touched.
	ModeSkip Mode = "skip"
)

// ParseMode validates a mode coming from the UI.
func ParseMode(value string) (Mode, error) {
	switch mode := Mode(value); mode {
	case ModeCopy, ModeOverwrite, ModeCopyDelete, ModeOverwriteDelete, ModeSkip:
		return mode, nil
	}
	return "", fmt.Errorf("unsupported data migration mode %q", value)
}

// Result counts the files copied and removed.
type Result struct {
	Migrated int
	Skipped  int
	Deleted  int
}

// Inspect reports whether oldDir holds any data and whether newDir already does.
func Inspect(oldDir, newDir string) (State, error) {
	oldAbs, err := filepath.Abs(oldDir)
	if err != nil {
		return State{}, fmt.Errorf("resolve old data directory: %w", err)
	}
	newAbs, err := filepath.Abs(newDir)
	if err != nil {
		return State{}, fmt.Errorf("resolve new data directory: %w", err)
	}
	return State{
		Same:       samePath(oldAbs, newAbs),
		OldHasData: hasData(oldAbs),
		NewHasData: hasData(newAbs),
	}, nil
}

// Migrate applies mode to the three managed subdirectories.
func Migrate(oldDir, newDir string, mode Mode) (Result, error) {
	oldAbs, err := filepath.Abs(oldDir)
	if err != nil {
		return Result{}, fmt.Errorf("resolve old data directory: %w", err)
	}
	newAbs, err := filepath.Abs(newDir)
	if err != nil {
		return Result{}, fmt.Errorf("resolve new data directory: %w", err)
	}
	if samePath(oldAbs, newAbs) {
		return Result{}, nil
	}
	if isWithin(oldAbs, newAbs) || isWithin(newAbs, oldAbs) {
		return Result{}, fmt.Errorf("data directories must not be inside each other: %s and %s", oldAbs, newAbs)
	}
	if mode == ModeSkip {
		return Result{}, nil
	}

	var result Result
	if mode == ModeOverwrite || mode == ModeOverwriteDelete {
		deleted, removeErr := removeManaged(newAbs)
		if removeErr != nil {
			return result, removeErr
		}
		result.Deleted += deleted
	}

	migrated, copyErr := copyManaged(oldAbs, newAbs)
	if copyErr != nil {
		return result, copyErr
	}
	result.Migrated = migrated

	if mode == ModeCopyDelete || mode == ModeOverwriteDelete {
		deleted, removeErr := removeManaged(oldAbs)
		if removeErr != nil {
			return result, removeErr
		}
		result.Deleted += deleted
		removeIfEmpty(oldAbs)
	}
	return result, nil
}

func samePath(a, b string) bool {
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isWithin(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func hasData(dir string) bool {
	for _, name := range managedDirs {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			return true
		}
		entries, readErr := os.ReadDir(path)
		if readErr == nil && len(entries) > 0 {
			return true
		}
	}
	return false
}

func removeManaged(dir string) (int, error) {
	removed := 0
	for _, name := range managedDirs {
		path := filepath.Join(dir, name)
		info, err := os.Stat(path)
		if err != nil {
			continue
		}
		if info.IsDir() {
			removed += countFiles(path)
		} else {
			removed++
		}
		if err := os.RemoveAll(path); err != nil {
			return removed, fmt.Errorf("remove %s: %w", path, err)
		}
	}
	return removed, nil
}

func copyManaged(oldDir, newDir string) (int, error) {
	copied := 0
	for _, name := range managedDirs {
		if err := copyTree(filepath.Join(oldDir, name), filepath.Join(newDir, name), &copied); err != nil {
			return copied, err
		}
	}
	return copied, nil
}

func copyTree(src, dst string, copied *int) error {
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat %s: %w", src, err)
	}

	if !info.IsDir() {
		if err := copyFile(src, dst, info.Mode().Perm()); err != nil {
			return err
		}
		*copied++
		return nil
	}

	if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	for _, entry := range entries {
		if err := copyTree(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name()), copied); err != nil {
			return err
		}
	}
	return nil
}

func copyFile(src, dst string, mode os.FileMode) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return fmt.Errorf("create directory for %s: %w", dst, err)
	}
	if err := os.WriteFile(dst, data, mode); err != nil {
		return fmt.Errorf("write %s: %w", dst, err)
	}
	return nil
}

func countFiles(dir string) int {
	count := 0
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	for _, entry := range entries {
		if entry.IsDir() {
			count += countFiles(filepath.Join(dir, entry.Name()))
		} else {
			count++
		}
	}
	return count
}

func removeIfEmpty(dir string) {
	entries, err := os.ReadDir(dir)
	if err == nil && len(entries) == 0 {
		_ = os.Remove(dir)
	}
}
