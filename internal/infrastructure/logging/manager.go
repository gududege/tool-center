// Package logging owns the three JSON-lines logs under <data>/log: application, task and
// per-plugin output. Every file is rotated by day (the file without a date suffix is the current
// one) and old files are deleted by the retention sweep.
//
// The package never calls slog itself: a failing log write reports to stderr (throttled) and
// returns, so a broken log directory cannot recurse through the logger.
package logging

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// cleanupInterval is how often the retention sweep runs while the app is open.
	cleanupInterval = 10 * time.Minute
	// orphanRawAge is how old an unregistered raw stdout/stderr file must be before it is deleted.
	orphanRawAge = 48 * time.Hour
	// errorThrottle keeps a log-write failure from flooding stderr.
	errorThrottle = time.Second
	// dateSuffix is the filename date format used by rotated files.
	dateSuffix = "20060102"
)

// Config is the startup configuration of the log manager.
type Config struct {
	// Dir is <data>/log. It is created when missing.
	Dir string
	// Level filters application.log only.
	Level Level
	// RetentionDays is how long date-suffixed files are kept.
	RetentionDays int
	// CompressThresholdMiB is the per-stream size above which base64(zstd) is used.
	CompressThresholdMiB int
	// MaxInlineMiB caps the compressed base64 size stored inline.
	MaxInlineMiB int
	// AppVersion is written to every record.
	AppVersion string
	// Stdout receives a copy of every application.log line. Nil means os.Stdout.
	Stdout io.Writer
	// Stderr receives write-failure notices. Nil means os.Stderr.
	Stderr io.Writer
	// Now is injectable for tests; nil means time.Now.
	Now func() time.Time
}

// Manager writes and reads the four log streams.
type Manager struct {
	dir        string
	appVersion string
	pid        int
	stdout     io.Writer
	stderr     io.Writer
	now        func() time.Time

	level        atomic.Int32
	retention    atomic.Int64
	thresholdMiB atomic.Int64
	maxInlineMiB atomic.Int64

	mu        sync.Mutex
	files     map[string]*rotatingFile
	rawActive map[string]struct{}

	errMu   sync.Mutex
	lastErr time.Time

	stopOnce sync.Once
	stop     chan struct{}
}

type rotatingFile struct {
	path string
	date string
	f    *os.File
}

// New creates a manager and the log directory.
func New(cfg Config) (*Manager, error) {
	if strings.TrimSpace(cfg.Dir) == "" {
		return nil, fmt.Errorf("log directory is empty")
	}
	if err := os.MkdirAll(cfg.Dir, 0755); err != nil {
		return nil, fmt.Errorf("create log directory %s: %w", cfg.Dir, err)
	}
	if cfg.Stdout == nil {
		cfg.Stdout = os.Stdout
	}
	if cfg.Stderr == nil {
		cfg.Stderr = os.Stderr
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	level := cfg.Level
	if level == "" {
		level = LevelInfo
	}
	if cfg.RetentionDays <= 0 {
		cfg.RetentionDays = 90
	}
	if cfg.CompressThresholdMiB <= 0 {
		cfg.CompressThresholdMiB = 1
	}
	if cfg.MaxInlineMiB <= 0 {
		cfg.MaxInlineMiB = 16
	}

	m := &Manager{
		dir:        cfg.Dir,
		appVersion: cfg.AppVersion,
		pid:        os.Getpid(),
		stdout:     cfg.Stdout,
		stderr:     cfg.Stderr,
		now:        cfg.Now,
		files:      make(map[string]*rotatingFile),
		rawActive:  make(map[string]struct{}),
		stop:       make(chan struct{}),
	}
	m.level.Store(int32(level.rank()))
	m.retention.Store(int64(cfg.RetentionDays))
	m.thresholdMiB.Store(int64(cfg.CompressThresholdMiB))
	m.maxInlineMiB.Store(int64(cfg.MaxInlineMiB))
	return m, nil
}

// Dir returns the log directory.
func (m *Manager) Dir() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dir
}

// CloseFiles closes every open log file without changing the directory. The next write reopens
// them lazily. Used before moving the data directory: Windows cannot delete or rename files that
// are still open.
func (m *Manager) CloseFiles() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, rf := range m.files {
		_ = rf.f.Close()
		delete(m.files, key)
	}
}

// SetDir switches the log directory (DataDirectory changed). Open files are closed and new ones
// are opened lazily in the new directory. Callers must ensure no task is running, so no raw file
// is being written; stale registrations are dropped.
func (m *Manager) SetDir(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("log directory is empty")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create log directory %s: %w", dir, err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, rf := range m.files {
		_ = rf.f.Close()
		delete(m.files, key)
	}
	m.rawActive = make(map[string]struct{})
	m.dir = dir
	return nil
}

// SetLogPolicy applies live settings. Levels and retention take effect immediately; the output
// compression limits apply to the next finished run.
func (m *Manager) SetLogPolicy(level Level, retentionDays, thresholdMiB, maxInlineMiB int) {
	if level == "" {
		level = LevelInfo
	}
	if retentionDays <= 0 {
		retentionDays = 90
	}
	if thresholdMiB <= 0 {
		thresholdMiB = 1
	}
	if maxInlineMiB <= 0 {
		maxInlineMiB = 16
	}
	m.level.Store(int32(level.rank()))
	m.retention.Store(int64(retentionDays))
	m.thresholdMiB.Store(int64(thresholdMiB))
	m.maxInlineMiB.Store(int64(maxInlineMiB))
}

// SetLevel changes only the application.log filter (a settings save applies without a restart).
func (m *Manager) SetLevel(level Level) { m.level.Store(int32(level.rank())) }

// Close flushes and closes every open file and stops the cleanup loop.
func (m *Manager) Close() {
	m.stopOnce.Do(func() { close(m.stop) })
	m.mu.Lock()
	defer m.mu.Unlock()
	for key, rf := range m.files {
		_ = rf.f.Close()
		delete(m.files, key)
	}
}

// Start runs the retention sweep once and then every 10 minutes until Close.
func (m *Manager) Start() {
	m.RunCleanup()
	go func() {
		ticker := time.NewTicker(cleanupInterval)
		defer ticker.Stop()
		for {
			select {
			case <-m.stop:
				return
			case <-ticker.C:
				m.RunCleanup()
			}
		}
	}()
}

// --- writing ---

func (m *Manager) levelAllows(level Level) bool {
	return int32(level.rank()) >= m.level.Load()
}

func (m *Manager) base(category Category, level Level, msg string) map[string]any {
	fields := map[string]any{
		"time":     m.now().In(time.Local).Format(TimeLayout),
		"level":    string(level),
		"msg":      msg,
		"category": string(category),
		"pid":      m.pid,
	}
	if m.appVersion != "" {
		fields["appVersion"] = m.appVersion
	}
	return fields
}

func putString(fields map[string]any, key, value string) {
	if value != "" {
		fields[key] = value
	}
}

func putIntPtr(fields map[string]any, key string, value *int) {
	if value != nil {
		fields[key] = *value
	}
}

func putInt64Ptr(fields map[string]any, key string, value *int64) {
	if value != nil {
		fields[key] = *value
	}
}

func putBoolPtr(fields map[string]any, key string, value *bool) {
	if value != nil {
		fields[key] = *value
	}
}

// LogApp appends one application.log line and mirrors it to stdout.
func (m *Manager) LogApp(rec AppRecord) error {
	level := rec.Level
	if level == "" {
		level = LevelInfo
	}
	if !m.levelAllows(level) {
		return nil
	}
	fields := m.base(CategoryApp, level, rec.Msg)
	putString(fields, "event", rec.Event)
	putString(fields, "runningId", rec.RunningID)
	putString(fields, "pluginId", rec.PluginID)
	putString(fields, "pluginName", rec.PluginName)
	putString(fields, "tabName", rec.TabName)
	putString(fields, "target", rec.Target)
	putIntPtr(fields, "argCount", rec.ArgCount)
	putString(fields, "startedAt", rec.StartedAt)
	putIntPtr(fields, "exitCode", rec.ExitCode)
	putInt64Ptr(fields, "durationMs", rec.DurationMs)
	if len(rec.Changed) > 0 {
		fields["changed"] = rec.Changed
	}
	putString(fields, "registryName", rec.RegistryName)
	putString(fields, "dataDir", rec.DataDir)
	putString(fields, "error", rec.Error)
	putString(fields, "cmd", rec.Cmd)

	return m.writeLine(CategoryApp, "application", level, fields, true)
}

// LogTask appends one task.log line.
func (m *Manager) LogTask(rec TaskRecord) error {
	level := rec.Level
	if level == "" {
		level = LevelInfo
	}
	fields := m.base(CategoryTask, level, rec.Msg)
	putString(fields, "event", rec.Event)
	putString(fields, "runningId", rec.RunningID)
	putString(fields, "pluginId", rec.PluginID)
	putString(fields, "pluginName", rec.PluginName)
	putString(fields, "tabName", rec.TabName)
	putString(fields, "status", rec.Status)
	putString(fields, "taskType", rec.TaskType)
	putString(fields, "startedAt", rec.StartedAt)
	putString(fields, "endedAt", rec.EndedAt)
	putIntPtr(fields, "exitCode", rec.ExitCode)
	putInt64Ptr(fields, "durationMs", rec.DurationMs)
	putString(fields, "error", rec.Error)
	putBoolPtr(fields, "hasOutput", rec.HasOutput)
	putString(fields, "cmd", rec.Cmd)
	if rec.FormData != nil {
		fields["formData"] = rec.FormData
	}
	if len(rec.SensitiveFields) > 0 {
		fields["sensitiveFields"] = rec.SensitiveFields
	}

	return m.writeLine(CategoryTask, "task", level, fields, false)
}

// LogOutput appends one output.log line (one per finished run).
func (m *Manager) LogOutput(rec OutputRecord) error {
	level := rec.Level
	if level == "" {
		level = LevelInfo
	}
	fields := m.base(CategoryOutput, level, rec.Msg)
	putString(fields, "event", rec.Event)
	putString(fields, "runningId", rec.RunningID)
	putString(fields, "pluginId", rec.PluginID)
	putString(fields, "tabName", rec.TabName)
	putString(fields, "status", rec.Status)
	putString(fields, "startedAt", rec.StartedAt)
	putIntPtr(fields, "exitCode", rec.ExitCode)
	putInt64Ptr(fields, "durationMs", rec.DurationMs)
	putString(fields, "stdout", rec.Stdout)
	putString(fields, "stderr", rec.Stderr)
	putString(fields, "stdoutdata", rec.StdoutData)
	putString(fields, "stderrdata", rec.StderrData)
	putString(fields, "stdoutEncoding", rec.StdoutEncoding)
	putString(fields, "stderrEncoding", rec.StderrEncoding)
	if rec.StdoutTruncated {
		fields["stdoutTruncated"] = true
	}
	if rec.StderrTruncated {
		fields["stderrTruncated"] = true
	}
	return m.writeLine(CategoryOutput, outputBase(rec.PluginID), level, fields, false)
}

// LogAppFields writes an application record with arbitrary extra fields. It is used by the slog
// handler so existing slog calls keep their key/value attributes.
func (m *Manager) LogAppFields(level Level, msg string, extra map[string]any) error {
	if !m.levelAllows(level) {
		return nil
	}
	fields := m.base(CategoryApp, level, msg)
	for key, value := range extra {
		switch key {
		case "time", "level", "msg", "category", "pid":
			continue
		}
		fields[key] = value
	}
	return m.writeLine(CategoryApp, "application", level, fields, true)
}

func (m *Manager) writeLine(category Category, base string, level Level, fields map[string]any, mirror bool) error {
	data, err := json.Marshal(fields)
	if err != nil {
		m.report(fmt.Errorf("marshal %s log: %w", category, err))
		return err
	}
	data = append(data, '\n')

	m.mu.Lock()
	defer m.mu.Unlock()
	if mirror && m.stdout != nil {
		if _, werr := m.stdout.Write(data); werr != nil {
			m.reportLocked(fmt.Errorf("mirror application log to stdout: %w", werr))
		}
	}
	if err := m.appendLocked(base, data); err != nil {
		m.reportLocked(err)
		return err
	}
	return nil
}

func (m *Manager) appendLocked(base string, data []byte) error {
	rf, err := m.fileForLocked(base)
	if err != nil {
		return err
	}
	if _, err := rf.f.Write(data); err != nil {
		// Drop the handle: the next write reopens (and rotates if needed).
		_ = rf.f.Close()
		delete(m.files, base)
		return fmt.Errorf("write %s log: %w", base, err)
	}
	return nil
}

// fileForLocked returns the current file for base, rotating it when the local date changed.
func (m *Manager) fileForLocked(base string) (*rotatingFile, error) {
	today := m.now().In(time.Local).Format(dateSuffix)
	if rf, ok := m.files[base]; ok {
		if rf.date == today {
			return rf, nil
		}
		// The date rolled over while the app was running: close and rename the old current file.
		_ = rf.f.Close()
		delete(m.files, base)
		if err := m.rotateCurrent(base, rf.date); err != nil {
			return nil, err
		}
	}

	// First open in this process: a stale current file (the app was last used on another day) is
	// rotated as well, using its modification date.
	current := m.currentPath(base)
	if info, err := os.Stat(current); err == nil && !info.IsDir() {
		fileDate := info.ModTime().In(time.Local).Format(dateSuffix)
		if fileDate != today {
			if err := m.rotateFile(current, base, fileDate); err != nil {
				return nil, err
			}
		}
	}

	f, err := os.OpenFile(current, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		// The directory may have been removed (a data migration or a user deleting it); recreate it.
		if mkErr := os.MkdirAll(m.dir, 0755); mkErr == nil {
			f, err = os.OpenFile(current, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", current, err)
	}
	rf := &rotatingFile{path: current, date: today, f: f}
	m.files[base] = rf
	return rf, nil
}

func (m *Manager) rotateCurrent(base, date string) error {
	current := m.currentPath(base)
	if _, err := os.Stat(current); os.IsNotExist(err) {
		return nil
	}
	return m.rotateFile(current, base, date)
}

func (m *Manager) rotateFile(current, base, date string) error {
	target := filepath.Join(m.dir, base+"_"+date+".log")
	// Windows refuses to rename onto an existing file; a target from a clock rollback is stale.
	if _, err := os.Stat(target); err == nil {
		if err := os.Remove(target); err != nil {
			return fmt.Errorf("remove stale rotated log %s: %w", target, err)
		}
	}
	if err := os.Rename(current, target); err != nil {
		return fmt.Errorf("rotate %s to %s: %w", current, target, err)
	}
	return nil
}

func (m *Manager) currentPath(base string) string {
	return filepath.Join(m.dir, base+".log")
}

func (m *Manager) reportLocked(err error) {
	m.errMu.Lock()
	defer m.errMu.Unlock()
	now := m.now()
	if !m.lastErr.IsZero() && now.Sub(m.lastErr) < errorThrottle {
		return
	}
	m.lastErr = now
	fmt.Fprintf(m.stderr, "tool-center log: %v\n", err)
}

func (m *Manager) report(err error) { m.reportLocked(err) }

// --- raw stdout/stderr files ---

// RawPath is the temporary raw file for one stream of one run.
func (m *Manager) RawPath(pluginID, runningID, stream string) string {
	return filepath.Join(m.Dir(), fmt.Sprintf("plugin_%s_%s_%s.txt", safeComponent(pluginID), safeComponent(runningID), stream))
}

// BeginRaw opens the raw file for streaming output and marks it as active, so the orphan sweep
// never deletes a file that is still being written.
func (m *Manager) BeginRaw(pluginID, runningID, stream string) (io.WriteCloser, error) {
	if stream != "stdout" && stream != "stderr" {
		return nil, fmt.Errorf("unsupported output stream %q", stream)
	}
	path := m.RawPath(pluginID, runningID, stream)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, fmt.Errorf("open raw %s: %w", stream, err)
	}
	m.mu.Lock()
	m.rawActive[path] = struct{}{}
	m.mu.Unlock()
	return &rawWriter{file: f, manager: m, path: path}, nil
}

type rawWriter struct {
	file    *os.File
	manager *Manager
	path    string
	once    sync.Once
}

func (w *rawWriter) Write(p []byte) (int, error) { return w.file.Write(p) }

func (w *rawWriter) Close() error {
	var err error
	w.once.Do(func() {
		err = w.file.Close()
		w.manager.mu.Lock()
		delete(w.manager.rawActive, w.path)
		w.manager.mu.Unlock()
	})
	return err
}

// maxRawReadBytes caps how much of one raw stream is loaded for the final output.log record.
// A long-running interactive job can produce gigabytes; only the tail is kept (matching the
// inline truncation policy) so the application does not have to hold the whole file in memory.
const maxRawReadBytes int64 = 64 << 20

// FinishOutput reads the two raw files, encodes them according to the current thresholds, writes
// the single output.log line and deletes the raw files. The raw writers must be closed first.
func (m *Manager) FinishOutput(rec OutputRecord) error {
	stdout, stdoutCut, err := readRawStream(m.RawPath(rec.PluginID, rec.RunningID, "stdout"), maxRawReadBytes)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read raw stdout: %w", err)
	}
	stderr, stderrCut, err := readRawStream(m.RawPath(rec.PluginID, rec.RunningID, "stderr"), maxRawReadBytes)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read raw stderr: %w", err)
	}

	threshold := int(m.thresholdMiB.Load()) * 1024 * 1024
	maxInline := int(m.maxInlineMiB.Load()) * 1024 * 1024
	encodedOut, err := EncodeStream(stdout, threshold, maxInline)
	if err != nil {
		return fmt.Errorf("encode stdout: %w", err)
	}
	encodedErr, err := EncodeStream(stderr, threshold, maxInline)
	if err != nil {
		return fmt.Errorf("encode stderr: %w", err)
	}

	rec.Stdout = encodedOut.Plain
	rec.StdoutData = encodedOut.Data
	rec.StdoutEncoding = encodedOut.Encoding
	rec.StdoutTruncated = encodedOut.Truncated || stdoutCut
	rec.Stderr = encodedErr.Plain
	rec.StderrData = encodedErr.Data
	rec.StderrEncoding = encodedErr.Encoding
	rec.StderrTruncated = encodedErr.Truncated || stderrCut

	if err := m.LogOutput(rec); err != nil {
		return err
	}
	m.DeleteRaw(rec.PluginID, rec.RunningID)
	return nil
}

// readRawStream reads at most limit bytes from the end of path. The bool reports that the head was
// dropped because the file was larger than the limit.
func readRawStream(path string, limit int64) ([]byte, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, false, err
	}
	size := info.Size()
	if limit <= 0 || size <= limit {
		data, readErr := io.ReadAll(file)
		return data, false, readErr
	}
	if _, err := file.Seek(size-limit, io.SeekStart); err != nil {
		return nil, false, err
	}
	data, readErr := io.ReadAll(file)
	return data, true, readErr
}

// DeleteRaw removes both raw files of one run.
func (m *Manager) DeleteRaw(pluginID, runningID string) {
	for _, stream := range []string{"stdout", "stderr"} {
		path := m.RawPath(pluginID, runningID, stream)
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			m.report(fmt.Errorf("remove raw %s: %w", path, err))
		}
		m.mu.Lock()
		delete(m.rawActive, path)
		m.mu.Unlock()
	}
}

// safeComponent keeps a plugin id or running id safe as a filename component.
func safeComponent(value string) string {
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	out := b.String()
	if out == "" || strings.Trim(out, ".") == "" {
		out = "plugin_" + out
	}
	return out
}

func outputBase(pluginID string) string {
	return "plugin_" + safeComponent(pluginID) + "_output"
}

// --- cleanup ---

var datedLogPattern = regexp.MustCompile(`^(application|task|plugin_.+_output)_(\d{8})\.log$`)

// RunCleanup deletes date-suffixed logs older than the retention window and unregistered raw
// stdout/stderr files older than 48 hours. Files without a date suffix (the current files) are
// never deleted.
func (m *Manager) RunCleanup() {
	dir := m.Dir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		m.report(fmt.Errorf("read log directory: %w", err))
		return
	}

	today := m.now().In(time.Local)
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
	cutoff := todayStart.AddDate(0, 0, -int(m.retention.Load()))
	rawCutoff := today.Add(-orphanRawAge)
	active := m.activeRawSet()

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		path := filepath.Join(dir, name)

		if match := datedLogPattern.FindStringSubmatch(name); match != nil {
			date, err := time.ParseInLocation(dateSuffix, match[2], time.Local)
			if err != nil {
				continue
			}
			if date.Before(cutoff) {
				if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
					m.report(fmt.Errorf("remove expired log %s: %w", path, err))
				}
			}
			continue
		}

		if !isRawFileName(name) {
			continue
		}
		if _, ok := active[path]; ok {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(rawCutoff) {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				m.report(fmt.Errorf("remove orphan raw output %s: %w", path, err))
			}
		}
	}
}

func (m *Manager) activeRawSet() map[string]struct{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	active := make(map[string]struct{}, len(m.rawActive))
	for path := range m.rawActive {
		active[path] = struct{}{}
	}
	return active
}

func isRawFileName(name string) bool {
	return strings.HasPrefix(name, "plugin_") &&
		(strings.HasSuffix(name, "_stdout.txt") || strings.HasSuffix(name, "_stderr.txt"))
}

// LogSize returns the total size of the log directory.
func (m *Manager) LogSize() (int64, error) {
	var total int64
	err := filepath.WalkDir(m.Dir(), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("measure log directory: %w", err)
	}
	return total, nil
}

// logFiles returns the current file first, then the rotated files newest first.
func (m *Manager) logFiles(base string) []string {
	dir := m.Dir()
	var dated []string
	entries, err := os.ReadDir(dir)
	if err == nil {
		prefix := base + "_"
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".log") {
				continue
			}
			stamp := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".log")
			if _, err := time.ParseInLocation(dateSuffix, stamp, time.Local); err != nil {
				continue
			}
			dated = append(dated, filepath.Join(dir, name))
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(dated)))

	files := make([]string, 0, len(dated)+1)
	current := filepath.Join(dir, base+".log")
	if _, err := os.Stat(current); err == nil {
		files = append(files, current)
	}
	return append(files, dated...)
}
