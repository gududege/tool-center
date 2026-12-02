//go:build !windows

package terminal

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
)

type host struct {
	bin  string
	args []string
}

func linuxHosts() []host {
	return []host{
		{bin: "x-terminal-emulator", args: []string{"-e"}},
		{bin: "gnome-terminal", args: []string{"--"}},
		{bin: "konsole", args: []string{"-e"}},
		{bin: "xfce4-terminal", args: []string{"-x"}},
		{bin: "xterm", args: []string{"-e"}},
	}
}

// Available reports whether a native terminal can be opened on this platform.
func Available() (bool, string) {
	if runtime.GOOS == "darwin" {
		return true, ""
	}
	for _, h := range linuxHosts() {
		if _, err := exec.LookPath(h.bin); err == nil {
			return true, ""
		}
	}
	return false, "no supported terminal emulator found (x-terminal-emulator, gnome-terminal, konsole, xfce4-terminal, xterm)"
}

func launch(ctx context.Context, req Request, configPath, resultPath, pidPath, stateDir string) Outcome {
	if err := startTerminal(req, configPath, stateDir); err != nil {
		return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: err.Error()}
	}
	return waitForResult(ctx, resultPath, pidPath, nil)
}

func startTerminal(req Request, configPath, stateDir string) error {
	if runtime.GOOS == "darwin" {
		// `open` does not inherit the caller's environment, but the relay only needs the config
		// path, which is passed on the command line.
		scriptPath := filepath.Join(stateDir, "run.command")
		script := "#!/bin/sh\nexec " + shellQuote(req.RelayPath) + " " + shellQuote(configPath) + "\n"
		if err := os.WriteFile(scriptPath, []byte(script), 0755); err != nil {
			return fmt.Errorf("write terminal launcher: %w", err)
		}
		if err := exec.Command("open", "-a", "Terminal", scriptPath).Run(); err != nil {
			return fmt.Errorf("open Terminal: %w", err)
		}
		return nil
	}

	for _, h := range linuxHosts() {
		path, err := exec.LookPath(h.bin)
		if err != nil {
			continue
		}
		args := append(append([]string{}, h.args...), req.RelayPath, configPath)
		cmd := exec.Command(path, args...)
		if err := cmd.Start(); err != nil {
			continue
		}
		return nil
	}
	return fmt.Errorf("no supported terminal emulator found (x-terminal-emulator, gnome-terminal, konsole, xfce4-terminal, xterm)")
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func killProcessTree(childPID int) {
	if childPID <= 0 {
		return
	}
	// The relay puts the child in its own process group, so a negative PID reaches its descendants.
	if err := syscall.Kill(-childPID, syscall.SIGKILL); err == nil {
		return
	}
	_ = syscall.Kill(childPID, syscall.SIGKILL)
}
