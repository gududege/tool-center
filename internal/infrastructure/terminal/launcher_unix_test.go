//go:build !windows

package terminal

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gududege/tool-center/internal/infrastructure/relayasset"
	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
)

// TestLauncherSmoke opens a real terminal window, so it only runs when explicitly requested:
//
//	TC_TERMINAL_SMOKE=1 go test ./internal/infrastructure/terminal -run TestLauncherSmoke -v
func TestLauncherSmoke(t *testing.T) {
	if os.Getenv("TC_TERMINAL_SMOKE") != "1" {
		t.Skip("set TC_TERMINAL_SMOKE=1 to open a real terminal window")
	}
	if ok, reason := Available(); !ok {
		t.Skip(reason)
	}
	relay, err := relayasset.Extract(t.TempDir(), "smoke")
	if err != nil {
		t.Fatalf("extract relay: %v", err)
	}
	dir := t.TempDir()
	stdoutPath := filepath.Join(dir, "stdout.txt")
	stderrPath := filepath.Join(dir, "stderr.txt")

	outcome := NewLauncher().Run(context.Background(), Request{
		RelayPath:  relay,
		Program:    "sh",
		Args:       []string{"-c", "echo hello; exit 5"},
		StdoutPath: stdoutPath,
		StderrPath: stderrPath,
		Title:      "terminal smoke",
	})
	if outcome.Reason != relayproto.ReasonCompleted {
		t.Errorf("reason = %q, want completed (error %q)", outcome.Reason, outcome.Error)
	}
	if !outcome.Started {
		t.Error("Started = false")
	}
	if outcome.ExitCode != 5 {
		t.Errorf("exit code = %d, want 5", outcome.ExitCode)
	}
	stdout, err := os.ReadFile(stdoutPath)
	if err != nil {
		t.Fatalf("read raw stdout: %v", err)
	}
	if !strings.Contains(string(stdout), "hello") {
		t.Errorf("stdout = %q", stdout)
	}
}
