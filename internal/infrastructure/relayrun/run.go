// Package relayrun is the body of the terminal relay binary. It starts a program attached to the
// current console (stdin stays the real terminal), copies stdout/stderr to both the console and the
// raw log files, and reports how the run ended so the application can finish the task.
package relayrun

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
)

type runner struct {
	cfg relayproto.Config

	startedAt time.Time
	result    sync.Once

	interrupted atomic.Bool
	closed      atomic.Bool
	done        atomic.Bool
	console     bool
}

// Run starts the configured program and blocks until it exits, returning the child's exit code.
func Run(cfg relayproto.Config) int {
	r := &runner{cfg: cfg}
	// The launcher creates the relay through os/exec, which wires nil standard streams to the NUL
	// device; the relay therefore opens the real console handles itself (Windows CONIN$/CONOUT$).
	consoleIn, consoleOut, consoleErr, consoleAttached, closeConsole := consoleStreams()
	r.console = consoleAttached
	defer closeConsole()
	r.initConsole(consoleOut)
	r.setTitle(cfg.Title)

	stdoutFile := openRaw(cfg.StdoutPath)
	stderrFile := openRaw(cfg.StderrPath)

	cmd := exec.Command(cfg.Program, cfg.Args...)
	cmd.Dir = cfg.Directory
	cmd.Env = cfg.Environment
	cmd.Stdin = consoleIn
	configureChild(cmd)

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		r.writeResult(relayproto.ReasonError, -1, "create stdout pipe: "+err.Error())
		closeFiles(stdoutFile, stderrFile)
		return 1
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		r.writeResult(relayproto.ReasonError, -1, "create stderr pipe: "+err.Error())
		closeFiles(stdoutFile, stderrFile)
		return 1
	}

	r.startedAt = time.Now()
	if err := cmd.Start(); err != nil {
		r.writeResult(relayproto.ReasonError, -1, "start program: "+err.Error())
		closeFiles(stdoutFile, stderrFile)
		return 1
	}

	r.writePID(cmd.Process.Pid)
	r.installSignals(cmd.Process.Pid)

	var wg sync.WaitGroup
	wg.Add(2)
	go pump(&wg, stdoutPipe, stdoutFile, consoleOut)
	go pump(&wg, stderrPipe, stderrFile, consoleErr)

	waitErr := cmd.Wait()
	wg.Wait()
	closeFiles(stdoutFile, stderrFile)

	code := exitCode(waitErr)
	reason := relayproto.ReasonCompleted
	if r.closed.Load() {
		reason = relayproto.ReasonClosed
	} else if r.interrupted.Load() {
		reason = relayproto.ReasonCancelled
	}
	r.writeResult(reason, code, "")
	r.done.Store(true)
	r.holdConsole(consoleIn, consoleOut)
	return code
}

// holdConsole keeps the terminal window open after the run so the user can read the output there.
// The prompt goes to the console only, never to the raw log files.
func (r *runner) holdConsole(in, out *os.File) {
	if !r.cfg.HoldOpen || in == nil || out == nil {
		return
	}
	prepareConsoleHold(in)
	consoleWrite(out, "\r\n[finished] Press Enter to close this window\r\n")
	// One byte is enough: cooked consoles deliver it on Enter, and a terminal left in raw mode by
	// the program still closes on the next key press.
	reader := bufio.NewReader(in)
	_, _ = reader.ReadByte()
}

func openRaw(path string) *os.File {
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil
	}
	return file
}

func closeFiles(files ...*os.File) {
	for _, file := range files {
		if file != nil {
			_ = file.Close()
		}
	}
}

// pump copies one stream to the raw file and to the console. The file write is authoritative:
// a failed log write stops the pump, while a console write failure (window already gone) is
// ignored so the log still receives the remaining output. The console side normalizes the
// encoding (UTF-8 or the system ANSI code page) without touching the raw bytes.
func pump(wg *sync.WaitGroup, src io.Reader, file *os.File, console *os.File) {
	defer wg.Done()
	text := newConsoleTextWriter(console)
	defer text.Flush()
	_, _ = io.Copy(teeWriter{file: file, console: text}, src)
}

type teeWriter struct {
	file    *os.File
	console io.Writer
}

func (w teeWriter) Write(p []byte) (int, error) {
	if w.file != nil {
		if _, err := w.file.Write(p); err != nil {
			return 0, err
		}
	}
	if w.console != nil {
		_, _ = w.console.Write(p)
	}
	return len(p), nil
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.ExitCode()
	}
	return -1
}

// writeResult records the outcome exactly once; a Ctrl+Close handler may beat the main goroutine.
func (r *runner) writeResult(reason string, code int, errMsg string) {
	r.result.Do(func() {
		ended := time.Now()
		res := relayproto.Result{
			Reason:    reason,
			ExitCode:  code,
			StartedAt: formatTime(r.startedAt),
			EndedAt:   formatTime(ended),
			Error:     errMsg,
			Console:   r.console,
		}
		writeJSON(r.cfg.ResultPath, res)
	})
}

func (r *runner) writePID(childPID int) {
	writeJSON(r.cfg.PIDPath, relayproto.PID{
		RelayPID:  os.Getpid(),
		ChildPID:  childPID,
		StartedAt: formatTime(r.startedAt),
	})
}

func writeJSON(path string, value any) {
	if path == "" {
		return
	}
	data, err := json.Marshal(value)
	if err != nil {
		return
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
	}
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339Nano)
}
