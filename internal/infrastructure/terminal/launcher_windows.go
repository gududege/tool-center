//go:build windows

package terminal

import (
	"context"
	"os/exec"
	"strconv"
	"syscall"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
	"golang.org/x/sys/windows"
)

// Available reports whether interactive runs can be launched on this platform. The relay is
// checked separately (it may be missing from a developer build).
func Available() (bool, string) {
	return true, ""
}

func launch(ctx context.Context, req Request, configPath, resultPath, pidPath, stateDir string) Outcome {
	cmd := exec.Command(req.RelayPath, configPath)
	// A new console window hosts the relay; the system default terminal (Windows Terminal on
	// Windows 11) decides how it is rendered. The relay may linger after the program exits, so the
	// task is finished by the result file rather than by the terminal process exiting.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_CONSOLE}
	if err := cmd.Start(); err != nil {
		return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: "start terminal: " + err.Error()}
	}
	exited := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(exited)
	}()
	return waitForResult(ctx, resultPath, pidPath, exited)
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	event, err := windows.WaitForSingleObject(handle, 0)
	return err == nil && event == uint32(windows.WAIT_TIMEOUT)
}

// killProcessTree terminates a leftover child process (and its descendants) with taskkill.
func killProcessTree(pid int) {
	if pid <= 0 {
		return
	}
	cmd := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = cmd.Run()
}
