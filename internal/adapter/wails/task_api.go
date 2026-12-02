package wails

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/gududege/tool-center/internal/application/task"
	domainTask "github.com/gududege/tool-center/internal/domain/task"
)

// TaskApi provides task-related APIs
type TaskApi struct {
	service *task.Service
}

// NewTaskApi creates the task API
func NewTaskApi(service *task.Service) *TaskApi {
	return &TaskApi{service: service}
}

// RunPlugin runs a plugin
func (a *TaskApi) RunPlugin(req RunPluginRequest) (*RunPluginResponse, error) {
	slog.Info("RunPlugin called", "pluginId", req.PluginID, "tabName", req.TabName)
	taskID, err := a.service.RunPluginWithOptions(req.PluginID, req.FormData, task.RunOptions{
		TabName:         req.TabName,
		Cmd:             req.Cmd,
		Params:          req.Params,
		SensitiveFields: req.SensitiveFields,
		Interactive:     req.Interactive,
	})
	if err != nil {
		slog.Error("RunPlugin failed", "pluginId", req.PluginID, "error", err)
		return nil, fmt.Errorf("run plugin: %w", err)
	}
	slog.Info("RunPlugin started", "pluginId", req.PluginID, "taskId", taskID)
	return &RunPluginResponse{TaskID: taskID}, nil
}

// GetTask returns a single task
func (a *TaskApi) GetTask(taskID string) (*TaskDto, error) {
	t, err := a.service.GetTask(taskID)
	if err != nil {
		return nil, fmt.Errorf("get task: %w", err)
	}
	dto := taskToDto(t)
	return &dto, nil
}

// GetTasks returns all tasks (folded task.log entries, newest first).
func (a *TaskApi) GetTasks() ([]TaskDto, error) {
	tasks, err := a.service.ListTasks()
	if err != nil {
		return nil, fmt.Errorf("get tasks: %w", err)
	}

	dtos := make([]TaskDto, 0, len(tasks))
	for _, t := range tasks {
		dtos = append(dtos, taskToDto(t))
	}
	return dtos, nil
}

// GetTaskPage returns one page of the persisted task list. search filters by plugin id, tab name
// and command (case-insensitive substring).
func (a *TaskApi) GetTaskPage(page, pageSize int, search string) (*TaskPageDto, error) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	tasks, total, err := a.service.TaskPage(page, pageSize, search)
	if err != nil {
		return nil, fmt.Errorf("get task page: %w", err)
	}
	dtos := make([]TaskDto, 0, len(tasks))
	for _, t := range tasks {
		dtos = append(dtos, taskToDto(t))
	}
	return &TaskPageDto{Tasks: dtos, Total: total, Page: page, PageSize: pageSize}, nil
}

// DeleteAllTasks removes every finished task from the list. Running tasks are kept.
func (a *TaskApi) DeleteAllTasks() (*DeleteAllTasksResponse, error) {
	count, err := a.service.DeleteAllTasks()
	if err != nil {
		return nil, fmt.Errorf("delete all tasks: %w", err)
	}
	return &DeleteAllTasksResponse{Deleted: count}, nil
}

// GetTaskParams returns the sanitized parameter snapshot stored with a task (used by rerun).
func (a *TaskApi) GetTaskParams(taskID string) (*TaskParamsDto, error) {
	params, err := a.service.GetTaskParams(taskID)
	if err != nil {
		return nil, fmt.Errorf("get task params: %w", err)
	}
	return &TaskParamsDto{
		TaskID:          params.TaskID,
		PluginID:        params.PluginID,
		TaskType:        string(params.TaskType),
		FormData:        params.FormData,
		SensitiveFields: params.SensitiveFields,
	}, nil
}

// GetTaskOutputDetail returns the decompressed stdout/stderr of one run plus its task metadata.
func (a *TaskApi) GetTaskOutputDetail(runningID string) (*TaskOutputDetailDto, error) {
	detail, err := a.service.TaskOutputDetail(runningID)
	if err != nil {
		return nil, fmt.Errorf("get task output: %w", err)
	}
	return &TaskOutputDetailDto{
		RunningID:       detail.RunningID,
		PluginID:        detail.PluginID,
		Cmd:             detail.Cmd,
		Status:          detail.Status,
		StartedAt:       detail.StartedAt,
		ExitCode:        detail.ExitCode,
		DurationMs:      detail.DurationMs,
		Stdout:          detail.Stdout,
		Stderr:          detail.Stderr,
		StdoutTruncated: detail.StdoutTruncated,
		StderrTruncated: detail.StderrTruncated,
		HasOutput:       detail.HasOutput,
	}, nil
}

// CancelTask cancels a task (graceful: Ctrl+C -> 5min -> Kill)
func (a *TaskApi) CancelTask(taskID string) (*CancelTaskResponse, error) {
	if err := a.service.CancelTask(taskID); err != nil {
		return &CancelTaskResponse{Success: false}, fmt.Errorf("cancel task: %w", err)
	}
	return &CancelTaskResponse{Success: true}, nil
}

// StopTask force-stops a task (immediate Kill)
func (a *TaskApi) StopTask(taskID string) (*StopTaskResponse, error) {
	if err := a.service.StopTask(taskID); err != nil {
		return &StopTaskResponse{Success: false}, fmt.Errorf("stop task: %w", err)
	}
	return &StopTaskResponse{Success: true}, nil
}

// DeleteTask deletes a task
func (a *TaskApi) DeleteTask(taskID string) (*DeleteTaskResponse, error) {
	if err := a.service.DeleteTask(taskID); err != nil {
		return &DeleteTaskResponse{Success: false}, fmt.Errorf("delete task: %w", err)
	}
	return &DeleteTaskResponse{Success: true}, nil
}

// GetTaskOutput returns the task output
func (a *TaskApi) GetTaskOutput(taskID string) ([]OutputEventDto, error) {
	events, err := a.service.GetTaskOutput(taskID)
	if err != nil {
		return nil, fmt.Errorf("get task output: %w", err)
	}

	dtos := make([]OutputEventDto, 0, len(events))
	for _, e := range events {
		dtos = append(dtos, OutputEventDto{
			TaskID:    e.TaskID,
			Timestamp: e.Timestamp.Format(time.RFC3339Nano),
			Level:     string(e.Level),
			Source:    string(e.Source),
			Message:   e.Message,
		})
	}
	return dtos, nil
}

func taskToDto(t *domainTask.Task) TaskDto {
	dto := TaskDto{
		ID:        t.ID,
		PluginID:  t.PluginID,
		Status:    string(t.Status),
		TaskType:  string(domainTask.NormalizeTaskType(t.Type)),
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
		ExitCode:  t.ExitCode,
		HasOutput: t.HasOutput,
		HasParams: t.HasParams,
		Cmd:       t.Cmd,
	}
	if !t.CreatedAt.IsZero() {
		dto.CreatedAt = t.CreatedAt.Format(time.RFC3339)
	} else {
		dto.CreatedAt = ""
	}
	if t.StartedAt != nil {
		dto.StartedAt = t.StartedAt.Format(time.RFC3339)
	}
	if t.EndedAt != nil {
		dto.EndedAt = t.EndedAt.Format(time.RFC3339)
	}
	return dto
}
