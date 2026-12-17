# Day 57: Containerized PostgreSQL Integration Testing with Testcontainers

## Programme Information

| Item | Details |
|---|---|
| Programme | SIWES Go Engineering |
| Week | 09 |
| Day | 57 |
| Topic | Containerized PostgreSQL Integration Testing |
| Language | Go |
| Database | PostgreSQL 16.16 |
| PostgreSQL Driver | pgx v5.13.0 |
| Database Interface | database/sql |
| Container Runtime | Docker |
| Container Testing Library | Testcontainers for Go v0.45.0 |
| Go Version | 1.26.8 |
| Project Type | Practical Engineering Lab |

---

## 1. Project Overview

This project explores containerized database integration testing in Go using Testcontainers.

Database integration tests verify that application components communicate correctly with a real database. However, maintaining a separate database environment for automated tests can introduce configuration problems, shared state, and accidental interference with development data.

Testcontainers addresses this problem by allowing tests to create and manage disposable containers programmatically.

In this exercise, each integration test starts its own PostgreSQL container, connects to the database, performs its test operations, and removes the container during cleanup.

The project implements a small user repository and tests it against real PostgreSQL instances.

The project demonstrates how to:

- Use Testcontainers for Go.
- Start PostgreSQL containers programmatically.
- Configure a disposable database, username, and password.
- Wait for PostgreSQL to become ready before connecting.
- Obtain a dynamically assigned database connection string.
- Connect to PostgreSQL through `database/sql` and pgx.
- Create a database schema for integration tests.
- Implement repository CRUD operations.
- Verify actual PostgreSQL constraints.
- Inspect PostgreSQL-specific error codes.
- Manage database and container cleanup.
- Run integration tests repeatedly and in randomized order.
- Use Go's race detector and static analysis tools.

The exercise uses a `users` table with an automatically generated ID, a unique email address, and a database-generated creation timestamp.

---

## 2. Learning Objectives

By completing this exercise, I learned how to:

1. Explain containerized database integration testing.
2. Understand the purpose of Testcontainers.
3. Distinguish traditional database integration testing from containerized integration testing.
4. Start PostgreSQL containers from Go tests.
5. Configure database credentials and database names.
6. Wait for a database container to become ready.
7. Retrieve a dynamically assigned connection string.
8. Connect to a containerized PostgreSQL instance using pgx.
9. Use Go's `database/sql` interface.
10. Create a test schema programmatically.
11. Implement a database-backed repository.
12. Test database CRUD operations.
13. Verify missing-record behaviour.
14. Test PostgreSQL unique constraints.
15. Inspect PostgreSQL error code `23505`.
16. Manage test timeouts using `context`.
17. Register cleanup callbacks using `t.Cleanup`.
18. Close database connections before terminating containers.
19. Run tests repeatedly and in randomized order.
20. Use the Go race detector, compiler, formatter, and static analysis tools.

---

## 3. Technologies Used

| Technology | Purpose |
|---|---|
| Go 1.26.8 | Application programming language |
| PostgreSQL 16.16 | Relational database |
| Docker 29.10.2 | Container runtime |
| Testcontainers for Go v0.45.0 | Programmatic container management |
| Testcontainers PostgreSQL module | PostgreSQL container configuration |
| pgx v5.13.0 | PostgreSQL driver |
| database/sql | Database connection management |
| context | Timeouts and cancellation |
| errors | Error inspection and wrapping |
| testing | Automated integration tests |
| go test | Test execution |
| go test -race | Race detection |
| go vet | Static analysis |
| gofmt | Source formatting |

### Important Dependencies

The project uses:

    github.com/jackc/pgx/v5

    github.com/testcontainers/testcontainers-go/modules/postgres

The PostgreSQL module provides a convenient interface for configuring and starting PostgreSQL containers.

The pgx standard-library driver allows the application to use PostgreSQL through Go's `database/sql` interface.

---

## 4. Project Structure

    day57/
    ├── go.mod
    ├── go.sum
    ├── postgres_container_test.go
    ├── test_helpers_test.go
    ├── test_schema_test.go
    ├── user.go
    ├── user_integration_test.go
    └── README.md

### File Responsibilities

| File | Responsibility |
|---|---|
| go.mod | Defines the Go module and dependencies |
| go.sum | Records dependency checksums |
| test_helpers_test.go | Starts PostgreSQL containers and manages connections |
| postgres_container_test.go | Verifies PostgreSQL container startup and connectivity |
| test_schema_test.go | Creates the database schema used by repository tests |
| user.go | Defines the User model and repository operations |
| user_integration_test.go | Contains user repository integration tests |
| README.md | Documents the exercise |

The Go source files use the `integration` package.

This project is a repository and testing lab rather than a standalone command-line application.

---

## 5. Understanding Containerized Integration Testing

Containerized integration testing uses containers to provide real external dependencies during automated tests.

For database testing, this means starting an actual database server inside a container rather than depending on a manually configured database installation.

The test process controls the lifecycle of the database environment.

A typical lifecycle is:

1. A test begins.
2. Testcontainers requests a PostgreSQL container.
3. Docker creates and starts the container.
4. Testcontainers waits for PostgreSQL readiness.
5. The test obtains the database connection string.
6. Go opens a database connection.
7. The test executes SQL statements.
8. Assertions verify the results.
9. Cleanup closes the database connection.
10. The PostgreSQL container is terminated.

### Traditional Integration Testing vs Containerized Integration Testing

| Traditional Integration Testing | Containerized Integration Testing |
|---|---|
| Often depends on a manually configured database | Starts a database container programmatically |
| Requires external database setup | Test code manages database startup |
| May share a database between tests | Can provide a separate database instance per test |
| Requires manual cleanup or reset procedures | Registers automated container cleanup |
| Configuration may differ between developers | Uses a defined container image and configuration |
| Can accidentally target the wrong database | Uses explicit disposable test configuration |

Containerized testing does not eliminate every environment difference, but it makes database setup and cleanup more repeatable.

---

## 6. Understanding Testcontainers

Testcontainers is a library that allows Go tests to create and manage Docker containers.

Instead of manually running a database before testing, application tests can request the required database environment.

This project uses the PostgreSQL module:

    github.com/testcontainers/testcontainers-go/modules/postgres

The test helper configures the container with:

| Setting | Value |
|---|---|
| Image | postgres:16-alpine |
| Database | integration_test_db |
| Username | integration_user |
| Password | integration_password |
| Container port | 5432 |
| SSL mode | disable |

The database credentials are intended only for this disposable local test environment.

### Why Use a Versioned Image?

The image reference `postgres:16-alpine` selects the PostgreSQL 16 Alpine image line.

The tested container reported PostgreSQL 16.16.

Using a major-version image tag makes it possible to test against the intended PostgreSQL major release, although the exact patch release can change as the image is updated.

For highly reproducible CI environments, consider pinning an image digest or a specific patch-version tag.

---

## 7. Starting the PostgreSQL Container

The function `startPostgresContainer` in `test_helpers_test.go` is responsible for preparing the database environment.

Its main responsibilities are:

- Create a bounded startup context.
- Start PostgreSQL.
- Configure the database credentials.
- Wait for the database readiness checks.
- Register container cleanup.
- Obtain the connection string.
- Open the SQL database connection.
- Register database connection cleanup.
- Verify connectivity with `PingContext`.

The container is started using the PostgreSQL module:

    container, err := postgres.Run(
        ctx,
        postgresImage,
        postgres.WithDatabase(testDatabase),
        postgres.WithUsername(testDatabaseUser),
        postgres.WithPassword(testDatabasePass),
        postgres.BasicWaitStrategies(),
    )

The `postgres.Run` function starts the configured container.

The readiness strategy prevents the test from immediately connecting to a database that has not finished starting.

### Why Readiness Checks Matter

Starting a container does not necessarily mean the database inside it is ready to accept connections.

PostgreSQL may need additional time to initialize its data directory and start its database server.

A readiness check prevents tests from relying on arbitrary sleep durations.

The test then retrieves the connection string:

    connectionString, err := container.ConnectionString(
        ctx,
        "sslmode=disable",
    )

Testcontainers provides the connection details, including the dynamically mapped host port.

This means the tests do not need to assume that PostgreSQL is exposed on a particular host port.

---

## 8. Database Connection Management

The project uses pgx through the standard-library database interface.

The driver is registered through a blank import:

    _ "github.com/jackc/pgx/v5/stdlib"

The database connection is opened with:

    db, err := sql.Open("pgx", connectionString)

`sql.Open` initializes a database handle. It does not necessarily establish a network connection immediately.

The helper verifies that the database is reachable using:

    db.PingContext(pingCtx)

This checks that the application can communicate with PostgreSQL before returning the database handle to the test.

### Why Use Context Timeouts?

Database startup and network operations should not continue indefinitely.

This project uses bounded contexts for:

- Container startup.
- Database connectivity checks.
- Repository test operations.
- Container termination.

A timeout ensures that a stalled operation eventually returns control to the test process.

---

## 9. Test Cleanup and Resource Management

Resource cleanup is an important part of integration testing.

A test that creates a container must also ensure that the container is removed when the test finishes.

This project uses `t.Cleanup` to register cleanup operations.

The helper registers container termination:

    t.Cleanup(func() {
        cleanupCtx, cleanupCancel := context.WithTimeout(
            context.Background(),
            30*time.Second,
        )
        defer cleanupCancel()

        if err := container.Terminate(cleanupCtx); err != nil {
            t.Errorf("terminate PostgreSQL container: %v", err)
        }
    })

It also registers database connection closure:

    t.Cleanup(func() {
        if err := db.Close(); err != nil {
            t.Errorf("close PostgreSQL connection: %v", err)
        }
    })

### Cleanup Order

Go executes registered `t.Cleanup` callbacks in last-in, first-out order.

The database connection cleanup is registered after the container cleanup.

Therefore, the database connection is closed first, followed by container termination.

This order is important because the application should release its database resources before the database server is removed.

### Why Use a Separate Cleanup Context?

The original setup context is bounded and is canceled when the helper returns.

Container termination therefore uses a separate context with its own timeout.

This gives cleanup an independent opportunity to finish even after the setup context has expired.

### Testcontainers Resource Reaper

Testcontainers also uses a resource reaper, commonly known as Ryuk, to help clean up resources associated with a test session.

The application should still register explicit cleanup callbacks.

The resource reaper provides additional protection against leaked test resources.

---

## 10. Verifying the PostgreSQL Container

The file `postgres_container_test.go` contains:

    TestPostgresContainerStartsSuccessfully

This test verifies that:

- The PostgreSQL container starts.
- The configured database exists.
- The configured database user is active.
- PostgreSQL returns a server version.
- The container is running.
- A database query can execute successfully.

The test queries:

    SELECT current_database(), current_user, version()

It then compares the returned database and user with the expected configuration.

### Container State Verification

The test also inspects the container state:

    state, err := container.State(ctx)

It verifies:

    state.Running

This confirms that the container is running while the test is executing.

---

## 11. Creating the Test Database Schema

The file `test_schema_test.go` contains the function:

    createTestSchema(ctx, db)

It creates the `users` table:

    CREATE TABLE users (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        name TEXT NOT NULL,
        email TEXT NOT NULL UNIQUE,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    )

### Schema Behaviour

| Column | Behaviour |
|---|---|
| id | Automatically generated primary key |
| name | Required text value |
| email | Required and unique text value |
| created_at | Database-generated timestamp |

The identity column generates a new ID for inserted users.

The `NOT NULL` constraints prevent required fields from containing null values.

The unique constraint prevents two users from having the same email address.

The timestamp default allows PostgreSQL to generate the creation time.

### Why Create the Schema in Test Code?

The database starts as a fresh PostgreSQL instance.

The test creates the schema before exercising repository operations.

This keeps the test environment independent of an existing development database.

---

## 12. User Repository Implementation

The file `user.go` contains the user model and repository.

### User Model

The model contains:

| Field | Go Type | Purpose |
|---|---|---|
| ID | int64 | Database-generated identifier |
| Name | string | User name |
| Email | string | Unique email address |
| CreatedAt | time.Time | Creation timestamp |

### Repository Structure

The repository stores a database handle:

    type UserRepository struct {
        db *sql.DB
    }

It is initialized through:

    NewUserRepository(db)

This keeps database operations inside a dedicated repository rather than scattering SQL statements throughout the application.

### Repository Operations

| Method | Responsibility |
|---|---|
| Create | Inserts a user and returns the generated record |
| GetByID | Retrieves a user by ID |
| List | Returns users ordered by ID |
| Delete | Removes a user by ID |

### Error Handling

The repository defines:

    ErrUserNotFound

When a query returns `sql.ErrNoRows`, `GetByID` translates it into the application-level `ErrUserNotFound` error.

This allows callers to check the error using:

    errors.Is(err, ErrUserNotFound)

The repository also wraps other database errors with contextual information.

---

## 13. User Repository Integration Tests

The file `user_integration_test.go` contains the repository integration tests.

Each test calls:

    setupUserRepository(t)

This helper:

1. Starts a fresh PostgreSQL container.
2. Opens a database connection.
3. Creates a bounded test context.
4. Creates the users table.
5. Returns a repository and its test context.

Each repository test therefore works with its own disposable database instance.

### Test 1: Create and Retrieve a User

    TestUserRepositoryCreateAndGetByID

This test creates a user and verifies:

- The database generates a positive ID.
- The name is stored correctly.
- The email is stored correctly.
- The database generates the creation timestamp.
- Retrieving the user returns the expected record.

### Test 2: List Users

    TestUserRepositoryList

This test inserts three users and verifies:

- The repository returns all three records.
- The records are ordered by ID.
- Each returned name matches the expected value.
- Each returned email matches the expected value.

### Test 3: Delete a User

    TestUserRepositoryDelete

This test:

1. Creates a user.
2. Deletes the user.
3. Attempts to retrieve the deleted record.
4. Verifies that the repository returns `ErrUserNotFound`.

### Test 4: Handle Missing Users

    TestUserRepositoryReturnsNotFound

This test verifies that retrieving or deleting a nonexistent user returns the application-level `ErrUserNotFound` error.

### Test 5: Reject Duplicate Emails

    TestUserRepositoryRejectsDuplicateEmail

This test inserts a user and then attempts to insert another user with the same email address.

The second insertion must fail because the email column has a unique constraint.

---

## 14. PostgreSQL Error Codes

PostgreSQL provides structured error information.

The pgx driver exposes PostgreSQL errors through:

    *pgconn.PgError

This project uses `errors.As` to inspect the underlying PostgreSQL error.

Example:

    var postgresError *pgconn.PgError

    if !errors.As(err, &postgresError) {
        t.Fatalf("expected PostgreSQL error, got %T: %v", err, err)
    }

The test verifies:

    postgresError.Code == "23505"

### Meaning of Error Code 23505

PostgreSQL error code `23505` represents a unique-constraint violation.

The test also logs the constraint name:

    users_email_key

This identifies the specific database constraint responsible for rejecting the duplicate email.

### Why Inspect the Database Error Code?

Checking only that an insertion failed does not establish why it failed.

The database could reject an insertion because of:

- A unique constraint.
- A NOT NULL constraint.
- Invalid SQL.
- A connection failure.
- Another database error.

Inspecting the PostgreSQL error code makes the test more precise.

It verifies that the expected database rule caused the failure.

---

## 15. Test Isolation

Test isolation means that one test should not depend on data or side effects created by another test.

This project achieves isolation by starting a new PostgreSQL container for each test that calls `startPostgresContainer`.

For example:

- The container-startup test receives its own PostgreSQL container.
- The create-and-retrieve test receives another container.
- The list test receives another container.
- The delete test receives another container.
- The missing-user test receives another container.
- The duplicate-email test receives another container.

Each repository test creates its own users table.

Consequently, inserted users and database changes do not carry over into the next test.

### Benefits of Isolation

- Tests do not share database records.
- Test order does not determine database contents.
- Failed tests do not leave application data in a shared test database.
- Each test starts from a known database state.
- Repeated execution is more reliable.

The tests in this exercise run sequentially. Running independent containers in parallel is possible, but should be introduced only after considering Docker resource limits and test execution time.

---

## 16. Running the Project

### Prerequisites

Install or configure:

- Go 1.26 or a compatible later version.
- Docker Engine.
- A running Docker daemon.
- Internet access for downloading Go dependencies and container images.

Verify the Go installation:

    go version

Verify Docker:

    docker version

Verify that Docker can run containers:

    docker ps

The project does not require a manually created PostgreSQL database or a preconfigured PostgreSQL host port.

### Navigate to the Project

    cd ~/Desktop/SIWES/Go_Engineering/week09/day57

### Install Dependencies

    go mod download

### Run the Container Startup Test

    go test -v -run '^TestPostgresContainerStartsSuccessfully$' -count=1

### Run the Duplicate Email Test

    go test -v -run '^TestUserRepositoryRejectsDuplicateEmail$' -count=1

### Run All Integration Tests

    go test -v ./... -count=1

Docker must be running because the tests create real containers.

The first execution may take longer if Docker needs to download the required images.

---

## 17. Testing

### Test Inventory

| Test | Behaviour Verified |
|---|---|
| TestPostgresContainerStartsSuccessfully | PostgreSQL container startup, connectivity, configuration, and state |
| TestUserRepositoryCreateAndGetByID | User creation and retrieval |
| TestUserRepositoryList | Listing and ordering users |
| TestUserRepositoryDelete | User deletion |
| TestUserRepositoryReturnsNotFound | Missing-record handling |
| TestUserRepositoryRejectsDuplicateEmail | Unique constraint and PostgreSQL error code |

### Run All Tests

    go test -v ./... -count=1

The `-count=1` flag disables reuse of cached test results.

### Run Tests with the Race Detector

    go test -race ./...

The race detector checks for data races in Go code.

It does not replace database correctness tests, but it provides additional confidence in concurrent Go code.

### Randomize Test Order and Repeat

    go test -shuffle=on -count=2 ./...

The `-shuffle=on` flag randomizes test execution order.

The `-count=2` flag runs the suite twice.

This helps identify tests that accidentally depend on execution order or retained state.

### Compile Tests Without Running Them

    go test -run '^$' ./...

This checks that the test package compiles without executing the integration tests.

### Run Static Analysis

    go vet ./...

### Build the Package

    go build ./...

### Check Formatting

    gofmt -l .

An empty result means no Go files require formatting.

### Check the Git Diff

    git diff --check

This checks for whitespace errors in tracked changes.

---

## 18. Docker Resource and Cleanup Verification

After running the integration tests, inspect the active containers:

    docker ps

The disposable PostgreSQL containers should no longer appear.

The existing containers used by other exercises and projects should remain unaffected.

For this exercise, the existing containers included:

| Container | Image |
|---|---|
| day55_postgres | postgres:16-alpine |
| ally_db | postgres:16-alpine |
| n8n-postgres-db-1 | pgvector/pgvector:pg16 |

The test cleanup verification confirmed that these existing containers remained running.

The disposable Day57 PostgreSQL containers were terminated after their respective tests.

### Important Docker Safety Principle

Integration tests should manage only the resources they create.

Avoid broad cleanup commands such as:

    docker rm -f $(docker ps -aq)

Such commands can remove unrelated containers belonging to other projects.

Testcontainers should manage the lifecycle of the containers created by the tests.

---

## 19. Quality Assurance

The following validation workflow was executed.

### Complete Integration Test Suite

    go test -v ./... -count=1

Result: PASS.

All six integration tests passed against real PostgreSQL containers.

### Race Detector

    go test -race ./...

Result: PASS.

### Randomized Test Execution

    go test -shuffle=on -count=2 ./...

Result: PASS.

The complete test suite passed twice with randomized ordering.

### Static Analysis

    go vet ./...

Result: PASS.

No reported issues.

### Build

    go build ./...

Result: PASS.

### Formatting

    gofmt -l .

Result: PASS.

No unformatted Go files were reported.

### Git Diff Validation

    git diff --check

Result: PASS.

No whitespace errors were reported.

---

## 20. Practical Results

### Implemented Features

The project successfully implements:

1. A Go test helper for starting PostgreSQL containers.
2. PostgreSQL database and user configuration.
3. Container readiness checks.
4. Dynamic connection string retrieval.
5. pgx integration through `database/sql`.
6. Database connectivity verification.
7. Automated database connection cleanup.
8. Automated container termination.
9. A reusable test schema creation function.
10. A user model and repository.
11. Create, retrieve, list, and delete operations.
12. Missing-record error handling.
13. Duplicate-email constraint testing.
14. PostgreSQL-specific error inspection.
15. Isolated database environments for repository tests.

### Verified Results

| Verification | Result |
|---|---|
| PostgreSQL container startup | PASS |
| Database connection | PASS |
| Database and user configuration | PASS |
| PostgreSQL version verification | PASS |
| Container running-state verification | PASS |
| User creation | PASS |
| User retrieval | PASS |
| User listing | PASS |
| User deletion | PASS |
| Missing-record handling | PASS |
| Duplicate-email rejection | PASS |
| PostgreSQL error code `23505` | PASS |
| Container cleanup | PASS |
| Existing Docker containers preserved | PASS |
| Complete integration test suite | PASS |
| Race detector | PASS |
| Randomized test execution, twice | PASS |
| Go vet | PASS |
| Go build | PASS |
| Formatting check | PASS |
| Git diff check | PASS |

The complete integration test suite reported:

    ok containerized-integration-testing-lab 14.337s

The race detector reported:

    ok containerized-integration-testing-lab 15.506s

The shuffled test execution reported:

    ok containerized-integration-testing-lab 27.322s

The duplicate-email integration test verified:

    PostgreSQL error code: 23505
    constraint: users_email_key

---

## 21. Lessons Learned, Conclusion and Next Exercise

### Lessons Learned

This exercise reinforced several important database engineering concepts.

**1. Real database behaviour matters**

Mocks can help test application logic, but they cannot fully reproduce PostgreSQL behaviour. Integration tests verify actual SQL execution, constraints, database-generated values, and driver errors.

**2. Test environments should be disposable**

A test should not depend on a manually maintained database or data left behind by previous tests.

**3. Readiness is different from startup**

A running container does not automatically mean its database is ready. Readiness checks should complete before the application attempts to connect.

**4. Cleanup is part of test correctness**

Database connections should be closed and containers terminated. Resource cleanup prevents test infrastructure from accumulating over time.

**5. Contexts make resource operations safer**

Timeouts and cancellation help prevent container startup, database queries, and cleanup from hanging indefinitely.

**6. Database errors contain useful information**

PostgreSQL error codes allow tests and applications to distinguish specific database failures.

**7. Isolation improves test reliability**

Giving each repository test its own database environment prevents shared state from affecting the result.

**8. Repeatability is important**

Running tests repeatedly and in randomized order helps expose hidden dependencies between tests.

### Conclusion

Day 57 introduced containerized PostgreSQL integration testing with Testcontainers for Go.

The project demonstrated how to create real PostgreSQL environments directly from Go tests, connect to them using pgx and `database/sql`, exercise repository operations, verify database constraints, and automatically clean up test resources.

All six integration tests passed. The race detector, randomized test execution, static analysis, build, formatting, and Git diff checks also passed.

The exercise provides a foundation for running reliable database integration tests locally and in automated CI pipelines.

### Next Exercise

The next exercise should build on containerized integration testing by exploring database migrations and schema verification in disposable PostgreSQL environments, including how to test both successful migrations and migration failures.

---

**Day 57 Status: Implementation and technical validation completed.**
