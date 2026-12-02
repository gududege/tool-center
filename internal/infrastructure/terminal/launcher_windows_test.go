//go:build windows

package terminal

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/gududege/tool-center/internal/infrastructure/relayasset"
	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
	"golang.org/x/sys/windows"
)

// TestLauncherSmoke opens a real console window, so it only runs when explicitly requested:
//
//	TC_TERMINAL_SMOKE=1 go test ./internal/infrastructure/terminal -run TestLauncherSmoke -v
func TestLauncherSmoke(t *testing.T) {
	if os.Getenv("TC_TERMINAL_SMOKE") != "1" {
		t.Skip("set TC_TERMINAL_SMOKE=1 to open a real terminal window")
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
		Program:    "cmd",
		Args:       []string{"/c", "echo hello & exit 5"},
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

// TestRelayAttachesToConsole reproduces the launcher's process setup (CREATE_NEW_CONSOLE, nil
// standard streams) and proves the relay recovers the real console: the child must see a console
// stdin instead of NUL, and the result must report a console.
func TestRelayAttachesToConsole(t *testing.T) {
	if os.Getenv("TC_TERMINAL_SMOKE") != "1" {
		t.Skip("set TC_TERMINAL_SMOKE=1 to open a real terminal window")
	}
	relay, err := relayasset.Extract(t.TempDir(), "smoke")
	if err != nil {
		t.Fatalf("extract relay: %v", err)
	}
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	resultPath := filepath.Join(dir, "result.json")
	stdoutPath := filepath.Join(dir, "stdout.txt")
	cfg := relayproto.Config{
		Program:    "powershell.exe",
		Args:       []string{"-NoProfile", "-Command", "[Console]::IsInputRedirected"},
		StdoutPath: stdoutPath,
		StderrPath: filepath.Join(dir, "stderr.txt"),
		ResultPath: resultPath,
		PIDPath:    filepath.Join(dir, "pid.json"),
	}
	if _, err := exec.LookPath(cfg.Program); err != nil {
		t.Skipf("%s not available", cfg.Program)
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(relay, configPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE}
	if err := cmd.Run(); err != nil {
		t.Fatalf("run relay: %v", err)
	}

	raw, err := os.ReadFile(resultPath)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	var result relayproto.Result
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("parse result: %v", err)
	}
	if !result.Console {
		t.Error("relay did not attach to a console")
	}
	stdout, err := os.ReadFile(stdoutPath)
	if err != nil {
		t.Fatalf("read raw stdout: %v", err)
	}
	if !strings.Contains(string(stdout), "False") {
		t.Errorf("child stdin is redirected (stdout = %q); the relay must hand it the console", stdout)
	}
}
