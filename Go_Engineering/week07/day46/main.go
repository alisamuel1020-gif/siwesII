package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type BankAccount struct {
	AccountID string
	OwnerName string
	Balance   float64
}

func main() {
	password := os.Getenv("DB_PASSWORD")

	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is not set")
	}

	connStr := "postgres://" +
		url.UserPassword("app_user", password).String() +
		"@localhost:5432/employee_management?sslmode=disable"

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}

	fmt.Println("Successfully connected to PostgreSQL!")

	// TRANSFER ₦5,000 FROM ALI TO JOHN
	err = transferFunds(db, "ACC001", "ACC002", 5000.00)
	if err != nil {
		log.Println("Transfer failed:", err)
	}

	// DISPLAY BANK ACCOUNTS

	rows, err := db.Query(
		"SELECT account_id, owner_name, balance FROM bank_accounts",
	)
	if err != nil {
		log.Fatal("Failed to retrieve bank accounts:", err)
	}
	defer rows.Close()

	fmt.Println("\n===== BANK ACCOUNTS =====")

	for rows.Next() {
		var account BankAccount

		err := rows.Scan(
			&account.AccountID,
			&account.OwnerName,
			&account.Balance,
		)
		if err != nil {
			log.Fatal("Failed to scan account:", err)
		}

		fmt.Printf("%s | %s | ₦%.2f\n",
			account.AccountID,
			account.OwnerName,
			account.Balance,
		)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error reading bank accounts:", err)
	}
}

func transferFunds(db *sql.DB, fromID, toID string, amount float64) error {

	// VALIDATE TRANSFER AMOUNT
	if amount <= 0 {
		return fmt.Errorf("transfer amount must be greater than zero")
	}

	// PREVENT TRANSFER TO SAME ACCOUNT
	if fromID == toID {
		return fmt.Errorf("sender and receiver accounts must be different")
	}

	// START DATABASE TRANSACTION
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback()

	fmt.Println("Transaction started successfully!")

	// PREPARE DEBIT STATEMENT
	debitStmt, err := tx.Prepare(
		"UPDATE bank_accounts SET balance = balance - $1 WHERE account_id = $2 AND balance >= $1",
	)
	if err != nil {
		return fmt.Errorf("failed to prepare debit statement: %w", err)
	}
	defer debitStmt.Close()

	// EXECUTE DEBIT STATEMENT
	result, err := debitStmt.Exec(amount, fromID)
	if err != nil {
		return fmt.Errorf("failed to debit sender account: %w", err)
	}

	// CHECK AFFECTED ROWS
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check debit result: %w", err)
	}

	if rowsAffected != 1 {
		return fmt.Errorf("sender account not found or insufficient funds")
	}

	fmt.Println("Sender account debited successfully!")

	// PREPARE CREDIT STATEMENT
	creditStmt, err := tx.Prepare(
		"UPDATE bank_accounts SET balance = balance + $1 WHERE account_id = $2",
	)
	if err != nil {
		return fmt.Errorf("failed to prepare credit statement: %w", err)
	}
	defer creditStmt.Close()

	// EXECUTE CREDIT STATEMENT
	result, err = creditStmt.Exec(amount, toID)
	if err != nil {
		return fmt.Errorf("failed to credit receiver account: %w", err)
	}

	// CHECK AFFECTED ROWS
	rowsAffected, err = result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check credit result: %w", err)
	}

	if rowsAffected != 1 {
		return fmt.Errorf("receiver account not found")
	}

	fmt.Println("Receiver account credited successfully!")

	// COMMIT TRANSACTION
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	fmt.Println("\nTransaction committed successfully!")
	fmt.Println("Fund transfer completed!")

	return nil
}
