package taskservice

import (
	"context"
	"errors"
	"testing"

	"go-project-architecture-lab/internal/task"
)

var errStorageFailure = errors.New("storage failure")

type fakeRepository struct {
	tasks map[string]task.Task
	err   error
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		tasks: make(map[string]task.Task),
	}
}

func (f *fakeRepository) Save(ctx context.Context, item task.Task) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if f.err != nil {
		return f.err
	}

	f.tasks[item.ID] = item
	return nil
}

func (f *fakeRepository) FindByID(ctx context.Context, id string) (task.Task, error) {
	if err := ctx.Err(); err != nil {
		return task.Task{}, err
	}

	if f.err != nil {
		return task.Task{}, f.err
	}

	item, exists := f.tasks[id]
	if !exists {
		return task.Task{}, errors.New("task not found")
	}

	return item, nil
}

func (f *fakeRepository) List(ctx context.Context) ([]task.Task, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if f.err != nil {
		return nil, f.err
	}

	items := make([]task.Task, 0, len(f.tasks))

	for _, item := range f.tasks {
		items = append(items, item)
	}

	return items, nil
}

var _ Repository = (*fakeRepository)(nil)

func TestNewServiceRejectsNilRepository(t *testing.T) {
	service, err := NewService(nil)

	if !errors.Is(err, ErrInvalidRepository) {
		t.Fatalf("NewService() error = %v, want %v", err, ErrInvalidRepository)
	}

	if service != nil {
		t.Error("NewService() should return nil service for nil repository")
	}
}

func TestCreateTask(t *testing.T) {
	repo := newFakeRepository()

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	created, err := service.CreateTask(context.Background(), "task-1", "Learn dependency injection")
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if created.ID != "task-1" {
		t.Errorf("ID = %q, want task-1", created.ID)
	}

	if created.Title != "Learn dependency injection" {
		t.Errorf("Title = %q, want Learn dependency injection", created.Title)
	}

	if _, exists := repo.tasks["task-1"]; !exists {
		t.Error("CreateTask() did not save task")
	}
}

func TestCreateTaskRejectsInvalidInput(t *testing.T) {
	service, err := NewService(newFakeRepository())
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	_, err = service.CreateTask(context.Background(), "task-1", "   ")

	if !errors.Is(err, task.ErrEmptyTitle) {
		t.Errorf("CreateTask() error = %v, want %v", err, task.ErrEmptyTitle)
	}
}

func TestCreateTaskWrapsRepositoryError(t *testing.T) {
	repo := newFakeRepository()
	repo.err = errStorageFailure

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	_, err = service.CreateTask(context.Background(), "task-1", "Learn Go")

	if !errors.Is(err, errStorageFailure) {
		t.Errorf("CreateTask() error = %v, want wrapped storage error", err)
	}
}

func TestGetTask(t *testing.T) {
	repo := newFakeRepository()

	expected, err := task.New("task-1", "Learn Go")
	if err != nil {
		t.Fatalf("task.New() error = %v", err)
	}

	repo.tasks[expected.ID] = expected

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	got, err := service.GetTask(context.Background(), expected.ID)
	if err != nil {
		t.Fatalf("GetTask() error = %v", err)
	}

	if got != expected {
		t.Errorf("GetTask() = %+v, want %+v", got, expected)
	}
}

func TestListTasks(t *testing.T) {
	repo := newFakeRepository()

	for i := 1; i <= 2; i++ {
		item, err := task.New(
			string(rune('0'+i)),
			"Learn Go",
		)
		if err != nil {
			t.Fatalf("task.New() error = %v", err)
		}

		repo.tasks[item.ID] = item
	}

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	items, err := service.ListTasks(context.Background())
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}

	if len(items) != 2 {
		t.Errorf("ListTasks() returned %d tasks, want 2", len(items))
	}
}

func TestCompleteTask(t *testing.T) {
	repo := newFakeRepository()

	created, err := task.New("task-1", "Learn Go")
	if err != nil {
		t.Fatalf("task.New() error = %v", err)
	}

	repo.tasks[created.ID] = created

	service, err := NewService(repo)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	completed, err := service.CompleteTask(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("CompleteTask() error = %v", err)
	}

	if !completed.Completed {
		t.Error("CompleteTask() should mark task as completed")
	}

	stored, exists := repo.tasks[created.ID]
	if !exists {
		t.Fatal("completed task was not saved")
	}

	if !stored.Completed {
		t.Error("repository still contains an incomplete task")
	}
}

func TestNewServiceRejectsTypedNilRepository(t *testing.T) {
	var repo *fakeRepository

	service, err := NewService(repo)

	if !errors.Is(err, ErrInvalidRepository) {
		t.Fatalf("NewService() error = %v, want %v", err, ErrInvalidRepository)
	}

	if service != nil {
		t.Error("NewService() should return nil service for typed nil repository")
	}
}
