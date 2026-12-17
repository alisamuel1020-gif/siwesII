package taskservice

import (
	"context"

	"go-project-architecture-lab/internal/task"
)

type Repository interface {
	Save(ctx context.Context, item task.Task) error
	FindByID(ctx context.Context, id string) (task.Task, error)
	List(ctx context.Context) ([]task.Task, error)
}
