package repositories

import (
	"fmt"
	"slices"
	"sync"

	"github.com/cli-tool-center/tool-center/internal/domain/task"
)

// MemoryTaskRepository is an in-memory task repository implementation
type MemoryTaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]*task.Task
}

// NewMemoryTaskRepository creates an in-memory task repository
func NewMemoryTaskRepository() *MemoryTaskRepository {
	return &MemoryTaskRepository{
		tasks: make(map[string]*task.Task),
	}
}

// Get returns a task by ID
func (r *MemoryTaskRepository) Get(id string) (*task.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tasks[id]
	if !ok {
		return nil, fmt.Errorf("task %s not found", id)
	}
	return t, nil
}

// List returns all tasks
func (r *MemoryTaskRepository) List() ([]*task.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*task.Task, 0, len(r.tasks))
	for _, t := range r.tasks {
		result = append(result, t)
	}
	slices.SortFunc(result, func(a, b *task.Task) int {
		return b.CreatedAt.Compare(a.CreatedAt)
	})
	return result, nil
}

// Save saves a task
func (r *MemoryTaskRepository) Save(t *task.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[t.ID] = t
	return nil
}

// Delete deletes a task
func (r *MemoryTaskRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.tasks, id)
	return nil
}
