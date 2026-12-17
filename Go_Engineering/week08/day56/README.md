# Day 56: Database Integration Testing

## Programme Information

| Item | Details |
|---|---|
| Programme | SIWES Go Engineering |
| Week | 08 |
| Day | 56 |
| Topic | Database Integration Testing |
| Language | Go |
| Database | PostgreSQL 16.16 |
| PostgreSQL Driver | pgx v5.13.0 |
| Database Interface | database/sql |
| Go Version | 1.26.8 |
| Project Type | Practical Engineering Lab |

---

## 1. Project Overview

This project explores database integration testing in Go using PostgreSQL.

Integration testing verifies that different parts of an application work together correctly. Unlike unit tests that may use mocked dependencies, database integration tests communicate with a real database and verify actual database behaviour.

This exercise implements a user repository and tests it against a dedicated PostgreSQL test database.

The project demonstrates how to:

- Connect to PostgreSQL through Go's `database/sql` package.
- Use pgx as the PostgreSQL driver.
- Protect databases with test database configuration checks.
- Create and retrieve database records.
- List, update, and delete records.
- Verify database constraints and SQL errors.
- Test transaction rollback.
- Configure and inspect database connection pools.
- Clean up database resources after tests.
- Run integration tests repeatedly and in randomized order.
- Use Go's race detector when testing database-backed code.

The project uses a users table with an automatically generated ID, a unique email address, and a creation timestamp.

---

## 2. Learning Objectives

By completing this exercise, I learned how to:

1. Explain database integration testing.
2. Understand the difference between unit testing and integration testing.
3. Connect Go applications to PostgreSQL using `database/sql`.
4. Register and use the pgx PostgreSQL driver.
5. Configure a dedicated test database.
6. Validate database connection configuration before modifying data.
7. Verify the active database and database user.
8. Create a repository around a database connection.
9. Implement database CRUD operations.
10. Handle missing database records.
11. Translate `sql.ErrNoRows` into an application-level error.
12. Verify unique and NOT NULL database constraints.
13. Inspect PostgreSQL error codes.
14. Test transaction rollback.
15. Configure database connection-pool limits.
16. Clean up database connections and test data.
17. Run integration tests with randomized ordering.
18. Use Go's race detector.
19. Verify that tests skip safely when the test database is not configured.

---

## 3. Technologies Used

| Technology | Purpose |
|---|---|
| Go 1.26.8 | Application programming language |
| PostgreSQL 16.16 | Relational database |
| pgx v5.13.0 | PostgreSQL driver |
| database/sql | Database connection management |
| context | Query timeouts and cancellation |
| errors | Application-level error handling |
| net/url | Parsing and validating the database URL |
| testing | Integration testing |
| go test | Running automated tests |
| go test -race | Race detection |
| go vet | Static analysis |
| Docker | Local PostgreSQL environment |

The project uses the standard Go database interface with pgx's standard-library driver registration.

---

## 4. Project Structure

    day56/
    ├── go.mod
    ├── go.sum
    ├── user.go
    ├── user_integration_test.go
    ├── test_helpers_test.go
    └── README.md

### File Responsibilities

| File | Responsibility |
|---|---|
| go.mod | Defines the Go module and dependencies |
| go.sum | Records dependency checksums |
| user.go | Defines the User model and repository operations |
| user_integration_test.go | Contains PostgreSQL integration tests |
| test_helpers_test.go | Configures and prepares the test database |
| README.md | Documents the exercise |

The Go source files use the `integration` package. This project is a repository and testing lab, not a standalone command-line application.

---

## 5. Understanding Database Integration Testing

Database integration testing verifies that application code communicates correctly with a real database.

For example, a repository may contain a function that inserts a user.

A unit test could replace the database with a mock. An integration test instead connects to PostgreSQL, executes the actual SQL statement, and verifies the resulting database record.

Integration tests help identify problems involving:

- SQL syntax.
- Database connectivity.
- Column types.
- Constraints.
- Query results.
- Transactions.
- Connection management.
- Database-specific error behaviour.

This exercise uses a real PostgreSQL database rather than an in-memory database or mocked repository.

### Unit Tests vs Integration Tests

| Unit Testing | Integration Testing |
|---|---|
| Tests a small unit of code | Tests multiple components working together |
| Often uses mocks or fakes | Uses real external dependencies |
| Usually executes quickly | Usually takes longer |
| May not require a database | Requires a configured database |
| Does not verify actual SQL execution | Verifies actual database behaviour |

---

## 6. Dedicated PostgreSQL Test Database

Tests must not use a development or production database.

A dedicated database named `day56_test_db` was created for this exercise.

The local PostgreSQL environment uses:

| Setting | Value |
|---|---|
| Database | day56_test_db |
| Database user | day55_user |
| Host | 127.0.0.1 |
| Host port | 5434 |
| PostgreSQL version | 16.16 |

The database connection is supplied through the `TEST_DATABASE_URL` environment variable.

Example:

    export TEST_DATABASE_URL='postgres://day55_user:YOUR_PASSWORD@127.0.0.1:5434/day56_test_db?sslmode=disable'

The password should be supplied locally and must not be committed to source control.

### Verify the Database

Run:

    psql "$TEST_DATABASE_URL" -c \
        "SELECT current_database(), current_user;"

The result should identify `day56_test_db` as the active database and `day55_user` as the connected user.

---

## 7. Database Safety Guard

The integration test helper validates the test database configuration before allowing tests to modify database contents.

The helper checks:

- The database URL uses a PostgreSQL scheme.
- The host is exactly `127.0.0.1`.
- The port is exactly `5434`.
- The database name is exactly `day56_test_db`.
- The database username is exactly `day55_user`.
- The URL does not contain conflicting connection overrides.
- The actual connected database and user match the expected values.

These checks reduce the risk of accidentally running destructive tests against another database.

The test helper also creates the users table if it does not already exist.

**Important:** The helper truncates the users table and restarts its identity sequence before each test. Therefore, the configured database must remain dedicated to this exercise.

Never point `TEST_DATABASE_URL` at a development or production database.

---

## 8. Database Schema

The exercise uses a users table.

The schema contains the following columns:

| Column | PostgreSQL Type | Constraint |
|---|---|---|
| id | BIGSERIAL | Primary key |
| name | VARCHAR(100) | NOT NULL |
| email | VARCHAR(255) | NOT NULL, UNIQUE |
| created_at | TIMESTAMPTZ | NOT NULL, DEFAULT NOW() |

### Schema Behaviour

- `id` is generated automatically.
- `name` cannot be NULL.
- `email` cannot be NULL.
- Each email address must be unique.
- `created_at` receives the current database timestamp when a record is inserted without an explicit value.

The table is created by the integration test helper using `CREATE TABLE IF NOT EXISTS`.

This exercise does not use SQL migration files. Its purpose is to focus on database integration testing rather than migration management.

---

## 9. User Repository Implementation

The repository separates database operations from the code that calls them.

### User Model

The `User` structure represents a row in the users table.

It contains:

- `ID` — the user's database identifier.
- `Name` — the user's name.
- `Email` — the user's email address.
- `CreatedAt` — the timestamp at which the record was created.

### User Repository

The `UserRepository` holds a reference to `*sql.DB`.

The constructor is:

    NewUserRepository(db *sql.DB)

It returns a repository that can execute database operations through the supplied connection pool.

### Repository Operations

| Method | Purpose |
|---|---|
| CreateUser | Inserts a new user and returns the created record |
| GetUserByID | Retrieves one user using the database ID |
| ListUsers | Retrieves users ordered by ID |
| UpdateUserEmail | Updates a user's email address |
| DeleteUser | Deletes a user by ID |

### Error Handling

The repository defines:

    ErrUserNotFound

When a query returns `sql.ErrNoRows`, the repository translates that database-level result into the application-level `ErrUserNotFound` error.

The delete operation also checks the number of affected rows. If no record was deleted, it returns `ErrUserNotFound`.

---

## 10. Test Setup and Cleanup

The test helper provides a shared database setup function:

    openTestDB(t)

It performs the following operations:

1. Reads `TEST_DATABASE_URL`.
2. Skips the integration test if the variable is not configured.
3. Parses and validates the database URL.
4. Opens a PostgreSQL connection through pgx.
5. Registers database cleanup with `t.Cleanup`.
6. Verifies the actual database and connected user.
7. Creates the users table if necessary.
8. Clears existing test records and resets the identity sequence.

The test helper ensures that each test starts with an empty users table.

### Test Repository Setup

The `newTestRepository` helper:

- Opens the dedicated test database.
- Creates a `UserRepository`.
- Creates a context with a 10-second timeout.
- Registers context cancellation during cleanup.

### Resource Cleanup

Database connections and contexts must be cleaned up after tests.

Using `t.Cleanup` ensures cleanup functions run when a test finishes, including when a test fails.

---

## 11. CRUD Integration Tests

The exercise verifies all five repository operations against PostgreSQL.

### Create and Retrieve

`TestCreateAndGetUser` verifies that:

- A user can be inserted.
- PostgreSQL generates the user ID.
- The returned record contains the expected values.
- The inserted user can be retrieved by ID.

### List Users

`TestListUsers` verifies that:

- Multiple users can be inserted.
- The repository retrieves the records.
- Results are ordered by ID.

### Update Email

`TestUpdateUserEmail` verifies that:

- An existing user's email can be updated.
- The updated record is returned correctly.

### Delete User

`TestDeleteUser` verifies that:

- An existing user can be deleted.
- The deleted record can no longer be retrieved.

### Missing Records

`TestGetAndUpdateMissingUser` verifies that retrieving or updating a nonexistent user returns the expected application-level error.

---

## 12. Constraint and Error Testing

A database must enforce its constraints even when application code does not validate every input.

This exercise tests two PostgreSQL constraints.

### Unique Email Constraint

`TestCreateUserRejectsDuplicateEmail` attempts to insert two users with the same email address.

PostgreSQL rejects the duplicate value.

The test verifies the PostgreSQL error code:

    23505

This SQLSTATE represents a unique-constraint violation.

### NOT NULL Constraint

`TestCreateUserRejectsNullName` attempts to insert a record with a NULL name directly through the database connection.

PostgreSQL rejects the insert because the name column is NOT NULL.

The test verifies the PostgreSQL error code:

    23502

This SQLSTATE represents a not-null constraint violation.

These tests demonstrate that database constraints are enforced independently of application-level validation.

---

## 13. Transaction Rollback

Transactions allow multiple database operations to be treated as one unit of work.

A transaction can be committed when all operations succeed or rolled back when the operations should not be retained.

`TestTransactionRollback` verifies rollback behaviour against PostgreSQL.

The test:

1. Begins a database transaction.
2. Inserts a user inside the transaction.
3. Rolls back the transaction.
4. Checks the users table.
5. Verifies that no inserted user remains.

This confirms that a successful SQL insert inside a transaction does not become permanent until the transaction is committed.

### Important Transaction Methods

| Method | Purpose |
|---|---|
| BeginTx | Starts a transaction |
| ExecContext | Executes a statement inside the transaction |
| Commit | Permanently applies transaction changes |
| Rollback | Discards uncommitted transaction changes |

---

## 14. Database Connection Pool Testing

Go's `database/sql` package manages database connections through a connection pool.

The connection pool allows database connections to be reused instead of establishing a new connection for every query.

`TestDatabaseConnectionPool` configures the pool with:

| Setting | Value |
|---|---|
| Maximum open connections | 5 |
| Maximum idle connections | 2 |
| Maximum connection lifetime | 5 minutes |

The test verifies:

- The database connection can be pinged.
- The maximum open connection setting is 5.
- At least one connection has been opened.

This exercise verifies connection-pool configuration and basic connectivity. It does not perform a concurrent load or throughput benchmark.

---

## 15. Running the Project

### Prerequisites

Before running the integration tests, install or configure:

- Go 1.26.8 or a compatible newer Go version.
- PostgreSQL 16 or a compatible PostgreSQL version.
- Docker, if PostgreSQL is running in a container.
- The `psql` command-line client.

The PostgreSQL test database must be available.

### Navigate to the Project

    cd ~/Desktop/SIWES/Go_Engineering/week08/day56

### Install Dependencies

    go mod tidy

### Configure the Test Database

    export TEST_DATABASE_URL='postgres://day55_user:YOUR_PASSWORD@127.0.0.1:5434/day56_test_db?sslmode=disable'

Replace `YOUR_PASSWORD` with the local PostgreSQL user's password.

### Verify the Connection

    psql "$TEST_DATABASE_URL" -c \
        "SELECT current_database(), current_user;"

Confirm that the database is `day56_test_db`.

### Run the Integration Tests

    go test -v ./...

The verbose flag displays individual test results.

---

## 16. Testing

The project contains 11 PostgreSQL integration tests.

### Test Inventory

| Test | Behaviour Verified |
|---|---|
| TestCreateAndGetUser | Creating and retrieving a user |
| TestListUsers | Listing users in ID order |
| TestUpdateUserEmail | Updating an email address |
| TestDeleteUser | Deleting an existing user |
| TestGetAndUpdateMissingUser | Handling missing records |
| TestCreateUserRejectsDuplicateEmail | Unique email constraint |
| TestCreateUserRejectsNullName | NOT NULL constraint |
| TestTransactionRollback | Rolling back an uncommitted insert |
| TestDatabaseConnection | Database connectivity |
| TestTestDatabaseStartsEmpty | Initial test database state |
| TestDatabaseConnectionPool | Connection-pool configuration |

### Run All Tests

    go test -v ./...

### Run Tests with the Race Detector

    go test -race -v ./...

This checks for data races in the Go code while executing the integration tests.

### Randomize Test Order and Repeat Five Times

    go test -shuffle=on -count=5 -v ./...

This helps identify hidden dependencies between tests.

### Compile Tests Without Running Them

    go test -run '^$' ./...

### Verify Behaviour Without a Test Database URL

    env -u TEST_DATABASE_URL go test -v ./...

The integration tests should skip when the database URL is not configured.

A passing result in this situation confirms that tests handle missing configuration cleanly. It does not replace running the tests against PostgreSQL.

---

## 17. Quality Assurance

The project uses Go's formatting, testing, building, and static-analysis tools.

### Format Go Files

    gofmt -w *.go

### Run Static Analysis

    go vet ./...

### Run Integration Tests

    go test ./...

Ensure `TEST_DATABASE_URL` is configured before running this command if actual PostgreSQL integration tests are required.

### Run the Race Detector

    go test -race ./...

### Build the Package

    go build ./...

The project is a library package, so this command validates compilation without producing an application executable.

### Check Formatting

    gofmt -l .

No output means no Go files require formatting.

### Check Git Diff

    cd ~/Desktop/SIWES
    git diff --check

This checks for whitespace errors in tracked changes.

---

## 18. Practical Results

### Implemented Features

The exercise successfully implements:

1. A PostgreSQL-backed user repository.
2. User creation and retrieval.
3. User listing.
4. User email updates.
5. User deletion.
6. Application-level missing-record errors.
7. Unique email constraint verification.
8. NOT NULL constraint verification.
9. Transaction rollback testing.
10. Database connection verification.
11. Connection-pool configuration testing.
12. Test database safety checks.
13. Database setup and cleanup.
14. Integration test skipping when configuration is absent.

### Verified Results

The following checks were completed successfully during development:

| Verification | Result |
|---|---|
| Go test compilation | Passed |
| PostgreSQL integration tests | 11 passed |
| `go build ./...` | Passed |
| `go vet ./...` | Passed |
| Go formatting check | Passed |
| Race detector with PostgreSQL | 11 passed |
| Shuffled tests repeated five times | 55 executions passed |
| Tests without TEST_DATABASE_URL | 11 skipped cleanly |
| `go mod tidy` | Passed |

All PostgreSQL integration test runs used the dedicated `day56_test_db` database.

The randomized test runs completed without failures, demonstrating that the suite does not depend on a fixed test execution order.

---

## 19. Lessons Learned, Conclusion and Next Exercise

### Lessons Learned

This exercise reinforced several important database engineering practices:

1. Integration tests should use a real database when actual SQL behaviour needs verification.
2. Test databases must be isolated from development and production databases.
3. Database configuration should be validated before destructive test setup.
4. Database constraints provide important protection against invalid data.
5. Application-level errors make repository behaviour easier to understand.
6. Transactions allow database operations to be committed or rolled back safely.
7. Connection pools improve connection reuse and provide configurable resource limits.
8. Test cleanup is necessary to prevent data from leaking between tests.
9. Randomized test execution helps reveal hidden dependencies.
10. Race detection is useful for identifying concurrency problems in Go programs.

### Conclusion

Day56 introduced practical PostgreSQL integration testing in Go.

The exercise implemented a repository with complete CRUD operations and verified its behaviour against a real PostgreSQL database.

It also covered constraint violations, transaction rollback, connection-pool configuration, database safety, and reliable test setup and cleanup.

The successful integration, race-detection, and randomized test runs demonstrate that the exercise behaves consistently under the tested conditions.

### Next Exercise

Day57 — Week 09, Day 1.

The next topic will be confirmed from the SIWES curriculum before implementation begins.
