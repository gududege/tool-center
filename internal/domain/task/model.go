package task

import (
	"time"
)

// TaskType distinguishes a background run from an interactive terminal run.
type TaskType string

const (
	// TaskTypeSilent is a background run whose output is captured by the application.
	TaskTypeSilent TaskType = "silent"
	// TaskTypeInteractive is a run hosted by a native terminal window.
	TaskTypeInteractive TaskType = "interactive"
)

// NormalizeTaskType maps an empty/unknown value to silent; old task.log rows have no taskType.
func NormalizeTaskType(value TaskType) TaskType {
	if value == TaskTypeInteractive {
		return TaskTypeInteractive
	}
	return TaskTypeSilent
}

// Task is the task domain aggregate root
type Task struct {
	ID           string
	PluginID     string
	SessionID    string
	Status       TaskStatus
	Type         TaskType
	CreatedAt    time.Time
	StartedAt    *time.Time
	EndedAt      *time.Time
	ExitCode     *int
	ErrorMessage string
	ProcessID    *string
	// HasOutput reports whether output.log holds a row for this run (the UI shows the output
	// button only when it does).
	HasOutput bool
	// HasParams reports whether task.log holds a sanitized parameter snapshot for this run (the UI
	// enables rerun only when it does).
	HasParams bool
	// Cmd is the command preview the user saw; copied from task.log for the task list.
	Cmd string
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
