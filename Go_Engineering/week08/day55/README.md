# Day 55: Database Migrations

## Programme Information

| Item | Details |
|---|---|
| Programme | SIWES Go Engineering |
| Week | 08 |
| Day | 55 |
| Topic | Database Migrations |
| Language | Go |
| Database | PostgreSQL 16.16 |
| PostgreSQL Driver | pgx v5.13.0 |
| Migration Library | golang-migrate v4.20.1 |
| Go Version | 1.26.8 |
| Project Type | Practical Engineering Lab |

---

## 1. Project Overview

This project explores database schema migrations in Go using PostgreSQL and the `golang-migrate` migration library.

Database schemas change as applications evolve. New features may require additional tables, columns, constraints, indexes, or relationships. Applying these changes manually makes it difficult to keep development, testing, and production databases consistent.

Database migrations provide a controlled and repeatable way to manage schema changes.

This project demonstrates how to:

- Create versioned SQL migration files.
- Separate upward migrations from rollback migrations.
- Connect to PostgreSQL using Go's `database/sql` package and pgx.
- Configure and verify a database connection.
- Initialize a migration engine using `golang-migrate`.
- Apply all available migrations programmatically.
- Retrieve the current migration version.
- Detect dirty migration states.
- Roll back a migration.
- Reapply a previously rolled-back migration.
- Test migration behaviour against a dedicated PostgreSQL database.

The exercise uses a users table that evolves through three migrations.

---

## 2. Learning Objectives

By completing this exercise, I learned how to:

1. Explain database migrations and why applications need them.
2. Understand versioned database schema changes.
3. Create upward (`.up.sql`) migrations.
4. Create downward (`.down.sql`) migrations.
5. Organize migration files using sequential version numbers.
6. Use `golang-migrate` with PostgreSQL.
7. Open PostgreSQL connections using `database/sql` and pgx.
8. Configure database connection-pool limits.
9. Verify database connectivity using `PingContext`.
10. Construct a migration source path safely.
11. Apply migrations programmatically using Go.
12. Retrieve the current migration version.
13. Understand dirty migration states.
14. Roll back and reapply migrations.
15. Write unit tests for migration helper functions.
16. Write PostgreSQL integration tests for migration behaviour.
17. Protect development data by separating test and practice databases.

---

## 3. Technologies Used

| Technology | Purpose |
|---|---|
| Go 1.26.8 | Application programming language |
| PostgreSQL 16.16 | Relational database |
| pgx v5.13.0 | PostgreSQL driver |
| database/sql | Database connection management |
| golang-migrate v4.20.1 | Database migration engine |
| context | Connection timeout and cancellation |
| net/url | Migration source URL construction |
| filepath | Absolute migration directory resolution |
| errors | Error handling and error composition |
| testing | Unit and integration testing |
| go vet | Static analysis |
| Docker | Local PostgreSQL environment |

The project uses the `file` migration source driver and the PostgreSQL database driver provided by `golang-migrate`.

---

## 4. Project Structure

    day55/
    ├── go.mod
    ├── go.sum
    ├── main.go
    ├── migrate.go
    ├── migrate_test.go
    ├── migrations/
    │   ├── 000001_create_users.up.sql
    │   ├── 000001_create_users.down.sql
    │   ├── 000002_add_email_to_users.up.sql
    │   ├── 000002_add_email_to_users.down.sql
    │   ├── 000003_add_phone_number_to_users.up.sql
    │   └── 000003_add_phone_number_to_users.down.sql
    └── README.md

### File Responsibilities

| File | Responsibility |
|---|---|
| `main.go` | Application entry point and migration execution |
| `migrate.go` | Database connection, migration initialization, version retrieval, and cleanup |
| `migrate_test.go` | Unit tests and PostgreSQL migration lifecycle integration tests |
| `000001_create_users.up.sql` | Creates the users table |
| `000001_create_users.down.sql` | Removes the users table |
| `000002_add_email_to_users.up.sql` | Adds an email column |
| `000002_add_email_to_users.down.sql` | Removes the email column |
| `000003_add_phone_number_to_users.up.sql` | Adds a phone number column |
| `000003_add_phone_number_to_users.down.sql` | Removes the phone number column |
| `go.mod` | Go module and dependency definitions |
| `go.sum` | Dependency checksums |
| `README.md` | Project documentation |

---

## 5. Understanding Database Migrations

A database migration is a version-controlled change to a database schema.

Instead of manually modifying database tables, developers define schema changes in migration files.

Each migration has two directions:

- **Up migration:** Applies a schema change.
- **Down migration:** Reverses that schema change.

For example, adding an email column requires an upward migration:

    ALTER TABLE users
    ADD COLUMN email VARCHAR(255) UNIQUE;

Its corresponding downward migration removes the column:

    ALTER TABLE users
    DROP COLUMN IF EXISTS email;

This separation makes schema changes easier to track, reproduce, and reverse.

### Migration Versioning

Migration files use sequential version numbers.

The project uses:

    000001_create_users.up.sql
    000001_create_users.down.sql

    000002_add_email_to_users.up.sql
    000002_add_email_to_users.down.sql

    000003_add_phone_number_to_users.up.sql
    000003_add_phone_number_to_users.down.sql

The migration engine records the current version in its migration metadata table, `schema_migrations`.

---

## 6. Implemented Database Migrations

The project evolves the database through three migrations.

### Migration 1: Create Users Table

File: `000001_create_users.up.sql`

    CREATE TABLE users (
        id BIGSERIAL PRIMARY KEY,
        name VARCHAR(100) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

This creates a users table containing:

| Column | Type | Constraint |
|---|---|---|
| id | BIGSERIAL | Primary key |
| name | VARCHAR(100) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL, defaults to NOW() |

Rollback file: `000001_create_users.down.sql`

    DROP TABLE IF EXISTS users;

### Migration 2: Add Email

File: `000002_add_email_to_users.up.sql`

    ALTER TABLE users
    ADD COLUMN email VARCHAR(255) UNIQUE;

This adds an email column with a unique constraint.

The unique constraint prevents duplicate non-null email addresses.

Rollback file: `000002_add_email_to_users.down.sql`

    ALTER TABLE users
    DROP COLUMN IF EXISTS email;

### Migration 3: Add Phone Number

File: `000003_add_phone_number_to_users.up.sql`

    ALTER TABLE users
    ADD COLUMN phone_number VARCHAR(30);

This adds an optional phone number column.

Rollback file: `000003_add_phone_number_to_users.down.sql`

    ALTER TABLE users
    DROP COLUMN IF EXISTS phone_number;

### Final Database Schema

After applying all three migrations, the users table contains:

| Column | Type | Constraint |
|---|---|---|
| id | BIGINT | Primary key |
| name | VARCHAR(100) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL, defaults to NOW() |
| email | VARCHAR(255) | UNIQUE |
| phone_number | VARCHAR(30) | Nullable |

---

## 7. Database Connection Management

The `OpenDatabase` function in `migrate.go` establishes and verifies a PostgreSQL connection.

Its responsibilities include:

1. Rejecting a nil context.
2. Rejecting an empty database URL.
3. Opening a database handle using the pgx driver.
4. Configuring connection-pool limits.
5. Setting connection lifetime and idle-time limits.
6. Verifying connectivity using `PingContext`.
7. Closing the database handle when the initial connection check fails.

### Connection-Pool Configuration

The implementation uses:

| Setting | Value |
|---|---:|
| Maximum open connections | 5 |
| Maximum idle connections | 2 |
| Maximum connection lifetime | 5 minutes |
| Maximum connection idle time | 1 minute |
| Connection verification timeout | 5 seconds |

The `database/sql` package manages the underlying connection pool.

A `sql.DB` is a database handle that can be safely shared by multiple goroutines. It is not a single database connection.

---

## 8. Initializing the Migration Engine

The `NewMigrator` function creates the migration engine.

It performs the following operations:

1. Rejects a nil database handle.
2. Rejects an empty migration directory.
3. Resolves the migration directory to an absolute path.
4. Constructs a file-based migration source URL.
5. Creates a PostgreSQL migration driver.
6. Initializes the `golang-migrate` engine.

Using an absolute migration path helps avoid problems caused by running the executable from a different working directory.

The migration source is initialized with:

    migrate.NewWithDatabaseInstance(
        sourceURL,
        "postgres",
        driver,
    )

The migration engine uses PostgreSQL as its database driver.

---

## 9. Applying Migrations Programmatically

The `ApplyMigrations` function applies all available upward migrations.

It uses:

    migration.Up()

The function treats `migrate.ErrNoChange` as a successful outcome.

This is important because calling the migration runner again when the database is already up to date should not be treated as an application failure.

Other migration errors are returned with additional context.

### Current Migration Version

The `CurrentMigrationVersion` function retrieves the current schema version.

It uses:

    migration.Version()

The function returns:

- The current migration version.
- Whether the migration state is dirty.
- Any error encountered while reading the version.

An empty migration state is represented as version `0` and `dirty = false`.

### Dirty Migration States

A migration can enter a dirty state when an error interrupts migration execution.

The dirty flag indicates that the migration engine cannot safely assume the schema is in a fully consistent state.

The application checks the dirty flag after applying migrations and reports an error if the database remains dirty.

A dirty migration should be investigated and repaired deliberately. It should not be cleared blindly.

---

## 10. Closing Migration Resources

The `CloseMigrator` function releases migration resources.

It calls:

    migration.Close()

The PostgreSQL migration driver also closes the supplied database handle.

The implementation uses `errors.Join` to preserve errors returned while closing the migration source and database driver.

The application defers cleanup after successfully creating the migration engine.

If migration-engine initialization fails, the caller closes the database handle directly.

---

## 11. Application Entry Point

The `main.go` file provides the executable migration runner.

The application:

1. Reads `DATABASE_URL` from the environment.
2. Rejects a missing database URL.
3. Reads `MIGRATIONS_PATH`.
4. Defaults the migration directory to `migrations`.
5. Opens and verifies the PostgreSQL connection.
6. Initializes the migration engine.
7. Applies available migrations.
8. Retrieves the current migration version.
9. Checks whether the migration state is dirty.
10. Reports the final migration version.
11. Closes migration resources.

### Environment Variables

| Variable | Purpose |
|---|---|
| `DATABASE_URL` | PostgreSQL connection URL |
| `MIGRATIONS_PATH` | Optional migration directory; defaults to `migrations` |

The database URL is supplied through the environment rather than hardcoded in the application.

---

## 12. Running the Project

### Prerequisites

Install or provide:

- Go 1.26.8 or a compatible newer version.
- PostgreSQL.
- The `golang-migrate` CLI if using the CLI workflow.
- A PostgreSQL database dedicated to this exercise.

### Install Dependencies

From the project directory:

    go mod tidy

### Configure the Database

Set the database connection URL:

    export DATABASE_URL="postgres://day55_user:day55_dev_password@127.0.0.1:5434/day55_db?sslmode=disable"

The credentials above are for the local training environment. Use your own database credentials when setting up another environment.

### Run the Go Migration Application

    go run .

Expected output when migrations are applied successfully:

    Applying database migrations...
    Database migrations completed successfully.
    Current schema version: 3
    Dirty state: false

If the database is already at the latest version, the runner completes successfully without reapplying migrations.

### Specify a Different Migration Directory

The default directory is `migrations`.

To use another directory:

    export MIGRATIONS_PATH="migrations"

The directory must contain valid migration files.

---

## 13. Using the Migration CLI

The `golang-migrate` CLI can also manage migrations.

The following examples assume the `DATABASE_URL` environment variable points to the intended practice database.

### Check Migration Version

    migrate -path migrations -database "$DATABASE_URL" version

### Apply All Migrations

    migrate -path migrations -database "$DATABASE_URL" up

### Roll Back One Migration

    migrate -path migrations -database "$DATABASE_URL" down 1

### Apply Migrations Again

    migrate -path migrations -database "$DATABASE_URL" up

### Roll Back All Migrations

    migrate -path migrations -database "$DATABASE_URL" down -all

**Important:** Rolling back all migrations removes the schema created by this exercise. Only perform this operation against a disposable database whose contents can safely be removed.

The CLI and Go application both use the same migration files and migration metadata table.

---

## 14. Testing

The project includes unit tests and PostgreSQL integration tests in `migrate_test.go`.

### Unit Tests

The unit tests verify:

- Nil contexts are rejected.
- Missing database URLs are rejected.
- Unreachable database connections return errors.
- Nil database handles are rejected by `NewMigrator`.
- Empty migration paths are rejected.
- Nil migration engines are handled by migration helper functions.
- Closing a nil migration engine does not return an error.

### PostgreSQL Integration Tests

The integration test exercises the migration lifecycle against a real PostgreSQL database.

It verifies:

1. The database starts at migration version 0.
2. All migrations apply successfully.
3. The final migration version is 3.
4. The migration state is clean.
5. The `phone_number` column exists after migration.
6. Repeated upward migration does not cause an error.
7. Rolling back one migration returns the version to 2.
8. The `phone_number` column is removed after rollback.
9. Reapplying the migration restores version 3.

### Test Database Safety

The integration test uses `TEST_DATABASE_URL`, not `DATABASE_URL`.

Before resetting its application tables, it checks that:

- The database name is `day55_test_db`.
- The database host is `127.0.0.1`.
- The database port is `5434`.

These checks restrict the destructive integration test to the dedicated local test database used in this exercise. They reduce the risk of accidentally resetting a different database with the same name.

Configure the dedicated test database:

    export TEST_DATABASE_URL="postgres://day55_user:day55_dev_password@127.0.0.1:5434/day55_test_db?sslmode=disable"

**Warning:** The integration test drops `users` and `schema_migrations` in the designated test database. Never point `TEST_DATABASE_URL` at a database containing important data.

### Run Tests

    go test ./... -count=1 -v

### Run Tests with the Race Detector

    go test -race ./... -count=1

### Compile Tests Without Running Them

    go test -run '^$' ./...

---

## 15. Quality Assurance

The following validation commands are used:

### Format Go Files

    gofmt -w *.go

### Static Analysis

    go vet ./...

### Run Tests

    go test ./... -count=1

### Race Detection

    go test -race ./... -count=1

### Build the Application

    go build -o /tmp/day55-migrations .

### Remove the Temporary Binary

    rm -f /tmp/day55-migrations

### Check Formatting

    gofmt -d *.go

### Check Git Diff

    git diff --check

All these checks passed during the exercise.

---

## 16. Practical Results

The project was tested using a dedicated PostgreSQL 16.16 Docker container.

The migration lifecycle was verified using both the Go migration runner and the migration CLI.

### Verified Results

| Operation | Expected Result | Status |
|---|---|---|
| Initial migration state | Version 0, clean | PASS |
| Apply all migrations | Version 3, clean | PASS |
| Repeat upward migration | No error | PASS |
| Roll back one migration | Version 2, clean | PASS |
| Verify rollback | `phone_number` removed | PASS |
| Reapply migration | Version 3, clean | PASS |
| Final schema inspection | All five columns present | PASS |
| Go unit tests | Successful | PASS |
| PostgreSQL integration tests | Successful | PASS |
| Race detector | Successful | PASS |
| `go vet` | Successful | PASS |
| Go build | Successful | PASS |
| Formatting check | Successful | PASS |
| Git diff check | Successful | PASS |

The final test database was verified at migration version 3 with a clean migration state.

The final users table contained:

- `id`
- `name`
- `created_at`
- `email`
- `phone_number`

The email column also had its unique constraint.

---

## 17. Lessons Learned

This exercise demonstrated that database schema changes should be managed through controlled, versioned migrations rather than undocumented manual modifications.

Important lessons include:

1. Every schema change should have a clear migration version.
2. Upward and downward migrations should be maintained together.
3. Migration files should be applied in a predictable order.
4. Migration metadata makes it possible to track database schema versions.
5. A dirty migration state requires investigation.
6. Repeated migration execution should handle the no-change condition correctly.
7. Database connections and migration resources must be closed properly.
8. Integration tests should use dedicated test databases.
9. Destructive test operations must be guarded carefully.
10. Both migration application and rollback behaviour should be tested.

---

## 18. Conclusion

Day 55 focused on database migrations in Go using PostgreSQL and `golang-migrate`.

I implemented a migration runner, created three reversible SQL migrations, connected the application to PostgreSQL, and added tests for both helper functions and the complete migration lifecycle.

I also verified that migrations could be applied, rolled back, and reapplied while maintaining the expected database schema and a clean migration state.

This exercise provides a foundation for managing database schema changes in larger Go applications.

---

## 19. Next Exercise

**Day 56: Database Integration Testing**

The next exercise builds on this work by focusing on testing Go applications against real database instances, managing test data, isolating test environments, and verifying database-dependent application behaviour.
