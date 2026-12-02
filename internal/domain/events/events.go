package events

// DomainEvent is the domain event interface
type DomainEvent interface {
	Topic() string
}

// PluginLoaded is the plugin-loaded event
type PluginLoaded struct {
	PluginID string
}

func (e PluginLoaded) Topic() string { return "plugin.loaded" }

// PluginUnloaded is the plugin-unloaded event
type PluginUnloaded struct {
	PluginID string
}

func (e PluginUnloaded) Topic() string { return "plugin.unloaded" }

// PluginReloaded is the plugin-reloaded event
type PluginReloaded struct {
	PluginID string
}

func (e PluginReloaded) Topic() string { return "plugin.reloaded" }

// --- Task Events ---

// TaskCreated is the task-created event
type TaskCreated struct {
	TaskID   string
	PluginID string
	// TaskType is "interactive" or "silent"; the live task list uses it to decide whether the
	// row offers Cancel/Stop and the live Output button.
	TaskType string
}

func (e TaskCreated) Topic() string { return "task.created" }

// TaskStarted is the task-started event
type TaskStarted struct {
	TaskID string
}

func (e TaskStarted) Topic() string { return "task.started" }

// TaskCompleted is the task-completed event
type TaskCompleted struct {
	TaskID   string
	ExitCode int
}

func (e TaskCompleted) Topic() string { return "task.completed" }

// TaskFailed is the task-failed event
type TaskFailed struct {
	TaskID string
	Error  string
}

func (e TaskFailed) Topic() string { return "task.failed" }

// TaskCancelled is the task-cancelled event
type TaskCancelled struct {
	TaskID string
}

func (e TaskCancelled) Topic() string { return "task.cancelled" }

// TaskStopped is the event for a task force-stopped
type TaskStopped struct {
	TaskID string
}

func (e TaskStopped) Topic() string { return "task.stopped" }

// TaskStatusChanged is the task-status-changed event
type TaskStatusChanged struct {
	TaskID    string
	OldStatus string
	NewStatus string
}

func (e TaskStatusChanged) Topic() string { return "task.status-changed" }

// --- Output Events ---

// OutputReceived is the output event
type OutputReceived struct {
	TaskID string
	Event  interface{} // OutputEvent DTO
}

func (e OutputReceived) Topic() string { return "output.received" }
