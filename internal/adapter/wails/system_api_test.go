package wails

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSystemApi_WriteAndReadTextFile(t *testing.T) {
	api := NewSystemApi()
	path := filepath.Join(t.TempDir(), "nested", "params.json")

	if err := api.WriteTextFile(path, `{"host":"example.com"}`); err != nil {
		t.Fatalf("WriteTextFile failed: %v", err)
	}
	got, err := api.ReadTextFile(path)
	if err != nil {
		t.Fatalf("ReadTextFile failed: %v", err)
	}
	if got != `{"host":"example.com"}` {
		t.Errorf("content = %q", got)
	}
}

func TestSystemApi_ReadTextFile_Errors(t *testing.T) {
	api := NewSystemApi()

	if _, err := api.ReadTextFile("  "); err == nil {
		t.Error("expected error for an empty path")
	}
	if _, err := api.ReadTextFile(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("expected error for a missing file")
	}
	if _, err := api.ReadTextFile(t.TempDir()); err == nil {
		t.Error("expected error for a directory")
	}

	large := filepath.Join(t.TempDir(), "large.json")
	if err := os.WriteFile(large, []byte(strings.Repeat("x", maxTextFileSize+1)), 0644); err != nil {
		t.Fatalf("write large file: %v", err)
	}
	if _, err := api.ReadTextFile(large); err == nil {
		t.Error("expected error for a file above the size limit")
	}
}

func TestSystemApi_WriteTextFile_RejectsEmptyPath(t *testing.T) {
	if err := NewSystemApi().WriteTextFile("  ", "x"); err == nil {
		t.Error("expected error for an empty path")
	}
}
