package process

import "time"

// ProcessInstance is a CLI process instance
type ProcessInstance struct {
	ID               string
	TaskID           string
	PID              int
	Command          string
	Arguments        []string
	WorkingDirectory string
	Environment      []string
	StartedAt        time.Time
}
