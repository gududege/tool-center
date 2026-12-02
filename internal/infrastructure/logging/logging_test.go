package logging

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newTestManager(t *testing.T, now *time.Time) (*Manager, *bytes.Buffer) {
	t.Helper()
	stdout := &bytes.Buffer{}
	manager, err := New(Config{
		Dir:                  t.TempDir(),
		Level:                LevelInfo,
		RetentionDays:        90,
		CompressThresholdMiB: 1,
		MaxInlineMiB:         16,
		AppVersion:           "test",
		Stdout:               stdout,
		Stderr:               &bytes.Buffer{},
		Now:                  func() time.Time { return *now },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(manager.Close)
	return manager, stdout
}

func readFileLines(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%s): %v", path, err)
	}
	text := strings.TrimSpace(string(data))
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func decodeLine(t *testing.T, line string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatalf("unmarshal %q: %v", line, err)
	}
	return m
}

func TestLogAppLevelFilterAndStdoutMirror(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, stdout := newTestManager(t, &now)

	if err := manager.LogApp(AppRecord{Level: LevelDebug, Msg: "hidden"}); err != nil {
		t.Fatalf("LogApp debug: %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("debug record leaked to stdout: %q", stdout.String())
	}

	if err := manager.LogApp(AppRecord{Level: LevelInfo, Event: EventRunStart, Msg: "started", RunningID: "task-1", PluginID: "p1"}); err != nil {
		t.Fatalf("LogApp info: %v", err)
	}
	lines := readFileLines(t, filepath.Join(manager.Dir(), "application.log"))
	if len(lines) != 1 {
		t.Fatalf("application.log lines = %d, want 1", len(lines))
	}
	fields := decodeLine(t, lines[0])
	if fields["level"] != "info" || fields["msg"] != "started" || fields["category"] != "app" {
		t.Errorf("unexpected fields: %v", fields)
	}
	if fields["runningId"] != "task-1" || fields["pluginId"] != "p1" {
		t.Errorf("missing identity fields: %v", fields)
	}
	if fields["appVersion"] != "test" {
		t.Errorf("appVersion = %v", fields["appVersion"])
	}
	if !strings.Contains(stdout.String(), `"msg":"started"`) {
		t.Errorf("stdout mirror missing the line: %q", stdout.String())
	}

	manager.SetLevel(LevelError)
	if err := manager.LogApp(AppRecord{Level: LevelWarn, Msg: "warn hidden"}); err != nil {
		t.Fatalf("LogApp warn: %v", err)
	}
	if err := manager.LogApp(AppRecord{Level: LevelError, Msg: "boom"}); err != nil {
		t.Fatalf("LogApp error: %v", err)
	}
	lines = readFileLines(t, filepath.Join(manager.Dir(), "application.log"))
	if len(lines) != 2 {
		t.Fatalf("application.log lines = %d, want 2 (only error passes at level error)", len(lines))
	}
}

func TestRotationOnDateChange(t *testing.T) {
	now := time.Date(2026, 12, 1, 23, 59, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	if err := manager.LogApp(AppRecord{Level: LevelInfo, Msg: "day one"}); err != nil {
		t.Fatalf("LogApp: %v", err)
	}
	now = time.Date(2026, 12, 2, 0, 1, 0, 0, time.Local)
	if err := manager.LogApp(AppRecord{Level: LevelInfo, Msg: "day two"}); err != nil {
		t.Fatalf("LogApp: %v", err)
	}

	dated := filepath.Join(manager.Dir(), "application_20261201.log")
	if lines := readFileLines(t, dated); len(lines) != 1 || decodeLine(t, lines[0])["msg"] != "day one" {
		t.Fatalf("rotated file content = %v", lines)
	}
	current := readFileLines(t, filepath.Join(manager.Dir(), "application.log"))
	if len(current) != 1 || decodeLine(t, current[0])["msg"] != "day two" {
		t.Fatalf("current file content = %v", current)
	}
}

func TestRotationOfStaleCurrentFileOnFirstWrite(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 2, 9, 0, 0, 0, time.Local)
	current := filepath.Join(dir, "application.log")
	if err := os.WriteFile(current, []byte("{\"msg\":\"old\"}\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	stale := time.Date(2026, 12, 1, 18, 0, 0, 0, time.Local)
	if err := os.Chtimes(current, stale, stale); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}

	manager, err := New(Config{
		Dir:    dir,
		Level:  LevelInfo,
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
		Now:    func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer manager.Close()

	if err := manager.LogApp(AppRecord{Msg: "new"}); err != nil {
		t.Fatalf("LogApp: %v", err)
	}

	if _, err := os.Stat(filepath.Join(dir, "application_20261201.log")); err != nil {
		t.Fatalf("stale current file was not rotated: %v", err)
	}
	lines := readFileLines(t, current)
	if len(lines) != 1 || decodeLine(t, lines[0])["msg"] != "new" {
		t.Fatalf("current file = %v", lines)
	}
}

func TestRunCleanup(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	old := now.AddDate(0, 0, -91).Format(dateSuffix)
	edge := now.AddDate(0, 0, -90).Format(dateSuffix)
	files := map[string]bool{
		"application_" + old + ".log":      false, // deleted
		"application_" + edge + ".log":     true,  // exactly N days: kept
		"plugin_p1_output_" + old + ".log": false, // deleted
		"application.log":                  true,  // current file: never deleted
		"task.log":                         true,  // current file: never deleted
		"notes.txt":                        true,  // unrelated: ignored
	}
	for name := range files {
		if err := os.WriteFile(filepath.Join(manager.Dir(), name), []byte("{}\n"), 0644); err != nil {
			t.Fatalf("WriteFile(%s): %v", name, err)
		}
	}

	orphan := filepath.Join(manager.Dir(), "plugin_p1_task-20260101-000000000-001_stdout.txt")
	if err := os.WriteFile(orphan, []byte("orphan\n"), 0644); err != nil {
		t.Fatalf("WriteFile orphan: %v", err)
	}
	oldTime := now.Add(-49 * time.Hour)
	if err := os.Chtimes(orphan, oldTime, oldTime); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}
	recent := filepath.Join(manager.Dir(), "plugin_p1_task-20261201-000000000-002_stderr.txt")
	if err := os.WriteFile(recent, []byte("recent\n"), 0644); err != nil {
		t.Fatalf("WriteFile recent: %v", err)
	}

	// An active raw file must survive even when its mtime is old.
	active := manager.RawPath("p2", "task-20261201-000000000-003", "stdout")
	writer, err := manager.BeginRaw("p2", "task-20261201-000000000-003", "stdout")
	if err != nil {
		t.Fatalf("BeginRaw: %v", err)
	}
	if err := os.Chtimes(active, oldTime, oldTime); err != nil {
		t.Fatalf("Chtimes active: %v", err)
	}
	defer writer.Close()

	manager.RunCleanup()

	for name, want := range files {
		_, err := os.Stat(filepath.Join(manager.Dir(), name))
		if want && err != nil {
			t.Errorf("%s should be kept: %v", name, err)
		}
		if !want && err == nil {
			t.Errorf("%s should be deleted", name)
		}
	}
	if _, err := os.Stat(orphan); !os.IsNotExist(err) {
		t.Errorf("old orphan raw file should be deleted: %v", err)
	}
	if _, err := os.Stat(recent); err != nil {
		t.Errorf("recent raw file should be kept: %v", err)
	}
	if _, err := os.Stat(active); err != nil {
		t.Errorf("active raw file should be kept: %v", err)
	}
}

func TestEncodeStreamSmallIsPlain(t *testing.T) {
	raw := []byte("hello\nworld\n")
	got, err := EncodeStream(raw, 1024, 16*1024*1024)
	if err != nil {
		t.Fatalf("EncodeStream: %v", err)
	}
	if got.Plain != string(raw) || got.Data != "" || got.Encoding != "" || got.Truncated {
		t.Fatalf("unexpected encoding: %+v", got)
	}
}

func TestEncodeStreamLargeIsZstdAndDecodes(t *testing.T) {
	raw := bytes.Repeat([]byte("2026-12-01 10:00:00 INFO repeating output line\n"), 2000)
	got, err := EncodeStream(raw, 1024, 16*1024*1024)
	if err != nil {
		t.Fatalf("EncodeStream: %v", err)
	}
	if got.Encoding != EncodingZstdBase64 || got.Data == "" || got.Plain != "" {
		t.Fatalf("unexpected encoding: %+v", got)
	}
	if got.Truncated {
		t.Fatalf("large but compressible stream must not be truncated")
	}
	decoded, err := DecodeStream(got.Data)
	if err != nil {
		t.Fatalf("DecodeStream: %v", err)
	}
	if !bytes.Equal(decoded, raw) {
		t.Fatalf("decoded stream does not match the input")
	}
}

func TestEncodeStreamTruncatesToTail(t *testing.T) {
	var raw []byte
	for i := 0; i < 5000; i++ {
		raw = append(raw, []byte(fmt.Sprintf("line %04d %s\n", i, strings.Repeat("x", 40)))...)
	}
	got, err := EncodeStream(raw, 1024, 512)
	if err != nil {
		t.Fatalf("EncodeStream: %v", err)
	}
	if !got.Truncated || got.Encoding != EncodingZstdBase64 || got.Data == "" {
		t.Fatalf("unexpected encoding: %+v", got)
	}
	decoded, err := DecodeStream(got.Data)
	if err != nil {
		t.Fatalf("DecodeStream: %v", err)
	}
	if len(decoded) >= len(raw) {
		t.Fatalf("truncated payload (%d bytes) should be smaller than the input (%d bytes)", len(decoded), len(raw))
	}
	if !bytes.HasSuffix(raw, decoded) {
		t.Fatal("truncated payload must be the tail of the original stream")
	}
}

func TestFinishOutputAndFindOutput(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	runningID := "task-20261201-100000000-001"
	outWriter, err := manager.BeginRaw("p1", runningID, "stdout")
	if err != nil {
		t.Fatalf("BeginRaw stdout: %v", err)
	}
	errWriter, err := manager.BeginRaw("p1", runningID, "stderr")
	if err != nil {
		t.Fatalf("BeginRaw stderr: %v", err)
	}
	if _, err := outWriter.Write([]byte("out line 1\nout line 2\n")); err != nil {
		t.Fatalf("write stdout: %v", err)
	}
	if _, err := errWriter.Write([]byte("err line\n")); err != nil {
		t.Fatalf("write stderr: %v", err)
	}
	if err := outWriter.Close(); err != nil {
		t.Fatalf("close stdout: %v", err)
	}
	if err := errWriter.Close(); err != nil {
		t.Fatalf("close stderr: %v", err)
	}

	exit := 0
	if err := manager.FinishOutput(OutputRecord{
		RunningID: runningID,
		PluginID:  "p1",
		Status:    "completed",
		ExitCode:  &exit,
	}); err != nil {
		t.Fatalf("FinishOutput: %v", err)
	}

	// Raw files are removed after the single output line is written.
	for _, stream := range []string{"stdout", "stderr"} {
		if _, err := os.Stat(manager.RawPath("p1", runningID, stream)); !os.IsNotExist(err) {
			t.Errorf("raw %s file should be deleted, err = %v", stream, err)
		}
	}

	stored, err := manager.FindOutput("p1", runningID)
	if err != nil {
		t.Fatalf("FindOutput: %v", err)
	}
	stdout, stderr, err := stored.Decoded()
	if err != nil {
		t.Fatalf("Decoded: %v", err)
	}
	if stdout != "out line 1\nout line 2\n" || stderr != "err line\n" {
		t.Fatalf("decoded output = %q / %q", stdout, stderr)
	}
	if stored.Status != "completed" {
		t.Errorf("status = %q", stored.Status)
	}

	if _, err := manager.FindOutput("p1", "task-unknown"); err != ErrNotFound {
		t.Errorf("FindOutput(unknown) error = %v, want ErrNotFound", err)
	}
}

func TestFoldTasksCarriesFormData(t *testing.T) {
	now := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	if err := manager.LogTask(TaskRecord{
		RunningID: "task-p1", PluginID: "p1", Status: "running",
		StartedAt:       now.Format(TimeLayout),
		FormData:        map[string]any{"host": "example.com"},
		SensitiveFields: []string{"password"},
	}); err != nil {
		t.Fatalf("LogTask running: %v", err)
	}
	now = now.Add(time.Second)
	if err := manager.LogTask(TaskRecord{
		RunningID: "task-p1", PluginID: "p1", Status: "completed",
		StartedAt: now.Format(TimeLayout), EndedAt: now.Format(TimeLayout),
	}); err != nil {
		t.Fatalf("LogTask completed: %v", err)
	}

	stored, err := manager.FindTask("task-p1")
	if err != nil {
		t.Fatalf("FindTask: %v", err)
	}
	if stored.FormData["host"] != "example.com" {
		t.Errorf("FormData = %v, want the snapshot from the running row", stored.FormData)
	}
	if len(stored.SensitiveFields) != 1 || stored.SensitiveFields[0] != "password" {
		t.Errorf("SensitiveFields = %v", stored.SensitiveFields)
	}
}

func TestFoldTasksSearch(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	if err := manager.LogTask(TaskRecord{
		RunningID: "task-a", PluginID: "alpha", TabName: "deploy", Cmd: "echo hi",
		Status: "completed", StartedAt: now.Format(TimeLayout),
	}); err != nil {
		t.Fatalf("LogTask a: %v", err)
	}
	now = now.Add(time.Second)
	if err := manager.LogTask(TaskRecord{
		RunningID: "task-b", PluginID: "beta", TabName: "ping", Cmd: "echo bye",
		Status: "completed", StartedAt: now.Format(TimeLayout),
	}); err != nil {
		t.Fatalf("LogTask b: %v", err)
	}

	cases := []struct {
		search string
		want   string
	}{
		{"alpha", "task-a"},
		{"DEPLOY", "task-a"},
		{"bye", "task-b"},
		{"missing", ""},
	}
	for _, tc := range cases {
		tasks, total, err := manager.FoldTasks(1, 10, tc.search)
		if err != nil {
			t.Fatalf("FoldTasks(%q): %v", tc.search, err)
		}
		if tc.want == "" {
			if total != 0 || len(tasks) != 0 {
				t.Errorf("FoldTasks(%q) = %d tasks, want none", tc.search, total)
			}
			continue
		}
		if total != 1 || len(tasks) != 1 || tasks[0].RunningID != tc.want {
			t.Errorf("FoldTasks(%q) = %+v, want %s", tc.search, tasks, tc.want)
		}
	}
}

func TestFoldTasks(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	startA := now.Format(TimeLayout)
	if err := manager.LogTask(TaskRecord{RunningID: "task-a", PluginID: "p1", Status: "running", StartedAt: startA}); err != nil {
		t.Fatalf("LogTask A running: %v", err)
	}
	now = now.Add(time.Second)
	startB := now.Format(TimeLayout)
	if err := manager.LogTask(TaskRecord{RunningID: "task-b", PluginID: "p1", Status: "running", StartedAt: startB}); err != nil {
		t.Fatalf("LogTask B running: %v", err)
	}
	now = now.Add(time.Second)
	hasOutput := true
	exit := 0
	if err := manager.LogTask(TaskRecord{RunningID: "task-a", PluginID: "p1", Status: "completed", StartedAt: startA, EndedAt: now.Format(TimeLayout), ExitCode: &exit, HasOutput: &hasOutput}); err != nil {
		t.Fatalf("LogTask A completed: %v", err)
	}
	now = now.Add(time.Second)
	if err := manager.LogTask(TaskRecord{RunningID: "task-c", PluginID: "p1", Status: "running", StartedAt: now.Format(TimeLayout)}); err != nil {
		t.Fatalf("LogTask C running: %v", err)
	}
	now = now.Add(time.Second)
	if err := manager.LogTask(TaskRecord{RunningID: "task-c", PluginID: "p1", Event: EventTaskDeleted}); err != nil {
		t.Fatalf("LogTask C deleted: %v", err)
	}

	page1, total, err := manager.FoldTasks(1, 1, "")
	if err != nil {
		t.Fatalf("FoldTasks: %v", err)
	}
	if total != 2 {
		t.Fatalf("total = %d, want 2 (deleted task must be dropped)", total)
	}
	if len(page1) != 1 || page1[0].RunningID != "task-b" {
		t.Fatalf("page 1 = %+v, want task-b first (newest startedAt)", page1)
	}

	page2, _, err := manager.FoldTasks(2, 1, "")
	if err != nil {
		t.Fatalf("FoldTasks page 2: %v", err)
	}
	if len(page2) != 1 || page2[0].RunningID != "task-a" {
		t.Fatalf("page 2 = %+v, want task-a", page2)
	}
	if page2[0].Status != "completed" || !page2[0].HasOutput {
		t.Fatalf("folded task-a = %+v, want the latest completed line", page2[0])
	}
}

func TestSetDirSwitchesLogFiles(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)

	if err := manager.LogApp(AppRecord{Msg: "before"}); err != nil {
		t.Fatalf("LogApp: %v", err)
	}
	firstDir := manager.Dir()

	secondDir := t.TempDir()
	if err := manager.SetDir(secondDir); err != nil {
		t.Fatalf("SetDir: %v", err)
	}
	if manager.Dir() != secondDir {
		t.Fatalf("Dir() = %q, want %q", manager.Dir(), secondDir)
	}
	if err := manager.LogApp(AppRecord{Msg: "after"}); err != nil {
		t.Fatalf("LogApp after SetDir: %v", err)
	}

	first := readFileLines(t, filepath.Join(firstDir, "application.log"))
	if len(first) != 1 || decodeLine(t, first[0])["msg"] != "before" {
		t.Fatalf("first directory content = %v", first)
	}
	second := readFileLines(t, filepath.Join(secondDir, "application.log"))
	if len(second) != 1 || decodeLine(t, second[0])["msg"] != "after" {
		t.Fatalf("second directory content = %v", second)
	}
}

func TestCloseFilesAllowsTheDirectoryToBeRemoved(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)
	if err := manager.LogApp(AppRecord{Msg: "line"}); err != nil {
		t.Fatalf("LogApp: %v", err)
	}

	dir := manager.Dir()
	manager.CloseFiles()

	// Windows refuses to delete files that are still open; CloseFiles must release them.
	if err := os.RemoveAll(dir); err != nil {
		t.Fatalf("RemoveAll after CloseFiles: %v", err)
	}

	// The next write reopens the directory (creating it again).
	if err := manager.LogApp(AppRecord{Msg: "reopened"}); err != nil {
		t.Fatalf("LogApp after CloseFiles: %v", err)
	}
	lines := readFileLines(t, filepath.Join(dir, "application.log"))
	if len(lines) != 1 || decodeLine(t, lines[0])["msg"] != "reopened" {
		t.Fatalf("reopened content = %v", lines)
	}
}

func TestSetDirRejectsEmpty(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, _ := newTestManager(t, &now)
	if err := manager.SetDir(""); err == nil {
		t.Fatal("expected an error for an empty directory")
	}
}

func TestSlogHandlerWritesApplicationJSON(t *testing.T) {
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	manager, stdout := newTestManager(t, &now)
	logger := slog.New(NewSlogHandler(manager))

	logger.Debug("hidden")
	logger.Info("plugin loaded", "pluginId", "p1", "count", 3)

	lines := readFileLines(t, filepath.Join(manager.Dir(), "application.log"))
	if len(lines) != 1 {
		t.Fatalf("lines = %d, want 1", len(lines))
	}
	fields := decodeLine(t, lines[0])
	if fields["msg"] != "plugin loaded" || fields["pluginId"] != "p1" || fields["count"] != float64(3) {
		t.Errorf("fields = %v", fields)
	}
	if !strings.Contains(stdout.String(), "plugin loaded") {
		t.Errorf("stdout mirror missing the slog line")
	}
}
