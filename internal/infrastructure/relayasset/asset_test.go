package relayasset

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/klauspost/compress/zstd"
)

func compress(t *testing.T, raw []byte) []byte {
	t.Helper()
	writer, err := zstd.NewWriter(nil)
	if err != nil {
		t.Fatalf("create zstd writer: %v", err)
	}
	defer writer.Close()
	return writer.EncodeAll(raw, nil)
}

func TestExtractPayloadVersioning(t *testing.T) {
	dir := t.TempDir()
	payload := compress(t, []byte("relay-binary"))

	path, err := extractPayload(dir, "v1", "linux", payload)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "relay-binary" {
		t.Fatalf("extracted = %q, err = %v", data, err)
	}

	// A matching marker must not rewrite the file (checks the version cache).
	if err := os.WriteFile(path, []byte("stale"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := extractPayload(dir, "v1", "linux", payload); err != nil {
		t.Fatalf("extract again: %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "stale" {
		t.Errorf("matching marker rewrote the relay: %q", data)
	}

	// A new version (or a different payload) replaces it.
	if _, err := extractPayload(dir, "v2", "linux", payload); err != nil {
		t.Fatalf("extract v2: %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "relay-binary" {
		t.Errorf("version change did not refresh the relay: %q", data)
	}
	if _, err := os.Stat(path + ".version"); err != nil {
		t.Errorf("version marker missing: %v", err)
	}

	// Windows gets the .exe suffix.
	windowsPath, err := extractPayload(dir, "v1", "windows", payload)
	if err != nil {
		t.Fatalf("extract windows: %v", err)
	}
	if filepath.Base(windowsPath) != "tool-center-relay.exe" {
		t.Errorf("windows relay path = %q", windowsPath)
	}
}

func TestExtractForMissingPlatform(t *testing.T) {
	if _, err := ExtractFor(t.TempDir(), "v", "plan9", "mips"); err == nil {
		t.Error("expected an error for a platform without an embedded relay")
	}
}
