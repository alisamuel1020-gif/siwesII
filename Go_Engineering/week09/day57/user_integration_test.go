package integration

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func setupUserRepository(t *testing.T) (*UserRepository, context.Context) {
	t.Helper()

	db, _ := startPostgresContainer(t)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

	t.Cleanup(cancel)

	if err := createTestSchema(ctx, db); err != nil {
		t.Fatalf("create test schema: %v", err)
	}

	return NewUserRepository(db), ctx
}

func TestUserRepositoryCreateAndGetByID(t *testing.T) {
	repository, ctx := setupUserRepository(t)

	created, err := repository.Create(
		ctx,
		"Ada Lovelace",
		"ada@example.com",
	)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if created.ID <= 0 {
		t.Fatalf("expected generated ID, got %d", created.ID)
	}

	if created.Name != "Ada Lovelace" {
		t.Errorf("expected name %q, got %q", "Ada Lovelace", created.Name)
	}

	if created.Email != "ada@example.com" {
		t.Errorf("expected email %q, got %q", "ada@example.com", created.Email)
	}

	if created.CreatedAt.IsZero() {
		t.Error("expected database-generated creation timestamp")
	}

	found, err := repository.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get user by ID: %v", err)
	}

	if found.ID != created.ID ||
		found.Name != created.Name ||
		found.Email != created.Email {
		t.Errorf("retrieved user does not match created user: got %+v", found)
	}
}

func TestUserRepositoryList(t *testing.T) {
	repository, ctx := setupUserRepository(t)

	expected := []struct {
		name  string
		email string
	}{
		{"Ada Lovelace", "ada@example.com"},
		{"Grace Hopper", "grace@example.com"},
		{"Alan Turing", "alan@example.com"},
	}

	for _, item := range expected {
		if _, err := repository.Create(ctx, item.name, item.email); err != nil {
			t.Fatalf("create user %q: %v", item.name, err)
		}
	}

	users, err := repository.List(ctx)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}

	if len(users) != len(expected) {
		t.Fatalf("expected %d users, got %d", len(expected), len(users))
	}

	for i, item := range expected {
		if users[i].Name != item.name {
			t.Errorf("user %d: expected name %q, got %q", i, item.name, users[i].Name)
		}

		if users[i].Email != item.email {
			t.Errorf("user %d: expected email %q, got %q", i, item.email, users[i].Email)
		}
	}
}

func TestUserRepositoryDelete(t *testing.T) {
	repository, ctx := setupUserRepository(t)

	created, err := repository.Create(
		ctx,
		"Grace Hopper",
		"grace@example.com",
	)
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := repository.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}

	_, err = repository.GetByID(ctx, created.ID)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound after deletion, got %v", err)
	}
}

func TestUserRepositoryReturnsNotFound(t *testing.T) {
	repository, ctx := setupUserRepository(t)

	_, err := repository.GetByID(ctx, 999999)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}

	err = repository.Delete(ctx, 999999)
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound when deleting missing user, got %v", err)
	}
}

func TestUserRepositoryRejectsDuplicateEmail(t *testing.T) {
	repository, ctx := setupUserRepository(t)

	if _, err := repository.Create(ctx, "Ada Lovelace", "ada@example.com"); err != nil {
		t.Fatalf("create first user: %v", err)
	}

	_, err := repository.Create(ctx, "Another Ada", "ada@example.com")
	if err == nil {
		t.Fatal("expected duplicate email insertion to fail")
	}

	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf("expected PostgreSQL error, got %T: %v", err, err)
	}

	if postgresError.Code != "23505" {
		t.Errorf(
			"expected PostgreSQL unique violation code 23505, got %s",
			postgresError.Code,
		)
	}

	t.Logf(
		"PostgreSQL error code: %s, constraint: %s",
		postgresError.Code,
		postgresError.ConstraintName,
	)
}
