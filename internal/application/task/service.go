package task

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/gududege/tool-center/internal/domain/events"
	"github.com/gududege/tool-center/internal/domain/output"
	"github.com/gududege/tool-center/internal/domain/plugin"
	domainProcess "github.com/gududege/tool-center/internal/domain/process"
	"github.com/gududege/tool-center/internal/domain/settings"
	domainTask "github.com/gududege/tool-center/internal/domain/task"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
)

// ProcessRunner is the process runner interface
type ProcessRunner interface {
	Start(processID string, req domainProcess.StartRequest) error
	Wait(processID string) (int, error)
	Cancel(processID string) error
	Stop(processID string) error
	Remove(processID string)
	SetOutputHandler(handler func(taskID string, line string, source string))
}

// ParameterBuilder is the parameter builder interface
type ParameterBuilder interface {
	Build(mappings []plugin.ParameterMapping, formData map[string]any) ([]string, error)
}

// PluginRepository is the plugin repository interface (defined in the application layer)
type PluginRepository interface {
	Get(id string) (*plugin.Plugin, error)
}

// RunnerConfigProvider returns the interpreter executable and argument options from the live
// settings. It is called for every task, so saving the Interpreter tab applies to the next run
// without restarting the app.
type RunnerConfigProvider func() (paths, options map[string]string, err error)

// Service is the task application service
type Service struct {
	tasks         domainTask.Repository
	plugins       PluginRepository
	runner        ProcessRunner
	paramBuilder  ParameterBuilder
	eventBus      events.Bus
	outputsMu     sync.RWMutex
	outputs       map[string]*output.OutputBuffer
	maxOutput     int
	cancels       sync.Map
	runnerConfig  RunnerConfigProvider
	// proxy returns the live proxy settings injected into every child process. nil means no proxy.
	proxy func() (settings.ProxySettings, error)
}

// NewService creates the task service
func NewService(
	tasks domainTask.Repository,
	plugins PluginRepository,
	runner ProcessRunner,
	paramBuilder ParameterBuilder,
	eventBus events.Bus,
	maxOutput int,
	runnerConfig RunnerConfigProvider,
	proxy func() (settings.ProxySettings, error),
) *Service {
	s := &Service{
		tasks:         tasks,
		plugins:       plugins,
		runner:        runner,
		paramBuilder:  paramBuilder,
		eventBus:      eventBus,
		outputs:       make(map[string]*output.OutputBuffer),
		maxOutput:     maxOutput,
		runnerConfig:  runnerConfig,
		proxy:         proxy,
	}

	// Set the output handler
	runner.SetOutputHandler(s.handleOutput)

	return s
}

// RunPlugin runs a plugin and returns the task ID
func (s *Service) RunPlugin(pluginID string, formData map[string]any) (string, error) {
	p, err := s.plugins.Get(pluginID)
	if err != nil {
		return "", fmt.Errorf("plugin %s not found: %w", pluginID, err)
	}

	// Build arguments
	args, err := s.paramBuilder.Build(p.Execution.Parameters, formData)
	if err != nil {
		return "", fmt.Errorf("build arguments: %w", err)
	}

	slog.Info("run plugin", "pluginId", pluginID, "runner", p.Execution.Runner, "target", p.Execution.Target, "args", args)

	// Create the task
	task := &domainTask.Task{
		ID:        generateID(),
		PluginID:  pluginID,
		Status:    domainTask.Created,
		CreatedAt: time.Now(),
	}
	if err := s.tasks.Save(task); err != nil {
		return "", fmt.Errorf("save task: %w", err)
	}

	// Initialize the output buffer
	s.outputsMu.Lock()
	s.outputs[task.ID] = &output.OutputBuffer{
		TaskID: task.ID,
		Events: make([]output.OutputEvent, 0),
		MaxLen: s.maxOutput,
	}
	s.outputsMu.Unlock()

	// Publish the created event
	s.eventBus.Publish(events.TaskCreated{
		TaskID:   task.ID,
		PluginID: pluginID,
	})

	// Run asynchronously
	go s.executeTask(task.ID, p, args)

	return task.ID, nil
}

func (s *Service) executeTask(taskID string, p *plugin.Plugin, args []string) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancels.Store(taskID, cancel)
	defer s.cancels.Delete(taskID)
	defer cancel()

	s.transitionTaskStatus(taskID, domainTask.Queued)
	s.transitionTaskStatus(taskID, domainTask.Running)

	_ = ctx // placeholder for future context propagation to runner

	s.eventBus.Publish(events.TaskStarted{TaskID: taskID})
	s.appendSystemOutput(taskID, "Task started")

	// The child always starts from the inherited environment: a plugin that declares any variable
	// used to replace the whole environment, dropping PATH/HOME. The plugin's values win over the
	// inherited ones, and the proxy settings win over both.
	proxyCfg := settings.ProxySettings{Mode: settings.ProxyModeNone}
	if s.proxy != nil {
		if cfg, proxyErr := s.proxy(); proxyErr != nil {
			s.appendSystemOutput(taskID, fmt.Sprintf("Proxy settings unavailable: %v", proxyErr))
		} else {
			proxyCfg = cfg
		}
	}
	env, envErr := netproxy.ApplyEnv(os.Environ(), proxyCfg, p.Execution.Environment)
	if envErr != nil {
		s.appendSystemOutput(taskID, fmt.Sprintf("Proxy unavailable, running without proxy: %v", envErr))
	}

	// Interpreter paths/options are read per run, so a change in the Interpreter tab applies to the
	// next task without a restart. If the settings cannot be read, keep the run going with the
	// built-in defaults instead of failing the task.
	defaults := settings.DefaultSettings()
	runnerPaths, runnerOptions := defaults.RunnerPaths, defaults.RunnerOptions
	if s.runnerConfig != nil {
		if paths, options, cfgErr := s.runnerConfig(); cfgErr != nil {
			s.appendSystemOutput(taskID, fmt.Sprintf("Interpreter settings unavailable, using defaults: %v", cfgErr))
		} else {
			runnerPaths, runnerOptions = paths, options
		}
	}

	err := s.runner.Start(taskID, domainProcess.StartRequest{
		Target:           p.Execution.Target,
		Runner:           p.Execution.Runner,
		RunnerPath:       runnerPaths[p.Execution.Runner],
		RunnerOptions:    strings.Fields(runnerOptions[p.Execution.Runner]),
		Arguments:        args,
		WorkingDirectory: p.Execution.WorkingDirectory,
		Environment:      env,
	})
	if err != nil {
		s.saveTaskFinalState(taskID, domainTask.Failed, err.Error(), nil)
		s.appendSystemOutput(taskID, fmt.Sprintf("Task failed: %v", err))
		s.eventBus.Publish(events.TaskFailed{TaskID: taskID, Error: err.Error()})
		return
	}

	exitCode, waitErr := s.runner.Wait(taskID)

	t, getErr := s.tasks.Get(taskID)
	if getErr != nil {
		slog.Warn("executeTask: get task failed", "id", taskID, "error", getErr)
		s.runner.Remove(taskID)
		return
	}

	if t.Status == domainTask.Cancelling {
		t.Status = domainTask.Cancelled
		now := time.Now()
		t.EndedAt = &now
		if err := s.tasks.Save(t); err != nil {
			slog.Warn("executeTask: save cancelled state failed", "id", taskID, "error", err)
		}
		s.appendSystemOutput(taskID, "Task cancelled")
		s.eventBus.Publish(events.TaskCancelled{TaskID: taskID})
		s.runner.Remove(taskID)
		return
	}
	if t.Status == domainTask.Stopping {
		t.Status = domainTask.Stopped
		now := time.Now()
		t.EndedAt = &now
		if err := s.tasks.Save(t); err != nil {
			slog.Warn("executeTask: save stopped state failed", "id", taskID, "error", err)
		}
		s.appendSystemOutput(taskID, "Task stopped")
		s.eventBus.Publish(events.TaskStopped{TaskID: taskID})
		s.runner.Remove(taskID)
		return
	}

	if waitErr != nil {
		if t.Status.IsTerminal() {
			if t.Status == domainTask.Cancelled {
				s.appendSystemOutput(taskID, "Task cancelled")
				s.eventBus.Publish(events.TaskCancelled{TaskID: taskID})
			}
			s.runner.Remove(taskID)
			return
		}

		s.saveTaskFinalState(taskID, domainTask.Failed, waitErr.Error(), nil)
		s.appendSystemOutput(taskID, fmt.Sprintf("Task failed: %v", waitErr))
		s.eventBus.Publish(events.TaskFailed{TaskID: taskID, Error: waitErr.Error()})
		if err := s.runner.Stop(taskID); err != nil {
			slog.Warn("executeTask: stop process failed", "id", taskID, "error", err)
		}
		s.runner.Remove(taskID)
		return
	}

	s.saveTaskFinalState(taskID, domainTask.Completed, "", func(t *domainTask.Task) {
		t.ExitCode = &exitCode
	})

	t2, err := s.tasks.Get(taskID)
	if err != nil {
		slog.Warn("executeTask: get task after completion", "id", taskID, "error", err)
		s.runner.Remove(taskID)
		return
	}
	if t2.Status == domainTask.Cancelled {
		s.appendSystemOutput(taskID, "Task cancelled")
		s.eventBus.Publish(events.TaskCancelled{TaskID: taskID})
	} else {
		s.appendSystemOutput(taskID, fmt.Sprintf("Task completed with exit code %d", exitCode))
		s.eventBus.Publish(events.TaskCompleted{TaskID: taskID, ExitCode: exitCode})
	}
	s.runner.Remove(taskID)
}

// transitionTaskStatus atomically updates the task status
func (s *Service) transitionTaskStatus(taskID string, status domainTask.TaskStatus) {
	t, err := s.tasks.Get(taskID)
	if err != nil {
		slog.Warn("transition task status: task not found", "id", taskID, "status", status)
		return
	}
	t.Status = status
	if status == domainTask.Running {
		now := time.Now()
		t.StartedAt = &now
	}
	if err := s.tasks.Save(t); err != nil {
		slog.Warn("transition task status: save failed", "id", taskID, "status", status, "error", err)
	}
}

// saveTaskFinalState saves the task's final state, skipping it if CancelTask has already made it terminal.
// apply is optional and can set additional fields before Save (e.g. ExitCode).
func (s *Service) saveTaskFinalState(taskID string, status domainTask.TaskStatus, errMsg string, apply func(t *domainTask.Task)) {
	t, err := s.tasks.Get(taskID)
	if err != nil {
		slog.Warn("save task final state: task not found", "id", taskID)
		return
	}
	if t.Status.IsTerminal() || t.Status == domainTask.Cancelling || t.Status == domainTask.Stopping {
		return
	}
	t.Status = status
	t.ErrorMessage = errMsg
	now := time.Now()
	t.EndedAt = &now
	if apply != nil {
		apply(t)
	}
	if err := s.tasks.Save(t); err != nil {
		slog.Warn("save task final state: save failed", "id", taskID, "error", err)
	}
}

// handleOutput handles process output
func (s *Service) handleOutput(taskID string, line string, source string) {
	sourceType := output.StdoutSource
	if source == "stderr" {
		sourceType = output.StderrSource
	}

	event := output.OutputEvent{
		TaskID:    taskID,
		Timestamp: time.Now(),
		Source:    sourceType,
		Level:     output.InfoLevel,
		Message:   line,
	}

	if buf := s.getOutputBuffer(taskID); buf != nil {
		buf.Append(event)
	}

	s.eventBus.Publish(events.OutputReceived{
		TaskID: taskID,
		Event:  event,
	})
}

// appendSystemOutput appends a system log entry
func (s *Service) appendSystemOutput(taskID string, message string) {
	event := output.OutputEvent{
		TaskID:    taskID,
		Timestamp: time.Now(),
		Source:    output.SystemSource,
		Level:     output.InfoLevel,
		Message:   message,
	}

	if buf := s.getOutputBuffer(taskID); buf != nil {
		buf.Append(event)
	}

	s.eventBus.Publish(events.OutputReceived{
		TaskID: taskID,
		Event:  event,
	})
}

// getOutputBuffer returns the output buffer in a thread-safe way
func (s *Service) getOutputBuffer(taskID string) *output.OutputBuffer {
	s.outputsMu.RLock()
	defer s.outputsMu.RUnlock()
	return s.outputs[taskID]
}

// GetTask returns a single task
func (s *Service) GetTask(id string) (*domainTask.Task, error) {
	return s.tasks.Get(id)
}

// ListTasks returns all tasks
func (s *Service) ListTasks() ([]*domainTask.Task, error) {
	return s.tasks.List()
}

// CountActive returns how many tasks have not reached a terminal state (created, queued, running,
// cancelling or stopping). Settings changes that would swap the plugin or registry directory are
// refused while any of them is still active: the running process was started from the old path.
// An error means the count is unknown and callers must refuse the change rather than assume zero.
func (s *Service) CountActive() (int, error) {
	tasks, err := s.tasks.List()
	if err != nil {
		return 0, fmt.Errorf("list tasks: %w", err)
	}
	count := 0
	for _, t := range tasks {
		if !t.Status.IsTerminal() {
			count++
		}
	}
	return count, nil
}

// CountActiveForPlugin returns how many tasks of one plugin have not reached a terminal state.
// Installing, updating or removing a plugin is refused while its count is non-zero: the running
// process was started from files that would be replaced.
func (s *Service) CountActiveForPlugin(pluginID string) (int, error) {
	tasks, err := s.tasks.List()
	if err != nil {
		return 0, fmt.Errorf("list tasks: %w", err)
	}
	count := 0
	for _, t := range tasks {
		if t.PluginID == pluginID && !t.Status.IsTerminal() {
			count++
		}
	}
	return count, nil
}

// CancelTask gracefully cancels a task: send Ctrl+C → 5min → Kill
func (s *Service) CancelTask(id string) error {
	task, err := s.tasks.Get(id)
	if err != nil {
		return fmt.Errorf("task %s not found", id)
	}
	if task.Status.IsTerminal() {
		return fmt.Errorf("task %s already finished with status %s", id, task.Status)
	}

	oldStatus := task.Status
	s.transitionTaskStatus(id, domainTask.Cancelling)

	if err := s.runner.Cancel(id); err != nil {
		slog.Warn("cancel task: cancel process failed", "id", id, "error", err)
	}

	s.appendSystemOutput(id, "Task cancelling...")

	s.eventBus.Publish(events.TaskStatusChanged{
		TaskID:    id,
		OldStatus: string(oldStatus),
		NewStatus: string(domainTask.Cancelling),
	})

	return nil
}

// StopTask force-stops a task: Kill immediately
func (s *Service) StopTask(id string) error {
	task, err := s.tasks.Get(id)
	if err != nil {
		return fmt.Errorf("task %s not found", id)
	}
	if task.Status.IsTerminal() {
		return fmt.Errorf("task %s already finished with status %s", id, task.Status)
	}
	if task.Status != domainTask.Running && task.Status != domainTask.Cancelling {
		return fmt.Errorf("task %s is not running", id)
	}

	oldStatus := task.Status
	s.transitionTaskStatus(id, domainTask.Stopping)

	if err := s.runner.Stop(id); err != nil {
		slog.Warn("stop task: stop process failed", "id", id, "error", err)
	}

	s.appendSystemOutput(id, "Task stopping...")

	s.eventBus.Publish(events.TaskStatusChanged{
		TaskID:    id,
		OldStatus: string(oldStatus),
		NewStatus: string(domainTask.Stopping),
	})

	return nil
}

// DeleteTask deletes a task
func (s *Service) DeleteTask(id string) error {
	if err := s.tasks.Delete(id); err != nil {
		slog.Warn("delete task: failed", "id", id, "error", err)
	}
	s.outputsMu.Lock()
	delete(s.outputs, id)
	s.outputsMu.Unlock()
	return nil
}

// GetTaskOutput returns the task output
func (s *Service) GetTaskOutput(taskID string) ([]output.OutputEvent, error) {
	buf := s.getOutputBuffer(taskID)
	if buf == nil {
		return nil, fmt.Errorf("output for task %s not found", taskID)
	}
	return buf.GetEvents(), nil
}

// generateID generates a simple ID
func generateID() string {
	return "task-" + uuid.New().String()
}
