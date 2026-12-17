package integration

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func newTestRepository(t *testing.T) (*sql.DB, *UserRepository, context.Context) {
	t.Helper()

	db := openTestDB(t)
	repo := NewUserRepository(db)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)

	return db, repo, ctx
}

func TestCreateAndGetUser(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	created, err := repo.CreateUser(ctx, "Ada Lovelace", "ada@example.com")
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	if created.ID <= 0 {
		t.Fatalf("expected a generated ID, got %d", created.ID)
	}

	if created.Name != "Ada Lovelace" {
		t.Errorf("name = %q, want %q", created.Name, "Ada Lovelace")
	}

	if created.Email != "ada@example.com" {
		t.Errorf("email = %q, want %q", created.Email, "ada@example.com")
	}

	if created.CreatedAt.IsZero() {
		t.Fatal("expected CreatedAt to be populated")
	}

	fetched, err := repo.GetUserByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("GetUserByID() error = %v", err)
	}

	if fetched.ID != created.ID {
		t.Errorf("fetched ID = %d, want %d", fetched.ID, created.ID)
	}

	if fetched.Name != created.Name {
		t.Errorf("fetched name = %q, want %q", fetched.Name, created.Name)
	}

	if fetched.Email != created.Email {
		t.Errorf("fetched email = %q, want %q", fetched.Email, created.Email)
	}
}

func TestListUsers(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	first, err := repo.CreateUser(ctx, "Grace Hopper", "grace@example.com")
	if err != nil {
		t.Fatalf("create first user: %v", err)
	}

	second, err := repo.CreateUser(ctx, "Alan Turing", "alan@example.com")
	if err != nil {
		t.Fatalf("create second user: %v", err)
	}

	users, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("got %d users, want 2", len(users))
	}

	if users[0].ID != first.ID {
		t.Errorf("first user ID = %d, want %d", users[0].ID, first.ID)
	}

	if users[1].ID != second.ID {
		t.Errorf("second user ID = %d, want %d", users[1].ID, second.ID)
	}
}

func TestUpdateUserEmail(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	created, err := repo.CreateUser(ctx, "Katherine Johnson", "katherine@example.com")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	updated, err := repo.UpdateUserEmail(ctx, created.ID, "kj@example.com")
	if err != nil {
		t.Fatalf("UpdateUserEmail() error = %v", err)
	}

	if updated.Email != "kj@example.com" {
		t.Errorf("updated email = %q, want %q", updated.Email, "kj@example.com")
	}

	if updated.ID != created.ID {
		t.Errorf("updated ID = %d, want %d", updated.ID, created.ID)
	}
}

func TestDeleteUser(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	created, err := repo.CreateUser(ctx, "Linus Torvalds", "linus@example.com")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	if err := repo.DeleteUser(ctx, created.ID); err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	_, err = repo.GetUserByID(ctx, created.ID)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("GetUserByID() error = %v, want ErrUserNotFound", err)
	}

	err = repo.DeleteUser(ctx, created.ID)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("second DeleteUser() error = %v, want ErrUserNotFound", err)
	}
}

func TestGetAndUpdateMissingUser(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	_, err := repo.GetUserByID(ctx, 999999)
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("GetUserByID() error = %v, want ErrUserNotFound", err)
	}

	_, err = repo.UpdateUserEmail(ctx, 999999, "missing@example.com")
	if !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("UpdateUserEmail() error = %v, want ErrUserNotFound", err)
	}
}

func TestCreateUserRejectsDuplicateEmail(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	_, err := repo.CreateUser(ctx, "First User", "duplicate@example.com")
	if err != nil {
		t.Fatalf("create first user: %v", err)
	}

	_, err = repo.CreateUser(ctx, "Second User", "duplicate@example.com")
	if err == nil {
		t.Fatal("expected duplicate email to fail")
	}

	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf("expected PostgreSQL error, got %T: %v", err, err)
	}

	if postgresError.Code != "23505" {
		t.Errorf("PostgreSQL error code = %q, want 23505", postgresError.Code)
	}
}

func TestCreateUserRejectsNullName(t *testing.T) {
	db, _, ctx := newTestRepository(t)

	_, err := db.ExecContext(
		ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2)",
		nil,
		"null-name@example.com",
	)
	if err == nil {
		t.Fatal("expected NULL name to violate the NOT NULL constraint")
	}

	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		t.Fatalf("expected PostgreSQL error, got %T: %v", err, err)
	}

	if postgresError.Code != "23502" {
		t.Errorf("PostgreSQL error code = %q, want 23502", postgresError.Code)
	}
}

func TestTransactionRollback(t *testing.T) {
	db, repo, ctx := newTestRepository(t)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin transaction: %v", err)
	}

	_, err = tx.ExecContext(
		ctx,
		"INSERT INTO users (name, email) VALUES ($1, $2)",
		"Temporary User",
		"temporary@example.com",
	)
	if err != nil {
		_ = tx.Rollback()
		t.Fatalf("insert inside transaction: %v", err)
	}

	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback transaction: %v", err)
	}

	users, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("list users after rollback: %v", err)
	}

	if len(users) != 0 {
		t.Fatalf("got %d users after rollback, want 0", len(users))
	}
}

func TestDatabaseConnection(t *testing.T) {
	db := openTestDB(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var databaseName string
	err := db.QueryRowContext(ctx, "SELECT current_database()").Scan(&databaseName)
	if err != nil {
		t.Fatalf("query current database: %v", err)
	}

	if databaseName != expectedTestDatabase {
		t.Fatalf(
			"connected to %q, want %q",
			databaseName,
			expectedTestDatabase,
		)
	}

}

func TestTestDatabaseStartsEmpty(t *testing.T) {
	_, repo, ctx := newTestRepository(t)

	users, err := repo.ListUsers(ctx)
	if err != nil {
		t.Fatalf("ListUsers() error = %v", err)
	}

	if len(users) != 0 {
		t.Fatalf("test database contains %d users at test start, want 0", len(users))
	}
}

func TestDatabaseConnectionPool(t *testing.T) {
	db := openTestDB(t)

	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("PingContext() error = %v", err)
	}

	stats := db.Stats()

	if stats.MaxOpenConnections != 5 {
		t.Errorf(
			"MaxOpenConnections = %d, want 5",
			stats.MaxOpenConnections,
		)
	}

	if stats.OpenConnections < 1 {
		t.Error("expected at least one open database connection")
	}
}
