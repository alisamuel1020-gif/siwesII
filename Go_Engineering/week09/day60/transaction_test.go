package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsRetryableTransactionError(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		retryable bool
	}{
		{
			name: "deadlock detected",
			err: &pgconn.PgError{
				Code: "40P01",
			},
			retryable: true,
		},
		{
			name: "serialization failure",
			err: &pgconn.PgError{
				Code: "40001",
			},
			retryable: true,
		},
		{
			name: "lock not available",
			err: &pgconn.PgError{
				Code: "55P03",
			},
			retryable: false,
		},
		{
			name: "query canceled",
			err: &pgconn.PgError{
				Code: "57014",
			},
			retryable: false,
		},
		{
			name:      "ordinary error",
			err:       errors.New("connection refused"),
			retryable: false,
		},
		{
			name:      "nil error",
			err:       nil,
			retryable: false,
		},
		{
			name: "wrapped deadlock error",
			err: fmt.Errorf("transaction failed: %w", &pgconn.PgError{
				Code: "40P01",
			}),
			retryable: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsRetryableTransactionError(tt.err)

			if got != tt.retryable {
				t.Fatalf(
					"IsRetryableTransactionError() = %v, want %v",
					got,
					tt.retryable,
				)
			}
		})
	}
}

func TestWithTransactionRetryRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		dbNil  bool
		opNil  bool
		config RetryConfig
	}{
		{
			name:   "nil database",
			dbNil:  true,
			config: DefaultRetryConfig(),
		},
		{
			name:   "nil operation",
			opNil:  true,
			config: DefaultRetryConfig(),
		},
		{
			name: "zero attempts",
			config: RetryConfig{
				MaxAttempts: 0,
				InitialWait: time.Millisecond,
				MaxWait:     time.Second,
			},
		},
		{
			name: "negative attempts",
			config: RetryConfig{
				MaxAttempts: -1,
				InitialWait: time.Millisecond,
				MaxWait:     time.Second,
			},
		},
		{
			name: "zero initial wait",
			config: RetryConfig{
				MaxAttempts: 3,
				InitialWait: 0,
				MaxWait:     time.Second,
			},
		},
		{
			name: "maximum wait below initial wait",
			config: RetryConfig{
				MaxAttempts: 3,
				InitialWait: 2 * time.Second,
				MaxWait:     time.Second,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var db *sql.DB
			if !tt.dbNil {
				db = &sql.DB{}
			}

			operation := func(*sql.Tx) error { return nil }
			if tt.opNil {
				operation = nil
			}

			err := WithTransactionRetry(
				context.Background(),
				db,
				nil,
				tt.config,
				operation,
			)

			if !errors.Is(err, ErrInvalidRetryConfig) {
				t.Fatalf("expected ErrInvalidRetryConfig, got %v", err)
			}
		})
	}
}

func TestDefaultRetryConfig(t *testing.T) {
	config := DefaultRetryConfig()

	if config.MaxAttempts != 5 {
		t.Errorf("MaxAttempts = %d, want 5", config.MaxAttempts)
	}

	if config.InitialWait != 50*time.Millisecond {
		t.Errorf("InitialWait = %v, want 50ms", config.InitialWait)
	}

	if config.MaxWait != 2*time.Second {
		t.Errorf("MaxWait = %v, want 2s", config.MaxWait)
	}
}

func TestPostgresLockTimeout(t *testing.T) {
	db := startPostgresContainer(t)
	ctx := newTestContext(t)

	var accountID int64
	err := db.QueryRowContext(
		ctx,
		`INSERT INTO accounts (owner, balance) VALUES ($1, $2) RETURNING id`,
		"Lock Owner",
		1000,
	).Scan(&accountID)
	if err != nil {
		t.Fatalf("create account: %v", err)
	}

	tx1, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin first transaction: %v", err)
	}
	defer tx1.Rollback()

	var lockedID int64
	if err := tx1.QueryRowContext(
		ctx,
		`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`,
		accountID,
	).Scan(&lockedID); err != nil {
		t.Fatalf("first transaction lock: %v", err)
	}

	tx2, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin second transaction: %v", err)
	}
	defer tx2.Rollback()

	if _, err := tx2.ExecContext(ctx, `SET LOCAL lock_timeout = '200ms'`); err != nil {
		t.Fatalf("set lock timeout: %v", err)
	}

	err = tx2.QueryRowContext(
		ctx,
		`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`,
		accountID,
	).Scan(&lockedID)

	if err == nil {
		t.Fatal("expected lock timeout, got nil")
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected PostgreSQL error, got %T: %v", err, err)
	}

	if pgErr.Code != "55P03" {
		t.Fatalf("SQLSTATE = %s, want 55P03; error: %v", pgErr.Code, err)
	}

	if IsRetryableTransactionError(err) {
		t.Fatal("lock timeout should not be classified as automatically retryable")
	}
}

func TestPostgresDeadlockDetection(t *testing.T) {
	db := startPostgresContainer(t)
	ctx := newTestContext(t)

	var firstID, secondID int64

	if err := db.QueryRowContext(
		ctx,
		`INSERT INTO accounts (owner, balance) VALUES ($1, $2) RETURNING id`,
		"First Owner",
		1000,
	).Scan(&firstID); err != nil {
		t.Fatalf("create first account: %v", err)
	}

	if err := db.QueryRowContext(
		ctx,
		`INSERT INTO accounts (owner, balance) VALUES ($1, $2) RETURNING id`,
		"Second Owner",
		1000,
	).Scan(&secondID); err != nil {
		t.Fatalf("create second account: %v", err)
	}

	tx1, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin first transaction: %v", err)
	}
	defer tx1.Rollback()

	tx2, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin second transaction: %v", err)
	}
	defer tx2.Rollback()

	var lockedID int64

	if err := tx1.QueryRowContext(
		ctx,
		`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`,
		firstID,
	).Scan(&lockedID); err != nil {
		t.Fatalf("first transaction initial lock: %v", err)
	}

	if err := tx2.QueryRowContext(
		ctx,
		`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`,
		secondID,
	).Scan(&lockedID); err != nil {
		t.Fatalf("second transaction initial lock: %v", err)
	}

	start := make(chan struct{})
	type lockResult struct {
		name string
		err  error
	}
	results := make(chan lockResult, 2)

	go func() {
		<-start
		var id int64
		err := tx1.QueryRowContext(
			ctx,
			`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`,
			secondID,
		).Scan(&id)
		results <- lockResult{name: "first transaction", err: err}
	}()

	go func() {
		<-start
		var id int64
		err := tx2.QueryRowContext(
			ctx,
			`SELECT id FROM accounts WHERE id = $1 FOR UPDATE`,
			firstID,
		).Scan(&id)
		results <- lockResult{name: "second transaction", err: err}
	}()

	close(start)

	var deadlockDetected bool
	var firstSucceeded, secondSucceeded bool

	for range 2 {
		select {
		case result := <-results:
			if result.err == nil {
				if result.name == "first transaction" {
					firstSucceeded = true
				} else {
					secondSucceeded = true
				}
				continue
			}

			var pgErr *pgconn.PgError
			if !errors.As(result.err, &pgErr) {
				t.Fatalf("%s returned unexpected error: %v", result.name, result.err)
			}

			if pgErr.Code != "40P01" {
				t.Fatalf(
					"%s SQLSTATE = %s, want 40P01: %v",
					result.name,
					pgErr.Code,
					result.err,
				)
			}

			deadlockDetected = true

		case <-ctx.Done():
			t.Fatalf("timed out waiting for deadlock resolution: %v", ctx.Err())
		}
	}

	if !deadlockDetected {
		t.Fatal("expected PostgreSQL to detect a deadlock")
	}

	if firstSucceeded == secondSucceeded {
		t.Fatalf(
			"expected exactly one transaction to acquire its second lock; first=%v second=%v",
			firstSucceeded,
			secondSucceeded,
		)
	}

	if firstSucceeded {
		if err := tx1.Commit(); err != nil {
			t.Fatalf("commit surviving first transaction: %v", err)
		}
	} else {
		if err := tx2.Commit(); err != nil {
			t.Fatalf("commit surviving second transaction: %v", err)
		}
	}
}

func TestWithTransactionRetrySucceedsAfterDeadlock(t *testing.T) {
	db := startPostgresContainer(t)
	ctx := newTestContext(t)

	config := RetryConfig{
		MaxAttempts: 3,
		InitialWait: 10 * time.Millisecond,
		MaxWait:     20 * time.Millisecond,
	}

	attempts := 0

	err := WithTransactionRetry(
		ctx,
		db,
		nil,
		config,
		func(tx *sql.Tx) error {
			attempts++

			if attempts == 1 {
				return &pgconn.PgError{
					Code:    "40P01",
					Message: "simulated deadlock",
				}
			}

			_, err := tx.ExecContext(
				ctx,
				`INSERT INTO accounts (owner, balance) VALUES ($1, $2)`,
				"Retry Success",
				500,
			)
			return err
		},
	)
	if err != nil {
		t.Fatalf("transaction retry failed: %v", err)
	}

	if attempts != 2 {
		t.Fatalf("operation attempts = %d, want 2", attempts)
	}

	var count int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM accounts WHERE owner = $1`,
		"Retry Success",
	).Scan(&count); err != nil {
		t.Fatalf("count inserted accounts: %v", err)
	}

	if count != 1 {
		t.Fatalf("inserted account count = %d, want 1", count)
	}
}

func TestWithTransactionRetryExhaustion(t *testing.T) {
	db := startPostgresContainer(t)
	ctx := newTestContext(t)

	config := RetryConfig{
		MaxAttempts: 3,
		InitialWait: 10 * time.Millisecond,
		MaxWait:     20 * time.Millisecond,
	}

	attempts := 0

	err := WithTransactionRetry(
		ctx,
		db,
		nil,
		config,
		func(tx *sql.Tx) error {
			attempts++

			return &pgconn.PgError{
				Code:    "40001",
				Message: "simulated serialization failure",
			}
		},
	)

	if !errors.Is(err, ErrRetriesExhausted) {
		t.Fatalf("error = %v, want ErrRetriesExhausted", err)
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "40001" {
		t.Fatalf("error = %v, want preserved PostgreSQL SQLSTATE 40001", err)
	}

	if attempts != config.MaxAttempts {
		t.Fatalf(
			"operation attempts = %d, want %d",
			attempts,
			config.MaxAttempts,
		)
	}
}

func TestWithTransactionRetryDoesNotRetryNonRetryableError(t *testing.T) {
	db := startPostgresContainer(t)
	ctx := newTestContext(t)

	expectedErr := errors.New("business rule violation")
	attempts := 0

	err := WithTransactionRetry(
		ctx,
		db,
		nil,
		DefaultRetryConfig(),
		func(tx *sql.Tx) error {
			attempts++
			return expectedErr
		},
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("error = %v, want %v", err, expectedErr)
	}

	if attempts != 1 {
		t.Fatalf("operation attempts = %d, want 1", attempts)
	}
}

func TestWithTransactionRetryStopsWhenContextIsCancelled(t *testing.T) {
	db := startPostgresContainer(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	config := RetryConfig{
		MaxAttempts: 5,
		InitialWait: 2 * time.Second,
		MaxWait:     4 * time.Second,
	}

	attempts := 0
	callbackStarted := make(chan struct{})

	result := make(chan error, 1)

	go func() {
		result <- WithTransactionRetry(
			ctx,
			db,
			nil,
			config,
			func(tx *sql.Tx) error {
				attempts++
				close(callbackStarted)

				return &pgconn.PgError{
					Code:    "40P01",
					Message: "simulated deadlock",
				}
			},
		)
	}()

	<-callbackStarted
	cancel()

	err := <-result
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	if attempts != 1 {
		t.Fatalf("operation attempts = %d, want 1", attempts)
	}
}

func TestWithTransactionRetryRejectsNilContext(t *testing.T) {
	err := WithTransactionRetry(
		nil,
		&sql.DB{},
		nil,
		DefaultRetryConfig(),
		func(*sql.Tx) error { return nil },
	)

	if !errors.Is(err, ErrInvalidRetryConfig) {
		t.Fatalf("error = %v, want ErrInvalidRetryConfig", err)
	}
}
