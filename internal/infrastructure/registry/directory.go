package registry

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
)

const pluginJSONFileName = "plugin.json"

// InspectDirectory reports whether switching the registry directory would leave registry data
// behind and whether the target already holds some. Both values are resolved the same way the
// settings are (relative to the app working directory).
func InspectDirectory(oldDir, newDir string) (domainRegistry.DirectoryState, error) {
	newPath, err := resolveDir(newDir)
	if err != nil {
		return domainRegistry.DirectoryState{}, fmt.Errorf("new registry directory: %w", err)
	}
	// An unset old value simply holds no data.
	if strings.TrimSpace(oldDir) == "" {
		return domainRegistry.DirectoryState{NewHasData: hasRegistryData(newPath)}, nil
	}
	oldPath, err := resolveDir(oldDir)
	if err != nil {
		return domainRegistry.DirectoryState{}, fmt.Errorf("old registry directory: %w", err)
	}
	return domainRegistry.DirectoryState{
		Same:       samePath(oldPath, newPath),
		OldHasData: hasRegistryData(oldPath),
		NewHasData: hasRegistryData(newPath),
	}, nil
}

// MigrateDirectory applies one migration mode to the registry data of the old registry directory.
// Copy modes move only the entries the registry scan would load: registries.json plus the
// top-level directories that hold a registry.json or plugin.json, so unrelated files stay put.
// Modes that delete remove the old directory itself once the copy (if any) is complete.
func MigrateDirectory(oldDir, newDir string, mode domainRegistry.MigrationMode) (domainRegistry.MigrationResult, error) {
	var result domainRegistry.MigrationResult
	if _, err := domainRegistry.ParseMigrationMode(string(mode)); err != nil {
		return result, err
	}

	oldPath, err := resolveDir(oldDir)
	if err != nil {
		return result, fmt.Errorf("old registry directory: %w", err)
	}
	newPath, err := resolveDir(newDir)
	if err != nil {
		return result, fmt.Errorf("new registry directory: %w", err)
	}
	if samePath(oldPath, newPath) {
		return result, fmt.Errorf("old and new registry directories are the same")
	}
	// Copying a directory into itself (or deleting a directory that contains the target) would
	// either recurse or destroy the copy, so both directions are rejected.
	if isSubDir(oldPath, newPath) || isSubDir(newPath, oldPath) {
		return result, fmt.Errorf("the old and new registry directories must not contain each other")
	}

	info, err := os.Stat(oldPath)
	if err != nil {
		return result, fmt.Errorf("read old registry directory %s: %w", oldPath, err)
	}
	if !info.IsDir() {
		return result, fmt.Errorf("old registry path %s is not a directory", oldPath)
	}

	entries, err := dataEntries(oldPath)
	if err != nil {
		return result, err
	}
	if len(entries) == 0 {
		return result, fmt.Errorf("no registry data found in %s", oldPath)
	}

	copyData := mode != domainRegistry.MigrationDeleteOnly
	overwrite := mode == domainRegistry.MigrationCopyOverwrite || mode == domainRegistry.MigrationCopyOverwriteDelete
	deleteOld := mode == domainRegistry.MigrationDeleteOnly ||
		mode == domainRegistry.MigrationCopyDelete || mode == domainRegistry.MigrationCopyOverwriteDelete

	if copyData {
		if err := os.MkdirAll(newPath, 0o755); err != nil {
			return result, fmt.Errorf("create registry directory %s: %w", newPath, err)
		}
		for _, entry := range entries {
			target := filepath.Join(newPath, filepath.Base(entry))
			entryInfo, err := os.Stat(entry)
			if err != nil {
				return result, fmt.Errorf("read %s: %w", entry, err)
			}
			if entryInfo.IsDir() {
				err = copyDirMerged(entry, target, overwrite, &result)
			} else {
				err = copyFileMerged(entry, target, overwrite, &result)
			}
			if err != nil {
				return result, err
			}
		}
	}

	if deleteOld {
		// The old directory itself goes away, not only the registry data inside it.
		if err := ensureRemovableDirectory(oldPath); err != nil {
			return result, err
		}
		result.Deleted = countFiles(oldPath)
		if err := os.RemoveAll(oldPath); err != nil {
			return result, fmt.Errorf("delete %s: %w", oldPath, err)
		}
	}
	return result, nil
}

// resolveDir turns a configured directory value into an absolute path. Empty values are
// rejected because the registry scan would otherwise fall back to the working directory.
func resolveDir(dir string) (string, error) {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return "", fmt.Errorf("directory is empty")
	}
	absolute, err := filepath.Abs(filepath.FromSlash(trimmed))
	if err != nil {
		return "", fmt.Errorf("resolve %q: %w", trimmed, err)
	}
	return filepath.Clean(absolute), nil
}

// hasRegistryData reports whether dir holds a registry.json or plugin.json anywhere. Hidden
// directories are skipped, matching the registry scan.
func hasRegistryData(dir string) bool {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	found := false
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return nil
		}
		if entry.IsDir() {
			if path != dir && strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		switch entry.Name() {
		case registryFileName, pluginJSONFileName:
			found = true
			return fs.SkipAll
		}
		return nil
	})
	return found
}

// dataEntries lists what a registry directory owns: registries.json and the top-level entries that
// contain registry data. Everything else (docs, install artifacts of unrelated tools) is ignored
// when copying.
func dataEntries(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", dir, err)
	}
	var result []string
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		full := filepath.Join(dir, name)
		if entry.IsDir() {
			if hasRegistryData(full) {
				result = append(result, full)
			}
			continue
		}
		if name == registryFileName || name == pluginJSONFileName || name == registriesFileName {
			result = append(result, full)
		}
	}
	return result, nil
}

// copyDirMerged copies a directory tree, merging into an existing target directory.
func copyDirMerged(src, target string, overwrite bool, result *domainRegistry.MigrationResult) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		return copyFileMerged(path, filepath.Join(target, rel), overwrite, result)
	})
}

// copyFileMerged copies one file. Without overwrite an existing target file is left untouched and
// counted as skipped, so a merge never silently replaces data of the new directory.
func copyFileMerged(src, target string, overwrite bool, result *domainRegistry.MigrationResult) error {
	if !overwrite {
		if _, err := os.Stat(target); err == nil {
			result.Skipped++
			return nil
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat %s: %w", target, err)
		}
	}
	info, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return fmt.Errorf("read %s: %w", src, err)
	}
	mode := info.Mode().Perm()
	if mode == 0 {
		mode = 0o644
	}
	if err := writeFileBytes(target, data, mode); err != nil {
		return err
	}
	result.Migrated++
	return nil
}

// countFiles reports how many files a path holds (1 for a regular file).
func countFiles(path string) int {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	if !info.IsDir() {
		return 1
	}
	count := 0
	_ = filepath.WalkDir(path, func(_ string, entry fs.DirEntry, walkErr error) error {
		if walkErr == nil && !entry.IsDir() {
			count++
		}
		return nil
	})
	return count
}

// isSubDir reports whether child lies inside parent (not counting parent itself).
func isSubDir(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// ensureRemovableDirectory refuses to delete a filesystem root or a directory the application
// itself runs from: "delete the old registry directory" can never mean those.
func ensureRemovableDirectory(dir string) error {
	root := filepath.VolumeName(dir) + string(filepath.Separator)
	if strings.EqualFold(filepath.Clean(dir), filepath.Clean(root)) {
		return fmt.Errorf("refusing to delete the filesystem root %s", dir)
	}
	if wd, err := os.Getwd(); err == nil && (samePath(wd, dir) || isSubDir(dir, wd)) {
		return fmt.Errorf("refusing to delete %s: the application runs from a directory inside it", dir)
	}
	return nil
}
