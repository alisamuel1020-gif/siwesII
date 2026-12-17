# Day 60 — Advanced PostgreSQL Concurrency: Deadlocks, Lock Timeouts, and Transaction Retries

## Overview

Day 60 explores advanced PostgreSQL concurrency behavior in Go.

The project examines how concurrent transactions can conflict when they
attempt to acquire locks on database rows. It demonstrates PostgreSQL
deadlock detection, lock timeouts, and transaction retry handling.

The implementation uses Go's `database/sql` package with the pgx PostgreSQL
driver. Integration tests use disposable PostgreSQL 16 containers through
Testcontainers for Go.

A transaction retry helper recognizes PostgreSQL deadlock and serialization
failure errors. It retries eligible operations using exponential backoff,
while returning non-retryable errors immediately.

## Learning Objectives

By completing this exercise, you should be able to:

1. Explain how PostgreSQL row-level locks work.
2. Understand how concurrent transactions can produce deadlocks.
3. Configure and test PostgreSQL lock timeouts.
4. Recognize PostgreSQL deadlock and serialization failure SQLSTATE codes.
5. Implement transaction retries in Go.
6. Use exponential backoff between retry attempts.
7. Respect context cancellation during retry delays.
8. Preserve errors for inspection with `errors.Is` and `errors.As`.
9. Understand why retryable transaction callbacks must avoid external side
   effects.
10. Test concurrency behavior against a real PostgreSQL database using
    Testcontainers.

## Technologies

- Go 1.26.8
- PostgreSQL 16
- `database/sql`
- pgx v5 PostgreSQL driver
- Testcontainers for Go
- Docker
- Go standard library `errors`, `context`, and `time` packages

## Project Structure

```text
day60/
├── go.mod
├── go.sum
├── README.md
├── schema.sql
├── test_helpers_test.go
├── transaction.go
└── transaction_test.go
```


## File Responsibilities

- transaction.go: Retry configuration, PostgreSQL error classification,
  and transaction retry implementation.
- transaction_test.go: Unit and PostgreSQL integration tests for lock
  timeouts, deadlocks, retry behavior, and cancellation.
- schema.sql: Database tables, constraints, and indexes used by the tests.
- test_helpers_test.go: Disposable PostgreSQL container setup and test
  helpers.
- go.mod: Module definition and dependencies.
- go.sum: Dependency checksums.
- README.md: Project documentation and instructions.

## Understanding PostgreSQL Locks

PostgreSQL uses locks to coordinate concurrent database operations.

When a transaction modifies a row, it can acquire a row-level lock that
prevents conflicting operations from proceeding until the lock is released.

For example, consider two transactions attempting to update the same
account:
1. Transaction A locks the account row.
2. Transaction B attempts to lock the same row.
3. Transaction B must wait until Transaction A releases its lock.
This behavior protects database consistency, but transactions that wait for
each other can create concurrency problems.

## Lock Timeouts

A transaction can wait for a lock longer than an application should tolerate.

PostgreSQL provides the lock_timeout setting to limit how long a statement
waits to acquire a lock.

The setting can be applied to an individual transaction:
```sql
SET LOCAL lock_timeout = '200ms';
```


SET LOCAL applies the setting only for the current transaction.

If the lock cannot be acquired before the timeout expires, PostgreSQL
returns SQLSTATE 55P03 (lock_not_available).

A lock timeout is not the same as a deadlock. It indicates that a lock could
not be acquired within the configured period.

The Day 60 integration tests verify this behavior using two concurrent
transactions attempting to lock the same account.

## Understanding Deadlocks

A deadlock occurs when transactions hold locks that other transactions
need, creating a circular wait.

For example:
1. Transaction A locks account 1.
2. Transaction B locks account 2.
3. Transaction A requests account 2.
4. Transaction B requests account 1.
Neither transaction can proceed because each is waiting for the other.

PostgreSQL detects deadlocks and aborts one of the transactions so that the
other can continue.

The PostgreSQL SQLSTATE code for a deadlock is:
```text
40P01
```


The Day 60 deadlock integration test creates two transactions that acquire
account locks in opposite order. It verifies that PostgreSQL detects the
deadlock and allows the surviving transaction to complete.

## PostgreSQL Transaction Error Codes

Not every database error should trigger a transaction retry.

This project recognizes two retryable PostgreSQL SQLSTATE codes.

| SQLSTATE | Meaning | Retryable |
| --- | --- | --- |
| `40P01` | Deadlock detected | Yes |
| `40001` | Serialization failure | Yes |
| `55P03` | Lock not available | No |
| `57014` | Query canceled | No |

A lock timeout should not automatically be treated as a deadlock. Whether
an application retries a lock timeout is a separate policy decision.

## Identifying Retryable Errors

The IsRetryableTransactionError function uses errors.As to inspect
PostgreSQL errors, including wrapped errors.

It returns true for deadlocks and serialization failures.
```go
func IsRetryableTransactionError(err error) bool {
    var pgErr *pgconn.PgError
    if !errors.As(err, &pgErr) {
        return false
    }

    return pgErr.Code == "40P01" || pgErr.Code == "40001"
}
```

Using errors.As allows the application to inspect the underlying
PostgreSQL error without requiring the error to be returned directly.

## Transaction Retry Configuration

The retry behavior is controlled by RetryConfig.
```go
type RetryConfig struct {
    MaxAttempts int
    InitialWait time.Duration
    MaxWait     time.Duration
}
```


The configuration contains three fields:
- MaxAttempts: Maximum number of transaction attempts.
- InitialWait: Delay before the first retry.
- MaxWait: Maximum delay between retries.
The default configuration is:
```go
func DefaultRetryConfig() RetryConfig {
    return RetryConfig{
        MaxAttempts: 5,
        InitialWait: 50 * time.Millisecond,
        MaxWait:     2 * time.Second,
    }
}
```

The maximum wait prevents exponential backoff from increasing indefinitely.

Invalid configurations are rejected with ErrInvalidRetryConfig.

## Exponential Backoff

Immediately retrying a failed transaction can increase database pressure,
especially when many transactions fail simultaneously.

Exponential backoff progressively increases the delay between attempts.

With the default configuration, the retry delays are:

| Retry | Delay |
| --- | ---: |
| First retry | 50 ms |
| Second retry | 100 ms |
| Third retry | 200 ms |
| Fourth retry | 400 ms |

The configured maximum wait limits subsequent delays.

This gives conflicting transactions time to make progress before another
attempt begins.

## Implementing Transaction Retries

WithTransactionRetry executes an operation inside a database transaction.

Its main responsibilities are:
1. Validate the context, database, callback, and retry configuration.
2. Begin a transaction.
3. Execute the supplied operation.
4. Commit if the operation succeeds.
5. Roll back if the operation fails.
6. Determine whether the error is retryable.
7. Wait before retrying.
8. Stop when the operation succeeds, the context is canceled, or the
   maximum number of attempts is reached.
The function accepts a transaction callback:
```go
operation func(*sql.Tx) error
```


The callback receives the active transaction and returns an error if an
operation fails.

A successful callback does not guarantee a successful transaction:
the commit can also fail. Retryable commit errors are therefore considered
by the retry logic.

## Why Retry Callbacks Must Be Safe

A retryable operation can execute more than once.

For this reason, the callback should avoid non-transactional side effects
such as:
- Sending an email.
- Publishing an external message.
- Charging a payment provider.
- Making an irreversible HTTP request.
If the transaction fails and the callback is retried, those actions could
happen multiple times.

Keep retryable work inside the database transaction where possible.
For external side effects, consider an outbox pattern or another
idempotency mechanism.

## Context Cancellation

Transaction retries should respect the lifetime of the request or
operation that initiated them.

The implementation checks the context before beginning each attempt.

During backoff, it waits for either:
- The retry timer to expire.
- The context to be canceled.
If the context is canceled, the retry process stops and returns the
context error.

This prevents an application from continuing to wait and retry after the
caller has abandoned the operation.

## Error Handling

The implementation defines two package-level errors:
- ErrInvalidRetryConfig: The retry configuration or required input is
  invalid.
- ErrRetriesExhausted: All configured attempts failed with retryable
  errors.
Errors are wrapped to preserve their original causes.

This allows callers to inspect errors using the standard library:
```go
errors.Is(err, ErrRetriesExhausted)
```


For PostgreSQL errors, callers can also use errors.As to retrieve the
underlying *pgconn.PgError and inspect its SQLSTATE code.

## Testcontainers

The integration tests use Testcontainers for Go to start disposable
PostgreSQL 16 instances.

Each integration test receives its own database environment.

The test helper:
1. Creates a context with a startup timeout.
2. Starts a PostgreSQL container.
3. Waits for PostgreSQL to become ready.
4. Obtains the container connection string.
5. Opens a database connection through pgx.
6. Configures the connection pool.
7. Executes schema.sql.
8. Registers database and container cleanup.
These tests exercise actual PostgreSQL behavior rather than relying only
on mocked database responses.

The tests do not require modifying existing development databases.

## Running the Project

Navigate to the project directory:
```bash
cd ~/Desktop/SIWES/Go_Engineering/week09/day60
```


Download dependencies:
```bash
go mod download
```


Ensure Docker is running before executing the integration tests.

Run the complete test suite:
```bash
go test ./... -count=1
```


Run the tests with the race detector:
```bash
go test -race ./...
```


Run tests in a randomized order:
```bash
go test -shuffle=on ./...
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
go test -c -o /tmp/day60.test
```


Remove the generated test binary:
```bash
rm -f /tmp/day60.test
```


Verify module checksums:
```bash
go mod verify
```


Check for whitespace errors in Git changes:
```bash
git diff --check
```



## Test Coverage

The test suite covers:
1. Classification of PostgreSQL retryable errors.
2. Handling of wrapped PostgreSQL errors.
3. Rejection of invalid retry configurations.
4. Default retry configuration values.
5. PostgreSQL lock timeout behavior.
6. PostgreSQL deadlock detection.
7. Successful transaction retry after a deadlock error.
8. Retry exhaustion after repeated serialization failures.
9. Preservation of the underlying PostgreSQL error.
10. Immediate return for non-retryable errors.
11. Cancellation during a retry delay.
12. Rejection of a nil context.

## Key Lessons

- Row-level locks coordinate concurrent database operations.
- Transactions can deadlock when they acquire conflicting locks in
  different orders.
- PostgreSQL detects deadlocks and aborts one of the conflicting
  transactions.
- Lock timeouts and deadlocks are different database conditions.
- SQLSTATE codes provide a reliable way to classify PostgreSQL errors.
- Deadlock and serialization failures can be candidates for transaction
  retries.
- Exponential backoff reduces repeated contention.
- Context cancellation should stop pending retry attempts.
- Retry callbacks must be safe to execute more than once.
- Error wrapping should preserve the underlying error for inspection.
- Integration tests should use disposable databases rather than shared
  development data.

## Conclusion

Day 60 demonstrates how Go applications can handle advanced PostgreSQL
concurrency problems.

The project combines lock timeout testing, deadlock detection, SQLSTATE
error classification, transaction retries, exponential backoff, and
context-aware cancellation.

These techniques help build database applications that behave more
reliably when multiple transactions compete for shared resources.
