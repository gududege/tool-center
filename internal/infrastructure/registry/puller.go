package registry

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
)

const maxPullSize = 32 << 20 // 32 MiB, enough for any registry index or manifest

const manifestFileName = "manifest.json"

var (
	registryNamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)
	sha256Pattern       = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

// Puller fetches a registry address, validates it and turns it into a self-contained directory
// below the registry directory: the index plus a local snapshot of every plugin manifest.
type Puller struct {
	proxy proxyProvider
}

// NewPuller creates a puller. proxy is consulted for every remote request (a nil provider means
// "no proxy"), so changing the registry proxy settings applies to the next pull.
func NewPuller(proxy proxyProvider) *Puller {
	return &Puller{proxy: proxy}
}

// source is a normalized registry address.
type source struct {
	raw       string
	remote    *url.URL
	localPath string
}

// Pull downloads (or reads) the registry index and its manifests into
// <registry directory>/<name>/. Everything is validated in a staging directory first: a registry
// that fails validation is rejected as a whole and the previous snapshot is left untouched.
func (p *Puller) Pull(registryDir string, registry domainRegistry.Registry) (*domainRegistry.AddResult, error) {
	name := strings.TrimSpace(registry.Name)
	if !registryNamePattern.MatchString(name) || name == "." || name == ".." {
		return nil, fmt.Errorf("invalid registry name %q: use letters, digits, dots, underscores and hyphens", name)
	}

	src, err := normalizeAddress(registry.Address)
	if err != nil {
		return nil, err
	}

	targetDir := filepath.Join(registryDir, name)
	if src.localPath != "" {
		abs, absErr := filepath.Abs(src.localPath)
		// targetDir must be absolute too: registryDir is usually relative ("./registry"), and
		// comparing an absolute path with a relative one never matches.
		absTarget, targetErr := filepath.Abs(targetDir)
		if absErr == nil && targetErr == nil {
			addressDir := filepath.Dir(abs)
			if samePath(addressDir, absTarget) || isSubDir(absTarget, addressDir) {
				return nil, fmt.Errorf("the address points inside the registry directory %s; use the original file", targetDir)
			}
		}
	}

	data, err := p.read(src)
	if err != nil {
		return nil, err
	}
	var doc registryFile
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse registry.json: %w", err)
	}
	if err := validateRegistryDoc(&doc); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(registryDir, 0o755); err != nil {
		return nil, fmt.Errorf("create registry dir %s: %w", registryDir, err)
	}
	staging, err := os.MkdirTemp(registryDir, ".staging-")
	if err != nil {
		return nil, fmt.Errorf("create staging dir: %w", err)
	}
	defer os.RemoveAll(staging)

	if err := p.writeRegistry(staging, src, &doc); err != nil {
		return nil, err
	}
	if err := replaceDir(staging, targetDir); err != nil {
		return nil, err
	}
	return &domainRegistry.AddResult{Name: name, Plugins: len(doc.Plugins), Path: targetDir}, nil
}

// normalizeAddress turns a registry address into a source. Only aggregate registry.json files are
// supported: a single plugin's manifest.json is not a registry of its own.
// GitHub blob/raw/tree URLs are rewritten to raw.githubusercontent.com so they can be fetched.
func normalizeAddress(address string) (*source, error) {
	trimmed := strings.TrimSpace(address)
	if trimmed == "" {
		return nil, fmt.Errorf("address is empty")
	}

	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid url %q: %w", trimmed, err)
		}
		if parsed.Host == "" {
			return nil, fmt.Errorf("invalid url %q: missing host", trimmed)
		}
		parsed = normalizeGitHubURL(parsed)
		if err := requireRegistryFile(parsed.Path); err != nil {
			return nil, err
		}
		return &source{raw: trimmed, remote: parsed}, nil
	}

	localPath, err := filepath.Abs(filepath.FromSlash(trimmed))
	if err != nil {
		return nil, fmt.Errorf("resolve %q: %w", trimmed, err)
	}
	if err := requireRegistryFile(filepath.ToSlash(localPath)); err != nil {
		return nil, err
	}
	return &source{raw: trimmed, localPath: localPath}, nil
}

func requireRegistryFile(value string) error {
	base := path.Base(strings.ReplaceAll(value, "\\", "/"))
	if base != registryFileName {
		return fmt.Errorf("address must point at registry.json, got %q", base)
	}
	return nil
}

// normalizeGitHubURL rewrites github.com/<o>/<r>/(blob|raw|tree)/<ref>/<path> to the raw host.
func normalizeGitHubURL(parsed *url.URL) *url.URL {
	if !strings.EqualFold(parsed.Host, "github.com") {
		return parsed
	}
	segments := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(segments) < 5 {
		return parsed
	}
	switch segments[2] {
	case "blob", "raw", "tree":
		raw := &url.URL{
			Scheme: "https",
			Host:   "raw.githubusercontent.com",
			Path:   "/" + segments[0] + "/" + segments[1] + "/" + strings.Join(segments[3:], "/"),
		}
		return raw
	}
	return parsed
}

func (p *Puller) read(src *source) ([]byte, error) {
	if src.remote != nil {
		return p.readRemote(src.remote.String())
	}
	info, err := os.Stat(src.localPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", src.raw, err)
	}
	if info.Size() > maxPullSize {
		return nil, fmt.Errorf("%s is larger than %d bytes", src.raw, maxPullSize)
	}
	data, err := os.ReadFile(src.localPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", src.raw, err)
	}
	return data, nil
}

func (p *Puller) readRemote(address string) ([]byte, error) {
	cfg, err := currentProxy(p.proxy)
	if err != nil {
		return nil, fmt.Errorf("read proxy settings: %w", err)
	}
	client, err := netproxy.RegistryClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create http client: %w", err)
	}
	data, err := readRemoteWithFallback(client, address, cfg, maxPullSize)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", address, err)
	}
	return data, nil
}

// writeRegistry validates every entry against the manifest it points at, saves a local snapshot of
// each manifest and rewrites the index to reference those snapshots. Any inconsistency rejects the
// whole registry: a partially valid index would leave plugins that cannot be installed.
func (p *Puller) writeRegistry(staging string, src *source, doc *registryFile) error {
	for i := range doc.Plugins {
		entry := &doc.Plugins[i]
		manifest, err := p.loadManifest(src, entry.Manifest)
		if err != nil {
			return fmt.Errorf("plugin %s: %w", entry.ID, err)
		}
		if manifest.ID != entry.ID {
			return fmt.Errorf("plugin %s: manifest declares id %q", entry.ID, manifest.ID)
		}
		if manifest.Version != entry.Version {
			return fmt.Errorf("plugin %s: manifest declares version %q, registry says %q", entry.ID, manifest.Version, entry.Version)
		}
		if err := validateManifestDoc(manifest); err != nil {
			return fmt.Errorf("plugin %s: %w", entry.ID, err)
		}
		if err := p.absolutizeFiles(manifest, src, entry.Manifest); err != nil {
			return fmt.Errorf("plugin %s: %w", entry.ID, err)
		}

		rel := path.Join("plugins", entry.ID, manifestFileName)
		if err := writeJSONFile(filepath.Join(staging, filepath.FromSlash(rel)), manifest); err != nil {
			return err
		}
		entry.Manifest = rel
	}
	return writeJSONFile(filepath.Join(staging, registryFileName), doc)
}

// loadManifest fetches the manifest an entry references, over http(s) or from disk.
func (p *Puller) loadManifest(src *source, ref string) (*domainRegistry.Manifest, error) {
	var data []byte
	var err error
	switch {
	case isRemoteURL(ref):
		data, err = p.readRemote(ref)
	case src.remote != nil:
		var resolved string
		resolved, err = resolveRemote(src.remote, ref)
		if err == nil {
			data, err = p.readRemote(resolved)
		}
	default:
		local := filepath.FromSlash(ref)
		if !filepath.IsAbs(local) {
			local = filepath.Join(filepath.Dir(src.localPath), local)
		}
		info, statErr := os.Stat(local)
		if statErr != nil {
			return nil, fmt.Errorf("read manifest %s: %w", ref, statErr)
		}
		if info.Size() > maxPullSize {
			return nil, fmt.Errorf("manifest %s is larger than %d bytes", ref, maxPullSize)
		}
		data, err = os.ReadFile(local)
		if err != nil {
			err = fmt.Errorf("read manifest %s: %w", ref, err)
		}
	}
	if err != nil {
		return nil, err
	}

	var manifest domainRegistry.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest %s: %w", ref, err)
	}
	return &manifest, nil
}

// absolutizeFiles rewrites the manifest's file references to absolute locations, because only the
// manifest is kept inside the registry directory: the files themselves are fetched at install time.
func (p *Puller) absolutizeFiles(manifest *domainRegistry.Manifest, src *source, ref string) error {
	if isRemoteURL(ref) {
		base, err := url.Parse(ref)
		if err != nil {
			return fmt.Errorf("resolve manifest url %q: %w", ref, err)
		}
		return makeFileURLsAbsolute(manifest, base)
	}
	if src.remote != nil {
		resolved, err := resolveRemote(src.remote, ref)
		if err != nil {
			return fmt.Errorf("resolve manifest %q: %w", ref, err)
		}
		base, err := url.Parse(resolved)
		if err != nil {
			return fmt.Errorf("resolve manifest %q: %w", ref, err)
		}
		return makeFileURLsAbsolute(manifest, base)
	}

	local := filepath.FromSlash(ref)
	if !filepath.IsAbs(local) {
		local = filepath.Join(filepath.Dir(src.localPath), local)
	}
	return makeLocalFileURLsAbsolute(manifest, filepath.Dir(local))
}

// validateRegistryDoc enforces the published registry schema before anything is written.
func validateRegistryDoc(doc *registryFile) error {
	if doc.SchemaVersion != supportedSchemaVersion {
		return fmt.Errorf("registry.json schemaVersion is %d, want %d", doc.SchemaVersion, supportedSchemaVersion)
	}
	seen := make(map[string]bool, len(doc.Plugins))
	for index, plugin := range doc.Plugins {
		if strings.TrimSpace(plugin.ID) == "" {
			return fmt.Errorf("registry.json plugin #%d has no id", index+1)
		}
		// The id becomes a directory name under the registry directory and later under the plugin
		// directory, so it must never be able to escape either.
		if !pluginIDPattern.MatchString(plugin.ID) || plugin.ID == "." || plugin.ID == ".." {
			return fmt.Errorf("registry.json plugin id %q is invalid: use letters, digits, dots, underscores and hyphens", plugin.ID)
		}
		if seen[plugin.ID] {
			return fmt.Errorf("registry.json lists plugin %s more than once", plugin.ID)
		}
		seen[plugin.ID] = true
		if strings.TrimSpace(plugin.Version) == "" {
			return fmt.Errorf("registry.json plugin %s has no version", plugin.ID)
		}
		if strings.TrimSpace(plugin.Manifest) == "" {
			return fmt.Errorf("registry.json plugin %s has no manifest", plugin.ID)
		}
		if len(plugin.Platforms) == 0 {
			return fmt.Errorf("registry.json plugin %s has no platforms", plugin.ID)
		}
		for _, platform := range plugin.Platforms {
			if !platformPattern.MatchString(platform) {
				return fmt.Errorf("registry.json plugin %s has invalid platform %q", plugin.ID, platform)
			}
		}
	}
	return nil
}

// validateManifestDoc enforces the published manifest schema before anything is written. Every
// file must carry a checksum: installs verify it.
func validateManifestDoc(manifest *domainRegistry.Manifest) error {
	if manifest.SchemaVersion != manifestSchemaVersion {
		return fmt.Errorf("manifest.json schemaVersion is %q, want %q", manifest.SchemaVersion, manifestSchemaVersion)
	}
	if strings.TrimSpace(manifest.ID) == "" {
		return fmt.Errorf("manifest.json has no id")
	}
	if strings.TrimSpace(manifest.Version) == "" {
		return fmt.Errorf("manifest.json has no version")
	}
	if len(manifest.Artifacts) == 0 {
		return fmt.Errorf("manifest.json has no artifacts")
	}
	for index, artifact := range manifest.Artifacts {
		if len(artifact.Platforms) == 0 {
			return fmt.Errorf("manifest.json artifact #%d has no platforms", index+1)
		}
		for _, platform := range artifact.Platforms {
			if !platformPattern.MatchString(platform) {
				return fmt.Errorf("manifest.json artifact #%d has invalid platform %q", index+1, platform)
			}
		}
		if len(artifact.Files) == 0 {
			return fmt.Errorf("manifest.json artifact #%d has no files", index+1)
		}
		for installPath, ref := range artifact.Files {
			if _, err := safeInstallPath(installPath); err != nil {
				return fmt.Errorf("manifest.json artifact #%d: %w", index+1, err)
			}
			if strings.TrimSpace(ref.URL) == "" {
				return fmt.Errorf("manifest.json file %s has no url", installPath)
			}
			if !sha256Pattern.MatchString(ref.SHA256) {
				return fmt.Errorf("manifest.json file %s has an invalid sha256 %q", installPath, ref.SHA256)
			}
		}
	}
	return nil
}

// makeFileURLsAbsolute resolves every relative file reference of a remote manifest, because the
// saved copy no longer sits next to the files.
func makeFileURLsAbsolute(manifest *domainRegistry.Manifest, base *url.URL) error {
	for i := range manifest.Artifacts {
		for installPath, ref := range manifest.Artifacts[i].Files {
			if isRemoteURL(ref.URL) {
				continue
			}
			resolved, err := resolveRemote(base, ref.URL)
			if err != nil {
				return fmt.Errorf("resolve %s: %w", ref.URL, err)
			}
			ref.URL = resolved
			manifest.Artifacts[i].Files[installPath] = ref
		}
	}
	return nil
}

// makeLocalFileURLsAbsolute pins every relative file reference of a local manifest to the plugin
// directory it came from, so the snapshot stays installable after the registry copy is moved.
func makeLocalFileURLsAbsolute(manifest *domainRegistry.Manifest, baseDir string) error {
	for i := range manifest.Artifacts {
		for installPath, ref := range manifest.Artifacts[i].Files {
			if isRemoteURL(ref.URL) {
				continue
			}
			local := filepath.FromSlash(ref.URL)
			if filepath.IsAbs(local) {
				ref.URL = filepath.Clean(local)
				manifest.Artifacts[i].Files[installPath] = ref
				continue
			}
			clean := filepath.Clean(local)
			if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
				return fmt.Errorf("manifest.json file %s references %q outside the plugin directory", installPath, ref.URL)
			}
			ref.URL = filepath.Join(baseDir, clean)
			manifest.Artifacts[i].Files[installPath] = ref
		}
	}
	return nil
}

// resolveRemote resolves a relative reference against a remote address.
func resolveRemote(base *url.URL, ref string) (string, error) {
	refURL, err := url.Parse(strings.ReplaceAll(ref, "\\", "/"))
	if err != nil {
		return "", err
	}
	return base.ResolveReference(refURL).String(), nil
}

// replaceDir swaps a fully built staging directory into place, keeping the previous snapshot when
// the swap fails. The backup name starts with a dot, so a leftover copy is never scanned.
func replaceDir(staging, target string) error {
	backup := filepath.Join(filepath.Dir(target), "."+filepath.Base(target)+".old")
	if _, err := os.Stat(target); err == nil {
		if err := os.RemoveAll(backup); err != nil {
			return fmt.Errorf("clear previous registry backup: %w", err)
		}
		if err := os.Rename(target, backup); err != nil {
			return fmt.Errorf("move previous registry aside: %w", err)
		}
	}
	if err := os.Rename(staging, target); err != nil {
		if _, statErr := os.Stat(backup); statErr == nil {
			_ = os.Rename(backup, target)
		}
		return fmt.Errorf("store registry in %s: %w", target, err)
	}
	_ = os.RemoveAll(backup)
	return nil
}

func isRemoteURL(value string) bool {
	return strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://")
}

func writeFileBytes(target string, data []byte, modes ...os.FileMode) error {
	mode := os.FileMode(0o644)
	if len(modes) > 0 && modes[0] != 0 {
		mode = modes[0]
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target, data, mode); err != nil {
		return fmt.Errorf("write %s: %w", target, err)
	}
	return nil
}

func writeJSONFile(target string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", filepath.Base(target), err)
	}
	data = append(data, '\n')
	return writeFileBytes(target, data)
}

// samePath reports whether two absolute paths point at the same directory.
func samePath(a, b string) bool {
	if strings.EqualFold(filepath.Clean(a), filepath.Clean(b)) {
		return true
	}
	rel, err := filepath.Rel(a, b)
	return err == nil && rel == "."
}
