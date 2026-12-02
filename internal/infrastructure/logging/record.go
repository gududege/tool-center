package logging

import (
	"log/slog"
	"strings"
)

// Category is the log stream a record belongs to. It is written to every line so one parser can
// read any of the logs.
type Category string

const (
	CategoryApp    Category = "app"
	CategoryTask   Category = "task"
	CategoryOutput Category = "output"
)

// Level is one log level. Only application.log is filtered by it; the task and output logs are
// always written.
type Level string

const (
	LevelDebug Level = "debug"
	LevelInfo  Level = "info"
	LevelWarn  Level = "warn"
	LevelError Level = "error"
)

// ParseLevel maps a settings value to a level, falling back to info.
func ParseLevel(value string) Level {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(LevelDebug):
		return LevelDebug
	case string(LevelWarn):
		return LevelWarn
	case string(LevelError):
		return LevelError
	default:
		return LevelInfo
	}
}

func (l Level) rank() int {
	switch l {
	case LevelDebug:
		return 10
	case LevelInfo:
		return 20
	case LevelWarn:
		return 30
	case LevelError:
		return 40
	default:
		return 20
	}
}

func levelFromSlog(level slog.Level) Level {
	switch {
	case level < slog.LevelInfo:
		return LevelDebug
	case level < slog.LevelWarn:
		return LevelInfo
	case level < slog.LevelError:
		return LevelWarn
	default:
		return LevelError
	}
}

// FieldChange is one settings value that changed, stored inside `changed`.
type FieldChange struct {
	Old any `json:"old"`
	New any `json:"new"`
}

// AppRecord is one application.log record: user actions and warnings/errors.
type AppRecord struct {
	Level Level
	Event string
	Msg   string

	RunningID  string
	PluginID   string
	PluginName string
	TabName    string
	Target     string
	ArgCount   *int
	StartedAt  string
	ExitCode   *int
	DurationMs *int64

	Changed      map[string]FieldChange
	RegistryName string
	DataDir      string
	Error        string
	Cmd          string
}

// TaskRecord is one task.log line. A run writes one line when it starts and one per terminal
// transition; readers fold them by runningId.
type TaskRecord struct {
	Level Level
	Event string
	Msg   string

	RunningID  string
	PluginID   string
	PluginName string
	TabName    string
	Status     string
	TaskType   string
	StartedAt  string
	EndedAt    string
	ExitCode   *int
	DurationMs *int64
	Error      string
	HasOutput  *bool
	Cmd        string
	// FormData is the sanitized parameter snapshot used by the rerun button. It is written on the
	// initial "running" row and carried forward by the folder, so the later status rows do not
	// duplicate it.
	FormData map[string]any `json:"formData,omitempty"`
	// SensitiveFields lists the password/binary fields that were removed from FormData, so the UI
	// can tell the user what has to be re-entered on rerun.
	SensitiveFields []string `json:"sensitiveFields,omitempty"`
}

// OutputRecord is the single output.log line written when a run finishes.
type OutputRecord struct {
	Level Level
	Event string
	Msg   string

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

// TimeLayout is the local timestamp format used in every record (millisecond precision).
const TimeLayout = "2006-01-02T15:04:05.000-07:00"

// Event names used across the logs. Callers may pass their own; these are the shared vocabulary.
const (
	EventRunStart       = "run.start"
	EventRunEnd         = "run.end"
	EventTaskUpdate     = "task.update"
	EventTaskDeleted    = "task.deleted"
	EventOutputRecord   = "output.record"
	EventLogParseError  = "log.parse_error"
	EventSettingsSave   = "settings.save"
	EventDataDirectory  = "data.directory"
	EventRegistryAdd    = "registry.add"
	EventRegistryRemove = "registry.remove"
	EventRegistryPull   = "registry.pull"
	EventPluginInstall  = "plugin.install"
	EventPluginUpdate   = "plugin.update"
	EventPluginRemove   = "plugin.remove"
	EventFormImport     = "form.import"
	EventFormExport     = "form.export"
	EventTaskCancel     = "task.cancel"
	EventTaskStop       = "task.stop"
)
