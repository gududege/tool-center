package relayrun

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
)

func TestTeeWriterWritesFileAndConsole(t *testing.T) {
	dir := t.TempDir()
	file, err := os.Create(filepath.Join(dir, "raw.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	console, err := os.Create(filepath.Join(dir, "console.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer console.Close()

	if _, err := (teeWriter{file: file, console: console}).Write([]byte("hello")); err != nil {
		t.Fatalf("write: %v", err)
	}
	for _, path := range []string{file.Name(), console.Name()} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "hello" {
			t.Errorf("%s = %q, want hello", path, data)
		}
	}
}

// TestRunUsesBothStreamsAndWritesResult runs a tiny real command through the relay and checks the
// raw files, PID record and result. The relay's own copy goes to the test output; it is harmless.
func TestRunUsesBothStreamsAndWritesResult(t *testing.T) {
	dir := t.TempDir()
	stdoutPath := filepath.Join(dir, "stdout.txt")
	stderrPath := filepath.Join(dir, "stderr.txt")
	resultPath := filepath.Join(dir, "result.json")
	pidPath := filepath.Join(dir, "pid.json")

	var program string
	var args []string
	if runtime.GOOS == "windows" {
		program = "cmd"
		args = []string{"/c", "echo hello & echo oops 1>&2"}
	} else {
		program = "sh"
		args = []string{"-c", "echo hello; echo oops >&2"}
	}
	if _, err := exec.LookPath(program); err != nil {
		t.Skipf("%s not available", program)
	}

	code := Run(relayproto.Config{
		Program:     program,
		Args:        args,
		StdoutPath:  stdoutPath,
		StderrPath:  stderrPath,
		ResultPath:  resultPath,
		PIDPath:     pidPath,
		Environment: os.Environ(),
	})
	if code != 0 {
		t.Errorf("exit code = %d, want 0", code)
	}

	stdout, _ := os.ReadFile(stdoutPath)
	stderr, _ := os.ReadFile(stderrPath)
	if !bytes.Contains(stdout, []byte("hello")) {
		t.Errorf("stdout = %q", stdout)
	}
	if !bytes.Contains(stderr, []byte("oops")) {
		t.Errorf("stderr = %q", stderr)
	}

	result := readResultForTest(t, resultPath)
	if result.Reason != relayproto.ReasonCompleted {
		t.Errorf("reason = %q", result.Reason)
	}
	if _, err := os.Stat(pidPath); err != nil {
		t.Errorf("pid file missing: %v", err)
	}
}

func TestRunReportsNonZeroExit(t *testing.T) {
	dir := t.TempDir()
	var program string
	var args []string
	if runtime.GOOS == "windows" {
		program = "cmd"
		args = []string{"/c", "exit 3"}
	} else {
		program = "sh"
		args = []string{"-c", "exit 3"}
	}
	if _, err := exec.LookPath(program); err != nil {
		t.Skipf("%s not available", program)
	}
	resultPath := filepath.Join(dir, "result.json")
	code := Run(relayproto.Config{
		Program:    program,
		Args:       args,
		StdoutPath: filepath.Join(dir, "stdout.txt"),
		StderrPath: filepath.Join(dir, "stderr.txt"),
		ResultPath: resultPath,
		PIDPath:    filepath.Join(dir, "pid.json"),
	})
	if code != 3 {
		t.Errorf("exit code = %d, want 3", code)
	}
	result := readResultForTest(t, resultPath)
	if result.Reason != relayproto.ReasonCompleted || result.ExitCode != 3 {
		t.Errorf("result = %+v", result)
	}
}

func readResultForTest(t *testing.T, path string) relayproto.Result {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	var result relayproto.Result
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("parse result: %v", err)
	}
	return result
}

func TestHoldConsoleWritesPromptAndReadsEnter(t *testing.T) {
	dir := t.TempDir()
	inPath := filepath.Join(dir, "in.txt")
	outPath := filepath.Join(dir, "out.txt")
	// Any pending line (a single Enter) is enough to dismiss the window.
	if err := os.WriteFile(inPath, []byte("\n"), 0600); err != nil {
		t.Fatal(err)
	}
	in, err := os.Open(inPath)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.Create(outPath)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()

	r := &runner{cfg: relayproto.Config{HoldOpen: true}}
	r.holdConsole(in, out)

	prompt, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(prompt, []byte("Press Enter")) {
		t.Errorf("prompt = %q", prompt)
	}
}
