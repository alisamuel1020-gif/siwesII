# Week 08 — Day 52: PostgreSQL Transactions and Isolation Levels

## 1. Overview

This project explores PostgreSQL transaction management, ACID properties,
transaction isolation levels, concurrent database operations, and implementing
reliable transactions in Go using `database/sql` and the pgx PostgreSQL driver.

The practical exercises demonstrate how PostgreSQL maintains data consistency
when multiple transactions execute concurrently. They also show how Go
applications can manage commits, rollbacks, row-level locks, serialization
failures, and transaction retries.

**Programme:** Go Engineering SIWES <br>
**Week:** 08 <br>
**Day:** 52 <br>
**Topic:** PostgreSQL Transactions and Isolation Levels <br>
**Database:** PostgreSQL <br>
**Go Version:** 1.26.8 <br>
**PostgreSQL Driver:** pgx v5.13.0 <br>
**Go Module:** `transaction-demo`

---

## 2. Learning Objectives

By completing this project, I practised how to:

1. Explain and apply the ACID properties.
2. Start, commit, and roll back PostgreSQL transactions.
3. Understand PostgreSQL transaction isolation levels.
4. Demonstrate non-repeatable reads using concurrent database sessions.
5. Understand PostgreSQL Multi-Version Concurrency Control (MVCC).
6. Compare READ COMMITTED, REPEATABLE READ, and SERIALIZABLE.
7. Understand dirty reads, phantom reads, and serialization anomalies.
8. Demonstrate write-skew prevention using SERIALIZABLE transactions.
9. Manage database transactions in Go using `database/sql`.
10. Lock database rows using `SELECT ... FOR UPDATE`.
11. Detect PostgreSQL serialization failures using SQLSTATE codes.
12. Implement bounded transaction retries.
13. Write automated Go unit tests for transaction-related logic.

---

## 3. Technologies Used

| Technology | Purpose |
|---|---|
| Go 1.26.8 | Application development |
| PostgreSQL | Relational database |
| database/sql | Go database interface |
| pgx v5.13.0 | PostgreSQL driver |
| psql | PostgreSQL command-line client |
| Go testing package | Automated unit tests |

---

## 4. Project Structure

```text
day52/
├── README.md
├── go.mod
├── go.sum
├── main.go
├── main_test.go
└── transactions.sql
```
| File | Description |
| --- | --- |
| README.md | Project documentation |
| go.mod | Go module configuration and dependencies |
| go.sum | Dependency checksums |
| main.go | Go transaction implementation |
| main_test.go | Automated unit tests |
| transactions.sql | PostgreSQL transaction and isolation exercises |


## PART A: DATABASE TRANSACTIONS

### 5. Understanding Database Transactions
A database transaction is a sequence of database operations treated as one
logical unit of work.

A transaction ensures that related operations either complete successfully
together or are rolled back when an error occurs.

For example, transferring money between two bank accounts involves:
1. Deducting money from the sender.
2. Adding the same amount to the receiver.
Both operations must succeed together. If the destination account cannot be
credited, the sender's account must not lose money.

Without transactions, a failure between these operations could leave the
database in an inconsistent state.

### 6. ACID Properties
ACID describes four important properties of reliable database transactions.

#### 6.1 Atomicity
Atomicity means that all operations in a transaction succeed together or none
of them take effect.

For example, if an account is debited but the destination account cannot be
credited, the debit must be rolled back.

#### 6.2 Consistency
Consistency ensures that a transaction moves the database from one valid
state to another.

Database constraints help enforce consistency.

The accounts table uses:
CHECK (balance >= 0)

This prevents account balances from becoming negative.

#### 6.3 Isolation
Isolation controls how concurrent transactions interact.

It determines which changes made by one transaction can be observed by another
transaction.

PostgreSQL provides different isolation levels to control this behaviour.

#### 6.4 Durability
Durability means that once a transaction commits successfully, its changes
are persisted according to PostgreSQL's durability guarantees.

A successfully committed transaction is not automatically undone when the
application disconnects.

### 7. PostgreSQL Transaction Commands
PostgreSQL provides transaction commands for controlling database operations.
BEGIN
Starts a transaction.
BEGIN;

COMMIT
Permanently commits the changes made within the current transaction.
COMMIT;

ROLLBACK
Discards changes made within the current transaction.
ROLLBACK;

Example
BEGIN;

UPDATE accounts
SET balance = balance - 1000
WHERE account_id = 1;

UPDATE accounts
SET balance = balance + 1000
WHERE account_id = 2;

COMMIT;

Both account updates belong to the same transaction.

If an operation fails before the commit, the transaction can be rolled back.

## PART B: SQL PRACTICAL EXERCISES

### 8. Creating the Transaction Lab Schema
The exercises use a dedicated PostgreSQL schema named transaction_lab
inside the employee_management database.
CREATE SCHEMA IF NOT EXISTS transaction_lab;

The accounts table is defined as:
CREATE TABLE transaction_lab.accounts (
    account_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_name VARCHAR(100) NOT NULL,
    balance NUMERIC(12, 2) NOT NULL CHECK (balance >= 0)
);

Two sample accounts are inserted:
Account ID	Account Name	Initial Balance
1	Account A	50,000
2	Account B	30,000


The CHECK constraint prevents a balance below zero.

### 9. Successful Transaction Demonstration
A transfer of 10,000 from Account A to Account B was performed inside a
single transaction.
BEGIN;

UPDATE transaction_lab.accounts
SET balance = balance - 10000
WHERE account_id = 1;

UPDATE transaction_lab.accounts
SET balance = balance + 10000
WHERE account_id = 2;

COMMIT;

The transaction committed successfully.

Expected balances:
Account	Balance Before	Balance After
Account A	50,000	40,000
Account B	30,000	40,000
Combined	80,000	80,000


The combined balance remained unchanged.

### 10. Rollback Demonstration
A second transaction attempted to deduct 5,000 from Account A.
BEGIN;

UPDATE transaction_lab.accounts
SET balance = balance - 5000
WHERE account_id = 1;

ROLLBACK;

The transaction was rolled back.

The deduction did not persist, and the account balances remained unchanged.

This demonstrated how ROLLBACK reverses uncommitted database modifications.

Important: transactions.sql drops and recreates
transaction_lab.accounts. Running the script again resets the exercise
accounts and their balances. Do not rerun it if you need to preserve existing
account data.

## PART C: TRANSACTION ISOLATION LEVELS

### 11. Understanding Isolation Levels
An isolation level determines how concurrent transactions interact when
reading and modifying the same database records.

PostgreSQL supports four SQL isolation-level names:
1. READ UNCOMMITTED
2. READ COMMITTED
3. REPEATABLE READ
4. SERIALIZABLE
PostgreSQL treats READ UNCOMMITTED as READ COMMITTED.

Therefore, PostgreSQL does not permit dirty reads, even when READ UNCOMMITTED
is explicitly requested.
Isolation Level Comparison
Isolation Level	Dirty Reads	Non-repeatable Reads	Phantom Reads
READ UNCOMMITTED	Not possible in PostgreSQL	Possible	Possible
READ COMMITTED	Not possible	Possible	Possible
REPEATABLE READ	Not possible	Prevented	Prevented in PostgreSQL
SERIALIZABLE	Not possible	Prevented	Prevented


SERIALIZABLE additionally prevents serialization anomalies by rejecting
transactions when necessary.

### 12. READ COMMITTED
READ COMMITTED is PostgreSQL's default transaction isolation level.

Each SQL statement obtains a snapshot of data committed before that statement
began.

A transaction can therefore see changes committed by another transaction
between two successive queries.
Practical Demonstration
Two independent PostgreSQL sessions were used.

Session A:
SET search_path TO transaction_lab;

BEGIN;

SET TRANSACTION ISOLATION LEVEL READ COMMITTED;

SELECT account_id, account_name, balance
FROM accounts
WHERE account_id = 1;

Session A initially observed a balance of 40,000.

Session B:
SET search_path TO transaction_lab;

BEGIN;

UPDATE accounts
SET balance = balance + 5000
WHERE account_id = 1;

COMMIT;

SELECT account_id, account_name, balance
FROM accounts
WHERE account_id = 1;

Session B committed the update and observed a balance of 45,000.

Session A then repeated its original SELECT without ending its transaction.

It also observed 45,000.
Observation
Session A observed two different balances for the same account within one
transaction.

This demonstrated a non-repeatable read.

The reason is that READ COMMITTED obtains a new snapshot for every statement.

### 13. REPEATABLE READ
REPEATABLE READ provides a stable transaction snapshot.

Changes committed by other transactions after the current transaction's
snapshot was established are not visible to subsequent queries in that
transaction.
Practical Demonstration
Two separate PostgreSQL sessions were used.

Session A:
SET search_path TO transaction_lab;

BEGIN;

SET TRANSACTION ISOLATION LEVEL REPEATABLE READ;

SELECT account_id, account_name, balance
FROM accounts
WHERE account_id = 1;

Session A initially observed a balance of 50,000.

Session B:
SET search_path TO transaction_lab;

BEGIN;

UPDATE accounts
SET balance = balance + 5000
WHERE account_id = 1;

COMMIT;

SELECT account_id, account_name, balance
FROM accounts
WHERE account_id = 1;

Session B committed the update and observed 55,000.

Session A repeated its SELECT.

It continued to observe 50,000 until its transaction ended.
Observation
The transaction retained its original snapshot despite another transaction
committing an update.

This demonstrated PostgreSQL's Multi-Version Concurrency Control (MVCC).

PostgreSQL's REPEATABLE READ also prevents phantom reads. However, snapshot
isolation does not eliminate every possible serialization anomaly.

### 14. SERIALIZABLE
SERIALIZABLE is PostgreSQL's strongest transaction isolation level.

It ensures that successfully committed concurrent transactions have an
outcome equivalent to some serial execution order.

PostgreSQL implements Serializable Snapshot Isolation (SSI) to detect
dangerous read/write dependency patterns.

A transaction may be aborted when PostgreSQL determines that allowing it to
commit could produce an outcome inconsistent with serial execution.
Practical Demonstration: Write Skew
A doctors table was created to represent an on-call scheduling system.

The business rule was:

At least one doctor must remain on call.

The table:
DROP TABLE IF EXISTS transaction_lab.doctors;

CREATE TABLE transaction_lab.doctors (
    doctor_id INTEGER PRIMARY KEY,
    doctor_name VARCHAR(100) NOT NULL,
    on_call BOOLEAN NOT NULL
);

INSERT INTO transaction_lab.doctors
    (doctor_id, doctor_name, on_call)
VALUES
    (1, 'Doctor A', TRUE),
    (2, 'Doctor B', TRUE);

Two separate PostgreSQL sessions began SERIALIZABLE transactions.

Both sessions checked how many doctors were currently on call:
BEGIN TRANSACTION ISOLATION LEVEL SERIALIZABLE;

SELECT COUNT(*) AS doctors_on_call
FROM transaction_lab.doctors
WHERE on_call = TRUE;

Both transactions initially observed two doctors on call.

Session A:
UPDATE transaction_lab.doctors
SET on_call = FALSE
WHERE doctor_id = 1;

COMMIT;

Session A committed successfully.

Session B:
UPDATE transaction_lab.doctors
SET on_call = FALSE
WHERE doctor_id = 2;

COMMIT;

PostgreSQL rejected one transaction with a serialization failure.

Observed error:
ERROR: could not serialize access due to read/write dependencies
among transactions

The error included SQLSTATE:
40001

Verification
The final state was checked using:
SELECT doctor_id, doctor_name, on_call
FROM transaction_lab.doctors
ORDER BY doctor_id;

SELECT COUNT(*) AS doctors_still_on_call
FROM transaction_lab.doctors
WHERE on_call = TRUE;

Observed result:
Doctor ID	Doctor Name	On Call
1	Doctor A	FALSE
2	Doctor B	TRUE


The number of doctors still on call was one.
Observation
PostgreSQL prevented the demonstrated write-skew anomaly by aborting one
transaction.

The important lesson is that SERIALIZABLE does not necessarily abort the
transaction that commits second. Either transaction may be selected for
cancellation.

The failed transaction must be retried from the beginning if the application
wants to attempt the operation again.

## PART D: MULTI-VERSION CONCURRENCY CONTROL

### 15. Understanding MVCC
Multi-Version Concurrency Control (MVCC) is PostgreSQL's mechanism for
managing concurrent access to database records.

Instead of requiring every reader to block behind every writer, PostgreSQL
maintains multiple row versions and allows transactions to work with snapshots
of the data.

This allows readers and writers to operate concurrently in many situations.
What the Experiments Demonstrated
- READ COMMITTED obtains a new snapshot for each statement.
- REPEATABLE READ retains a stable snapshot for the transaction.
- SERIALIZABLE adds checks for dangerous read/write dependency patterns.
- PostgreSQL may abort a transaction to prevent an inconsistent serializable
  outcome.
MVCC is central to PostgreSQL's concurrency model.

## PART E: GO TRANSACTION IMPLEMENTATION

### 16. Go Application Overview
The Go application implements a bank transfer using:
database/sql

The PostgreSQL driver is registered through:
import _ "github.com/jackc/pgx/v5/stdlib"

The application connects to the employee_management database and uses the
transaction_lab.accounts table.

The implementation demonstrates:
1. Connecting to PostgreSQL.
2. Reading account balances.
3. Starting a SERIALIZABLE transaction.
4. Locking the source account.
5. Checking the available balance.
6. Debiting the source account.
7. Crediting the destination account.
8. Committing the transaction.
9. Rolling back failed operations.
10. Retrying serialization failures.

### 17. Database Connection
The application reads the PostgreSQL password from an environment variable:
password := os.Getenv("DB_PASSWORD")

The connection is opened using:
db, err := sql.Open("pgx", dsn)

The connection is verified with:
db.PingContext(ctx)

The exercise uses these connection settings:
Setting	Value
Host	localhost
Port	5432
Database	employee_management
Username	app_user
Password	DB_PASSWORD environment variable
SSL Mode	disable


The password is not hard-coded in the source file.

### 18. Starting a Go Transaction
The application starts a SERIALIZABLE transaction using BeginTx:
tx, err := db.BeginTx(ctx, &sql.TxOptions{
    Isolation: sql.LevelSerializable,
})

The sql.TxOptions configuration specifies the isolation level for the
transaction.

### 19. Locking the Source Account
The source account is selected using:
SELECT balance
FROM transaction_lab.accounts
WHERE account_id = $1
FOR UPDATE;

FOR UPDATE obtains a row-level lock on the selected account.

This prevents conflicting updates to that row while the transaction is active.

The application also checks that the source account has sufficient funds
before performing the transfer.

### 20. Updating Account Balances
The application debits the source account:
UPDATE transaction_lab.accounts
SET balance = balance - $1
WHERE account_id = $2;

It then credits the destination account:
UPDATE transaction_lab.accounts
SET balance = balance + $1
WHERE account_id = $2;

Both operations use the same transaction.

The application checks the number of affected rows to ensure that both account
updates succeeded.

If the destination account does not exist, the application returns an error
instead of committing the debit.

### 21. Committing a Transaction
When all operations succeed, the application commits:
if err := tx.Commit(); err != nil {
    return fmt.Errorf("commit transaction: %w", err)
}

A successful commit makes the transaction's changes permanent.

### 22. Rolling Back a Transaction
The application uses:
defer tx.Rollback()

This ensures that an unfinished transaction is rolled back when the function
returns.

If the transaction has already committed, the deferred rollback has no
further effect on the committed data.

This is an important safety pattern when implementing transactions with
database/sql.

## PART F: SERIALIZATION FAILURE HANDLING

### 23. PostgreSQL SQLSTATE Codes
PostgreSQL uses SQLSTATE codes to identify database errors.

Two relevant codes are:
SQLSTATE	Meaning
40001	Serialization failure
23505	Unique constraint violation


The application uses pgconn.PgError to inspect PostgreSQL-specific errors.

The errors.As function allows the application to recognise a PostgreSQL
error even when it is wrapped by another Go error.

The serialization failure check is based on SQLSTATE 40001.

Only serialization failures are considered retryable by the current
implementation.

### 24. Bounded Retry Mechanism
The application implements a bounded retry mechanism.

The retry process is:
1. An operation encounters a serialization failure.
2. The failed transaction ends.
3. The application waits briefly.
4. A new transaction begins.
5. The complete transfer operation is attempted again.
6. The application stops after the configured retry limit.
The retry delay increases between attempts.
Why Retry the Entire Transaction?
A serialization failure means PostgreSQL could not safely commit the
transaction using the observed execution history.

Retrying only the failed SQL statement would not recreate the original
transaction's complete logic and snapshot.

The application must therefore repeat the entire transaction.
Important Engineering Consideration
External side effects should not be repeated inside an operation that may be
retried.

For example, sending an email or making an external payment request inside
the retryable transaction function could result in duplicate side effects.

Production applications should separate database transactions from external
side effects and use appropriate idempotency mechanisms.

Deadlock failures (40P01) are a separate error category and are not retried
by this implementation.

## PART G: ROLLBACK DEMONSTRATION IN GO

### 25. Deliberately Invalid Transfer
The Go application first attempts a transfer to a destination account that
does not exist.

The source account is debited first, but the destination update affects no
rows.

The application detects that the destination account was not updated and
returns an error.

Because the transaction has not committed, the deferred rollback restores
the original source balance.

The application then displays the account balances again to demonstrate that
the failed transfer did not change them.

### 26. Successful Transfer
After demonstrating rollback, the application performs a valid transfer of
5,000 from Account A to Account B.

Both updates succeed and the transaction commits.

The combined balance of the two accounts remains unchanged.

Each successful execution of the application performs another 5,000 transfer.
The application is therefore not idempotent and should not be run repeatedly
unless another transfer is intended.

## PART H: AUTOMATED TESTING

### 27. Unit Tests
The project includes automated tests in main_test.go.

The tests cover:
Test Case	Expected Behaviour
Zero transfer amount	Rejected
Negative transfer amount	Rejected
Serialization failure	Recognised
Unique constraint violation	Not treated as serialization failure
Ordinary error	Not treated as serialization failure
Nil error	Handled safely
Wrapped serialization failure	Recognised


These tests verify input validation and PostgreSQL error classification.

They use Go's standard testing package.
Run Tests
go test -v ./...

To disable cached results:
go test -count=1 -v ./...

Testing limitation: These are unit tests. They do not replace integration
tests against a real PostgreSQL instance.

## PART I: RUNNING THE PROJECT

### 28. Requirements
The project requires:
- Go 1.26.8 or a compatible newer version.
- PostgreSQL.
- A database named employee_management.
- A PostgreSQL role named app_user.
- Permission for app_user to connect to the database and create the
  exercise schema and tables.

### 29. Navigate to the Project
cd ~/Desktop/SIWES/Go_Engineering/week08/day52

### 30. Install Dependencies
go mod tidy

The project uses pgx v5.13.0.

### 31. Run the SQL Exercises
psql -h localhost -U app_user -d employee_management -W \
    -v ON_ERROR_STOP=1 -f transactions.sql

The command prompts for the PostgreSQL password.

Warning: The SQL script drops and recreates transaction_lab.accounts.
It resets the sample account data. Do not execute it again if you need to
preserve existing account balances.

### 32. Set the Database Password
The Go application reads its password from DB_PASSWORD.

Run:
read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD

The password is entered without being displayed in the terminal.

### 33. Run the Go Application
go run .

Alternatively, build and execute:
go build -o transaction-demo .
./transaction-demo

The application:
1. Connects to PostgreSQL.
2. Displays current account balances.
3. Attempts an invalid transfer to demonstrate rollback.
4. Displays balances after rollback.
5. Performs a valid transfer of 5,000.
6. Displays the resulting account balances.

### 34. Run Automated Tests
go test -count=1 -v ./...

### 35. Run Static Analysis
go vet ./...

### 36. Format the Go Files
gofmt -w main.go main_test.go

Check formatting without modifying files:
gofmt -d main.go main_test.go

## PART J: PRACTICAL RESULTS

### 37. SQL Experiment Results
The PostgreSQL exercises successfully demonstrated:
- Transaction commit.
- Transaction rollback.
- Non-repeatable reads under READ COMMITTED.
- Stable transaction snapshots under REPEATABLE READ.
- PostgreSQL MVCC behaviour.
- Serialization failure under SERIALIZABLE.
- Prevention of the demonstrated write-skew anomaly.
- Verification of the doctors-on-call business rule.

### 38. Go Application Results
The Go application successfully demonstrated:
- Connecting to PostgreSQL.
- Reading account balances.
- Starting a SERIALIZABLE transaction.
- Locking the source account row.
- Checking available funds.
- Debiting and crediting accounts atomically.
- Rolling back an invalid transfer.
- Completing a valid transfer.
- Preserving the combined account balance.
An observed successful transfer produced the following balances:
Account	Before Transfer	After Transfer
Account A	50,000	45,000
Account B	45,000	50,000
Combined	95,000	95,000


Actual balances may differ because the SQL exercises and application runs
modify the database.

### 39. Verification Results
The following verification commands completed successfully:
gofmt -d main.go main_test.go
go vet ./...
go test -count=1 -v ./...
go build -o transaction-demo .

The Go tests passed, static analysis completed successfully, and the
application built successfully.

The generated binary should be removed before committing:
rm -f transaction-demo

## PART K: ENGINEERING CONSIDERATIONS

### 40. Important Limitations
This project is an educational implementation, not a production banking
system.

The following improvements would be important in a production application.

#### 40.1 Monetary Precision
The PostgreSQL table uses NUMERIC(12,2), but the Go exercise uses float64
for transfer amounts.

Floating-point numbers cannot represent every decimal amount exactly.

Production financial applications should use integer minor currency units
(such as kobo) or an exact decimal implementation.

#### 40.2 Input Validation
Production implementations should validate:
- Source account IDs.
- Destination account IDs.
- Positive transfer amounts.
- Transfers between different accounts.
- Available account balances.

#### 40.3 Idempotency
A retry or repeated client request must not accidentally execute the same
transfer more than once.

Production applications should implement idempotency keys and appropriate
duplicate-request protection.

#### 40.4 Integration Testing
Unit tests do not verify actual PostgreSQL transaction behaviour.

Production systems should include integration tests using a real PostgreSQL
database, including concurrent transaction tests.

#### 40.5 Connection Management
Production applications should configure:
- Maximum open connections.
- Maximum idle connections.
- Connection lifetime.
- Connection timeouts.
- Query and transaction deadlines.

#### 40.6 Logging and Auditing
Financial operations should have structured logs and an audit trail.

Sensitive information, including passwords, should never be written to logs.

#### 40.7 Deadlocks
Deadlock errors and serialization failures are different PostgreSQL errors.

The current application retries SQLSTATE 40001 but does not retry deadlock
errors (40P01).

Production systems should define appropriate retry and recovery policies for
both error categories.

#### 40.8 External Side Effects
External operations should not be repeated blindly when a transaction is
retried.

Applications may need an outbox pattern or other reliable messaging
mechanism when database changes must trigger external actions.

### 41. Key Lessons
Through this project, I gained practical experience with:
- ACID properties.
- Transaction boundaries.
- BEGIN, COMMIT, and ROLLBACK.
- PostgreSQL transaction isolation levels.
- Concurrent database sessions.
- Non-repeatable reads.
- MVCC and transaction snapshots.
- Serializable Snapshot Isolation.
- Write-skew prevention.
- Row-level locking with FOR UPDATE.
- Go's database/sql transaction API.
- PostgreSQL SQLSTATE error handling.
- Bounded transaction retries.
- Automated Go unit testing.
- Database consistency and failure recovery.

### 42. Conclusion
This project extended my PostgreSQL and Go database engineering skills beyond
basic SQL queries and CRUD operations.

I explored how transactions preserve data consistency, how isolation levels
affect concurrent database operations, and how PostgreSQL detects
serialization anomalies.

I also implemented a Go application that performs atomic account transfers,
handles rollback scenarios, recognises serialization failures, and retries
failed transactions within a bounded limit.

The practical exercises strengthened my understanding of reliable database
operations and the importance of transaction management when developing
concurrent backend applications.
Project Status
Programme: Go Engineering SIWES
Week: 08
Day: 52
Topic: PostgreSQL Transactions and Isolation Levels
Status: Practical SQL exercises, Go implementation, and unit testing completed.
