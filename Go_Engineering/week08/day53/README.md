# Day 53: PostgreSQL Row-Level Locking and Deadlocks

A practical Go and PostgreSQL project exploring row-level locks, concurrent database operations, deadlock detection, safe transaction retries, and concurrent job claiming.

The project combines direct SQL experiments with a Go command-line application using `database/sql` and the PostgreSQL `pgx` driver.

---

## Learning Objectives

By completing this project, you should be able to:

- Explain why databases need locks when multiple transactions access the same records.
- Understand PostgreSQL row-level lock modes.
- Use `SELECT ... FOR UPDATE` to protect rows during transactions.
- Distinguish `FOR UPDATE`, `FOR NO KEY UPDATE`, `FOR SHARE`, and `FOR KEY SHARE`.
- Use `NOWAIT` to avoid waiting for a locked row.
- Use `SKIP LOCKED` to build concurrent job-processing workflows.
- Identify blocked transactions using PostgreSQL system views.
- Explain how deadlocks occur and how PostgreSQL detects them.
- Prevent common deadlocks through consistent lock ordering.
- Detect PostgreSQL deadlock errors in Go and retry transactions safely.
- Write unit tests for transaction and retry behavior.

---

## Technologies

- Go 1.26+
- PostgreSQL 18
- `database/sql`
- PostgreSQL `pgx` driver
- `go-sqlmock`
- SQL transactions and row-level locking
- Go unit testing

---

## Project Structure

```text
day53/
├── go.mod
├── go.sum
├── locking_lab.sql
├── main.go
├── main_test.go
└── README.md
```

### File Responsibilities

| File | Responsibility |
| --- | --- |
| `locking_lab.sql` | Creates the isolated PostgreSQL practice schema and sample data. |
| `main.go` | Implements the Go command-line application and database operations. |
| `main_test.go` | Tests input validation, deadlock detection, and transaction retry behavior. |
| `go.mod` | Defines the Go module and dependencies. |
| `go.sum` | Records dependency checksums. |
| `README.md` | Documents concepts, setup, implementation, and verification. |


## Part 1: PostgreSQL Row-Level Locking

### 1. Why Locking Matters

When multiple transactions access the same database records simultaneously, their operations can interfere with one another.

For example, imagine Alice has a balance of ₦100,000.

Two transactions attempt to withdraw ₦10,000 at approximately the same time.

Without appropriate concurrency control, both transactions could read the original balance before either update is committed. This can produce incorrect results.

Row-level locking allows PostgreSQL to coordinate concurrent access to individual records.

A transaction can acquire a lock, perform its operations, and release the lock when it commits or rolls back.

### 2. Practice Database

The SQL exercises use a dedicated schema named locking_lab.

It contains three tables:

#### Accounts

locking_lab.accounts

Used to practise:
- Concurrent balance updates.
- SELECT ... FOR UPDATE.
- FOR NO KEY UPDATE.
- FOR SHARE.
- FOR KEY SHARE.
- NOWAIT.

#### Jobs

locking_lab.jobs

Used to practise:
- Concurrent job claiming.
- FOR UPDATE SKIP LOCKED.
- Preventing multiple workers from claiming the same locked job.

#### Doctors

locking_lab.doctors

Used to practise:
- Concurrent updates.
- Conflicting transactions.
- Deadlock creation and recovery.

### 3. Initialize the Database

Requirements:
- PostgreSQL installed and running.
- A database named employee_management.
- A PostgreSQL user named app_user with permission to create and use the practice schema.
From the project directory, execute:
psql -h localhost -U app_user -d employee_management -W -v ON_ERROR_STOP=1 -f locking_lab.sql

The SQL script creates the schema and tables and inserts sample records.

The seed operations use ON CONFLICT DO NOTHING, so rerunning the script does not duplicate existing sample records or reset their balances and job statuses.

Verify the tables:
SELECT * FROM locking_lab.accounts ORDER BY account_id;

SELECT * FROM locking_lab.jobs ORDER BY job_id;

SELECT * FROM locking_lab.doctors ORDER BY doctor_id;

The initial sample data includes:
Account	Initial Balance
Alice	100,000.00
Bob	50,000.00


The jobs initially have a pending status, and both doctors initially have on_call = TRUE.

## Part 2: PostgreSQL Lock Modes

### 4. FOR UPDATE

FOR UPDATE obtains a strong row-level lock.

Other transactions attempting conflicting updates or locks on the same row must wait until the transaction holding the lock finishes.

Example:
BEGIN;

SELECT *
FROM locking_lab.accounts
WHERE account_id = 1
FOR UPDATE;

-- Perform related operations.

COMMIT;

This is useful when an application must read a record and then safely modify it within the same transaction.

### 5. FOR NO KEY UPDATE

FOR NO KEY UPDATE obtains a row lock that is weaker than FOR UPDATE.

It is appropriate when changing non-key columns without needing the stronger protection provided by FOR UPDATE.

Example:
BEGIN;

SELECT *
FROM locking_lab.accounts
WHERE account_id = 2
FOR NO KEY UPDATE;

COMMIT;

### 6. FOR SHARE

FOR SHARE allows multiple transactions to hold compatible shared locks on the same row.

However, conflicting updates and deletes must wait until the shared locks are released.

Example:
BEGIN;

SELECT *
FROM locking_lab.accounts
WHERE account_id = 1
FOR SHARE;

COMMIT;

### 7. FOR KEY SHARE

FOR KEY SHARE is a weaker row-level lock.

It protects key values against deletion or updates that change the relevant key columns, while allowing updates to ordinary non-key columns.

Example:
BEGIN;

SELECT *
FROM locking_lab.accounts
WHERE account_id = 1
FOR KEY SHARE;

COMMIT;

### 8. Comparing the Lock Modes

Lock Mode	Main Purpose
FOR UPDATE	Strong protection for a row being modified.
FOR NO KEY UPDATE	Protects a row when updating non-key columns.
FOR SHARE	Allows compatible shared access while preventing conflicting modifications.
FOR KEY SHARE	Protects key values while permitting certain non-key updates.


These are row-level locks. PostgreSQL also uses other internal locks to coordinate database operations.

## Part 3: Avoiding Lock Waits

### 9. NOWAIT

Normally, a transaction requesting a conflicting row lock waits until the lock becomes available.

NOWAIT changes this behavior: PostgreSQL returns an error immediately if the requested row is locked incompatibly.

Example:
BEGIN;

SELECT *
FROM locking_lab.accounts
WHERE account_id = 1
FOR UPDATE NOWAIT;

COMMIT;

If another transaction holds a conflicting lock, PostgreSQL reports that the row lock cannot be obtained.

An application can catch the error and decide whether to retry, return a conflict response, or take another action.

### 10. SKIP LOCKED

SKIP LOCKED tells PostgreSQL to skip rows that are currently locked by other transactions instead of waiting for them.

This is particularly useful for job queues.

Example:
BEGIN;

SELECT job_id, job_name
FROM locking_lab.jobs
WHERE status = 'pending'
ORDER BY job_id
LIMIT 1
FOR UPDATE SKIP LOCKED;

COMMIT;

Two workers can execute this query concurrently and claim different available jobs.

A typical job-claiming transaction should:
1. Find an available pending job.
2. Lock the selected row.
3. Change its status to processing.
4. Commit the transaction.
5. Process the job outside the database transaction.
The Go application implements this pattern in its claim-job command.

SKIP LOCKED does not automatically change a job's status. The application must update the selected record.

## Part 4: Deadlocks

### 11. What Is a Deadlock?

A deadlock occurs when two or more transactions hold locks that the other transactions need.

For example:
- Transaction A locks Doctor Alpha.
- Transaction B locks Doctor Beta.
- Transaction A requests Doctor Beta and must wait.
- Transaction B requests Doctor Alpha and must wait.
Both transactions are now waiting for one another.

PostgreSQL detects the deadlock and aborts one of the transactions so that the other can proceed.

### 12. PostgreSQL Deadlock Error

The PostgreSQL deadlock error has SQLSTATE:
40P01

The application can identify this error and decide whether to retry the transaction.

A retry must execute the entire transaction again, starting with a new transaction. It should not continue using a transaction that PostgreSQL has aborted.

### 13. Preventing Deadlocks with Consistent Lock Ordering

One practical prevention strategy is to acquire locks in a consistent order.

For example, when transferring money between two accounts, always lock the account with the smaller ID first.

The Go application's transfer operation follows this approach.

Consistent lock ordering reduces the possibility of transactions acquiring the same resources in opposite orders.

Other useful practices include:
- Keeping transactions short.
- Avoiding unnecessary locks.
- Performing slow external operations outside database transactions.
- Acquiring required locks in a predictable order.
- Handling deadlock errors explicitly.

## Part 5: Monitoring Locks

PostgreSQL provides system views and functions for investigating locks and blocked transactions.

### 14. Inspect Active Database Sessions

SELECT
    pid,
    usename,
    state,
    wait_event_type,
    wait_event,
    query
FROM pg_stat_activity
WHERE datname = current_database()
ORDER BY pid;

pg_stat_activity provides information about database sessions, their state, and what they are currently executing or waiting for.

### 15. Inspect Locks

SELECT
    locktype,
    relation::regclass AS relation,
    mode,
    granted,
    pid
FROM pg_locks
WHERE relation = 'locking_lab.accounts'::regclass;

The granted column indicates whether a requested lock has been granted.

### 16. Identify Blocking Transactions

SELECT
    pid,
    pg_blocking_pids(pid) AS blocking_pids,
    query
FROM pg_stat_activity
WHERE cardinality(pg_blocking_pids(pid)) > 0;

pg_blocking_pids() returns the process IDs of sessions blocking a given session.

These tools help investigate lock contention and diagnose database concurrency problems.

## Part 6: Go Application

### 17. Application Overview

The Go application demonstrates how to apply PostgreSQL locking and transaction techniques in a real program.

It uses:
- database/sql for database operations.
- pgx as the PostgreSQL driver.
- Contexts for database operations.
- SQL transactions for safe updates.
- SELECT ... FOR UPDATE for account operations.
- Consistent lock ordering for transfers.
- FOR UPDATE SKIP LOCKED for job claiming.
- PostgreSQL SQLSTATE 40P01 for deadlock detection.
- Bounded retries for deadlocked transactions.

### 18. Configure the Database Password

The application reads the PostgreSQL password from the DB_PASSWORD environment variable.

Set it in your terminal:
read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD

The password is hidden while being entered.

Do not hard-code database passwords or commit credentials to Git.

The application is configured for the local development database:
Setting	Value
Host	localhost
Port	5432
Database	employee_management
User	app_user
Password	DB_PASSWORD environment variable
SSL Mode	disable


The local sslmode=disable configuration is for this development exercise, not production deployment.

### 19. Install Dependencies

From the project directory:
go mod tidy

The main dependencies are:
- github.com/jackc/pgx/v5
- github.com/DATA-DOG/go-sqlmock

### 20. Run the Application

#### List Accounts and Jobs

go run . list

Displays account balances and job statuses.

#### Withdraw Money

go run . withdraw 1 10000

Withdraws 10,000 cents (100.00 currency units) from account ID 1.

The amount argument is expressed in cents, not whole currency units.

The operation locks the account row, checks that sufficient funds are available, updates the balance, and commits the transaction.

If the account does not have enough funds, the transaction fails without applying the withdrawal.

#### Transfer Money

go run . transfer 1 2 5000

Transfers 5,000 cents (50.00 currency units) from account ID 1 to account ID 2.

The application locks both account rows in ascending account ID order before checking and updating their balances.

This consistent lock ordering helps prevent transfer transactions from deadlocking one another.

#### Claim a Job

go run . claim-job

Claims one pending job using FOR UPDATE SKIP LOCKED and changes its status to processing.

Run the command repeatedly to claim additional available jobs.

If no pending jobs remain, the application reports that no jobs are available.

## Part 7: Deadlock Retry Implementation

### 21. Detecting Deadlocks in Go

The application uses PostgreSQL's error code to distinguish deadlocks from ordinary application errors.

The relevant SQLSTATE is:
40P01

The isDeadlock helper uses Go's error inspection facilities to identify PostgreSQL errors, including wrapped errors.

Ordinary errors, such as unique constraint violations, are not treated as deadlocks.

### 22. Retrying Transactions

The withDeadlockRetry function:
1. Begins a new database transaction.
2. Executes the requested operation.
3. Commits if the operation succeeds.
4. Rolls back when an operation fails.
5. Checks whether the error represents a deadlock.
6. Retries deadlocked transactions up to three attempts.
7. Uses increasing delays before retries.
The retry delays are:
Retry	Delay
First retry	100 ms
Second retry	200 ms


If all attempts fail, the error is returned to the caller.

The entire transaction is retried rather than attempting to continue with an aborted transaction.

This is a basic bounded retry strategy. Production systems may additionally use randomized backoff, structured logging, metrics, and carefully designed idempotency guarantees.

## Part 8: Unit Testing

### 23. Test Coverage

The project includes unit tests for input validation, PostgreSQL deadlock detection, and transaction retry behavior.

#### Input Validation

TestParsePositiveInt64 checks:
- Valid positive integers.
- Large integers.
- Zero.
- Negative values.
- Non-numeric input.
- Empty input.
- Decimal input.
- Integer overflow.

#### Deadlock Detection

TestIsDeadlock checks:
- PostgreSQL deadlock errors.
- Wrapped deadlock errors.
- Unique constraint violations.
- Ordinary application errors.
- Nil errors.

#### Transaction Retry Behavior

The retry tests verify:
- Successful transactions.
- Successful retries after deadlocks.
- No retry for ordinary errors.
- Correct exhaustion of retry attempts.
go-sqlmock allows the transaction behavior to be tested without requiring a live PostgreSQL connection for every unit test.

### 24. Run Tests

Run all tests:
go test -count=1 -v ./...

Run tests without verbose output:
go test ./...

## Part 9: Verification

Run the following checks before committing.

#### Format Go Files

gofmt -w main.go main_test.go

#### Static Analysis

go vet ./...

#### Run Tests

go test -count=1 -v ./...

#### Build the Application

go build -o /tmp/row-locking-lab .

#### Inspect the Build

ls -lh /tmp/row-locking-lab

#### Check Whitespace Errors

From the repository root:
git diff --check

## Part 10: Important Lessons and Limitations

### 25. Key Takeaways

- Concurrent database operations require careful coordination.
- Row-level locks help protect records from conflicting operations.
- FOR UPDATE is useful when a transaction must safely read and modify a row.
- NOWAIT avoids waiting for an unavailable lock.
- SKIP LOCKED is useful for concurrent workers claiming jobs.
- Deadlocks occur when transactions wait on resources held by one another.
- PostgreSQL detects deadlocks and aborts a transaction to resolve them.
- Consistent lock ordering helps prevent common deadlock scenarios.
- Go applications should handle deadlock errors and retry complete transactions when appropriate.
- Unit tests can verify transaction retry logic without depending on a live database.

### 26. Current Application Limitations

This project is a learning exercise, not a complete production job-processing system.
- The job command claims jobs and marks them as processing; it does not execute or complete the jobs.
- There is no background worker or automatic recovery of abandoned processing jobs.
- There is no authentication or authorization layer.
- The retry strategy is intentionally simple and bounded.
- The database connection configuration is designed for local development.
- The SQL lab and Go application use a local PostgreSQL database.
These limitations provide useful opportunities for future exercises involving connection pooling, background workers, migrations, integration testing, and production database reliability.

## Conclusion

Day 53 demonstrates how PostgreSQL row-level locking protects concurrent database operations and how deadlocks can arise when transactions acquire locks in conflicting orders.

The practical SQL exercises explored PostgreSQL's row-lock modes, lock waiting, job claiming, deadlock detection, and lock monitoring.

The Go application then applied these ideas to account withdrawals, transfers, and job claiming, with bounded deadlock retries and unit tests.

The result is a practical foundation for building Go applications that interact safely with PostgreSQL under concurrent workloads.
