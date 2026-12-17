package taskservice

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"go-project-architecture-lab/internal/task"
)

var ErrInvalidRepository = errors.New("task repository cannot be nil")

type Service struct {
	repo Repository
}

func NewService(repo Repository) (*Service, error) {
	if repo == nil {
		return nil, ErrInvalidRepository
	}

	value := reflect.ValueOf(repo)

	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface,
		reflect.Map, reflect.Pointer, reflect.Slice:
		if value.IsNil() {
			return nil, ErrInvalidRepository
		}
	}

	return &Service{
		repo: repo,
	}, nil
}

func (s *Service) CreateTask(ctx context.Context, id, title string) (task.Task, error) {
	item, err := task.New(id, title)
	if err != nil {
		return task.Task{}, err
	}

	if err := s.repo.Save(ctx, item); err != nil {
		return task.Task{}, fmt.Errorf("save task: %w", err)
	}

	return item, nil
}

func (s *Service) GetTask(ctx context.Context, id string) (task.Task, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return task.Task{}, fmt.Errorf("get task: %w", err)
	}

	return item, nil
}

func (s *Service) ListTasks(ctx context.Context) ([]task.Task, error) {
	items, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}

	return items, nil
}

func (s *Service) CompleteTask(ctx context.Context, id string) (task.Task, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return task.Task{}, fmt.Errorf("find task to complete: %w", err)
	}

	item.Complete()

	if err := s.repo.Save(ctx, item); err != nil {
		return task.Task{}, fmt.Errorf("save completed task: %w", err)
	}

	return item, nil
}
