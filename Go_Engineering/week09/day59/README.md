# Day 59 — Database Transactions and Isolation Testing with PostgreSQL

## Overview

Day 59 explores database transactions in Go using PostgreSQL and the
`database/sql` package.

The project implements a small bank-transfer system. A transfer moves money
between two accounts and records the transfer and its audit entries as one
atomic operation. If any operation fails, the transaction is rolled back so
that partial changes are not persisted.

The integration tests use disposable PostgreSQL 16 containers through
Testcontainers for Go. Each test receives an isolated database environment.

## Learning Objectives

By completing this exercise, you should be able to:

1. Explain the ACID properties of database transactions.
2. Start transactions with `sql.DB.BeginTx`.
3. Commit successful transactions and roll back failed transactions.
4. Implement atomic multi-operation database workflows.
5. Test rollback behavior when an operation fails.
6. Understand PostgreSQL transaction isolation levels.
7. Test concurrent transactions and conflicting updates.
8. Prevent lost updates using row-level locking.
9. Recognize and test serialization failures.
10. Use Testcontainers to test real PostgreSQL behavior.

## Technologies

- Go 1.26.8
- PostgreSQL 16
- `database/sql`
- pgx v5 PostgreSQL driver
- Testcontainers for Go
- Docker
- `testify` for test assertions

## Project Structure

```text
day59/
├── bank.go
├── bank_test.go
├── go.mod
├── go.sum
├── README.md
├── schema.sql
└── test_helpers_test.go
```

## File Responsibilities

- `bank.go`: Account operations and atomic bank transfers.
- `bank_test.go`: PostgreSQL integration tests for account operations,
  transfers, rollback, concurrency, and isolation.
- `schema.sql`: Database tables, constraints, and indexes.
- `test_helpers_test.go`: Disposable PostgreSQL container setup and test
  helpers.
- `go.mod`: Module definition and dependencies.
- `go.sum`: Dependency checksums.

## Understanding ACID

Database transactions are commonly described using four properties.

### Atomicity

A transaction either completes all its operations or none of them.

For a bank transfer, the debit, credit, transfer record, and audit entries
must succeed together. If any operation fails, the transaction is rolled back.

### Consistency

A transaction must preserve database rules and constraints.

This project enforces rules such as:

- Account balances cannot be negative.
- Transfer amounts must be positive.
- A transfer cannot send money to the same account.
- Account references must point to existing accounts.

### Isolation

Concurrent transactions should not interfere in ways that violate the
database's consistency requirements.

The tests examine PostgreSQL's Read Committed, Repeatable Read, and
Serializable isolation levels.

### Durability

After a transaction commits successfully, its changes are persisted by the
database and remain available to subsequent transactions.

## Database Schema

The schema contains three tables.

### `accounts`

Stores account owners and balances.

Important constraints and fields:

- `id` is the primary key.
- `owner` is required.
- `balance` cannot be negative.
- Creation and update timestamps are recorded.

### `transfers`

Stores completed transfers.

Each record contains:

- Source account ID.
- Destination account ID.
- Transfer amount.
- Creation timestamp.

The database prevents non-positive amounts and transfers between identical
accounts. Both account references must point to existing accounts.

### `transaction_audit`

Records the balance changes associated with each transfer.

Each successful transfer creates two audit entries:

- A negative change for the source account.
- A positive change for the destination account.

The two changes must sum to zero.

## Implementing Atomic Transfers

The `Bank.Transfer` method uses a `database/sql` transaction.

Its workflow is:

1. Validate the source account, destination account, and amount.
2. Begin a database transaction.
3. Lock both account rows using `SELECT ... FOR UPDATE`.
4. Acquire locks in ascending account ID order.
5. Check that the source account has sufficient funds.
6. Check that the destination balance will not overflow `BIGINT`.
7. Debit the source account.
8. Credit the destination account.
9. Insert the transfer record.
10. Insert both audit records.
11. Commit the transaction.

If an operation fails before the commit, the deferred rollback ensures
that partial changes are not persisted.

## Why Lock Rows?

`SELECT ... FOR UPDATE` acquires row-level locks on the selected account
records.

This prevents another transaction from modifying those rows until the
current transaction completes. It helps ensure that concurrent transfers
cannot both make decisions based on the same stale account balance.

The implementation locks account IDs in ascending order. Consistent lock
ordering helps prevent deadlocks when transfers occur in opposite directions.

## Transaction Isolation Levels

PostgreSQL provides several transaction isolation levels. The tests exercise
the following behaviors.

### Read Committed

Each statement sees data committed before that statement begins.

A transaction can observe newly committed changes when it executes another
query. The integration test verifies this by reading an account balance,
allowing another transaction to update and commit it, and then reading again.

### Repeatable Read

A transaction uses a consistent snapshot for its reads.

Repeated reads of the same data continue to see the original snapshot, even
if another transaction commits changes after that snapshot was established.

### Serializable

Serializable isolation provides the strongest isolation guarantee.

PostgreSQL detects transaction dependencies that could produce a result
inconsistent with serial execution. It may abort a transaction with SQLSTATE
`40001` (serialization failure).

Applications using Serializable isolation should be prepared to retry
transactions that fail with serialization errors.

## Concurrency and Write Skew

The tests exercise concurrent database operations using goroutines and
independent database transactions.

### Concurrent Transfers

Multiple goroutines transfer money between the same two accounts.

The test verifies that:

- All expected transfers complete.
- Account balances remain correct.
- The combined balance is conserved.
- Transfer and audit records are created.

### Opposite-Direction Transfers

Concurrent transfers run in both directions between two accounts.

The test exercises the consistent row-lock ordering used by the transfer
implementation and verifies that the operations complete without deadlocks.

### Serializable Write Skew

Two transactions read the number of staff members currently on call. Each
transaction attempts to take a different staff member off call.

Under Serializable isolation, PostgreSQL aborts one transaction with a
serialization failure, preserving the requirement that at least one staff
member remains on call.

## Rollback Testing

The rollback integration test installs a PostgreSQL trigger that deliberately
rejects an audit insertion.

The transfer operation must fail without leaving behind:

- A debit.
- A credit.
- A transfer record.
- An audit record.

This verifies that the balance updates, transfer insertion, and audit
insertions belong to the same transaction.

## Testcontainers

The integration tests use Testcontainers to start disposable PostgreSQL 16
instances.

The test helper:

1. Starts a PostgreSQL container.
2. Waits for PostgreSQL to become ready.
3. Opens a database connection using pgx.
4. Applies `schema.sql`.
5. Runs the test against the isolated database.
6. Closes the database connection.
7. Stops and removes the container.

The tests do not depend on an existing local PostgreSQL database and do not
modify persistent development databases or containers.

Docker must be running before executing the integration tests.

## Running the Project

Change into the project directory:

```bash
cd ~/Desktop/SIWES/Go_Engineering/week09/day59
```

Download and verify dependencies:

```bash
go mod tidy
go mod verify
```

Run all tests:

```bash
go test ./... -count=1 -v
```

Run the race detector:

```bash
go test -race ./... -count=1
```

Run static analysis:

```bash
go vet ./...
```

Check Go formatting:

```bash
gofmt -l *.go
```

Compile the test binary without running the tests:

```bash
go test -c -o /tmp/day59.test
```

Remove the generated test binary:

```bash
rm -f /tmp/day59.test
```

## Test Coverage

The integration suite covers:

1. Account creation.
2. Invalid account input.
3. Successful transfers.
4. Invalid transfer input.
5. Insufficient funds.
6. Missing accounts.
7. Account lookup failures.
8. Rollback after audit insertion failure.
9. Concurrent transfers and balance conservation.
10. Read Committed and Repeatable Read behavior.
11. Concurrent opposite-direction transfers.
12. Serializable isolation and write-skew prevention.
13. Destination balance overflow protection.

## Key Lessons

- Use transactions when multiple database operations must succeed together.
- Commit successful work explicitly.
- Roll back failed transactions to prevent partial updates.
- Use row-level locks when concurrent operations modify shared records.
- Acquire locks consistently to reduce deadlock risk.
- Understand isolation levels before choosing one for an application.
- Handle Serializable transaction failures with a retry strategy where
  appropriate.
- Test database behavior against a real database engine.
- Use disposable integration-test databases to avoid modifying development
  data.

## Conclusion

Day 59 demonstrates how Go applications can use PostgreSQL transactions
to maintain data integrity under normal and concurrent workloads.

The bank-transfer exercise combines atomic operations, rollback handling,
row-level locking, isolation-level verification, and Testcontainers-based
integration testing.
