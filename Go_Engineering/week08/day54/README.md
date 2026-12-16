# Day 54: PostgreSQL Connection Pooling

## Programme Information

| Item | Details |
|---|---|
| Programme | SIWES Go Engineering |
| Week | 08 |
| Day | 54 |
| Topic | PostgreSQL Connection Pooling |
| Language | Go |
| Database | PostgreSQL 18.7 |
| PostgreSQL Driver | pgx v5.13.0 |
| Go Version | 1.26.8 |
| Project Type | Practical Engineering Lab |

---

## 1. Project Overview

This project explores PostgreSQL connection pooling in Go using the standard library's `database/sql` package and the pgx PostgreSQL driver.

Opening a new database connection for every query is inefficient. Establishing connections consumes resources and introduces additional latency. Connection pooling addresses this problem by maintaining reusable database connections.

The application:

- Loads database and connection-pool settings from environment variables.
- Validates configuration before connecting to PostgreSQL.
- Constructs a PostgreSQL connection string safely.
- Opens and configures a reusable database connection pool.
- Verifies database connectivity using `PingContext`.
- Executes multiple database queries concurrently.
- Coordinates goroutines using `sync.WaitGroup`.
- Collects and reports connection-pool statistics.
- Compares default and constrained connection-pool configurations.

The objective is to understand how connection-pool configuration affects concurrency, connection reuse, waiting time, and query execution performance.

---

## 2. Learning Objectives

By completing this exercise, I learned how to:

1. Explain database connection pooling and its importance.
2. Use Go's `database/sql` package to manage database connections.
3. Configure maximum open and idle database connections.
4. Configure connection lifetime and idle-time limits.
5. Load database configuration from environment variables.
6. Validate database configuration before establishing connections.
7. Build PostgreSQL connection strings safely.
8. Use `PingContext` to verify database connectivity.
9. Execute database queries concurrently using goroutines.
10. Coordinate concurrent operations with `sync.WaitGroup`.
11. Handle errors from concurrent database operations.
12. Inspect connection-pool statistics using `db.Stats()`.
13. Compare different connection-pool configurations.

---

## 3. Technologies Used

| Technology | Purpose |
|---|---|
| Go 1.26.8 | Application programming language |
| PostgreSQL 18.7 | Relational database |
| pgx v5.13.0 | PostgreSQL driver |
| database/sql | Database connection and pool management |
| context | Query cancellation and timeout management |
| net/url | Safe connection-string construction |
| sync | Coordination of concurrent goroutines |
| testing | Unit testing |
| go vet | Static analysis |

---

## 4. Project Structure

    day54/
    ├── go.mod
    ├── go.sum
    ├── main.go
    ├── pool.go
    ├── pool_test.go
    └── README.md

### File Responsibilities

| File | Responsibility |
|---|---|
| `main.go` | Application entry point, concurrent queries, and pool statistics |
| `pool.go` | Pool configuration, validation, DSN construction, and database initialization |
| `pool_test.go` | Unit tests for configuration, validation, DSN construction, and environment variables |
| `go.mod` | Go module definition and dependency management |
| `go.sum` | Dependency checksums |
| `README.md` | Project documentation |

---

## 5. Understanding Database Connection Pooling

A database connection represents a communication channel between an application and a database server.

Creating connections repeatedly can introduce unnecessary overhead.

Instead of opening a new connection for every query, a connection pool maintains reusable connections.

When an application needs a connection:

1. It requests a connection from the pool.
2. If an idle connection is available, the pool reuses it.
3. If no idle connection is available and the pool has not reached its maximum, another connection can be opened.
4. If the maximum number of open connections has been reached, the operation waits until a connection becomes available.
5. When the operation finishes, the connection is returned to the pool for reuse.

Go's `database/sql` package provides built-in connection-pool management through `sql.DB`.

### Important Distinction

`sql.DB` is not a single database connection. It represents a database handle that manages a pool of connections.

It is designed to be shared safely by multiple goroutines.

---

## 6. Connection-Pool Configuration

The application uses a `PoolConfig` structure to hold database and connection-pool settings.

### Default Configuration

| Setting | Default Value | Description |
|---|---:|---|
| Host | localhost | PostgreSQL server address |
| Port | 5432 | PostgreSQL server port |
| User | app_user | Database username |
| Database | employee_management | Database name |
| SSL Mode | disable | PostgreSQL SSL configuration |
| Max Open Connections | 25 | Maximum number of open connections |
| Max Idle Connections | 10 | Maximum number of idle connections |
| Connection Max Lifetime | 30 minutes | Maximum connection lifetime |
| Connection Max Idle Time | 5 minutes | Maximum idle time for a connection |

The password is supplied through an environment variable rather than being hardcoded in the source code.

### Environment Variables

| Variable | Purpose |
|---|---|
| `DB_HOST` | Database host |
| `DB_PORT` | Database port |
| `DB_USER` | Database username |
| `DB_PASSWORD` | Database password |
| `DB_NAME` | Database name |
| `DB_SSLMODE` | SSL mode |
| `DB_MAX_OPEN_CONNS` | Maximum open connections |
| `DB_MAX_IDLE_CONNS` | Maximum idle connections |
| `DB_CONN_MAX_LIFETIME` | Maximum connection lifetime |
| `DB_CONN_MAX_IDLE_TIME` | Maximum connection idle time |

---

## 7. Important Connection-Pool Settings

### 7.1 SetMaxOpenConns

    db.SetMaxOpenConns(cfg.MaxOpenConns)

This controls the maximum number of open connections.

When the limit is reached, additional database operations wait for an available connection.

A very low limit can cause connection contention under concurrent workloads.

### 7.2 SetMaxIdleConns

    db.SetMaxIdleConns(cfg.MaxIdleConns)

This controls the maximum number of idle connections retained by the pool.

Idle connections can be reused by future queries without requiring a new connection to be established.

The idle connection limit should not exceed the maximum open connection limit.

### 7.3 SetConnMaxLifetime

    db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

This controls how long a connection can be reused before it is closed.

It helps prevent connections from remaining in use indefinitely.

### 7.4 SetConnMaxIdleTime

    db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

This controls how long a connection can remain idle before being closed.

It helps the application release connections that are no longer needed.

---

## 8. Configuration Validation

Before opening a database connection, the application validates its configuration.

Validation checks include:

- Database host must not be empty.
- Database port must be valid.
- Database username must not be empty.
- Database password must be supplied.
- Database name must not be empty.
- Maximum open connections must be greater than zero.
- Maximum idle connections must not be negative.
- Maximum idle connections must not exceed maximum open connections.
- Connection lifetime must be positive.
- Connection idle time must be positive.

Invalid configuration is rejected before attempting to connect to PostgreSQL.

This prevents avoidable runtime errors caused by incorrect settings.

---

## 9. Safe PostgreSQL DSN Construction

The application constructs the PostgreSQL connection string using Go's `net/url` package.

This avoids manually concatenating connection-string components.

The implementation uses:

- `url.URL` to construct the URL.
- `url.UserPassword` to safely encode username and password.
- `net.JoinHostPort` to construct the host and port.
- URL query parameters to configure SSL mode.

The unit tests include a password containing special characters:

    p@ss:/word?#

The test verifies that the resulting connection string can be parsed correctly and that the original username, password, host, database, and SSL mode are preserved.

---

## 10. Opening the Database Pool

The `OpenPool` function is responsible for initializing the database connection pool.

Its responsibilities include:

1. Validating the configuration.
2. Constructing the PostgreSQL DSN.
3. Opening the database handle using the pgx driver.
4. Configuring the connection-pool limits.
5. Configuring connection lifetime and idle-time limits.
6. Verifying connectivity with `PingContext`.
7. Closing the database handle if the initial connection check fails.

The application uses a context with a timeout so that the initial connection attempt and database operations do not continue indefinitely.

---

## 11. Concurrent Database Queries

The application executes 40 database queries concurrently.

It uses goroutines to run the queries and a `sync.WaitGroup` to wait for all workers to finish.

Each worker executes the following PostgreSQL query:

    SELECT 1 FROM pg_sleep(0.1);

The query pauses for approximately 100 milliseconds before returning a result.

This provides a predictable workload for observing how different connection-pool configurations behave under concurrency.

### Why Use a WaitGroup?

A `sync.WaitGroup` allows the main goroutine to wait until all worker goroutines have completed.

Without synchronization, the application could finish before all database operations have completed.

### Error Handling

The application uses a buffered error channel to collect errors from concurrent workers.

This allows the application to report query failures after the workers finish.

---

## 12. Monitoring Connection-Pool Statistics

Go provides the `db.Stats()` method for inspecting connection-pool behavior.

The application reports the following statistics:

| Statistic | Meaning |
|---|---|
| OpenConnections | Current number of open connections |
| InUse | Connections currently being used |
| Idle | Connections currently idle |
| WaitCount | Total number of operations that waited for a connection |
| WaitDuration | Cumulative time spent waiting for connections |
| MaxOpenConnections | Configured maximum number of open connections |
| MaxIdleClosed | Connections closed because the maximum idle limit was exceeded |
| MaxIdleTimeClosed | Connections closed because they exceeded the idle-time limit |
| MaxLifetimeClosed | Connections closed because they exceeded the maximum lifetime |

### Understanding WaitCount

A higher `WaitCount` indicates that database operations have encountered situations where they needed to wait for an available connection.

### Understanding WaitDuration

`WaitDuration` is cumulative across waiting operations.

It is not the total elapsed time of the application.

Because multiple operations can wait concurrently, cumulative waiting time can exceed the actual wall-clock duration of the workload.

### Understanding Final Pool Statistics

The final statistics are sampled after the workload finishes.

They show the pool's state at that moment, not necessarily the maximum number of connections that were opened during execution.

---

## 13. Practical Experiments

Two experiments were performed using the same PostgreSQL database and the same workload of 40 concurrent queries.

### Experiment 1: Default Connection Pool

Configuration:

| Setting | Value |
|---|---:|
| Maximum open connections | 25 |
| Maximum idle connections | 10 |
| Concurrent queries | 40 |

Observed output:

    40 concurrent queries completed in 265ms

    Final Pool Statistics:
    OpenConnections:      10
    InUse:                0
    Idle:                 10
    WaitCount:            15
    WaitDuration:         2.316184092s
    MaxOpenConnections:   25
    MaxIdleClosed:        15
    MaxIdleTimeClosed:    0
    MaxLifetimeClosed:    0

### Observation

The default configuration allowed the application to process the workload relatively quickly.

Some operations waited for connections, as indicated by `WaitCount`.

After the workload completed, the pool retained 10 idle connections, matching the configured idle connection limit.

### Experiment 2: Constrained Connection Pool

Configuration:

| Setting | Value |
|---|---:|
| Maximum open connections | 5 |
| Maximum idle connections | 2 |
| Concurrent queries | 40 |

Observed output:

    40 concurrent queries completed in 859ms

    Final Pool Statistics:
    OpenConnections:      2
    InUse:                0
    Idle:                 2
    WaitCount:            35
    WaitDuration:         15.295800969s
    MaxOpenConnections:   5
    MaxIdleClosed:        3
    MaxIdleTimeClosed:    0
    MaxLifetimeClosed:    0

### Observation

The constrained configuration increased connection contention.

More operations had to wait for an available connection, and the workload took longer to complete.

The pool retained two idle connections after the workload, matching the configured idle connection limit.

### Experiment Comparison

| Metric | Default Pool | Constrained Pool |
|---|---:|---:|
| Maximum Open Connections | 25 | 5 |
| Maximum Idle Connections | 10 | 2 |
| Concurrent Queries | 40 | 40 |
| Execution Time | 265 ms | 859 ms |
| Wait Count | 15 | 35 |
| Wait Duration | 2.316 seconds | 15.296 seconds |
| Final Open Connections | 10 | 2 |
| Final Idle Connections | 10 | 2 |
| Max Idle Closed | 15 | 3 |

### Performance Analysis

The constrained configuration took approximately 3.2 times as long as the default configuration in these local experiments.

The results demonstrate that connection-pool limits influence how concurrent database operations are scheduled.

A smaller pool can reduce the number of simultaneous database connections, but it can also increase waiting time when many operations compete for those connections.

The best pool configuration depends on the application's workload, database capacity, and concurrency requirements.

These measurements are observations from local runs, not universal performance guarantees.

---

## 14. Running the Application

### Prerequisites

Ensure that:

- Go is installed.
- PostgreSQL is running.
- The target database exists.
- The configured PostgreSQL user has permission to connect.
- The pgx dependency is available.

### Configure Database Credentials

From the project directory, run:

    read -rsp "Enter PostgreSQL password for app_user: " DB_PASSWORD
    echo
    export DB_PASSWORD

The password is entered silently and is not displayed in the terminal.

### Run With the Default Configuration

    go run .

After execution:

    unset DB_PASSWORD

### Run With a Constrained Pool

    read -rsp "Enter PostgreSQL password for app_user: " DB_PASSWORD
    echo
    export DB_PASSWORD

    DB_MAX_OPEN_CONNS=5 \
    DB_MAX_IDLE_CONNS=2 \
    go run .

    unset DB_PASSWORD

---

## 15. Unit Testing and Verification

The project includes tests for:

- Default pool configuration.
- Valid and invalid pool configurations.
- PostgreSQL DSN construction.
- Special characters in database passwords.
- Environment-variable configuration.
- Invalid integer configuration values.
- Invalid duration configuration values.

Run the tests:

    go test ./... -count=1

Run static analysis:

    go vet ./...

Build the application:

    go build ./...

Check formatting:

    gofmt -d main.go pool.go pool_test.go

Check Git whitespace errors:

    git diff --check

---

## 16. Lessons Learned

Through this practical exercise, I learned that:

1. Database connection pooling reduces the overhead of repeatedly establishing database connections.
2. Go's `database/sql` package provides built-in connection-pool management.
3. `SetMaxOpenConns` controls the maximum number of simultaneous open connections.
4. `SetMaxIdleConns` controls how many idle connections the pool can retain.
5. Connection lifetime and idle-time settings help manage connection reuse.
6. Configuration should be validated before opening a database connection.
7. Concurrent goroutines can share a `sql.DB` safely.
8. A `sync.WaitGroup` helps coordinate concurrent database operations.
9. A small connection pool can increase contention under a concurrent workload.
10. `db.Stats()` provides useful information for monitoring pool behavior.
11. Cumulative connection waiting time is different from total application execution time.
12. Connection-pool settings should be selected based on measured workload requirements rather than arbitrary assumptions.

---

## 17. Assessment

### Questions

1. What is database connection pooling?
2. Why is `sql.DB` not considered a single database connection?
3. What is the difference between maximum open connections and maximum idle connections?
4. What happens when all available connections are in use?
5. What does `SetConnMaxLifetime` control?
6. What does `SetConnMaxIdleTime` control?
7. Why should database credentials be loaded from environment variables?
8. What is the purpose of `PingContext`?
9. Why was `sync.WaitGroup` used in this project?
10. What does `WaitCount` indicate?
11. Why can `WaitDuration` exceed the total execution time?
12. What did the constrained connection-pool experiment demonstrate?

### Practical Assessment

Modify the application to use different connection-pool configurations.

Compare the results and explain:

- How execution time changes.
- How `WaitCount` changes.
- How `WaitDuration` changes.
- How many idle connections remain after execution.

Do not assume that the largest possible connection pool is always the best choice.

---

## 18. References

- [Go database/sql documentation](https://pkg.go.dev/database/sql)
- [Go context documentation](https://pkg.go.dev/context)
- [Go sync documentation](https://pkg.go.dev/sync)
- [pgx PostgreSQL driver](https://github.com/jackc/pgx)
- [PostgreSQL documentation](https://www.postgresql.org/docs/)

---

## 19. Completion Record

| Item | Status |
|---|---|
| Day 54 Topic | PostgreSQL Connection Pooling |
| Implementation | Completed |
| Unit Testing | Passed |
| Static Analysis | Passed |
| Build Verification | Passed |
| Database Experiments | Completed |
| Documentation | Completed |

### Key Practical Outcome

Successfully implemented and tested a configurable PostgreSQL connection pool in Go, executed 40 concurrent database queries, and compared the performance of default and constrained pool configurations.
