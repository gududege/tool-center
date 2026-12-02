package logging

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadRawStreamKeepsTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "raw.txt")
	if err := os.WriteFile(path, []byte("0123456789"), 0644); err != nil {
		t.Fatal(err)
	}

	data, cut, err := readRawStream(path, 4)
	if err != nil {
		t.Fatalf("readRawStream: %v", err)
	}
	if string(data) != "6789" || !cut {
		t.Errorf("data = %q, cut = %v; want tail 6789", data, cut)
	}

	data, cut, err = readRawStream(path, 100)
	if err != nil {
		t.Fatalf("readRawStream: %v", err)
	}
	if string(data) != "0123456789" || cut {
		t.Errorf("data = %q, cut = %v; want full file", data, cut)
	}

	if _, _, err := readRawStream(filepath.Join(t.TempDir(), "missing.txt"), 10); err == nil {
		t.Error("expected an error for a missing file")
	}
}
