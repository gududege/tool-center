// Package terminal launches an interactive run inside a native terminal window and reports how it
// ended. The relay it starts owns the child process, mirrors output into the raw log files and
// leaves a result file the application can read even when the terminal host is asynchronous
// (macOS `open`, gnome-terminal's server model).
package terminal

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
)

// Request describes one interactive run.
type Request struct {
	// RelayPath is the extracted relay executable.
	RelayPath string
	// Program and Args are the command to run (already including interpreter options).
	Program string
	Args    []string
	Dir     string
	// Environment is the full child environment (inherited environment + plugin values + proxy).
	Environment []string
	// StdoutPath/StderrPath are the raw output files the relay writes.
	StdoutPath string
	StderrPath string
	// Title is shown as the terminal title.
	Title string
	// HoldOpen keeps the terminal window open after the program exits until Enter/close.
	HoldOpen bool
}

// Outcome is how one interactive run ended. Started reports whether the child was launched (a
// relay that failed before spawning it leaves no raw output and sets Started=false).
type Outcome struct {
	Reason   string
	ExitCode int
	Started  bool
	Error    string
}

// Launcher starts the relay in a native terminal window.
type Launcher struct{}

// NewLauncher creates a launcher.
func NewLauncher() *Launcher {
	return &Launcher{}
}

// Run launches the terminal and blocks until the run ends.
func (l *Launcher) Run(ctx context.Context, req Request) Outcome {
	stateDir, err := os.MkdirTemp("", "tool-center-terminal-")
	if err != nil {
		return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: "create terminal state directory: " + err.Error()}
	}
	defer os.RemoveAll(stateDir)

	configPath := filepath.Join(stateDir, "config.json")
	resultPath := filepath.Join(stateDir, "result.json")
	pidPath := filepath.Join(stateDir, "pid.json")

	cfg := relayproto.Config{
		Program:     req.Program,
		Args:        req.Args,
		Directory:   req.Dir,
		Environment: req.Environment,
		StdoutPath:  req.StdoutPath,
		StderrPath:  req.StderrPath,
		ResultPath:  resultPath,
		PIDPath:     pidPath,
		Title:       req.Title,
		HoldOpen:    req.HoldOpen,
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: "encode terminal config: " + err.Error()}
	}
	// Mode 0600: the config carries the real command arguments, which may include passwords.
	if err := os.WriteFile(configPath, data, 0600); err != nil {
		return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: "write terminal config: " + err.Error()}
	}

	return launch(ctx, req, configPath, resultPath, pidPath, stateDir)
}

// readResult reads the relay's result file. A missing or partially written file means "not done".
func readResult(path string) (relayproto.Result, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return relayproto.Result{}, false
	}
	var result relayproto.Result
	if err := json.Unmarshal(data, &result); err != nil || result.Reason == "" {
		return relayproto.Result{}, false
	}
	return result, true
}

// readPID reads the relay's PID record.
func readPID(path string) (relayproto.PID, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return relayproto.PID{}, false
	}
	var pid relayproto.PID
	if err := json.Unmarshal(data, &pid); err != nil || pid.RelayPID <= 0 {
		return relayproto.PID{}, false
	}
	return pid, true
}

// waitForResult polls the relay's result file. exited is nil on hosts that have no process handle
// (Unix terminal emulators); on Windows it fires when the relay process exits without a result.
// Holding the terminal open does not delay the task: the relay writes the result before it waits
// for Enter, so the application finishes as soon as the program ends.
func waitForResult(ctx context.Context, resultPath, pidPath string, exited <-chan struct{}) Outcome {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	start := time.Now()
	var lastAlive time.Time

	for {
		if result, ok := readResult(resultPath); ok {
			pid, pidOK := readPID(pidPath)
			return outcomeFromResult(result, pid, pidOK)
		}

		if exited != nil {
			select {
			case <-exited:
				if result, ok := readResult(resultPath); ok {
					pid, pidOK := readPID(pidPath)
					return outcomeFromResult(result, pid, pidOK)
				}
				if pid, ok := readPID(pidPath); ok && pid.ChildPID > 0 {
					killProcessTree(pid.ChildPID)
					return Outcome{
						Reason:   relayproto.ReasonClosed,
						ExitCode: -1,
						Started:  true,
						Error:    "terminal exited without reporting a result",
					}
				}
				return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: "terminal relay did not start"}
			default:
			}
		}

		if pid, ok := readPID(pidPath); ok {
			alive := processAlive(pid.RelayPID) || processAlive(pid.ChildPID)
			if alive {
				lastAlive = time.Now()
			} else {
				if lastAlive.IsZero() {
					lastAlive = time.Now()
				}
				if time.Since(lastAlive) > 2*time.Second {
					killProcessTree(pid.ChildPID)
					return Outcome{
						Reason:   relayproto.ReasonClosed,
						ExitCode: -1,
						Started:  true,
						Error:    "terminal ended without reporting a result",
					}
				}
			}
		} else if exited == nil && time.Since(start) > 10*time.Second {
			return Outcome{Reason: relayproto.ReasonError, ExitCode: -1, Error: "terminal did not start"}
		}

		select {
		case <-ctx.Done():
			return Outcome{Reason: relayproto.ReasonClosed, ExitCode: -1, Started: true, Error: "application is shutting down"}
		case <-ticker.C:
		}
	}
}

func outcomeFromResult(result relayproto.Result, pid relayproto.PID, pidOK bool) Outcome {
	started := pidOK && pid.ChildPID > 0
	return Outcome{
		Reason:   result.Reason,
		ExitCode: result.ExitCode,
		Started:  started,
		Error:    result.Error,
	}
}
