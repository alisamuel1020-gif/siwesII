package memory

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"go-project-architecture-lab/internal/task"
)

func TestSaveAndFindByID(t *testing.T) {
	repo := NewTaskRepository()
	ctx := context.Background()

	created, err := task.New("task-1", "Learn Go architecture")
	if err != nil {
		t.Fatalf("task.New() error = %v", err)
	}

	if err := repo.Save(ctx, created); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := repo.FindByID(ctx, "task-1")
	if err != nil {
		t.Fatalf("FindByID() error = %v", err)
	}

	if got != created {
		t.Errorf("FindByID() = %+v, want %+v", got, created)
	}
}

func TestFindByIDNotFound(t *testing.T) {
	repo := NewTaskRepository()

	_, err := repo.FindByID(context.Background(), "missing")

	if !errors.Is(err, ErrTaskNotFound) {
		t.Errorf("FindByID() error = %v, want %v", err, ErrTaskNotFound)
	}
}

func TestList(t *testing.T) {
	repo := NewTaskRepository()
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		item, err := task.New(fmt.Sprintf("task-%d", i), fmt.Sprintf("Task %d", i))
		if err != nil {
			t.Fatalf("task.New() error = %v", err)
		}

		if err := repo.Save(ctx, item); err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	items, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(items) != 3 {
		t.Errorf("List() returned %d tasks, want 3", len(items))
	}
}

func TestRepositoryRejectsCancelledContext(t *testing.T) {
	repo := NewTaskRepository()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	item, err := task.New("task-1", "Learn Go")
	if err != nil {
		t.Fatalf("task.New() error = %v", err)
	}

	if err := repo.Save(ctx, item); !errors.Is(err, context.Canceled) {
		t.Errorf("Save() error = %v, want context.Canceled", err)
	}

	if _, err := repo.FindByID(ctx, "task-1"); !errors.Is(err, context.Canceled) {
		t.Errorf("FindByID() error = %v, want context.Canceled", err)
	}

	if _, err := repo.List(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("List() error = %v, want context.Canceled", err)
	}
}

func TestConcurrentSaveAndRead(t *testing.T) {
	repo := NewTaskRepository()
	ctx := context.Background()

	const workers = 20

	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			item, err := task.New(fmt.Sprintf("task-%d", id), fmt.Sprintf("Task %d", id))
			if err != nil {
				t.Errorf("task.New() error = %v", err)
				return
			}

			if err := repo.Save(ctx, item); err != nil {
				t.Errorf("Save() error = %v", err)
				return
			}

			if _, err := repo.FindByID(ctx, item.ID); err != nil {
				t.Errorf("FindByID() error = %v", err)
			}
		}(i)
	}

	wg.Wait()

	items, err := repo.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(items) != workers {
		t.Errorf("List() returned %d tasks, want %d", len(items), workers)
	}
}
