package task

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyTitle = errors.New("task title cannot be empty")
	ErrInvalidID  = errors.New("task ID cannot be empty")
)

type Task struct {
	ID        string
	Title     string
	Completed bool
	CreatedAt time.Time
}

func New(id, title string) (Task, error) {
	id = strings.TrimSpace(id)
	title = strings.TrimSpace(title)

	if id == "" {
		return Task{}, ErrInvalidID
	}

	if title == "" {
		return Task{}, ErrEmptyTitle
	}

	return Task{
		ID:        id,
		Title:     title,
		CreatedAt: time.Now().UTC(),
	}, nil
}

func (t *Task) Complete() {
	t.Completed = true
}
