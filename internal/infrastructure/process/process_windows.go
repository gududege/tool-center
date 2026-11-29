//go:build windows

package process

import (
	"os"
	"os/exec"
	"syscall"
)

func setCreateProcessGroup(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= syscall.CREATE_NEW_PROCESS_GROUP
}

func setHideWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	setCreateProcessGroup(cmd)
}

func sendInterrupt(p *os.Process) bool {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attached, _, _ := kernel32.NewProc("AttachConsole").Call(uintptr(p.Pid))
	if attached == 0 {
		// The process has no console (GUI environment); cannot send a signal
		return false
	}

	// CTRL_BREAK_EVENT is sent to the target process group (child process and its descendants)
	// and does not affect the Wails main process.
	// Note: CTRL_C_EVENT is not used here, because CREATE_NEW_PROCESS_GROUP disables CTRL_C_EVENT
	// handling for all processes in that group, so the signal cannot be delivered. CTRL_BREAK_EVENT is not subject to this restriction.
	kernel32.NewProc("GenerateConsoleCtrlEvent").Call(
		uintptr(1),     // CTRL_BREAK_EVENT
		uintptr(p.Pid), // Child process group ID; deliver only to that group
	)
	kernel32.NewProc("FreeConsole").Call()
	return true
}
