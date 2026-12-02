package task

import (
	"strings"
	"testing"

	"github.com/gududege/tool-center/internal/domain/plugin"
	domainTask "github.com/gududege/tool-center/internal/domain/task"
)

func newLoggedService(t *testing.T) *Service {
	t.Helper()
	return NewService(
		&stubTaskRepo{tasks: make(map[string]*domainTask.Task)},
		&stubPluginRepo{plugins: map[string]*plugin.Plugin{"test-plugin": newStubPlugin()}},
		&stubRunner{started: make(map[string]bool)},
		&stubParamBuilder{},
		&eventCollector{},
		1000,
		nil,
		nil,
		newTestLogManager(t),
	)
}

func TestService_TaskPageReadsTaskLog(t *testing.T) {
	svc := newLoggedService(t)
	taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{
		TabName: "tab one",
		Cmd:     "echo --stub",
		Params:  map[string]any{"msg": "hello"},
	})
	if err != nil {
		t.Fatalf("RunPluginWithOptions: %v", err)
	}
	waitForTask(t, svc, taskID)

	tasks, total, err := svc.TaskPage(1, 10, "")
	if err != nil {
		t.Fatalf("TaskPage: %v", err)
	}
	if total != 1 || len(tasks) != 1 {
		t.Fatalf("total = %d, len = %d, want 1", total, len(tasks))
	}
	task := tasks[0]
	if task.ID != taskID || task.PluginID != "test-plugin" {
		t.Errorf("task = %+v", task)
	}
	if task.Status != domainTask.Completed {
		t.Errorf("status = %s, want completed", task.Status)
	}
	if !task.HasOutput || task.Cmd != "echo --stub" {
		t.Errorf("hasOutput/cmd = %v/%q", task.HasOutput, task.Cmd)
	}
	if !task.HasParams {
		t.Error("HasParams = false, want true for a task with a parameter snapshot")
	}

	params, err := svc.GetTaskParams(taskID)
	if err != nil {
		t.Fatalf("GetTaskParams: %v", err)
	}
	if params.PluginID != "test-plugin" || params.FormData["msg"] != "hello" {
		t.Errorf("params = %+v", params)
	}
}

func TestService_TaskOutputDetail(t *testing.T) {
	svc := newLoggedService(t)
	taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{Cmd: "echo --stub"})
	if err != nil {
		t.Fatalf("RunPluginWithOptions: %v", err)
	}
	waitForTask(t, svc, taskID)

	detail, err := svc.TaskOutputDetail(taskID)
	if err != nil {
		t.Fatalf("TaskOutputDetail: %v", err)
	}
	if !strings.Contains(detail.Stdout, "stub running") {
		t.Errorf("stdout = %q, want the stub line", detail.Stdout)
	}
	if detail.Cmd != "echo --stub" {
		t.Errorf("cmd = %q", detail.Cmd)
	}
	if detail.Status != string(domainTask.Completed) {
		t.Errorf("status = %q", detail.Status)
	}
}

func TestService_DeleteTaskWritesTombstone(t *testing.T) {
	svc := newLoggedService(t)
	taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{})
	if err != nil {
		t.Fatalf("RunPluginWithOptions: %v", err)
	}
	waitForTask(t, svc, taskID)

	if err := svc.DeleteTask(taskID); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	tasks, total, err := svc.TaskPage(1, 10, "")
	if err != nil {
		t.Fatalf("TaskPage: %v", err)
	}
	if total != 0 || len(tasks) != 0 {
		t.Fatalf("deleted task still listed: total=%d tasks=%+v", total, tasks)
	}
}

func TestService_DeleteAllTasks(t *testing.T) {
	svc := newLoggedService(t)
	for i := 0; i < 2; i++ {
		taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{})
		if err != nil {
			t.Fatalf("RunPluginWithOptions: %v", err)
		}
		waitForTask(t, svc, taskID)
	}

	count, err := svc.DeleteAllTasks()
	if err != nil {
		t.Fatalf("DeleteAllTasks: %v", err)
	}
	if count != 2 {
		t.Fatalf("deleted = %d, want 2", count)
	}
	tasks, total, err := svc.TaskPage(1, 10, "")
	if err != nil {
		t.Fatalf("TaskPage: %v", err)
	}
	if total != 0 || len(tasks) != 0 {
		t.Fatalf("tasks remain after delete all: total=%d tasks=%+v", total, tasks)
	}
}

func TestService_GetTaskFallsBackToLog(t *testing.T) {
	svc := newLoggedService(t)
	taskID, err := svc.RunPluginWithOptions("test-plugin", nil, RunOptions{})
	if err != nil {
		t.Fatalf("RunPluginWithOptions: %v", err)
	}
	waitForTask(t, svc, taskID)

	// Simulate a restart: the in-memory repository no longer knows the task.
	if err := svc.tasks.Delete(taskID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	task, err := svc.GetTask(taskID)
	if err != nil {
		t.Fatalf("GetTask: %v", err)
	}
	if task.ID != taskID || task.PluginID != "test-plugin" {
		t.Errorf("task = %+v", task)
	}
	if task.Status != domainTask.Completed {
		t.Errorf("status = %s", task.Status)
	}
}
