package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestParsePositiveInt64(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		field     string
		want      int64
		wantError bool
	}{
		{
			name:  "valid positive integer",
			value: "100",
			field: "account ID",
			want:  100,
		},
		{
			name:  "valid large integer",
			value: "999999999",
			field: "amount",
			want:  999999999,
		},
		{
			name:      "zero is rejected",
			value:     "0",
			field:     "account ID",
			wantError: true,
		},
		{
			name:      "negative number is rejected",
			value:     "-50",
			field:     "amount",
			wantError: true,
		},
		{
			name:      "non-numeric input is rejected",
			value:     "hello",
			field:     "account ID",
			wantError: true,
		},
		{
			name:      "empty input is rejected",
			value:     "",
			field:     "amount",
			wantError: true,
		},
		{
			name:      "decimal input is rejected",
			value:     "10.5",
			field:     "amount",
			wantError: true,
		},
		{
			name:      "integer overflow is rejected",
			value:     "999999999999999999999999",
			field:     "amount",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parsePositiveInt64(tt.value, tt.field)

			if tt.wantError {
				if err == nil {
					t.Fatalf("expected an error, got nil")
				}

				if got != 0 {
					t.Errorf("expected zero on error, got %d", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("expected %d, got %d", tt.want, got)
			}
		})
	}
}

func TestIsDeadlock(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "PostgreSQL deadlock error",
			err:  &pgconn.PgError{Code: "40P01"},
			want: true,
		},
		{
			name: "wrapped PostgreSQL deadlock error",
			err: fmt.Errorf(
				"transaction failed: %w",
				&pgconn.PgError{Code: "40P01"},
			),
			want: true,
		},
		{
			name: "unique violation is not a deadlock",
			err:  &pgconn.PgError{Code: "23505"},
			want: false,
		},
		{
			name: "ordinary application error",
			err:  errors.New("insufficient funds"),
			want: false,
		},
		{
			name: "nil error",
			err:  nil,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDeadlock(tt.err)

			if got != tt.want {
				t.Errorf("expected %t, got %t", tt.want, got)
			}
		})
	}
}

func newMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create mock database: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db, mock
}

func TestWithDeadlockRetrySuccess(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectCommit()

	attempts := 0

	err := withDeadlockRetry(
		context.Background(),
		db,
		func(tx *sql.Tx) error {
			attempts++
			return nil
		},
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled database expectations: %v", err)
	}
}

func TestWithDeadlockRetryRetriesSuccessfully(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectRollback()

	mock.ExpectBegin()
	mock.ExpectCommit()

	attempts := 0

	err := withDeadlockRetry(
		context.Background(),
		db,
		func(tx *sql.Tx) error {
			attempts++

			if attempts == 1 {
				return &pgconn.PgError{Code: "40P01"}
			}

			return nil
		},
	)

	if err != nil {
		t.Fatalf("expected retry to succeed, got: %v", err)
	}

	if attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled database expectations: %v", err)
	}
}

func TestWithDeadlockRetryDoesNotRetryOrdinaryError(t *testing.T) {
	db, mock := newMockDB(t)

	mock.ExpectBegin()
	mock.ExpectRollback()

	ordinaryErr := errors.New("insufficient funds")
	attempts := 0

	err := withDeadlockRetry(
		context.Background(),
		db,
		func(tx *sql.Tx) error {
			attempts++
			return ordinaryErr
		},
	)

	if !errors.Is(err, ordinaryErr) {
		t.Errorf("expected original error, got: %v", err)
	}

	if attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled database expectations: %v", err)
	}
}

func TestWithDeadlockRetryExhaustsAttempts(t *testing.T) {
	db, mock := newMockDB(t)

	for i := 0; i < maxDeadlockRetries; i++ {
		mock.ExpectBegin()
		mock.ExpectRollback()
	}

	attempts := 0

	err := withDeadlockRetry(
		context.Background(),
		db,
		func(tx *sql.Tx) error {
			attempts++
			return &pgconn.PgError{Code: "40P01"}
		},
	)

	if err == nil {
		t.Fatal("expected an error after exhausting retries")
	}

	if attempts != maxDeadlockRetries {
		t.Errorf(
			"expected %d attempts, got %d",
			maxDeadlockRetries,
			attempts,
		)
	}

	if !errors.Is(err, &pgconn.PgError{Code: "40P01"}) {
		var pgErr *pgconn.PgError

		if !errors.As(err, &pgErr) || pgErr.Code != "40P01" {
			t.Errorf("expected wrapped deadlock error, got: %v", err)
		}
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unfulfilled database expectations: %v", err)
	}
}
