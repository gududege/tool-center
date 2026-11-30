// Package registry models the plugin registry published alongside the plugin repository.
package registry

import "fmt"

// Entry is one installable plugin as advertised by a registry.json file.
type Entry struct {
	ID          string
	Name        string
	Description string
	Group       []string
	Version     string
	Platforms   []string
	// Manifest is the absolute path of the snapshot of the plugin's manifest.json kept inside
	// the pulled registry directory.
	Manifest string
	// Source is the registry.json this entry came from (absolute path).
	Source string
}

// Issue codes let the UI show a short localized message while the raw reason stays available as
// the detail line.
const (
	// IssueOutdated means the entry points at a manifest that is not a local snapshot, which is
	// what registries pulled by older versions look like; such data must be added again.
	IssueOutdated = "outdated"
	// IssueDuplicateID means one registry.json lists the same plugin id more than once.
	IssueDuplicateID = "duplicate_id"
	// IssueInvalidEntry means a registry entry or file could not be used at all.
	IssueInvalidEntry = "invalid_entry"
	// IssueInvalidRegistry means the registry.json itself could not be read or validated.
	IssueInvalidRegistry = "invalid_registry"
)

// Issue reports a registry or entry that could not be used. The scan keeps going, so a
// single broken registry never hides the rest.
type Issue struct {
	Registry string
	Plugin   string
	Code     string
	Reason   string
}

// Manifest describes how to install one plugin at one version.
type Manifest struct {
	SchemaVersion string     `json:"schemaVersion"`
	ID            string     `json:"id"`
	Version       string     `json:"version"`
	Artifacts     []Artifact `json:"artifacts"`
}

// Artifact is one file set that covers a set of platforms.
type Artifact struct {
	Platforms []string           `json:"platforms"`
	Files     map[string]FileRef `json:"files"`
}

// FileRef points at one installable file and its expected content hash.
type FileRef struct {
	URL    string `json:"url"`
	SHA256 string `json:"sha256"`
}

// InstallRecord is written to .install.json inside an installed plugin directory. It is the
// authoritative record of what is installed and where it came from: the plugin loader ignores the
// hidden file, and a record whose registry is no longer configured marks the plugin as local.
type InstallRecord struct {
	ID           string            `json:"id"`
	Version      string            `json:"version"`
	RegistryName string            `json:"registryName,omitempty"`
	InstalledAt  string            `json:"installedAt"`
	Files        map[string]string `json:"files,omitempty"`
}

// InstallRecordFile is the file name of the record kept next to plugin.json.
const InstallRecordFile = ".install.json"

// Registry is one configured plugin source: a name plus the address of an aggregate registry.json.
// Adding it copies the index and its manifests into <registry directory>/<name>/.
type Registry struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	AddedAt string `json:"addedAt,omitempty"`
}

// AddResult reports what adding one registry wrote.
type AddResult struct {
	Name    string
	Plugins int
	Path    string
}

// MigrationMode is one answer to "what should happen to the old registry data?" when the
// registry directory changes.
type MigrationMode string

// Migration modes. The copy variants differ in whether files already present in the new
// directory are kept, and in whether the old data is removed afterwards.
const (
	// MigrationDeleteOnly removes the registry data from the old directory without copying it.
	MigrationDeleteOnly MigrationMode = "delete"
	// MigrationCopy copies the data to the new directory and keeps the old one.
	MigrationCopy MigrationMode = "copy"
	// MigrationCopyDelete copies the data and then removes it from the old directory.
	MigrationCopyDelete MigrationMode = "copy-delete"
	// MigrationCopySkip copies only files missing from the new directory.
	MigrationCopySkip MigrationMode = "copy-skip"
	// MigrationCopyOverwrite copies everything, replacing files that already exist.
	MigrationCopyOverwrite MigrationMode = "copy-overwrite"
	// MigrationCopyOverwriteDelete overwrites the new directory and then removes the old data.
	MigrationCopyOverwriteDelete MigrationMode = "copy-overwrite-delete"
)

// ParseMigrationMode validates a mode coming from the UI.
func ParseMigrationMode(value string) (MigrationMode, error) {
	switch mode := MigrationMode(value); mode {
	case MigrationDeleteOnly, MigrationCopy, MigrationCopyDelete,
		MigrationCopySkip, MigrationCopyOverwrite, MigrationCopyOverwriteDelete:
		return mode, nil
	}
	return "", fmt.Errorf("unsupported migration mode %q", value)
}

// DirectoryState is what the "registry directory changed" prompt needs to decide its options.
type DirectoryState struct {
	// Same reports that both values resolve to the same directory, so nothing has to move.
	Same bool
	// OldHasData reports that the old directory contains registry data (registry.json or plugin.json).
	OldHasData bool
	// NewHasData reports that the target directory already contains registry data.
	NewHasData bool
}

// MigrationResult reports what a directory change did, counted in files.
type MigrationResult struct {
	Migrated int
	Skipped  int
	Deleted  int
}

// AnyPlatform matches every platform; it is used by plugins whose files are the same everywhere.
const AnyPlatform = "any"

// PlatformMatches reports whether platforms covers goos/goarch (or any platform).
func PlatformMatches(platforms []string, goos, goarch string) bool {
	want := goos + "/" + goarch
	for _, platform := range platforms {
		if platform == AnyPlatform || platform == want {
			return true
		}
	}
	return false
}
