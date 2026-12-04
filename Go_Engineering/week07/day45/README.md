# Week 7 – Day 45: Connecting Go to PostgreSQL

## Project Overview

This project demonstrates how to connect a Go application to a PostgreSQL database using Go's `database/sql` package and the PostgreSQL `pgx` driver.

The application performs the four fundamental database operations (CRUD):

- Create – Insert employee records.
- Read – Retrieve employee records.
- Update – Modify employee information.
- Delete – Remove employee records.

## Technologies Used

- Go
- PostgreSQL 18
- database/sql
- pgx PostgreSQL driver
- SQL

## Project Structure

```text
day45/
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Database Configuration

Database name: `employee_management`

Table name: `employees`

Table columns:

| Column | Data Type | Description |
|---|---|---|
| id | VARCHAR(20) | Employee ID and primary key |
| name | VARCHAR(100) | Employee name |
| department | VARCHAR(100) | Employee department |
| age | INT | Employee age |

The application connects using the PostgreSQL role `app_user`.

## Environment Variable

The database password is supplied through the `DB_PASSWORD` environment variable rather than being hardcoded.

Set it in the terminal:

```bash
read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD
```

## Running the Application

Format the code:

```bash
gofmt -w main.go
```

Run static analysis:

```bash
go vet ./...
```

Run tests:

```bash
go test ./...
```

Start the application:

```bash
go run .
```

## CRUD Operations

### 1. Create

Uses `INSERT INTO` to add an employee.

`ON CONFLICT (id) DO NOTHING` prevents duplicate employee IDs from causing a primary-key error.

### 2. Read

Uses `SELECT` and `db.Query()` to retrieve employee records.

`rows.Next()` iterates through records, while `rows.Scan()` copies database values into the Employee struct.

### 3. Update

Uses `UPDATE` to modify an employee's department.

`RowsAffected()` checks how many records were updated.

### 4. Delete

Uses `DELETE` to remove an employee.

`RowsAffected()` determines whether a matching record was deleted.

## Security and Error Handling

- Database credentials are stored in an environment variable.
- Parameterized SQL queries help prevent SQL injection.
- `db.Ping()` verifies the database connection.
- Errors are checked during database operations.
- `defer db.Close()` ensures the database connection is closed when the application exits.
- `defer rows.Close()` ensures query rows are closed.

## Expected Output

```text
Successfully connected to PostgreSQL!

Employee inserted successfully! Rows affected: 1

Employee updated successfully! Rows affected: 1

Employee deleted successfully! Rows affected: 1

===== EMPLOYEE RECORDS =====
EMP001 | Ali Samuel | Engineering | 25
```

## What I Learned

- Connecting Go applications to PostgreSQL.
- Using Go's `database/sql` package.
- Installing and using the `pgx` PostgreSQL driver.
- Executing SQL statements from Go.
- Performing database CRUD operations.
- Using parameterized queries.
- Retrieving and scanning database records.
- Checking affected rows.
- Managing database connections and handling errors.
- Protecting database credentials with environment variables.

## Conclusion

This project provided practical experience connecting Go applications to PostgreSQL and performing database operations. It demonstrates how Go can interact with a relational database to manage employee records.
