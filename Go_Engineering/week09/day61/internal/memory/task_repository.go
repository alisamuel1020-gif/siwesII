package memory

import (
	"context"
	"errors"
	"sync"

	"go-project-architecture-lab/internal/task"
	"go-project-architecture-lab/internal/taskservice"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository struct {
	mu    sync.RWMutex
	tasks map[string]task.Task
}

func NewTaskRepository() *TaskRepository {
	return &TaskRepository{
		tasks: make(map[string]task.Task),
	}
}

func (r *TaskRepository) Save(ctx context.Context, item task.Task) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.tasks[item.ID] = item

	return nil
}

func (r *TaskRepository) FindByID(ctx context.Context, id string) (task.Task, error) {
	if err := ctx.Err(); err != nil {
		return task.Task{}, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	item, exists := r.tasks[id]
	if !exists {
		return task.Task{}, ErrTaskNotFound
	}

	return item, nil
}

func (r *TaskRepository) List(ctx context.Context) ([]task.Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	items := make([]task.Task, 0, len(r.tasks))

	for _, item := range r.tasks {
		items = append(items, item)
	}

	return items, nil
}

var _ taskservice.Repository = (*TaskRepository)(nil)
