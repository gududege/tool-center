package wails

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/cli-tool-center/tool-center/internal/application/task"
	domainTask "github.com/cli-tool-center/tool-center/internal/domain/task"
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
	slog.Info("RunPlugin called", "pluginId", req.PluginID, "formData", req.FormData)
	taskID, err := a.service.RunPlugin(req.PluginID, req.FormData)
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

// GetTasks returns all tasks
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
		CreatedAt: t.CreatedAt.Format(time.RFC3339),
	}
	if t.StartedAt != nil {
		dto.StartedAt = t.StartedAt.Format(time.RFC3339)
	}
	if t.EndedAt != nil {
		dto.EndedAt = t.EndedAt.Format(time.RFC3339)
	}
	return dto
}
