package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrInvalidRetryConfig = errors.New("invalid transaction retry configuration")
	ErrRetriesExhausted   = errors.New("transaction retries exhausted")
)

type RetryConfig struct {
	MaxAttempts int
	InitialWait time.Duration
	MaxWait     time.Duration
}

func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts: 5,
		InitialWait: 50 * time.Millisecond,
		MaxWait:     2 * time.Second,
	}
}

func IsRetryableTransactionError(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}

	return pgErr.Code == "40P01" || pgErr.Code == "40001"
}

// WithTransactionRetry executes an operation in a transaction and retries
// PostgreSQL deadlock and serialization failures. The operation may execute
// multiple times, so it must avoid non-transactional side effects.
func WithTransactionRetry(
	ctx context.Context,
	db *sql.DB,
	txOptions *sql.TxOptions,
	config RetryConfig,
	operation func(*sql.Tx) error,
) error {
	if ctx == nil || db == nil || operation == nil ||
		config.MaxAttempts < 1 ||
		config.InitialWait <= 0 ||
		config.MaxWait < config.InitialWait {
		return ErrInvalidRetryConfig
	}

	wait := config.InitialWait

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		tx, err := db.BeginTx(ctx, txOptions)
		if err != nil {
			if !IsRetryableTransactionError(err) {
				return fmt.Errorf("begin transaction: %w", err)
			}
		} else {
			err = operation(tx)
			if err == nil {
				err = tx.Commit()
			} else {
				if rollbackErr := tx.Rollback(); rollbackErr != nil &&
					!errors.Is(rollbackErr, sql.ErrTxDone) {
					return errors.Join(
						fmt.Errorf("transaction operation: %w", err),
						fmt.Errorf("rollback transaction: %w", rollbackErr),
					)
				}
			}

			if err == nil {
				return nil
			}

			if !IsRetryableTransactionError(err) {
				return fmt.Errorf("transaction operation: %w", err)
			}
		}

		if attempt == config.MaxAttempts {
			return fmt.Errorf("%w after %d attempts: %w",
				ErrRetriesExhausted, attempt, err)
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}

		wait *= 2
		if wait > config.MaxWait {
			wait = config.MaxWait
		}
	}

	return ErrRetriesExhausted
}
