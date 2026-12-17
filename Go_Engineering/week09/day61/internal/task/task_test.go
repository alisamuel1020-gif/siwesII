package task

import (
	"errors"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	created, err := New("task-1", "Learn Go architecture")
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	if created.ID != "task-1" {
		t.Errorf("ID = %q, want %q", created.ID, "task-1")
	}

	if created.Title != "Learn Go architecture" {
		t.Errorf("Title = %q, want %q", created.Title, "Learn Go architecture")
	}

	if created.Completed {
		t.Error("new task should not be completed")
	}

	if created.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}

	if created.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt location = %v, want UTC", created.CreatedAt.Location())
	}
}

func TestNewTrimsWhitespace(t *testing.T) {
	created, err := New(" task-1 ", "  Learn Go  ")
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	if created.ID != "task-1" {
		t.Errorf("ID = %q, want %q", created.ID, "task-1")
	}

	if created.Title != "Learn Go" {
		t.Errorf("Title = %q, want %q", created.Title, "Learn Go")
	}
}

func TestNewRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		title   string
		wantErr error
	}{
		{
			name:    "empty ID",
			id:      "",
			title:   "Learn Go",
			wantErr: ErrInvalidID,
		},
		{
			name:    "whitespace ID",
			id:      "   ",
			title:   "Learn Go",
			wantErr: ErrInvalidID,
		},
		{
			name:    "empty title",
			id:      "task-1",
			title:   "",
			wantErr: ErrEmptyTitle,
		},
		{
			name:    "whitespace title",
			id:      "task-1",
			title:   "   ",
			wantErr: ErrEmptyTitle,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.id, tt.title)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("New() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestComplete(t *testing.T) {
	created, err := New("task-1", "Learn Go")
	if err != nil {
		t.Fatalf("New() returned unexpected error: %v", err)
	}

	created.Complete()

	if !created.Completed {
		t.Error("Complete() should mark the task as completed")
	}
}
