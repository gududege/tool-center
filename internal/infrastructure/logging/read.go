package logging

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ErrNotFound reports that no record matched the requested run.
var ErrNotFound = errors.New("log record not found")

// logEntry mirrors every field that can appear in a JSON line. Unused fields stay empty.
type logEntry struct {
	Time     string `json:"time"`
	Level    string `json:"level"`
	Msg      string `json:"msg"`
	Category string `json:"category"`
	Event    string `json:"event"`

	RunningID  string `json:"runningId"`
	PluginID   string `json:"pluginId"`
	PluginName string `json:"pluginName"`
	TabName    string `json:"tabName"`
	Status     string `json:"status"`
	TaskType   string `json:"taskType"`
	StartedAt  string `json:"startedAt"`
	EndedAt    string `json:"endedAt"`
	UpdatedAt  string `json:"updatedAt"`
	ExitCode   *int   `json:"exitCode"`
	DurationMs *int64 `json:"durationMs"`
	Error      string `json:"error"`
	HasOutput  *bool  `json:"hasOutput"`
	Cmd        string `json:"cmd"`

	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutData      string `json:"stdoutdata"`
	StderrData      string `json:"stderrdata"`
	StdoutEncoding  string `json:"stdoutEncoding"`
	StderrEncoding  string `json:"stderrEncoding"`
	StdoutTruncated bool   `json:"stdoutTruncated"`
	StderrTruncated bool   `json:"stderrTruncated"`

	FormData        map[string]any `json:"formData"`
	SensitiveFields []string       `json:"sensitiveFields"`
}

// StoredOutput is one run's output record, still in its stored (possibly compressed) form.
type StoredOutput struct {
	RunningID  string
	PluginID   string
	TabName    string
	Status     string
	StartedAt  string
	ExitCode   *int
	DurationMs *int64

	Stdout          string
	Stderr          string
	StdoutData      string
	StderrData      string
	StdoutEncoding  string
	StderrEncoding  string
	StdoutTruncated bool
	StderrTruncated bool
}

// Decoded returns the plain stdout/stderr text, decompressing the zstd streams.
func (o *StoredOutput) Decoded() (stdout, stderr string, err error) {
	stdout = o.Stdout
	if o.StdoutEncoding == EncodingZstdBase64 && o.StdoutData != "" {
		raw, decodeErr := DecodeStream(o.StdoutData)
		if decodeErr != nil {
			return "", "", fmt.Errorf("decode stdout: %w", decodeErr)
		}
		stdout = string(raw)
	}
	stderr = o.Stderr
	if o.StderrEncoding == EncodingZstdBase64 && o.StderrData != "" {
		raw, decodeErr := DecodeStream(o.StderrData)
		if decodeErr != nil {
			return "", "", fmt.Errorf("decode stderr: %w", decodeErr)
		}
		stderr = string(raw)
	}
	return stdout, stderr, nil
}

// StoredTask is one folded task (the latest task.log line for a runningId).
type StoredTask struct {
	RunningID  string
	PluginID   string
	PluginName string
	TabName    string
	Status     string
	TaskType   string
	StartedAt  string
	EndedAt    string
	UpdatedAt  string
	ExitCode   *int
	DurationMs *int64
	Error      string
	HasOutput  bool
	Cmd        string
	// FormData/SensitiveFields come from the initial "running" row and are carried through the
	// later status rows by FoldTasks.
	FormData        map[string]any
	SensitiveFields []string
}

// FindOutputAny returns the output record of one run without knowing its plugin. Running ids are
// unique, so this also works after a restart when the in-memory task list no longer knows the
// plugin.
func (m *Manager) FindOutputAny(runningID string) (*StoredOutput, error) {
	for _, path := range m.allOutputFiles() {
		entries, err := m.readEntries(path)
		if err != nil {
			m.report(err)
			continue
		}
		for i := len(entries) - 1; i >= 0; i-- {
			entry := entries[i]
			if entry.Category != string(CategoryOutput) || entry.RunningID != runningID {
				continue
			}
			return storedOutput(entry), nil
		}
	}
	return nil, ErrNotFound
}

func storedOutput(entry logEntry) *StoredOutput {
	return &StoredOutput{
		RunningID:       entry.RunningID,
		PluginID:        entry.PluginID,
		TabName:         entry.TabName,
		Status:          entry.Status,
		StartedAt:       entry.StartedAt,
		ExitCode:        entry.ExitCode,
		DurationMs:      entry.DurationMs,
		Stdout:          entry.Stdout,
		Stderr:          entry.Stderr,
		StdoutData:      entry.StdoutData,
		StderrData:      entry.StderrData,
		StdoutEncoding:  entry.StdoutEncoding,
		StderrEncoding:  entry.StderrEncoding,
		StdoutTruncated: entry.StdoutTruncated,
		StderrTruncated: entry.StderrTruncated,
	}
}

// allOutputFiles returns every plugin output log, current files first and rotated files newest
// first. It is used only by FindOutputAny; plugin-aware reads use logFiles.
func (m *Manager) allOutputFiles() []string {
	dir := m.Dir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		m.report(fmt.Errorf("read log directory: %w", err))
		return nil
	}
	var current, dated []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "plugin_") {
			continue
		}
		if strings.HasSuffix(name, "_output.log") {
			current = append(current, filepath.Join(dir, name))
			continue
		}
		if !strings.HasSuffix(name, ".log") {
			continue
		}
		trimmed := strings.TrimSuffix(name, ".log")
		if idx := strings.LastIndex(trimmed, "_"); idx > 0 {
			if _, err := time.ParseInLocation(dateSuffix, trimmed[idx+1:], time.Local); err == nil && strings.HasSuffix(trimmed[:idx], "_output") {
				dated = append(dated, filepath.Join(dir, name))
			}
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dated)))
	return append(current, dated...)
}

// FindOutput returns the output record of one run, scanning the current file first and then the
// rotated files newest first.
func (m *Manager) FindOutput(pluginID, runningID string) (*StoredOutput, error) {
	for _, path := range m.logFiles(outputBase(pluginID)) {
		entries, err := m.readEntries(path)
		if err != nil {
			m.report(err)
			continue
		}
		for i := len(entries) - 1; i >= 0; i-- {
			entry := entries[i]
			if entry.Category != string(CategoryOutput) || entry.RunningID != runningID {
				continue
			}
			return &StoredOutput{
				RunningID:       entry.RunningID,
				PluginID:        entry.PluginID,
				TabName:         entry.TabName,
				Status:          entry.Status,
				StartedAt:       entry.StartedAt,
				ExitCode:        entry.ExitCode,
				DurationMs:      entry.DurationMs,
				Stdout:          entry.Stdout,
				Stderr:          entry.Stderr,
				StdoutData:      entry.StdoutData,
				StderrData:      entry.StderrData,
				StdoutEncoding:  entry.StdoutEncoding,
				StderrEncoding:  entry.StderrEncoding,
				StdoutTruncated: entry.StdoutTruncated,
				StderrTruncated: entry.StderrTruncated,
			}, nil
		}
	}
	return nil, ErrNotFound
}

// FoldTasks folds task.log lines by runningId (the latest line wins), drops deleted tasks, filters
// by search (case-insensitive substring over plugin id, tab name and command), sorts newest first
// and returns one page plus the total count. page is 1-based.
func (m *Manager) FoldTasks(page, pageSize int, search string) ([]StoredTask, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 200
	}

	latest := make(map[string]logEntry)
	for _, path := range m.logFiles("task") {
		entries, err := m.readEntries(path)
		if err != nil {
			m.report(err)
			continue
		}
		for _, entry := range entries {
			if entry.Category != string(CategoryTask) || entry.RunningID == "" {
				continue
			}
			previous, ok := latest[entry.RunningID]
			if !ok {
				latest[entry.RunningID] = entry
				continue
			}
			if timeAfter(entry.Time, previous.Time) {
				// The parameter snapshot is written once, on the initial row; the terminal row must
				// not hide it.
				if entry.FormData == nil {
					entry.FormData = previous.FormData
				}
				if entry.SensitiveFields == nil {
					entry.SensitiveFields = previous.SensitiveFields
				}
				latest[entry.RunningID] = entry
			}
		}
	}

	tasks := make([]StoredTask, 0, len(latest))
	for _, entry := range latest {
		if entry.Event == EventTaskDeleted {
			continue
		}
		tasks = append(tasks, StoredTask{
			RunningID:       entry.RunningID,
			PluginID:        entry.PluginID,
			PluginName:      entry.PluginName,
			TabName:         entry.TabName,
			Status:          entry.Status,
			TaskType:        entry.TaskType,
			StartedAt:       entry.StartedAt,
			EndedAt:         entry.EndedAt,
			UpdatedAt:       entry.Time,
			ExitCode:        entry.ExitCode,
			DurationMs:      entry.DurationMs,
			Error:           entry.Error,
			HasOutput:       entry.HasOutput != nil && *entry.HasOutput,
			Cmd:             entry.Cmd,
			FormData:        entry.FormData,
			SensitiveFields: entry.SensitiveFields,
		})
	}

	if needle := strings.ToLower(strings.TrimSpace(search)); needle != "" {
		filtered := tasks[:0]
		for _, task := range tasks {
			if strings.Contains(strings.ToLower(task.PluginID), needle) ||
				strings.Contains(strings.ToLower(task.TabName), needle) ||
				strings.Contains(strings.ToLower(task.Cmd), needle) {
				filtered = append(filtered, task)
			}
		}
		tasks = filtered
	}

	sort.Slice(tasks, func(i, j int) bool {
		if tasks[i].StartedAt != tasks[j].StartedAt {
			return timeAfter(tasks[i].StartedAt, tasks[j].StartedAt)
		}
		return timeAfter(tasks[i].UpdatedAt, tasks[j].UpdatedAt)
	})

	total := len(tasks)
	start := (page - 1) * pageSize
	if start >= total {
		return []StoredTask{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return tasks[start:end], total, nil
}

// FindTask returns the folded task record for one running id.
func (m *Manager) FindTask(runningID string) (*StoredTask, error) {
	tasks, _, err := m.FoldTasks(1, 1<<30, "")
	if err != nil {
		return nil, err
	}
	for i := range tasks {
		if tasks[i].RunningID == runningID {
			return &tasks[i], nil
		}
	}
	return nil, ErrNotFound
}

func timeAfter(a, b string) bool {
	if a == b {
		return false
	}
	ta, errA := time.Parse(TimeLayout, a)
	tb, errB := time.Parse(TimeLayout, b)
	if errA == nil && errB == nil {
		return ta.After(tb)
	}
	// Fall back to lexical order when one side is missing or formatted differently.
	return a > b
}

func (m *Manager) readEntries(path string) ([]logEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open log %s: %w", path, err)
	}
	defer f.Close()

	// A line can hold a whole multi-megabyte output payload, so a default bufio.Scanner (64 KiB
	// token limit) cannot be used here.
	reader := bufio.NewReaderSize(f, 1<<20)
	entries := make([]logEntry, 0, 64)
	var firstParseErr error
	parseErrors := 0
	for {
		line, readErr := reader.ReadBytes('\n')
		if len(line) > 0 {
			line = trimLine(line)
			if len(line) > 0 {
				var entry logEntry
				if err := json.Unmarshal(line, &entry); err != nil {
					parseErrors++
					if firstParseErr == nil {
						firstParseErr = err
					}
				} else {
					entries = append(entries, entry)
				}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return entries, fmt.Errorf("read log %s: %w", path, readErr)
		}
	}
	if firstParseErr != nil {
		m.reportParseError(path, firstParseErr, parseErrors)
	}
	return entries, nil
}

func trimLine(line []byte) []byte {
	line = bytesTrimSuffix(line, '\n')
	line = bytesTrimSuffix(line, '\r')
	return line
}

func bytesTrimSuffix(line []byte, suffix byte) []byte {
	if len(line) > 0 && line[len(line)-1] == suffix {
		return line[:len(line)-1]
	}
	return line
}

// reportParseError writes a single warning per file to application.log (best effort). It never
// recurses into the log being read: application.log is not one of the streams read here.
func (m *Manager) reportParseError(path string, parseErr error, count int) {
	_ = m.LogApp(AppRecord{
		Level: LevelWarn,
		Event: EventLogParseError,
		Msg:   "skipping malformed log lines",
		Error: fmt.Sprintf("%s: %d line(s) skipped, first error: %v", strings.TrimSpace(path), count, parseErr),
	})
}
