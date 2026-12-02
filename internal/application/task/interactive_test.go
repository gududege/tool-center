package task

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	domainTask "github.com/gududege/tool-center/internal/domain/task"
	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
	"github.com/gududege/tool-center/internal/infrastructure/terminal"
)

type stubTerminal struct {
	outcome terminal.Outcome
	request terminal.Request
	ran     bool
}

func (s *stubTerminal) Run(ctx context.Context, req terminal.Request) terminal.Outcome {
	s.ran = true
	s.request = req
	if req.StdoutPath != "" {
		_ = os.WriteFile(req.StdoutPath, []byte("interactive out\n"), 0644)
	}
	if req.StderrPath != "" {
		_ = os.WriteFile(req.StderrPath, []byte("interactive err\n"), 0644)
	}
	return s.outcome
}

func newInteractiveService(t *testing.T, runner TerminalRunner) *Service {
	t.Helper()
	svc := newLoggedService(t)
	svc.SetTerminal(runner, func() (string, error) { return "/fake/tool-center-relay", nil })
	return svc
}

func TestService_InteractiveRunCompletedWithNonZeroExit(t *testing.T) {
	fake := &stubTerminal{outcome: terminal.Outcome{
		Reason:   relayproto.ReasonCompleted,
		ExitCode: 7,
		Started:  true,
	}}
	svc := newInteractiveService(t, fake)

	taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{
		TabName:     "tab interactive",
		Cmd:         "echo --stub",
		Interactive: true,
	})
	if err != nil {
		t.Fatalf("RunPluginWithOptions: %v", err)
	}
	waitForTask(t, svc, taskID)

	task, err := svc.GetTask(taskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if task.Type != domainTask.TaskTypeInteractive {
		t.Errorf("type = %q, want interactive", task.Type)
	}
	if task.Status != domainTask.Completed {
		t.Errorf("status = %q, want completed (nonzero exit must not be failed)", task.Status)
	}
	if task.ExitCode == nil || *task.ExitCode != 7 {
		t.Errorf("exit code = %v, want 7", task.ExitCode)
	}
	if !task.HasOutput {
		t.Error("hasOutput = false, want true")
	}

	detail, err := svc.TaskOutputDetail(taskID)
	if err != nil {
		t.Fatalf("TaskOutputDetail: %v", err)
	}
	if !strings.Contains(detail.Stdout, "interactive out") || !strings.Contains(detail.Stderr, "interactive err") {
		t.Errorf("stdout/stderr = %q/%q", detail.Stdout, detail.Stderr)
	}

	data, err := os.ReadFile(filepath.Join(svc.logs.Dir(), "task.log"))
	if err != nil {
		t.Fatalf("read task.log: %v", err)
	}
	if !strings.Contains(string(data), `"taskType":"interactive"`) {
		t.Errorf("task.log has no interactive taskType: %s", data)
	}
}

type blockingTerminal struct {
	release chan struct{}
}

func (b *blockingTerminal) Run(ctx context.Context, req terminal.Request) terminal.Outcome {
	<-b.release
	return terminal.Outcome{Reason: relayproto.ReasonCompleted, Started: true}
}

func TestService_InteractiveCancelRejected(t *testing.T) {
	fake := &blockingTerminal{release: make(chan struct{})}
	svc := newInteractiveService(t, fake)

	taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{Interactive: true})
	if err != nil {
		t.Fatalf("RunPluginWithOptions: %v", err)
	}
	waitForStatus(t, svc, taskID, domainTask.Running)

	if err := svc.CancelTask(taskID); err == nil || !strings.Contains(err.Error(), "interactive") {
		t.Errorf("CancelTask error = %v, want interactive rejection", err)
	}
	if err := svc.StopTask(taskID); err == nil || !strings.Contains(err.Error(), "interactive") {
		t.Errorf("StopTask error = %v, want interactive rejection", err)
	}

	close(fake.release)
	waitForTask(t, svc, taskID)
}

func waitForStatus(t *testing.T, svc *Service, taskID string, want domainTask.TaskStatus) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if task, err := svc.GetTask(taskID); err == nil && task.Status == want {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("task %s did not reach status %s", taskID, want)
}

func TestService_InteractiveUnavailableCreatesNoTask(t *testing.T) {
	// No SetTerminal: the preflight must reject the run before a task exists.
	svc := newLoggedService(t)
	if _, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{Interactive: true}); err == nil {
		t.Fatal("RunPluginWithOptions succeeded without a terminal runner")
	}
	if tasks, err := svc.tasks.List(); err != nil || len(tasks) != 0 {
		t.Fatalf("tasks = %v, err = %v; want no task", tasks, err)
	}
}

func TestInteractiveOutcomeStatus(t *testing.T) {
	cases := []struct {
		outcome    terminal.Outcome
		wantStatus domainTask.TaskStatus
		wantError  string
	}{
		{terminal.Outcome{Reason: relayproto.ReasonCompleted, ExitCode: 0}, domainTask.Completed, ""},
		{terminal.Outcome{Reason: relayproto.ReasonCompleted, ExitCode: 9}, domainTask.Completed, ""},
		{terminal.Outcome{Reason: relayproto.ReasonCancelled}, domainTask.Cancelled, ""},
		{terminal.Outcome{Reason: relayproto.ReasonClosed}, domainTask.Stopped, ""},
		{terminal.Outcome{Reason: relayproto.ReasonError, Error: "spawn failed"}, domainTask.Stopped, "spawn failed"},
	}
	for _, tc := range cases {
		status, errMsg := interactiveOutcomeStatus(tc.outcome)
		if status != tc.wantStatus || errMsg != tc.wantError {
			t.Errorf("outcome %+v -> (%s, %q), want (%s, %q)", tc.outcome, status, errMsg, tc.wantStatus, tc.wantError)
		}
	}
}
