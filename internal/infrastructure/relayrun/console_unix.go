//go:build !windows

package relayrun

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// consoleStreams returns the process standard streams: a terminal emulator spawns the relay with
// the pty as stdin/stdout/stderr.
func consoleStreams() (*os.File, *os.File, *os.File, bool, func()) {
	return os.Stdin, os.Stdout, os.Stderr, true, func() {}
}

func (r *runner) initConsole(console *os.File) {}

// setTitle writes the standard OSC title sequence to the terminal.
func (r *runner) setTitle(title string) {
	if title == "" {
		return
	}
	_, _ = fmt.Fprintf(os.Stdout, "\x1b]0;%s\x07", title)
}

func (r *runner) installSignals(childPID int) {
	ch := make(chan os.Signal, 8)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		for sig := range ch {
			if r.done.Load() {
				os.Exit(0)
			}
			switch sig {
			case syscall.SIGHUP, syscall.SIGTERM:
				r.closed.Store(true)
				forwardSignal(childPID, sig.(syscall.Signal))
			case os.Interrupt:
				r.interrupted.Store(true)
				forwardSignal(childPID, syscall.SIGINT)
			}
		}
	}()
}

// forwardSignal delivers the terminal's signal to the child's process group: the relay starts the
// child in its own group, so the terminal's signal only reaches the relay otherwise.
func forwardSignal(childPID int, sig syscall.Signal) {
	if err := syscall.Kill(-childPID, sig); err == nil {
		return
	}
	_ = syscall.Kill(childPID, sig)
}

func consoleWrite(out *os.File, text string) {
	if out == nil {
		return
	}
	_, _ = out.Write([]byte(text))
}

func platformConsoleCodePage() uint32 { return 0 }

func transcodeLegacy(data []byte) []byte { return data }

func writeConsoleBytes(out *os.File, data []byte) {
	if out == nil || len(data) == 0 {
		return
	}
	_, _ = out.Write(data)
}

func prepareConsoleHold(console *os.File) {}

func configureChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}
