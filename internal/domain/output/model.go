package output

import "time"

// OutputSource is the output source
type OutputSource string

const (
	StdoutSource OutputSource = "stdout"
	StderrSource OutputSource = "stderr"
	SystemSource OutputSource = "system"
)

// LogLevel is the log level
type LogLevel string

const (
	TraceLevel LogLevel = "trace"
	DebugLevel LogLevel = "debug"
	InfoLevel  LogLevel = "info"
	WarnLevel  LogLevel = "warn"
	ErrorLevel LogLevel = "error"
)

// OutputEvent is the unified output event model
type OutputEvent struct {
	ID        string
	TaskID    string
	Timestamp time.Time
	Source    OutputSource
	Level     LogLevel
	Message   string
}

// OutputBuffer is the task log buffer (append-only)
type OutputBuffer struct {
	TaskID string
	Events []OutputEvent
	MaxLen int
}

// Append adds an event, evicting the oldest entries (FIFO) when the limit is exceeded
func (b *OutputBuffer) Append(event OutputEvent) {
	if b.MaxLen > 0 && len(b.Events) >= b.MaxLen {
		b.Events = b.Events[len(b.Events)-b.MaxLen+1:]
	}
	b.Events = append(b.Events, event)
}

// GetEvents returns all events
func (b *OutputBuffer) GetEvents() []OutputEvent {
	result := make([]OutputEvent, len(b.Events))
	copy(result, b.Events)
	return result
}
