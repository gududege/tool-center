package terminal

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
)

func writeTestResult(t *testing.T, path string, result relayproto.Result) {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

func writeTestPID(t *testing.T, path string, pid relayproto.PID) {
	t.Helper()
	data, err := json.Marshal(pid)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatal(err)
	}
}

// The relay writes the result before it holds the window open, so the application must finish the
// task from the result instead of waiting for the terminal process to exit.
func TestWaitForResultReturnsWhenResultAppears(t *testing.T) {
	dir := t.TempDir()
	resultPath := filepath.Join(dir, "result.json")
	pidPath := filepath.Join(dir, "pid.json")
	writeTestPID(t, pidPath, relayproto.PID{RelayPID: os.Getpid(), ChildPID: os.Getpid()})

	neverExits := make(chan struct{})
	done := make(chan Outcome, 1)
	go func() {
		done <- waitForResult(context.Background(), resultPath, pidPath, neverExits)
	}()

	// Give the poller a moment, then publish the result while the relay keeps running.
	time.Sleep(100 * time.Millisecond)
	writeTestResult(t, resultPath, relayproto.Result{Reason: relayproto.ReasonCompleted, ExitCode: 0})

	select {
	case outcome := <-done:
		if outcome.Reason != relayproto.ReasonCompleted || !outcome.Started {
			t.Errorf("outcome = %+v", outcome)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("waitForResult did not return after the result appeared")
	}
}

func TestWaitForResultRelayExitedWithoutResult(t *testing.T) {
	dir := t.TempDir()
	resultPath := filepath.Join(dir, "result.json")
	pidPath := filepath.Join(dir, "pid.json")
	exited := make(chan struct{})
	close(exited)

	outcome := waitForResult(context.Background(), resultPath, pidPath, exited)
	if outcome.Reason != relayproto.ReasonError || outcome.Started {
		t.Errorf("outcome = %+v, want an error outcome", outcome)
	}
}

func TestWaitForResultRelayExitedWithPIDRecord(t *testing.T) {
	dir := t.TempDir()
	resultPath := filepath.Join(dir, "result.json")
	pidPath := filepath.Join(dir, "pid.json")
	// A PID that cannot exist, so killing it is a no-op.
	writeTestPID(t, pidPath, relayproto.PID{RelayPID: 99999999, ChildPID: 99999999})
	exited := make(chan struct{})
	close(exited)

	outcome := waitForResult(context.Background(), resultPath, pidPath, exited)
	if outcome.Reason != relayproto.ReasonClosed || !outcome.Started {
		t.Errorf("outcome = %+v, want closed/started", outcome)
	}
}
