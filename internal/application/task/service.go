package task

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gududege/tool-center/internal/domain/events"
	"github.com/gududege/tool-center/internal/domain/output"
	"github.com/gududege/tool-center/internal/domain/plugin"
	domainProcess "github.com/gududege/tool-center/internal/domain/process"
	"github.com/gududege/tool-center/internal/domain/settings"
	domainTask "github.com/gududege/tool-center/internal/domain/task"
	"github.com/gududege/tool-center/internal/infrastructure/logging"
	"github.com/gududege/tool-center/internal/infrastructure/netproxy"
	"github.com/gududege/tool-center/internal/infrastructure/relayproto"
	"github.com/gududege/tool-center/internal/infrastructure/runningid"
	"github.com/gududege/tool-center/internal/infrastructure/terminal"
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

// TerminalRunner runs one interactive task in a native terminal window. It blocks until the run
// ends; the outcome carries the relay's reason and the child's exit code.
type TerminalRunner interface {
	Run(ctx context.Context, req terminal.Request) terminal.Outcome
}

// RunOptions carries the values that are only known to the caller: the workspace tab name, the
// command preview shown to the user, and the sanitized parameter snapshot used by rerun (binary
// fields removed, passwords blanked).
type RunOptions struct {
	TabName         string
	Cmd             string
	Params          map[string]any
	SensitiveFields []string
	Interactive     bool

	// relayPath is resolved by RunPluginWithOptions before the task is created; executeTask uses it.
	relayPath string
}

// Service is the task application service.
type Service struct {
	tasks        domainTask.Repository
	plugins      PluginRepository
	runner       ProcessRunner
	paramBuilder ParameterBuilder
	eventBus     events.Bus
	cancels      sync.Map
	runnerConfig RunnerConfigProvider
	// proxy returns the live proxy settings injected into every child process. nil means no proxy.
	proxy func() (settings.ProxySettings, error)

	logs *logging.Manager
	gen  *runningid.Generator

	terminal  TerminalRunner
	relayPath func() (string, error)

	rawsMu sync.Mutex
	raws   map[string]*rawStreams
}

// NewService creates the task service. The optional log manager enables the file-backed logs; the
// maxOutput argument is kept for call-site compatibility and is no longer used (output lives in
// the log files, not in memory).
func NewService(
	tasks domainTask.Repository,
	plugins PluginRepository,
	runner ProcessRunner,
	paramBuilder ParameterBuilder,
	eventBus events.Bus,
	maxOutput int,
	runnerConfig RunnerConfigProvider,
	proxy func() (settings.ProxySettings, error),
	logs ...*logging.Manager,
) *Service {
	_ = maxOutput
	s := &Service{
		tasks:        tasks,
		plugins:      plugins,
		runner:       runner,
		paramBuilder: paramBuilder,
		eventBus:     eventBus,
		runnerConfig: runnerConfig,
		proxy:        proxy,
		gen:          runningid.NewGenerator(),
		raws:         make(map[string]*rawStreams),
	}
	if len(logs) > 0 {
		s.logs = logs[0]
	}

	// Set the output handler
	runner.SetOutputHandler(s.handleOutput)

	return s
}

// SetTerminal enables interactive runs. relayPath resolves (and extracts on first use) the relay
// executable; returning an error makes the run fail before a task is created.
func (s *Service) SetTerminal(runner TerminalRunner, relayPath func() (string, error)) {
	s.terminal = runner
	s.relayPath = relayPath
}

// RunPlugin runs a plugin with default options (no tab name, no command preview, no parameter
// snapshot).
func (s *Service) RunPlugin(pluginID string, formData map[string]any) (string, error) {
	return s.RunPluginWithOptions(pluginID, formData, RunOptions{})
}

// RunPluginWithOptions runs a plugin and returns the running id (also the task id).
func (s *Service) RunPluginWithOptions(pluginID string, formData map[string]any, opts RunOptions) (string, error) {
	p, err := s.plugins.Get(pluginID)
	if err != nil {
		return "", fmt.Errorf("plugin %s not found: %w", pluginID, err)
	}

	// Build arguments
	args, err := s.paramBuilder.Build(p.Execution.Parameters, formData)
	if err != nil {
		return "", fmt.Errorf("build arguments: %w", err)
	}

	// Interactive mode is validated before the task exists, so a missing relay, log directory or
	// terminal host does not leave a task row behind.
	if opts.Interactive {
		if s.terminal == nil || s.relayPath == nil {
			return "", fmt.Errorf("interactive mode is not available in this build")
		}
		if s.logs == nil {
			return "", fmt.Errorf("interactive mode requires file logging")
		}
		relay, err := s.relayPath()
		if err != nil {
			return "", fmt.Errorf("prepare terminal relay: %w", err)
		}
		opts.relayPath = relay
	}

	now := time.Now()
	runningID := s.gen.Next(now)
	slog.Info("run plugin", "pluginId", pluginID, "runningId", runningID, "runner", p.Execution.Runner, "target", p.Execution.Target, "interactive", opts.Interactive, "args", args)

	taskType := domainTask.TaskTypeSilent
	if opts.Interactive {
		taskType = domainTask.TaskTypeInteractive
	}

	// Create the task
	task := &domainTask.Task{
		ID:        runningID,
		PluginID:  pluginID,
		Status:    domainTask.Created,
		Type:      taskType,
		CreatedAt: now,
		HasParams: len(opts.Params) > 0,
	}
	if err := s.tasks.Save(task); err != nil {
		return "", fmt.Errorf("save task: %w", err)
	}

	// Open the raw stdout/stderr files now, so streaming output is captured from the first line.
	// Interactive runs let the relay create these files instead (the application cannot tee the
	// child's console output).
	if !opts.Interactive {
		if raw := s.beginRaw(pluginID, runningID); raw != nil {
			s.rawsMu.Lock()
			s.raws[runningID] = raw
			s.rawsMu.Unlock()
		}
	}

	// Publish the created event
	s.eventBus.Publish(events.TaskCreated{
		TaskID:   runningID,
		PluginID: pluginID,
		TaskType: string(taskType),
	})

	// Run asynchronously
	go s.executeTask(runningID, p, args, opts)

	return runningID, nil
}

func (s *Service) executeTask(taskID string, p *plugin.Plugin, args []string, opts RunOptions) {
	ctx, cancel := context.WithCancel(context.Background())
	s.cancels.Store(taskID, cancel)
	defer s.cancels.Delete(taskID)
	defer cancel()

	startedAt := time.Now()
	s.transitionTaskStatus(taskID, domainTask.Queued)
	s.transitionTaskStatus(taskID, domainTask.Running)

	// Cancel/stop can arrive before the process is started; honour it instead of launching.
	if current, getErr := s.tasks.Get(taskID); getErr == nil {
		switch current.Status {
		case domainTask.Cancelling:
			s.finish(taskID, p, opts, startedAt, domainTask.Cancelled, -1, "", false)
			return
		case domainTask.Stopping:
			s.finish(taskID, p, opts, startedAt, domainTask.Stopped, -1, "", false)
			return
		}
	}

	s.eventBus.Publish(events.TaskStarted{TaskID: taskID})
	s.logTaskRunning(taskID, p, opts, startedAt)
	s.logAppRunStart(taskID, p, opts, startedAt, len(args))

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

	if opts.Interactive {
		outcome := s.runInteractive(ctx, taskID, p, opts, args, env, runnerPaths, runnerOptions)
		status, errMsg := interactiveOutcomeStatus(outcome)
		s.finish(taskID, p, opts, startedAt, status, outcome.ExitCode, errMsg, outcome.Started)
		return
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
		s.finish(taskID, p, opts, startedAt, domainTask.Failed, -1, err.Error(), false)
		return
	}

	exitCode, waitErr := s.runner.Wait(taskID)

	t, getErr := s.tasks.Get(taskID)
	if getErr != nil {
		slog.Warn("executeTask: get task failed", "id", taskID, "error", getErr)
		s.takeRaw(taskID)
		s.runner.Remove(taskID)
		return
	}

	status := domainTask.Completed
	errMsg := ""
	switch {
	case t.Status == domainTask.Cancelling:
		status = domainTask.Cancelled
	case t.Status == domainTask.Stopping:
		status = domainTask.Stopped
	case t.Status.IsTerminal():
		status = t.Status
		errMsg = t.ErrorMessage
	case waitErr != nil:
		status = domainTask.Failed
		errMsg = waitErr.Error()
	}

	s.finish(taskID, p, opts, startedAt, status, exitCode, errMsg, true)
}

// runInteractive launches the task in a native terminal window and waits for the relay's outcome.
func (s *Service) runInteractive(ctx context.Context, taskID string, p *plugin.Plugin, opts RunOptions, args, env []string, runnerPaths, runnerOptions map[string]string) terminal.Outcome {
	program := p.Execution.Target
	programArgs := args
	if p.Execution.Runner != "" && p.Execution.Runner != "binary" {
		program = runnerPaths[p.Execution.Runner]
		programArgs = append(append(append([]string{}, strings.Fields(runnerOptions[p.Execution.Runner])...), p.Execution.Target), args...)
	}

	title := opts.TabName
	if title == "" {
		title = p.Metadata.Name
	}
	title = title + " · " + taskID

	return s.terminal.Run(ctx, terminal.Request{
		RelayPath:   opts.relayPath,
		Program:     program,
		Args:        programArgs,
		Dir:         p.Execution.WorkingDirectory,
		Environment: env,
		StdoutPath:  s.logs.RawPath(p.Metadata.ID, taskID, "stdout"),
		StderrPath:  s.logs.RawPath(p.Metadata.ID, taskID, "stderr"),
		Title:       title,
		HoldOpen:    true,
	})
}

// interactiveOutcomeStatus maps the relay's reason to a task status. Interactive runs never use the
// failed status: a nonzero exit is completed (the exit code tells the story), and a run that could
// not start ends as stopped with the error recorded.
func interactiveOutcomeStatus(outcome terminal.Outcome) (domainTask.TaskStatus, string) {
	switch outcome.Reason {
	case relayproto.ReasonCancelled:
		return domainTask.Cancelled, ""
	case relayproto.ReasonClosed:
		return domainTask.Stopped, ""
	case relayproto.ReasonError:
		return domainTask.Stopped, outcome.Error
	default:
		return domainTask.Completed, ""
	}
}

func taskTypeFromOptions(opts RunOptions) string {
	if opts.Interactive {
		return string(domainTask.TaskTypeInteractive)
	}
	return string(domainTask.TaskTypeSilent)
}

// finish is the single exit path of a run: it closes the raw output, writes output.log and the
// terminal task.log line, persists the final task state, and publishes the matching event.
func (s *Service) finish(taskID string, p *plugin.Plugin, opts RunOptions, startedAt time.Time, status domainTask.TaskStatus, exitCode int, errMsg string, started bool) {
	endedAt := time.Now()
	durationMs := endedAt.Sub(startedAt).Milliseconds()

	if raw := s.takeRaw(taskID); raw != nil {
		raw.close()
	}

	hasOutput := false
	if s.logs != nil {
		if !started {
			// The process never started: there is no output line to write.
			s.logs.DeleteRaw(p.Metadata.ID, taskID)
		} else {
			rec := logging.OutputRecord{
				Level:      logging.LevelInfo,
				Event:      logging.EventOutputRecord,
				Msg:        "run output",
				RunningID:  taskID,
				PluginID:   p.Metadata.ID,
				TabName:    opts.TabName,
				Status:     string(status),
				StartedAt:  startedAt.Format(logging.TimeLayout),
				DurationMs: &durationMs,
			}
			if exitCode >= 0 {
				rec.ExitCode = &exitCode
			}
			if err := s.logs.FinishOutput(rec); err != nil {
				slog.Warn("write output log", "taskId", taskID, "error", err)
			} else {
				hasOutput = true
			}
		}
	}

	s.saveTaskFinalState(taskID, status, errMsg, func(t *domainTask.Task) {
		if exitCode >= 0 {
			t.ExitCode = &exitCode
		}
		if t.StartedAt == nil {
			t.StartedAt = &startedAt
		}
		t.EndedAt = &endedAt
		t.HasOutput = hasOutput
	})

	if s.logs != nil {
		var exitPtr *int
		if exitCode >= 0 {
			exitPtr = &exitCode
		}
		has := hasOutput
		_ = s.logs.LogTask(logging.TaskRecord{
			Level:           logging.LevelInfo,
			Event:           logging.EventTaskUpdate,
			Msg:             "task finished",
			RunningID:       taskID,
			PluginID:        p.Metadata.ID,
			PluginName:      p.Metadata.Name,
			TabName:         opts.TabName,
			Status:          string(status),
			TaskType:        taskTypeFromOptions(opts),
			StartedAt:       startedAt.Format(logging.TimeLayout),
			EndedAt:         endedAt.Format(logging.TimeLayout),
			ExitCode:        exitPtr,
			DurationMs:      &durationMs,
			Error:           errMsg,
			HasOutput:       &has,
			Cmd:             opts.Cmd,
			FormData:        opts.Params,
			SensitiveFields: opts.SensitiveFields,
		})
		s.logAppRunEnd(taskID, p, opts, status, startedAt, exitCode, durationMs, errMsg)
	}

	switch status {
	case domainTask.Completed:
		s.appendSystemOutput(taskID, fmt.Sprintf("Task completed with exit code %d", exitCode))
		s.eventBus.Publish(events.TaskCompleted{TaskID: taskID, ExitCode: exitCode})
	case domainTask.Cancelled:
		s.appendSystemOutput(taskID, "Task cancelled")
		s.eventBus.Publish(events.TaskCancelled{TaskID: taskID})
	case domainTask.Stopped:
		s.appendSystemOutput(taskID, "Task stopped")
		s.eventBus.Publish(events.TaskStopped{TaskID: taskID})
	default:
		s.appendSystemOutput(taskID, fmt.Sprintf("Task failed: %v", errMsg))
		s.eventBus.Publish(events.TaskFailed{TaskID: taskID, Error: errMsg})
	}

	s.runner.Remove(taskID)
}

func (s *Service) logTaskRunning(taskID string, p *plugin.Plugin, opts RunOptions, startedAt time.Time) {
	if s.logs == nil {
		return
	}
	_ = s.logs.LogTask(logging.TaskRecord{
		Level:           logging.LevelInfo,
		Event:           logging.EventTaskUpdate,
		Msg:             "task running",
		RunningID:       taskID,
		PluginID:        p.Metadata.ID,
		PluginName:      p.Metadata.Name,
		TabName:         opts.TabName,
		Status:          string(domainTask.Running),
		TaskType:        taskTypeFromOptions(opts),
		StartedAt:       startedAt.Format(logging.TimeLayout),
		Cmd:             opts.Cmd,
		FormData:        opts.Params,
		SensitiveFields: opts.SensitiveFields,
	})
}

func (s *Service) logAppRunStart(taskID string, p *plugin.Plugin, opts RunOptions, startedAt time.Time, argCount int) {
	if s.logs == nil {
		return
	}
	_ = s.logs.LogApp(logging.AppRecord{
		Level:      logging.LevelInfo,
		Event:      logging.EventRunStart,
		Msg:        "run started",
		RunningID:  taskID,
		PluginID:   p.Metadata.ID,
		PluginName: p.Metadata.Name,
		TabName:    opts.TabName,
		Target:     p.Execution.Target,
		ArgCount:   &argCount,
		StartedAt:  startedAt.Format(logging.TimeLayout),
		Cmd:        opts.Cmd,
	})
}

func (s *Service) logAppRunEnd(taskID string, p *plugin.Plugin, opts RunOptions, status domainTask.TaskStatus, startedAt time.Time, exitCode int, durationMs int64, errMsg string) {
	level := logging.LevelInfo
	msg := "run finished"
	switch status {
	case domainTask.Cancelled, domainTask.Stopped:
		level = logging.LevelWarn
		msg = "run cancelled"
	case domainTask.Failed:
		level = logging.LevelError
		msg = "run failed"
	}
	var exitPtr *int
	if exitCode >= 0 {
		exitPtr = &exitCode
	}
	_ = s.logs.LogApp(logging.AppRecord{
		Level:      level,
		Event:      logging.EventRunEnd,
		Msg:        msg,
		RunningID:  taskID,
		PluginID:   p.Metadata.ID,
		PluginName: p.Metadata.Name,
		TabName:    opts.TabName,
		Target:     p.Execution.Target,
		StartedAt:  startedAt.Format(logging.TimeLayout),
		ExitCode:   exitPtr,
		DurationMs: &durationMs,
		Error:      errMsg,
		Cmd:        opts.Cmd,
	})
}

// transitionTaskStatus atomically updates the task status
func (s *Service) transitionTaskStatus(taskID string, status domainTask.TaskStatus) {
	t, err := s.tasks.Get(taskID)
	if err != nil {
		slog.Warn("transition task status: task not found", "id", taskID, "status", status)
		return
	}
	// A cancel/stop requested before the process started must not be overwritten by the queued →
	// running transitions of executeTask.
	if status == domainTask.Queued || status == domainTask.Running {
		if t.Status.IsTerminal() || t.Status == domainTask.Cancelling || t.Status == domainTask.Stopping {
			return
		}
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
	if t.Status.IsTerminal() {
		// A concurrent writer already stored a terminal state; keep it.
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

// handleOutput forwards one process line to the live UI event and to the raw output file.
func (s *Service) handleOutput(taskID string, line string, source string) {
	sourceType := output.StdoutSource
	if source == "stderr" {
		sourceType = output.StderrSource
	}

	s.rawsMu.Lock()
	raw := s.raws[taskID]
	s.rawsMu.Unlock()
	if raw != nil {
		writer := raw.stdoutWriter
		if source == "stderr" {
			writer = raw.stderrWriter
		}
		if writer != nil {
			if _, err := io.WriteString(writer, line+"\n"); err != nil {
				slog.Warn("write raw output", "taskId", taskID, "source", source, "error", err)
			}
		}
	}

	event := output.OutputEvent{
		TaskID:    taskID,
		Timestamp: time.Now(),
		Source:    sourceType,
		Level:     output.InfoLevel,
		Message:   line,
	}
	s.eventBus.Publish(events.OutputReceived{
		TaskID: taskID,
		Event:  event,
	})
}

// appendSystemOutput publishes a system message for the live output panel.
func (s *Service) appendSystemOutput(taskID string, message string) {
	event := output.OutputEvent{
		TaskID:    taskID,
		Timestamp: time.Now(),
		Source:    output.SystemSource,
		Level:     output.InfoLevel,
		Message:   message,
	}
	s.eventBus.Publish(events.OutputReceived{
		TaskID: taskID,
		Event:  event,
	})
}

// GetTask returns a single task from the live repository, falling back to task.log after a restart.
func (s *Service) GetTask(id string) (*domainTask.Task, error) {
	task, err := s.tasks.Get(id)
	if err == nil {
		return task, nil
	}
	if s.logs != nil {
		if stored, findErr := s.logs.FindTask(id); findErr == nil {
			return taskFromStored(*stored), nil
		}
	}
	return nil, err
}

// ListTasks returns the tasks across the current and rotated task.log files, newest first.
// It falls back to the in-memory repository when no log manager is configured.
func (s *Service) ListTasks() ([]*domainTask.Task, error) {
	if s.logs == nil {
		return s.tasks.List()
	}
	stored, _, err := s.logs.FoldTasks(1, 1<<30, "")
	if err != nil {
		return nil, err
	}
	tasks := make([]*domainTask.Task, 0, len(stored))
	for _, item := range stored {
		tasks = append(tasks, taskFromStored(item))
	}
	return tasks, nil
}

// TaskPage returns one page of folded task.log entries, newest first, plus the total count.
// search is a case-insensitive substring filter over plugin id, tab name and command.
func (s *Service) TaskPage(page, pageSize int, search string) ([]*domainTask.Task, int, error) {
	if s.logs == nil {
		all, err := s.tasks.List()
		if err != nil {
			return nil, 0, err
		}
		if needle := strings.ToLower(strings.TrimSpace(search)); needle != "" {
			filtered := all[:0]
			for _, task := range all {
				if strings.Contains(strings.ToLower(task.PluginID), needle) ||
					strings.Contains(strings.ToLower(task.Cmd), needle) {
					filtered = append(filtered, task)
				}
			}
			all = filtered
		}
		return all, len(all), nil
	}
	stored, total, err := s.logs.FoldTasks(page, pageSize, search)
	if err != nil {
		return nil, 0, err
	}
	tasks := make([]*domainTask.Task, 0, len(stored))
	for _, item := range stored {
		tasks = append(tasks, taskFromStored(item))
	}
	return tasks, total, nil
}

// TaskParams is the sanitized parameter snapshot stored with a task, used by the rerun button.
type TaskParams struct {
	TaskID          string
	PluginID        string
	TaskType        domainTask.TaskType
	FormData        map[string]any
	SensitiveFields []string
}

// GetTaskParams reads the parameter snapshot of one task from task.log. Tasks written before the
// snapshot existed return an error, which the UI shows as "no parameter record".
func (s *Service) GetTaskParams(taskID string) (*TaskParams, error) {
	if s.logs == nil {
		return nil, fmt.Errorf("parameters for task %s not found", taskID)
	}
	stored, err := s.logs.FindTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("parameters for task %s not found: %w", taskID, err)
	}
	if len(stored.FormData) == 0 {
		return nil, fmt.Errorf("task %s has no parameter record", taskID)
	}
	return &TaskParams{
		TaskID:          taskID,
		PluginID:        stored.PluginID,
		TaskType:        domainTask.NormalizeTaskType(domainTask.TaskType(stored.TaskType)),
		FormData:        stored.FormData,
		SensitiveFields: stored.SensitiveFields,
	}, nil
}

// OutputDetail is the decompressed output of one run plus the task metadata shown in the header.
type OutputDetail struct {
	RunningID       string
	PluginID        string
	Cmd             string
	Status          string
	StartedAt       string
	ExitCode        *int
	DurationMs      *int64
	Stdout          string
	Stderr          string
	StdoutTruncated bool
	StderrTruncated bool
	HasOutput       bool
}

// TaskOutputDetail reads one run's output from output.log and decompresses it. The command
// preview and status come from task.log (output.log does not store cmd).
func (s *Service) TaskOutputDetail(runningID string) (*OutputDetail, error) {
	if s.logs == nil {
		return nil, fmt.Errorf("output for task %s not found", runningID)
	}
	stored, err := s.logs.FindOutputAny(runningID)
	if err != nil {
		return nil, fmt.Errorf("output for task %s not found: %w", runningID, err)
	}
	stdout, stderr, err := stored.Decoded()
	if err != nil {
		return nil, err
	}
	detail := &OutputDetail{
		RunningID:       stored.RunningID,
		PluginID:        stored.PluginID,
		Status:          stored.Status,
		StartedAt:       stored.StartedAt,
		ExitCode:        stored.ExitCode,
		DurationMs:      stored.DurationMs,
		Stdout:          stdout,
		Stderr:          stderr,
		StdoutTruncated: stored.StdoutTruncated,
		StderrTruncated: stored.StderrTruncated,
	}
	if task, taskErr := s.logs.FindTask(runningID); taskErr == nil {
		detail.Cmd = task.Cmd
		detail.HasOutput = task.HasOutput
		if detail.PluginID == "" {
			detail.PluginID = task.PluginID
		}
		if detail.Status == "" {
			detail.Status = task.Status
		}
	}
	return detail, nil
}

func taskFromStored(item logging.StoredTask) *domainTask.Task {
	task := &domainTask.Task{
		ID:           item.RunningID,
		PluginID:     item.PluginID,
		Status:       domainTask.TaskStatus(item.Status),
		Type:         domainTask.NormalizeTaskType(domainTask.TaskType(item.TaskType)),
		ExitCode:     item.ExitCode,
		ErrorMessage: item.Error,
		HasOutput:    item.HasOutput,
		HasParams:    len(item.FormData) > 0,
		Cmd:          item.Cmd,
	}
	if startedAt := parseLogTime(item.StartedAt); !startedAt.IsZero() {
		task.CreatedAt = startedAt
		task.StartedAt = &startedAt
	}
	if endedAt := parseLogTime(item.EndedAt); !endedAt.IsZero() {
		task.EndedAt = &endedAt
	}
	return task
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
	if domainTask.NormalizeTaskType(task.Type) == domainTask.TaskTypeInteractive {
		return fmt.Errorf("interactive tasks are stopped from their terminal window")
	}

	oldStatus := task.Status
	s.transitionTaskStatus(id, domainTask.Cancelling)

	if err := s.runner.Cancel(id); err != nil {
		slog.Warn("cancel task: cancel process failed", "id", id, "error", err)
	}

	s.appendSystemOutput(id, "Task cancelling...")
	if s.logs != nil {
		_ = s.logs.LogApp(logging.AppRecord{
			Level:     logging.LevelInfo,
			Event:     logging.EventTaskCancel,
			Msg:       "task cancel requested",
			RunningID: id,
			PluginID:  task.PluginID,
		})
	}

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
	if domainTask.NormalizeTaskType(task.Type) == domainTask.TaskTypeInteractive {
		return fmt.Errorf("interactive tasks are stopped from their terminal window")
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
	if s.logs != nil {
		_ = s.logs.LogApp(logging.AppRecord{
			Level:     logging.LevelWarn,
			Event:     logging.EventTaskStop,
			Msg:       "task stop requested",
			RunningID: id,
			PluginID:  task.PluginID,
		})
	}

	s.eventBus.Publish(events.TaskStatusChanged{
		TaskID:    id,
		OldStatus: string(oldStatus),
		NewStatus: string(domainTask.Stopping),
	})

	return nil
}

// DeleteTask deletes a task from the live list and appends a tombstone line so it stays hidden
// after a restart. The output file is kept until the retention sweep removes it.
func (s *Service) DeleteTask(id string) error {
	if err := s.tasks.Delete(id); err != nil {
		slog.Warn("delete task: failed", "id", id, "error", err)
	}
	if s.logs != nil {
		if err := s.logs.LogTask(logging.TaskRecord{
			Level:     logging.LevelInfo,
			Event:     logging.EventTaskDeleted,
			Msg:       "task deleted",
			RunningID: id,
		}); err != nil {
			slog.Warn("delete task: write tombstone failed", "id", id, "error", err)
		}
	}
	return nil
}

// DeleteAllTasks tombstones every finished task and returns how many were removed. Active tasks
// (created/queued/running/cancelling/stopping) are kept: they still have a live process.
func (s *Service) DeleteAllTasks() (int, error) {
	if s.logs == nil {
		tasks, err := s.tasks.List()
		if err != nil {
			return 0, fmt.Errorf("list tasks: %w", err)
		}
		count := 0
		for _, task := range tasks {
			if !task.Status.IsTerminal() {
				continue
			}
			if err := s.tasks.Delete(task.ID); err != nil {
				return count, fmt.Errorf("delete task %s: %w", task.ID, err)
			}
			count++
		}
		return count, nil
	}

	stored, _, err := s.logs.FoldTasks(1, 1<<30, "")
	if err != nil {
		return 0, fmt.Errorf("list tasks: %w", err)
	}
	count := 0
	for _, item := range stored {
		if !domainTask.TaskStatus(item.Status).IsTerminal() {
			continue
		}
		if err := s.DeleteTask(item.RunningID); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

// GetTaskOutput returns the output of one run, read from output.log and decompressed. Lines carry
// no per-line timestamp; the run start time is used for every line.
func (s *Service) GetTaskOutput(taskID string) ([]output.OutputEvent, error) {
	if s.logs == nil {
		return nil, fmt.Errorf("output for task %s not found", taskID)
	}
	stored, err := s.logs.FindOutputAny(taskID)
	if err != nil {
		return nil, fmt.Errorf("output for task %s not found: %w", taskID, err)
	}
	stdout, stderr, err := stored.Decoded()
	if err != nil {
		return nil, err
	}
	startedAt := parseLogTime(stored.StartedAt)

	result := make([]output.OutputEvent, 0)
	appendLines := func(text, source string) {
		if text == "" {
			return
		}
		for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
			line = strings.TrimSuffix(line, "\r")
			result = append(result, output.OutputEvent{
				TaskID:    taskID,
				Timestamp: startedAt,
				Source:    output.OutputSource(source),
				Level:     output.InfoLevel,
				Message:   line,
			})
		}
	}
	appendLines(stdout, string(output.StdoutSource))
	appendLines(stderr, string(output.StderrSource))
	return result, nil
}

func parseLogTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(logging.TimeLayout, value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

// rawStreams holds the two raw output files of one run.
type rawStreams struct {
	stdout       io.WriteCloser
	stderr       io.WriteCloser
	stdoutWriter io.Writer
	stderrWriter io.Writer
	stdoutBuf    *bufio.Writer
	stderrBuf    *bufio.Writer
}

func (r *rawStreams) close() {
	if r.stdoutBuf != nil {
		_ = r.stdoutBuf.Flush()
	}
	if r.stderrBuf != nil {
		_ = r.stderrBuf.Flush()
	}
	if r.stdout != nil {
		_ = r.stdout.Close()
	}
	if r.stderr != nil {
		_ = r.stderr.Close()
	}
}

func (s *Service) beginRaw(pluginID, runningID string) *rawStreams {
	if s.logs == nil {
		return nil
	}
	raw := &rawStreams{}
	if writer, err := s.logs.BeginRaw(pluginID, runningID, "stdout"); err == nil {
		raw.stdout = writer
		raw.stdoutBuf = bufio.NewWriterSize(writer, 64*1024)
		raw.stdoutWriter = raw.stdoutBuf
	} else {
		slog.Warn("open raw stdout", "pluginId", pluginID, "error", err)
	}
	if writer, err := s.logs.BeginRaw(pluginID, runningID, "stderr"); err == nil {
		raw.stderr = writer
		raw.stderrBuf = bufio.NewWriterSize(writer, 64*1024)
		raw.stderrWriter = raw.stderrBuf
	} else {
		slog.Warn("open raw stderr", "pluginId", pluginID, "error", err)
	}
	return raw
}

func (s *Service) takeRaw(taskID string) *rawStreams {
	s.rawsMu.Lock()
	defer s.rawsMu.Unlock()
	raw := s.raws[taskID]
	delete(s.raws, taskID)
	return raw
}
