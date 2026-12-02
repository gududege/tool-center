// Package relayproto defines the files exchanged between the application and the terminal
// relay process. The application writes a Config (mode 0600, deleted by the relay immediately
// after reading); the relay writes a PID record once the child is running and a Result when the
// run ends, so the application can finish the task even when the terminal host is asynchronous.
package relayproto

// Config is written by the application for one interactive run.
type Config struct {
	Program          string   `json:"program"`
	Args             []string `json:"args"`
	Directory        string   `json:"directory,omitempty"`
	Environment      []string `json:"environment,omitempty"`
	StdoutPath       string   `json:"stdoutPath"`
	StderrPath       string   `json:"stderrPath"`
	ResultPath       string   `json:"resultPath"`
	PIDPath          string   `json:"pidPath"`
	Title            string   `json:"title,omitempty"`
	// HoldOpen keeps the terminal window open after the program exits (or Ctrl+C) until the user
	// presses Enter or closes the window, so the output can be read in the native terminal.
	HoldOpen bool `json:"holdOpen,omitempty"`
}

// Result reasons.
const (
	// ReasonCompleted means the child exited on its own (any exit code).
	ReasonCompleted = "completed"
	// ReasonCancelled means the user interrupted the run (Ctrl+C / SIGINT).
	ReasonCancelled = "cancelled"
	// ReasonClosed means the terminal window went away (CTRL_CLOSE / SIGHUP / SIGTERM).
	ReasonClosed = "closed"
	// ReasonError means the relay could not start the child.
	ReasonError = "error"
)

// Result is written by the relay when the run ends. It is written atomically (tmp + rename).
type Result struct {
	Reason    string `json:"reason"`
	ExitCode  int    `json:"exitCode"`
	StartedAt string `json:"startedAt,omitempty"`
	EndedAt   string `json:"endedAt,omitempty"`
	Error     string `json:"error,omitempty"`
	// Console reports whether the relay found a real console to mirror output to (diagnostics).
	Console bool `json:"console,omitempty"`
}

// PID is written by the relay after the child process starts. It lets the application detect a
// relay or terminal host that died without writing a Result.
type PID struct {
	RelayPID  int    `json:"relayPid"`
	ChildPID  int    `json:"childPid"`
	StartedAt string `json:"startedAt"`
}
