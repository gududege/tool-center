// Package registry implements the filesystem side of the plugin registry: scanning registry
// files and installing plugins from the manifests they point at.
package registry

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
)

const (
	registryFileName        = "registry.json"
	supportedSchemaVersion  = 1
	manifestSchemaVersion   = "1.0"
	installRecordPermission = 0o644
)

// platformPattern matches a platform token: any, or a GOOS/GOARCH pair.
var platformPattern = regexp.MustCompile(`^(any|[a-z0-9]+/[a-z0-9]+)$`)

// Loader reads registry.json files from a directory tree.
type Loader struct{}

// NewLoader creates a registry loader.
func NewLoader() *Loader {
	return &Loader{}
}

// registryFile mirrors the generated registry.json published by the plugin repository.
type registryFile struct {
	SchemaVersion int          `json:"schemaVersion"`
	GeneratedAt   string       `json:"generatedAt"`
	Plugins       []registryER `json:"plugins"`
}

type registryER struct {
	ID          string   `json:"id"`
	Name        string   `json:"name,omitempty"`
	Description string   `json:"description,omitempty"`
	Group       []string `json:"group,omitempty"`
	Version     string   `json:"version"`
	Platforms   []string `json:"platforms"`
	Manifest    string   `json:"manifest"`
}

// Load walks dir recursively and collects every registry.json it finds. Each registry is a
// separate namespace: the same plugin id may appear in different registries, so entries are never
// merged. Duplicate ids inside one registry.json are reported and the later entry is skipped.
//
// Every entry must point at a manifest snapshot kept next to the registry.json. Registries pulled
// by older versions reference remote or outside-local manifests instead; those entries are
// reported as outdated and skipped, and the user has to add the registry again.
func (l *Loader) Load(dir string) ([]domainRegistry.Entry, []domainRegistry.Issue, error) {
	if dir == "" {
		return nil, nil, fmt.Errorf("registry directory is not configured")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("read registry dir %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, nil, fmt.Errorf("registry path %s is not a directory", dir)
	}

	var entries []domainRegistry.Entry
	var issues []domainRegistry.Issue

	walkErr := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			slog.Warn("skip unreadable registry path", "path", path, "error", walkErr)
			return nil
		}
		if entry.IsDir() {
			// Hidden directories (.git, caches, staging leftovers, ...) never hold registries.
			if path != dir && strings.HasPrefix(entry.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if entry.Name() != registryFileName {
			return nil
		}

		fileEntries, fileIssues, err := l.loadFile(path)
		if err != nil {
			issues = append(issues, domainRegistry.Issue{
				Registry: path,
				Code:     domainRegistry.IssueInvalidRegistry,
				Reason:   err.Error(),
			})
			return nil
		}
		issues = append(issues, fileIssues...)

		base := filepath.Dir(path)
		seen := make(map[string]bool, len(fileEntries))
		for _, e := range fileEntries {
			if seen[e.ID] {
				issues = append(issues, domainRegistry.Issue{
					Registry: path,
					Plugin:   e.ID,
					Code:     domainRegistry.IssueDuplicateID,
					Reason:   fmt.Sprintf("registry %s lists plugin %s more than once", path, e.ID),
				})
				continue
			}
			seen[e.ID] = true

			manifest, err := resolveLocalManifest(base, e.Manifest)
			if err != nil {
				issues = append(issues, domainRegistry.Issue{
					Registry: path,
					Plugin:   e.ID,
					Code:     domainRegistry.IssueOutdated,
					Reason:   err.Error(),
				})
				continue
			}
			e.Source = path
			e.Manifest = manifest
			entries = append(entries, e)
		}
		return nil
	})
	if walkErr != nil {
		return nil, nil, fmt.Errorf("walk registry dir %s: %w", dir, walkErr)
	}

	// Stable by id, so equal ids from different registries keep the walk (registry name) order.
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	return entries, issues, nil
}

// loadFile parses one registry.json and validates its entries. Entries that cannot be used are
// reported as issues and dropped; a broken registry never aborts the scan.
func (l *Loader) loadFile(path string) ([]domainRegistry.Entry, []domainRegistry.Issue, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	var file registryFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if file.SchemaVersion != supportedSchemaVersion {
		return nil, nil, fmt.Errorf("unsupported registry schemaVersion %d in %s", file.SchemaVersion, path)
	}

	entries := make([]domainRegistry.Entry, 0, len(file.Plugins))
	var issues []domainRegistry.Issue
	for _, raw := range file.Plugins {
		id := strings.TrimSpace(raw.ID)
		switch {
		case id == "":
			issues = append(issues, domainRegistry.Issue{
				Registry: path,
				Code:     domainRegistry.IssueInvalidEntry,
				Reason:   "entry without id skipped",
			})
			continue
		case !pluginIDPattern.MatchString(id) || id == "." || id == "..":
			issues = append(issues, invalidEntry(path, id, "entry with an invalid id skipped"))
			continue
		case strings.TrimSpace(raw.Version) == "":
			issues = append(issues, invalidEntry(path, id, "entry without version skipped"))
			continue
		case strings.TrimSpace(raw.Manifest) == "":
			issues = append(issues, invalidEntry(path, id, "entry without manifest skipped"))
			continue
		case len(raw.Platforms) == 0:
			issues = append(issues, invalidEntry(path, id, "entry without platforms skipped"))
			continue
		}
		name := strings.TrimSpace(raw.Name)
		if name == "" {
			name = id
		}
		entries = append(entries, domainRegistry.Entry{
			ID:          id,
			Name:        name,
			Description: raw.Description,
			Group:       raw.Group,
			Version:     raw.Version,
			Platforms:   raw.Platforms,
			Manifest:    raw.Manifest,
		})
	}
	return entries, issues, nil
}

func invalidEntry(registryPath, pluginID, reason string) domainRegistry.Issue {
	return domainRegistry.Issue{
		Registry: registryPath,
		Plugin:   pluginID,
		Code:     domainRegistry.IssueInvalidEntry,
		Reason:   reason,
	}
}

// resolveLocalManifest turns an entry's manifest reference into the absolute path of the local
// snapshot. Anything else (http(s), absolute or outside paths) is data from an older pull.
func resolveLocalManifest(baseDir, value string) (string, error) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		return "", fmt.Errorf("manifest is empty; re-add the registry to pull its manifests")
	}
	if isRemoteURL(raw) || filepath.IsAbs(raw) || strings.HasPrefix(raw, "/") {
		return "", fmt.Errorf("manifest %q is not a local snapshot; re-add the registry to pull its manifests", raw)
	}
	base, err := filepath.Abs(baseDir)
	if err != nil {
		return "", fmt.Errorf("resolve registry dir %s: %w", baseDir, err)
	}
	local := filepath.Join(base, filepath.FromSlash(raw))
	if rel, relErr := filepath.Rel(base, local); relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("manifest %q points outside the registry directory", raw)
	}
	info, err := os.Stat(local)
	if err != nil {
		return "", fmt.Errorf("manifest %q is missing; re-add the registry to pull its manifests", raw)
	}
	if info.IsDir() {
		return "", fmt.Errorf("manifest %q is a directory", raw)
	}
	return local, nil
}
