# Day 58 — Database Migrations and Schema Verification with Testcontainers

## Overview

Day58 focuses on testing database migrations and verifying PostgreSQL schema changes using Go, `golang-migrate`, pgx, and Testcontainers.

The project runs real migrations against disposable PostgreSQL containers. It verifies migration metadata, schema changes, repeated execution, rollback and reapplication, dirty states, and failed migrations.

Each integration test creates its own PostgreSQL container. No persistent local database is used.

## Learning Objectives

By completing this exercise, you should understand how to:

1. Configure `golang-migrate` with PostgreSQL.
2. Organize versioned up and down migration files.
3. Apply migrations programmatically.
4. Read migration versions and dirty states.
5. Verify actual PostgreSQL schema changes.
6. Test repeated migration execution.
7. Roll back and reapply migrations.
8. Understand and test dirty migration states.
9. Verify failed migration behavior.
10. Use Testcontainers for isolated integration testing.
11. Manage database and container cleanup.
12. Validate a Go database integration project.

## Technologies

| Technology | Version / Purpose |
|---|---|
| Go | 1.26.8 |
| PostgreSQL | 16 Alpine |
| golang-migrate | v4.20.1 |
| pgx | v5.13.0 |
| Testcontainers Go | v0.45.0 |
| database/sql | Standard Go database interface |
| Docker | Container runtime |

## Project Structure

```text
day58/
├── go.mod
├── go.sum
├── README.md
├── migrate.go
├── test_helpers_test.go
├── migration_integration_test.go
├── migration_unit_test.go
├── migration_failure_test.go
└── migrations/
    ├── 000001_create_users.up.sql
    ├── 000001_create_users.down.sql
    ├── 000002_add_email_to_users.up.sql
    ├── 000002_add_email_to_users.down.sql
    ├── 000003_add_phone_number_to_users.up.sql
    └── 000003_add_phone_number_to_users.down.sql
```

## 1. Understanding Database Migrations

A database migration is a version-controlled change to a database schema.

Instead of manually changing database tables, developers create migration files describing how the schema should change.

A migration normally contains two operations:
- Up migration: applies a schema change.
- Down migration: reverses a schema change.
For example, an up migration might add a column:
```sql
ALTER TABLE users ADD COLUMN email VARCHAR(255) UNIQUE;
```

Its corresponding down migration removes the column:
```sql
ALTER TABLE users DROP COLUMN IF EXISTS email;
```

Migration files are executed in version order. This makes schema changes repeatable, reviewable, and easier to coordinate across environments.

## 2. Migration Files

This project contains three sequential migrations.

### Migration 000001 — Create Users

File: 000001_create_users.up.sql
```sql
CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

The corresponding down migration removes the table:
```sql
DROP TABLE IF EXISTS users;
```

### Migration 000002 — Add Email

File: 000002_add_email_to_users.up.sql
```sql
ALTER TABLE users ADD COLUMN email VARCHAR(255) UNIQUE;
```

The corresponding down migration is:
```sql
ALTER TABLE users DROP COLUMN IF EXISTS email;
```

### Migration 000003 — Add Phone Number

File: 000003_add_phone_number_to_users.up.sql
```sql
ALTER TABLE users ADD COLUMN phone_number VARCHAR(30);
```

The corresponding down migration is:
```sql
ALTER TABLE users DROP COLUMN IF EXISTS phone_number;
```

### Expected Final Schema

After all three migrations, the users table contains:
| Column | Type | Constraint |
| --- | --- | --- |
| id | BIGINT | Primary key |
| name | VARCHAR(100) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL, defaults to NOW() |
| email | VARCHAR(255) | UNIQUE |
| phone_number | VARCHAR(30) | Nullable |

The expected migration version is 3, with dirty = false.

## 3. Migration Engine — migrate.go

The migrate.go file contains reusable migration helpers.

### NewMigrator

```go
func NewMigrator(db *sql.DB, migrationPath string) (*migrate.Migrate, error)
```

This function:
- Rejects a nil database connection.
- Rejects an empty migration directory.
- Resolves the migration directory to an absolute path.
- Creates a file migration source.
- Creates a PostgreSQL migration driver.
- Initializes the migration engine.

### ApplyMigrations

```go
func ApplyMigrations(migration *migrate.Migrate) error
```

This helper applies all pending up migrations.

It treats migrate.ErrNoChange as a successful outcome because there may be no pending migrations. Other migration errors are returned with additional context.

### CurrentMigrationVersion

```go
func CurrentMigrationVersion(
    migration *migrate.Migrate,
) (uint, bool, error)
```

This helper retrieves:
- The current migration version.
- Whether the migration state is dirty.
- Any error encountered while reading migration metadata.
A database without an applied migration version is represented as version 0 and dirty = false.

### CloseMigrator

```go
func CloseMigrator(migration *migrate.Migrate) error
```

This helper closes the migration source and database driver. It uses errors.Join to preserve errors from both close operations and safely accepts a nil migration engine.

## 4. Disposable PostgreSQL Containers

The test_helpers_test.go file contains the shared PostgreSQL Testcontainers setup.

The helper:
- Creates a context with a two-minute timeout.
- Starts a PostgreSQL 16 Alpine container.
- Creates a dedicated test database and credentials.
- Registers container termination with t.Cleanup.
- Retrieves the container connection string.
- Opens a PostgreSQL connection through pgx.
- Registers database cleanup.
- Verifies connectivity using PingContext.
- Returns the database connection and container.

### Test Database Configuration

| Setting | Value |
| --- | --- |
| Image | postgres:16-alpine |
| Database | migration_test_db |
| Username | migration_user |
| Password | migration_password |

These credentials are only for disposable integration-test containers.

### Test Isolation

Each integration test starts its own PostgreSQL container.

This provides:
- Independent database state.
- Repeatable test execution.
- No dependency on a developer's existing database.
- No accidental modification of persistent databases.
- Automatic cleanup after each test.
The tests do not connect to the Day55 PostgreSQL instance, Ally's database, or other persistent containers.

Docker must be running before executing the integration tests.

## 5. Migration Integration Tests

The migration_integration_test.go file verifies actual migration behavior against PostgreSQL.

### TestMigrationInitialState

Verifies that a newly created database has no applied migration version.

Expected state:
version = 0
dirty   = false

### TestApplyMigrationsAndVerifySchema

Applies all migrations and verifies:
- The current migration version is 3.
- The migration state is clean.
- The users table exists.
- All expected columns exist.
- The email unique index exists.
- The schema_migrations metadata records version 3.
- The metadata dirty flag is false.
The test uses PostgreSQL's information_schema and system catalog metadata to verify the actual database schema.

### TestRepeatedUpMigrations

Applies all migrations and then attempts to apply them again.

The second execution should not fail merely because there are no pending migrations. The final migration version remains 3, with a clean state.

### TestRollbackAndReapplyMigration

This test exercises a real rollback and reapplication.

The sequence is:
- Apply all three migrations.
- Roll back one migration using Steps(-1).
- Verify the version is 2.
- Verify that phone_number no longer exists.
- Reapply the pending migration.
- Verify the version returns to 3.
- Verify that phone_number exists again.

### TestDirtyMigrationState

This test manually changes the migration metadata to simulate a dirty migration state.

It verifies that:
- The migration version remains 3.
- The dirty flag is true.
- Applying migrations while the database is dirty returns the expected migrate.ErrDirty error.
A dirty state indicates that a migration did not complete successfully or that migration state requires investigation.

## 6. Migration Unit Tests

The migration_unit_test.go file tests helper validation and nil handling.
| Test | Expected behavior |
| --- | --- |
| TestNewMigratorRejectsNilDatabase | Rejects a nil database |
| TestNewMigratorRejectsEmptyMigrationPath | Rejects an empty migration path |
| TestApplyMigrationsRejectsNilMigrator | Rejects a nil migration engine |
| TestCurrentMigrationVersionRejectsNilMigrator | Rejects a nil migration engine |
| TestCloseMigratorAcceptsNilMigrator | Safely accepts nil |

These tests verify predictable error handling without requiring a running PostgreSQL container.

## 7. Failed Migration Testing

The migration_failure_test.go file verifies how the migration engine handles invalid SQL.

### TestFailedMigrationLeavesDatabaseDirty

The test:
- Starts a disposable PostgreSQL container.
- Creates a temporary migration directory.
- Writes a migration containing invalid SQL.
- Initializes the migration engine against that directory.
- Attempts to apply the invalid migration.
- Confirms that the migration fails.
- Reads the migration metadata.
- Verifies that the database is marked dirty at version 1.
This demonstrates why migration failures must be handled carefully.

### Important Recovery Consideration

Do not blindly force a migration version to clear a dirty state.

Before attempting recovery:
- Inspect the failed migration.
- Inspect the actual database schema.
- Determine whether the migration partially changed the database.
- Correct the underlying issue.
- Reconcile the database state with the migration history.
- Use migration recovery commands only when the intended version is known and the database has been verified.
Forcing a migration version without checking the actual schema can leave migration history inconsistent with the database.

## 8. Understanding Migration Metadata

The migration engine maintains a schema_migrations table.

It records the migration version and whether the database is dirty.
| Field | Meaning |
| --- | --- |
| version | Most recently recorded migration version |
| dirty | Whether the migration state requires recovery |

For this project:
| Database state | Version | Dirty |
| --- | --- | --- |
| Initial database | 0 | false |
| All migrations applied | 3 | false |
| One migration rolled back | 2 | false |
| Failed first migration | 1 | true |

Migration metadata helps the migration engine determine which migrations have already been applied.

## 9. Installing Dependencies

From the Day58 project directory:
```bash
go mod tidy
```

Direct dependencies:
```text
github.com/golang-migrate/migrate/v4 v4.20.1
github.com/jackc/pgx/v5 v5.13.0
github.com/testcontainers/testcontainers-go/modules/postgres v0.45.0
```

The PostgreSQL Testcontainers module brings in the Testcontainers Go dependency.

## 10. Running the Tests

Make sure Docker is running.

Run all tests:
```bash
go test ./... -count=1
```

Run tests with verbose output:
```bash
go test -v ./... -count=1
```

Run the race detector:
```bash
go test -race ./... -count=1
```

Run tests in shuffled order:
```bash
go test -shuffle=on -count=1 ./...
```

Compile the test binary without executing it:
```bash
go test -c -o /tmp/day58-migration-lab.test .
```

Remove the temporary test binary:
```bash
rm -f /tmp/day58-migration-lab.test
```

Run static analysis:
```bash
go vet ./...
```

Format Go source files:
```bash
gofmt -w .
```

Check formatting:
```bash
gofmt -l .
```

Check whitespace errors:
```bash
git diff --check
```

## 11. Expected Test Results

The project contains eleven tests.
| Category | Number of tests |
| --- | --- |
| Migration integration tests | 5 |
| Migration helper unit tests | 5 |
| Failed migration integration test | 1 |
| Total | 11 |

All eleven tests passed during Day58 validation.

The following validation commands also passed:
- go test -v ./... -count=1
- go test -race ./... -count=1
- go test -shuffle=on -count=1 ./...
- go test ./... -count=1
- go vet ./...
- gofmt -l .
- git diff --check
- go test -c -o /tmp/day58-migration-lab.test .
The test binary compiled successfully.

This is a test-focused project, not an executable application. It does not define a main function, so the appropriate compilation check is go test -c, rather than building an application executable.

## 12. Troubleshooting

### Docker Is Not Running

Testcontainers requires access to a working Docker daemon.

Check:
```bash
docker info
```

Start Docker before running the integration tests if necessary.

### PostgreSQL Container Fails to Start

Check:
```bash
docker ps -a
```

Inspect available disk space and Docker logs if container startup fails.

### Migration Source Cannot Be Found

Run tests from the Day58 project directory:
```bash
cd ~/Desktop/SIWES/Go_Engineering/week09/day58
```

Confirm that the migration files exist:
```bash
ls -l migrations/
```

The migration engine resolves the migration path to an absolute path.

### Migration Is Dirty

Inspect the reported migration version and actual database schema.

Do not assume that clearing the dirty flag is sufficient. The underlying database may have been partially modified.

### Port Conflicts

Testcontainers manages its own dynamically mapped ports.

The tests do not require the Day55 database port or Ally's database port.

## 13. Engineering Lessons

This exercise reinforces several important backend engineering practices:
- Database schema changes should be version-controlled.
- Every up migration should have a carefully designed down migration.
- Migration tests should verify actual database state, not just successful function calls.
- Repeated migration execution should be handled safely.
- Rollback behavior should be tested.
- Dirty migration states must be treated as recovery situations.
- Failed migrations should be tested deliberately.
- Disposable containers provide reliable integration-test isolation.
- Database and container resources must be cleaned up.
- Tests should remain independent of persistent development databases.

## 14. Safety and Isolation

This project uses disposable PostgreSQL containers created specifically for testing.

Do not replace the Testcontainers setup with a connection to a production database or a persistent development database.

Before running destructive migration experiments in any real environment:
- Confirm the database target.
- Verify that backups are available.
- Review the migration and rollback SQL.
- Understand whether the migration is reversible.
- Never assume that a down migration restores deleted data.
A migration rollback reverses schema operations only to the extent explicitly implemented in its down migration. It does not automatically restore data that was lost.

## Conclusion

Day58 demonstrates how to test database migrations using real PostgreSQL instances inside disposable Docker containers.

The project verifies initial migration state, schema creation, migration metadata, repeated execution, rollback and reapplication, dirty states, and failed migrations.

By combining golang-migrate, pgx, and Testcontainers, Go developers can test database schema changes in an isolated and repeatable environment.

Day58 completed: Database Migrations and Schema Verification with Testcontainers for Go.
