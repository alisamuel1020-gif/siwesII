package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
)

const (
	maxRetries = 3
)

func main() {
	password := os.Getenv("DB_PASSWORD")
	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is required")
	}

	dsn := fmt.Sprintf(
		"host=localhost port=5432 user=app_user password=%s dbname=employee_management sslmode=disable",
		password,
	)

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Unable to configure database connection: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}

	fmt.Println("Successfully connected to PostgreSQL!")

	fmt.Println("\n===== BALANCES BEFORE TRANSFER =====")
	if err := displayBalances(ctx, db); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n===== TESTING TRANSACTION ROLLBACK =====")
	err = transfer(ctx, db, 1, 999, 5000)
	if err != nil {
		fmt.Printf("Expected transfer failure: %v\n", err)
		fmt.Println("The transaction should have been rolled back.")
	} else {
		log.Fatal("Expected the transfer to fail, but it succeeded")
	}

	fmt.Println("\n===== BALANCES AFTER ROLLBACK TEST =====")
	if err := displayBalances(ctx, db); err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n===== EXECUTING SUCCESSFUL TRANSFER =====")
	if err := transferWithRetry(ctx, db, 1, 2, 5000); err != nil {
		log.Fatalf("Transfer failed: %v", err)
	}

	fmt.Println("\n===== BALANCES AFTER TRANSFER =====")
	if err := displayBalances(ctx, db); err != nil {
		log.Fatal(err)
	}
}

func transferWithRetry(
	ctx context.Context,
	db *sql.DB,
	fromAccount int64,
	toAccount int64,
	amount float64,
) error {
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be positive")
	}

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := transfer(ctx, db, fromAccount, toAccount, amount)
		if err == nil {
			fmt.Printf("Transfer completed successfully on attempt %d.\n", attempt)
			return nil
		}

		if !isSerializationFailure(err) {
			return err
		}

		if attempt == maxRetries {
			return fmt.Errorf(
				"transaction failed after %d attempts: %w",
				maxRetries,
				err,
			)
		}

		fmt.Printf(
			"Serialization failure on attempt %d. Retrying...\n",
			attempt,
		)

		delay := time.Duration(attempt) * 100 * time.Millisecond

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}

	return errors.New("transaction retry limit reached")
}

func transfer(
	ctx context.Context,
	db *sql.DB,
	fromAccount int64,
	toAccount int64,
	amount float64,
) error {
	tx, err := db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelSerializable,
	})
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// Rollback is harmless if Commit has already succeeded.
	defer tx.Rollback()

	var balance float64

	err = tx.QueryRowContext(
		ctx,
		`SELECT balance
		 FROM transaction_lab.accounts
		 WHERE account_id = $1
		 FOR UPDATE`,
		fromAccount,
	).Scan(&balance)
	if err != nil {
		return fmt.Errorf("read source account: %w", err)
	}

	if balance < amount {
		return fmt.Errorf(
			"insufficient funds: available %.2f, requested %.2f",
			balance,
			amount,
		)
	}

	result, err := tx.ExecContext(
		ctx,
		`UPDATE transaction_lab.accounts
		 SET balance = balance - $1
		 WHERE account_id = $2`,
		amount,
		fromAccount,
	)
	if err != nil {
		return fmt.Errorf("debit source account: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check debit result: %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("source account was not updated")
	}

	result, err = tx.ExecContext(
		ctx,
		`UPDATE transaction_lab.accounts
		 SET balance = balance + $1
		 WHERE account_id = $2`,
		amount,
		toAccount,
	)
	if err != nil {
		return fmt.Errorf("credit destination account: %w", err)
	}

	rowsAffected, err = result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check credit result: %w", err)
	}
	if rowsAffected != 1 {
		return fmt.Errorf("destination account was not updated")
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

func isSerializationFailure(err error) bool {
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		return pgErr.Code == "40001"
	}

	return false
}

func displayBalances(ctx context.Context, db *sql.DB) error {
	rows, err := db.QueryContext(
		ctx,
		`SELECT account_id, account_name, balance
		 FROM transaction_lab.accounts
		 ORDER BY account_id`,
	)
	if err != nil {
		return fmt.Errorf("query balances: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			id      int64
			name    string
			balance float64
		)

		if err := rows.Scan(&id, &name, &balance); err != nil {
			return fmt.Errorf("read account row: %w", err)
		}

		fmt.Printf("Account %d (%s): %.2f\n", id, name, balance)
	}

	return rows.Err()
}
