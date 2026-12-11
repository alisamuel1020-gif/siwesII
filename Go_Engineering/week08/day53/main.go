package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	maxDeadlockRetries = 3
)

type Job struct {
	ID   int64
	Name string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		printUsage()
		return errors.New("a command is required")
	}

	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		return errors.New("DB_PASSWORD environment variable is not set")
	}

	dsn := fmt.Sprintf(
		"host=localhost port=5432 user=app_user password=%s dbname=employee_management sslmode=disable",
		password,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	fmt.Println("Connected to PostgreSQL successfully.")

	switch os.Args[1] {
	case "list":
		return listData(ctx, db)

	case "withdraw":
		if len(os.Args) != 4 {
			return errors.New("usage: go run . withdraw <account_id> <amount_in_cents>")
		}

		accountID, err := parsePositiveInt64(os.Args[2], "account ID")
		if err != nil {
			return err
		}

		amount, err := parsePositiveInt64(os.Args[3], "amount in cents")
		if err != nil {
			return err
		}

		return withdraw(ctx, db, accountID, amount)

	case "transfer":
		if len(os.Args) != 5 {
			return errors.New("usage: go run . transfer <from_account_id> <to_account_id> <amount_in_cents>")
		}

		fromID, err := parsePositiveInt64(os.Args[2], "source account ID")
		if err != nil {
			return err
		}

		toID, err := parsePositiveInt64(os.Args[3], "destination account ID")
		if err != nil {
			return err
		}

		amount, err := parsePositiveInt64(os.Args[4], "amount in cents")
		if err != nil {
			return err
		}

		return transfer(ctx, db, fromID, toID, amount)

	case "claim-job":
		return claimJob(ctx, db)

	default:
		printUsage()
		return fmt.Errorf("unknown command: %s", os.Args[1])
	}
}

func printUsage() {
	fmt.Print(`
PostgreSQL Row Locking Lab

Commands:
  go run . list
  go run . withdraw <account_id> <amount_in_cents>
  go run . transfer <from_account_id> <to_account_id> <amount_in_cents>
  go run . claim-job

Examples:
  go run . list
  go run . withdraw 1 10000
  go run . transfer 1 2 5000
  go run . claim-job

Amounts are specified in cents.
For example, 10000 means 100.00.
`)
}

func parsePositiveInt64(value, field string) (int64, error) {
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil || number <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", field)
	}

	return number, nil
}

// isDeadlock checks whether PostgreSQL reported SQLSTATE 40P01.
func isDeadlock(err error) bool {
	var pgErr *pgconn.PgError

	return errors.As(err, &pgErr) && pgErr.Code == "40P01"
}

// withDeadlockRetry reruns an entire transaction after a deadlock.
// Each failed transaction is rolled back before another attempt begins.
func withDeadlockRetry(
	ctx context.Context,
	db *sql.DB,
	operation func(*sql.Tx) error,
) error {
	for attempt := 1; attempt <= maxDeadlockRetries; attempt++ {
		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin transaction: %w", err)
		}

		err = operation(tx)
		if err == nil {
			err = tx.Commit()
		} else {
			_ = tx.Rollback()
		}

		if err == nil {
			return nil
		}

		_ = tx.Rollback()

		if !isDeadlock(err) {
			return err
		}

		if attempt == maxDeadlockRetries {
			return fmt.Errorf(
				"deadlock persisted after %d attempts: %w",
				maxDeadlockRetries,
				err,
			)
		}

		delay := time.Duration(attempt) * 100 * time.Millisecond

		fmt.Printf(
			"Deadlock detected. Retry %d/%d in %s...\n",
			attempt,
			maxDeadlockRetries,
			delay,
		)

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}

	return errors.New("transaction retry limit reached")
}

// withdraw locks the selected account before checking and changing
// its balance.
func withdraw(
	ctx context.Context,
	db *sql.DB,
	accountID int64,
	amountCents int64,
) error {
	var newBalance string

	err := withDeadlockRetry(ctx, db, func(tx *sql.Tx) error {
		var sufficientFunds bool

		err := tx.QueryRowContext(
			ctx,
			`
			SELECT balance >= ($1::numeric / 100)
			FROM locking_lab.accounts
			WHERE account_id = $2
			FOR UPDATE
			`,
			amountCents,
			accountID,
		).Scan(&sufficientFunds)

		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("account %d does not exist", accountID)
		}

		if err != nil {
			return fmt.Errorf("lock account: %w", err)
		}

		if !sufficientFunds {
			return errors.New("insufficient funds")
		}

		err = tx.QueryRowContext(
			ctx,
			`
			UPDATE locking_lab.accounts
			SET balance = balance - ($1::numeric / 100)
			WHERE account_id = $2
			RETURNING balance::text
			`,
			amountCents,
			accountID,
		).Scan(&newBalance)

		if err != nil {
			return fmt.Errorf("withdraw funds: %w", err)
		}

		return nil
	})

	if err != nil {
		return err
	}

	fmt.Println("Withdrawal completed successfully.")
	fmt.Println("Account ID:", accountID)
	fmt.Println("New balance:", newBalance)

	return nil
}

// transfer locks both accounts in ascending account ID order.
// Consistent lock ordering helps prevent transfer deadlocks.
func transfer(
	ctx context.Context,
	db *sql.DB,
	fromID int64,
	toID int64,
	amountCents int64,
) error {
	if fromID == toID {
		return errors.New("source and destination accounts must be different")
	}

	var sourceBalance string
	var destinationBalance string

	err := withDeadlockRetry(ctx, db, func(tx *sql.Tx) error {
		firstID, secondID := fromID, toID

		if firstID > secondID {
			firstID, secondID = secondID, firstID
		}

		// Acquire locks in a consistent order.
		for _, id := range []int64{firstID, secondID} {
			var lockedID int64

			err := tx.QueryRowContext(
				ctx,
				`
				SELECT account_id
				FROM locking_lab.accounts
				WHERE account_id = $1
				FOR UPDATE
				`,
				id,
			).Scan(&lockedID)

			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("account %d does not exist", id)
			}

			if err != nil {
				return fmt.Errorf("lock account %d: %w", id, err)
			}
		}

		var sufficientFunds bool

		err := tx.QueryRowContext(
			ctx,
			`
			SELECT balance >= ($1::numeric / 100)
			FROM locking_lab.accounts
			WHERE account_id = $2
			`,
			amountCents,
			fromID,
		).Scan(&sufficientFunds)

		if err != nil {
			return fmt.Errorf("check source balance: %w", err)
		}

		if !sufficientFunds {
			return errors.New("insufficient funds in source account")
		}

		err = tx.QueryRowContext(
			ctx,
			`
			UPDATE locking_lab.accounts
			SET balance = balance - ($1::numeric / 100)
			WHERE account_id = $2
			RETURNING balance::text
			`,
			amountCents,
			fromID,
		).Scan(&sourceBalance)

		if err != nil {
			return fmt.Errorf("debit source account: %w", err)
		}

		err = tx.QueryRowContext(
			ctx,
			`
			UPDATE locking_lab.accounts
			SET balance = balance + ($1::numeric / 100)
			WHERE account_id = $2
			RETURNING balance::text
			`,
			amountCents,
			toID,
		).Scan(&destinationBalance)

		if err != nil {
			return fmt.Errorf("credit destination account: %w", err)
		}

		return nil
	})

	if err != nil {
		return err
	}

	fmt.Println("Transfer completed successfully.")
	fmt.Println("Source account:", fromID, "New balance:", sourceBalance)
	fmt.Println("Destination account:", toID, "New balance:", destinationBalance)

	return nil
}

// claimJob atomically selects and marks one pending job as processing.
// SKIP LOCKED allows concurrent workers to claim different jobs.
func claimJob(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin job transaction: %w", err)
	}
	defer tx.Rollback()

	var job Job

	err = tx.QueryRowContext(
		ctx,
		`
		SELECT job_id, job_name
		FROM locking_lab.jobs
		WHERE status = 'pending'
		ORDER BY job_id
		LIMIT 1
		FOR UPDATE SKIP LOCKED
		`,
	).Scan(&job.ID, &job.Name)

	if errors.Is(err, sql.ErrNoRows) {
		fmt.Println("No pending jobs are available.")
		return nil
	}

	if err != nil {
		return fmt.Errorf("select pending job: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		`
		UPDATE locking_lab.jobs
		SET status = 'processing'
		WHERE job_id = $1
		`,
		job.ID,
	)

	if err != nil {
		return fmt.Errorf("mark job as processing: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit job claim: %w", err)
	}

	fmt.Println("Job claimed successfully.")
	fmt.Println("Job ID:", job.ID)
	fmt.Println("Job name:", job.Name)
	fmt.Println("Status: processing")

	return nil
}

func listData(ctx context.Context, db *sql.DB) error {
	fmt.Println("\n===== ACCOUNTS =====")

	accountRows, err := db.QueryContext(
		ctx,
		`
		SELECT account_id, account_name, balance::text
		FROM locking_lab.accounts
		ORDER BY account_id
		`,
	)
	if err != nil {
		return fmt.Errorf("query accounts: %w", err)
	}

	for accountRows.Next() {
		var id int64
		var name, balance string

		if err := accountRows.Scan(&id, &name, &balance); err != nil {
			accountRows.Close()
			return fmt.Errorf("scan account: %w", err)
		}

		fmt.Printf("ID: %d | Name: %s | Balance: %s\n", id, name, balance)
	}

	if err := accountRows.Err(); err != nil {
		accountRows.Close()
		return fmt.Errorf("iterate accounts: %w", err)
	}
	accountRows.Close()

	fmt.Println("\n===== JOBS =====")

	jobRows, err := db.QueryContext(
		ctx,
		`
		SELECT job_id, job_name, status
		FROM locking_lab.jobs
		ORDER BY job_id
		`,
	)
	if err != nil {
		return fmt.Errorf("query jobs: %w", err)
	}

	for jobRows.Next() {
		var id int64
		var name, status string

		if err := jobRows.Scan(&id, &name, &status); err != nil {
			jobRows.Close()
			return fmt.Errorf("scan job: %w", err)
		}

		fmt.Printf("ID: %d | Name: %s | Status: %s\n", id, name, status)
	}

	if err := jobRows.Err(); err != nil {
		jobRows.Close()
		return fmt.Errorf("iterate jobs: %w", err)
	}
	jobRows.Close()

	return nil
}
