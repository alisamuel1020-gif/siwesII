# Week 7 — Day 46: Prepared Statements and Database Transactions in Go

## Project: Employee Banking Transaction System

### Overview

This project demonstrates how to use prepared SQL statements and database transactions in Go with PostgreSQL.

The application transfers money between two bank accounts while maintaining database consistency.

### Learning Objectives

- Understand prepared statements in Go.
- Execute SQL statements with parameters.
- Reuse prepared statements.
- Start database transactions.
- Understand `Commit()` and `Rollback()`.
- Maintain data consistency during financial operations.

### Technologies Used

- Go
- PostgreSQL
- `database/sql`
- PostgreSQL driver: `github.com/jackc/pgx/v5/stdlib`

### Database Structure

Database: `employee_management`

Table: `bank_accounts`

| Account ID | Owner Name | Balance |
|---|---|---:|
| ACC001 | Ali Samuel | ₦35,000.00 |
| ACC002 | John Doe | ₦35,000.00 |

### Project Features

1. Connects a Go application to PostgreSQL.
2. Uses prepared SQL statements for debit and credit operations.
3. Validates transfer amounts.
4. Prevents transfers between the same account.
5. Checks account balances before deducting money.
6. Checks whether the receiving account exists.
7. Uses transactions to protect account balances.
8. Displays all bank accounts and their balances.

### Prepared Statements

Prepared statements allow SQL statements to be prepared and executed with parameters.

Example:

```go
debitStmt, err := tx.Prepare(
    "UPDATE bank_accounts SET balance = balance - $1 WHERE account_id = $2 AND balance >= $1",
)
```

The parameters are supplied when executing the statement:

```go
result, err := debitStmt.Exec(amount, fromID)
```

### Database Transactions

The application uses the following transaction methods:

- `db.Begin()` starts a transaction.
- `tx.Commit()` permanently saves successful changes.
- `tx.Rollback()` cancels uncommitted changes.

A transaction ensures that both the debit and credit operations succeed together.

If the receiving account does not exist or an operation fails, the transaction is rolled back.

### Security

The PostgreSQL password is supplied through the `DB_PASSWORD` environment variable rather than being hardcoded in the source code.

SQL parameters are used instead of directly inserting user-provided values into SQL strings.

### How to Run

1. Ensure PostgreSQL is running.
2. Ensure the `employee_management` database and `bank_accounts` table exist.
3. Ensure the `app_user` role has the required table permissions.
4. Navigate to the project directory.
5. Set the database password securely:

```bash
read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD
```

6. Run the application:

```bash
go run .
```

### Testing and Validation

The project was manually tested to verify:

- Successful transfer between existing accounts.
- Rejection of transfers to nonexistent accounts.
- Rollback when the receiving account is missing.
- Preservation of account balances after a failed transfer.

The project can also be checked with:

```bash
gofmt -w .
go vet ./...
go test ./...
go build .
```

### Key Lesson

Database transactions help maintain data consistency by ensuring that related database operations either succeed together or fail together.
