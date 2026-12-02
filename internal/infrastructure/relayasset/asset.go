// Package relayasset embeds the terminal relay binaries and extracts the one matching the current
// platform into the data directory on the first interactive run.
//
// The binaries are generated at build time (see the generate:relay task) and are not committed;
// building without that step only disables interactive mode ("relay not embedded"), it does not
// break the build.
package relayasset

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

//go:embed all:files
var assets embed.FS

var extractMu sync.Mutex

// EmbeddedName is the file name of the compressed relay for one platform.
func EmbeddedName(goos, goarch string) string {
	return fmt.Sprintf("relay_%s_%s.zst", goos, goarch)
}

// HasEmbedded reports whether this build carries a relay for the running platform.
func HasEmbedded() bool {
	return HasEmbeddedFor(runtime.GOOS, runtime.GOARCH)
}

// HasEmbeddedFor reports whether this build carries a relay for the given platform.
func HasEmbeddedFor(goos, goarch string) bool {
	_, err := assets.ReadFile("files/" + EmbeddedName(goos, goarch))
	return err == nil
}

// Extract makes sure <dir>/tool-center-relay(.exe) matches the embedded relay and returns its path.
// version identifies the application build; the embedded payload hash is appended so rebuilding
// the relay without changing the app version still refreshes the extracted file.
func Extract(dir, version string) (string, error) {
	return ExtractFor(dir, version, runtime.GOOS, runtime.GOARCH)
}

// ExtractFor is Extract with an explicit target platform (used by tests).
func ExtractFor(dir, version, goos, goarch string) (string, error) {
	payload, err := assets.ReadFile("files/" + EmbeddedName(goos, goarch))
	if err != nil {
		return "", fmt.Errorf("terminal relay is not embedded for %s/%s", goos, goarch)
	}
	return extractPayload(dir, version, goos, payload)
}

// extractPayload installs payload when the extracted file/marker do not match.
func extractPayload(dir, version, goos string, payload []byte) (string, error) {
	extractMu.Lock()
	defer extractMu.Unlock()

	name := "tool-center-relay"
	if goos == "windows" {
		name += ".exe"
	}
	dest := filepath.Join(dir, name)
	versionPath := dest + ".version"

	marker := version + ":" + payloadHash(payload)

	if stored, readErr := os.ReadFile(versionPath); readErr == nil && strings.TrimSpace(string(stored)) == marker {
		if _, statErr := os.Stat(dest); statErr == nil {
			return dest, nil
		}
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("create relay directory: %w", err)
	}
	if err := writeRelay(payload, dest); err != nil {
		return "", err
	}
	if err := os.WriteFile(versionPath, []byte(marker), 0644); err != nil {
		return "", fmt.Errorf("write relay version: %w", err)
	}
	return dest, nil
}

// writeRelay decompresses the embedded payload and replaces dest atomically.
func writeRelay(payload []byte, dest string) error {
	decoder, err := zstd.NewReader(nil)
	if err != nil {
		return fmt.Errorf("create zstd reader: %w", err)
	}
	defer decoder.Close()
	binary, err := decoder.DecodeAll(payload, nil)
	if err != nil {
		return fmt.Errorf("decompress terminal relay: %w", err)
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), filepath.Base(dest)+".tmp-*")
	if err != nil {
		return fmt.Errorf("create relay file: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}()
	if _, err := tmp.Write(binary); err != nil {
		return fmt.Errorf("write relay file: %w", err)
	}
	if err := tmp.Chmod(0755); err != nil && runtime.GOOS != "windows" {
		return fmt.Errorf("chmod relay file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close relay file: %w", err)
	}
	if err := os.Rename(tmpPath, dest); err != nil {
		return fmt.Errorf("install relay file: %w", err)
	}
	return nil
}

func payloadHash(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:6])
}
