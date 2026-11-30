package registry

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	domainRegistry "github.com/gududege/tool-center/internal/domain/registry"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
)

const (
	maxManifestSize = 1 << 20   // 1 MiB
	maxArtifactSize = 512 << 20 // 512 MiB
)

var pluginIDPattern = regexp.MustCompile(`^[a-zA-Z0-9._-]+$`)

// Installer installs a plugin from its manifest into the plugin directory.
type Installer struct {
	proxy proxyProvider
	// guard is consulted once every file is downloaded and verified, right before the staged files
	// replace the installed ones. It lets the caller refuse the commit when the plugin started
	// running during the (possibly minutes-long) download; returning an error leaves the installed
	// version untouched.
	guard func(pluginID string) error
}

// InstallerOption customizes an Installer.
type InstallerOption func(*Installer)

// WithCommitGuard sets the callback that can abort an install just before files are replaced.
func WithCommitGuard(guard func(pluginID string) error) InstallerOption {
	return func(i *Installer) { i.guard = guard }
}

// NewInstaller creates an installer. proxy is consulted for every download (a nil provider means
// "no proxy"), so changing the registry proxy settings applies to the next install.
func NewInstaller(proxy proxyProvider, opts ...InstallerOption) *Installer {
	installer := &Installer{proxy: proxy}
	for _, opt := range opts {
		opt(installer)
	}
	return installer
}

// Install downloads (or copies) the files of the artifact matching the current platform,
// verifies every checksum and only then replaces the installed files, so a failed download
// never leaves a half-updated plugin behind. The commit guard (WithCommitGuard) can still abort
// the replacement at the last moment. registryName records which configured registry the plugin
// came from; it is what later marks the plugin as registry-managed.
func (i *Installer) Install(pluginDir string, entry domainRegistry.Entry, registryName string) (*domainRegistry.InstallRecord, error) {
	if !pluginIDPattern.MatchString(entry.ID) || entry.ID == "." || entry.ID == ".." {
		return nil, fmt.Errorf("invalid plugin id %q", entry.ID)
	}

	manifest, err := i.readManifest(entry.Manifest)
	if err != nil {
		return nil, fmt.Errorf("plugin %s: %w", entry.ID, err)
	}
	if manifest.ID != "" && manifest.ID != entry.ID {
		return nil, fmt.Errorf("plugin %s: manifest declares id %q", entry.ID, manifest.ID)
	}
	if manifest.Version != "" && manifest.Version != entry.Version {
		return nil, fmt.Errorf("plugin %s: manifest declares version %q, registry says %q", entry.ID, manifest.Version, entry.Version)
	}

	artifact, ok := selectArtifact(manifest.Artifacts, runtime.GOOS, runtime.GOARCH)
	if !ok {
		return nil, fmt.Errorf("plugin %s: no artifact for %s/%s", entry.ID, runtime.GOOS, runtime.GOARCH)
	}
	if len(artifact.Files) == 0 {
		return nil, fmt.Errorf("plugin %s: artifact has no files", entry.ID)
	}

	destDir := filepath.Join(pluginDir, entry.ID)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return nil, fmt.Errorf("create plugin dir %s: %w", destDir, err)
	}

	previous, _ := ReadInstallRecord(destDir)

	staging, err := os.MkdirTemp(destDir, ".staging-")
	if err != nil {
		return nil, fmt.Errorf("create staging dir: %w", err)
	}
	defer os.RemoveAll(staging)

	installed := make(map[string]string, len(artifact.Files))
	for installPath, ref := range artifact.Files {
		clean, err := safeInstallPath(installPath)
		if err != nil {
			return nil, fmt.Errorf("plugin %s: %w", entry.ID, err)
		}
		digest, err := i.stageFile(entry.Manifest, ref, clean, filepath.Join(staging, filepath.FromSlash(clean)))
		if err != nil {
			return nil, fmt.Errorf("plugin %s: %s: %w", entry.ID, installPath, err)
		}
		installed[clean] = digest
	}

	// Everything verified. The guard runs after the last byte is verified but before any installed
	// file changes: the download may have taken minutes, and the plugin may have started running in
	// the meantime (replacing a running binary fails on Windows and is wrong everywhere else).
	if i.guard != nil {
		if err := i.guard(entry.ID); err != nil {
			return nil, err
		}
	}

	// Move the staged files into place.
	for clean := range installed {
		src := filepath.Join(staging, filepath.FromSlash(clean))
		dst := filepath.Join(destDir, filepath.FromSlash(clean))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return nil, fmt.Errorf("create dir for %s: %w", clean, err)
		}
		if err := os.Rename(src, dst); err != nil {
			return nil, fmt.Errorf("install %s: %w", clean, err)
		}
	}

	// Drop files owned by the previous version that this one no longer ships.
	if previous != nil {
		for clean := range previous.Files {
			if _, kept := installed[clean]; kept {
				continue
			}
			if err := os.Remove(filepath.Join(destDir, filepath.FromSlash(clean))); err != nil && !os.IsNotExist(err) {
				return nil, fmt.Errorf("remove stale file %s: %w", clean, err)
			}
		}
	}

	version := manifest.Version
	if version == "" {
		version = entry.Version
	}
	record := &domainRegistry.InstallRecord{
		ID:           entry.ID,
		Version:      version,
		RegistryName: registryName,
		InstalledAt:  time.Now().UTC().Format(time.RFC3339),
		Files:        installed,
	}
	if err := writeInstallRecord(destDir, record); err != nil {
		return nil, err
	}
	return record, nil
}

// Uninstall removes an installed plugin directory.
func (i *Installer) Uninstall(pluginDir, id string) error {
	if !pluginIDPattern.MatchString(id) || id == "." || id == ".." {
		return fmt.Errorf("invalid plugin id %q", id)
	}
	dir := filepath.Join(pluginDir, id)
	if _, err := os.Stat(dir); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat plugin dir %s: %w", dir, err)
	}
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove plugin dir %s: %w", dir, err)
	}
	return nil
}

// ReadInstallRecord reads .install.json from an installed plugin directory.
func ReadInstallRecord(pluginDir string) (*domainRegistry.InstallRecord, error) {
	data, err := os.ReadFile(filepath.Join(pluginDir, domainRegistry.InstallRecordFile))
	if err != nil {
		return nil, err
	}
	var record domainRegistry.InstallRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("parse install record: %w", err)
	}
	return &record, nil
}

func writeInstallRecord(pluginDir string, record *domainRegistry.InstallRecord) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal install record: %w", err)
	}
	data = append(data, '\n')
	target := filepath.Join(pluginDir, domainRegistry.InstallRecordFile)
	temp := target + ".tmp"
	if err := os.WriteFile(temp, data, installRecordPermission); err != nil {
		return fmt.Errorf("write install record: %w", err)
	}
	if err := os.Rename(temp, target); err != nil {
		return fmt.Errorf("commit install record: %w", err)
	}
	return nil
}

// readManifest reads the local manifest snapshot of a pulled registry.
func (i *Installer) readManifest(ref string) (*domainRegistry.Manifest, error) {
	if isRemoteURL(ref) {
		return nil, fmt.Errorf("manifest %s is not a local snapshot; re-add the registry", ref)
	}
	info, err := os.Stat(ref)
	if err != nil {
		return nil, fmt.Errorf("read manifest %s: %w", ref, err)
	}
	if info.Size() > maxManifestSize {
		return nil, fmt.Errorf("manifest %s is larger than %d bytes", ref, maxManifestSize)
	}
	data, err := os.ReadFile(ref)
	if err != nil {
		return nil, fmt.Errorf("read manifest %s: %w", ref, err)
	}

	var manifest domainRegistry.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest %s: %w", ref, err)
	}
	if manifest.SchemaVersion != manifestSchemaVersion {
		return nil, fmt.Errorf("unsupported manifest schemaVersion %q in %s", manifest.SchemaVersion, ref)
	}
	return &manifest, nil
}

// stageFile writes one artifact file into the staging directory and verifies its checksum.
func (i *Installer) stageFile(manifestRef string, ref domainRegistry.FileRef, installPath, dst string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", err
	}

	if isRemoteURL(ref.URL) {
		return i.stageRemote(ref.URL, ref.SHA256, installPath, dst)
	}

	source, mode, err := i.openLocal(manifestRef, ref.URL)
	if err != nil {
		return "", err
	}
	defer source.Close()

	return writeAndVerify(source, dst, mode, ref.SHA256)
}

// stageRemote downloads one artifact file, trying every candidate URL in order. A failed or
// truncated download is retried from the next prefix; dst is truncated at the start of every
// attempt.
func (i *Installer) stageRemote(address, wantSum, installPath, dst string) (string, error) {
	cfg, err := currentProxy(i.proxy)
	if err != nil {
		return "", fmt.Errorf("read proxy settings: %w", err)
	}
	client, err := netproxy.RegistryClient(cfg)
	if err != nil {
		return "", fmt.Errorf("create http client: %w", err)
	}

	candidates := netproxy.CandidateURLs(address, cfg)
	mode := remoteFileMode(installPath)
	failures := make([]string, 0, len(candidates))
	var lastErr error
	for _, candidate := range candidates {
		sum, err := i.downloadOnce(client, candidate, dst, mode, wantSum)
		if err == nil {
			return sum, nil
		}
		lastErr = err
		failures = append(failures, fmt.Sprintf("%s: %v", attemptHost(candidate), err))
	}
	if len(candidates) == 1 {
		return "", lastErr
	}
	return "", fmt.Errorf("all GitHub proxies failed (%s)", strings.Join(failures, "; "))
}

func (i *Installer) downloadOnce(client *http.Client, address, dst string, mode os.FileMode, wantSum string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), netproxy.DownloadAttemptTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return "", err
	}
	response, err := client.Do(request)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%s", response.Status)
	}
	return writeAndVerify(response.Body, dst, mode, wantSum)
}

// writeAndVerify streams source into dst while hashing it and verifies the checksum.
func writeAndVerify(source io.Reader, dst string, mode os.FileMode, wantSum string) (string, error) {
	file, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return "", err
	}
	defer file.Close()

	digest := sha256.New()
	written, err := io.Copy(io.MultiWriter(file, digest), io.LimitReader(source, maxArtifactSize+1))
	if err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}
	if written > maxArtifactSize {
		return "", fmt.Errorf("file exceeds the %d byte limit", maxArtifactSize)
	}
	if err := file.Chmod(mode); err != nil && runtime.GOOS != "windows" {
		return "", fmt.Errorf("set mode: %w", err)
	}

	sum := hex.EncodeToString(digest.Sum(nil))
	if !strings.EqualFold(sum, wantSum) {
		return "", fmt.Errorf("checksum mismatch: got %s, want %s", sum, wantSum)
	}
	return sum, nil
}

// openLocal opens a file that ships next to the manifest snapshot.
func (i *Installer) openLocal(manifestRef, url string) (io.ReadCloser, os.FileMode, error) {
	localPath := url
	if !filepath.IsAbs(localPath) {
		localPath = filepath.Join(filepath.Dir(manifestRef), filepath.FromSlash(localPath))
	} else {
		localPath = filepath.FromSlash(localPath)
	}
	file, err := os.Open(localPath)
	if err != nil {
		return nil, 0, fmt.Errorf("open %s: %w", localPath, err)
	}
	mode := os.FileMode(0o644)
	if info, err := file.Stat(); err == nil {
		mode = info.Mode().Perm()
	}
	return file, mode, nil
}

// remoteFileMode decides the mode for downloaded files: executables and shell scripts get the
// execute bit, everything else is a regular file. The manifest does not carry modes, and an
// http download has no filesystem mode to copy.
func remoteFileMode(installPath string) os.FileMode {
	switch path.Ext(installPath) {
	case "", ".sh":
		return 0o755
	}
	return 0o644
}

// selectArtifact picks the file set for goos/goarch, preferring an exact match over "any".
func selectArtifact(artifacts []domainRegistry.Artifact, goos, goarch string) (domainRegistry.Artifact, bool) {
	want := goos + "/" + goarch
	var any domainRegistry.Artifact
	hasAny := false
	for _, artifact := range artifacts {
		for _, platform := range artifact.Platforms {
			switch platform {
			case want:
				return artifact, true
			case domainRegistry.AnyPlatform:
				if !hasAny {
					any, hasAny = artifact, true
				}
			}
		}
	}
	return any, hasAny
}

// safeInstallPath validates an install path and returns it in slash form.
func safeInstallPath(value string) (string, error) {
	if value == "" {
		return "", fmt.Errorf("empty install path")
	}
	slashed := strings.ReplaceAll(value, "\\", "/")
	if strings.HasPrefix(slashed, "/") || strings.Contains(slashed, ":") {
		return "", fmt.Errorf("install path %q must be relative", value)
	}
	clean := path.Clean(slashed)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("install path %q escapes the plugin directory", value)
	}
	return clean, nil
}
