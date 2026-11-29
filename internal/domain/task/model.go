package task

import (
	"time"
)

// Task is the task domain aggregate root
type Task struct {
	ID           string
	PluginID     string
	SessionID    string
	Status       TaskStatus
	CreatedAt    time.Time
	StartedAt    *time.Time
	EndedAt      *time.Time
	ExitCode     *int
	ErrorMessage string
	ProcessID    *string
}

// CanTransitionTo reports whether the task can transition to the target status
func (t *Task) CanTransitionTo(target TaskStatus) bool {
	if t.Status == target {
		return false
	}
	for _, s := range t.Status.ValidTransitions() {
		if s == target {
			return true
		}
	}
	return false
}
