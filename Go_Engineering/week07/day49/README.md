# Employee Performance Analysis System

A Go application that connects to PostgreSQL and analyzes employee records using SQL subqueries.

This project demonstrates how to execute single-row and multiple-row subqueries from Go using the `database/sql` package and PostgreSQL's pgx driver.

## Features

- PostgreSQL database connectivity.
- Identify employees older than the average employee age.
- Identify employees belonging to qualifying departments.
- Execute single-row subqueries using aggregate functions.
- Execute multiple-row subqueries using the `IN` operator.
- Use parameterized SQL queries.
- Retrieve and process multiple database records.
- Handle database errors and close database resources properly.

## Technology Stack

- **Language:** Go
- **Database:** PostgreSQL 18
- **Database Driver:** pgx v5
- **Database Package:** `database/sql`

## Project Structure

```text
day49/
├── main.go
├── go.mod
├── go.sum
└── README.md
```

## Database Configuration

The application connects to the existing `employee_management` PostgreSQL database.

Connection details:

| Setting | Value |
|---|---|
| Database | employee_management |
| Host | localhost |
| Port | 5432 |
| Username | app_user |
| Password | DB_PASSWORD environment variable |
| Driver | pgx |

The application uses the existing `employees` table.

Relevant columns:

- `id`
- `name`
- `department`
- `age`
- `department_id`

## SQL Concepts Demonstrated

### 1. SQL Subqueries

A subquery is an SQL query nested inside another SQL query.

The inner query executes as part of the outer query and provides a result that the outer query uses.

### 2. Single-Row Subquery

This query identifies employees whose ages are greater than the average age of all employees.

```sql
SELECT name, age
FROM employees
WHERE age > (
    SELECT AVG(age)
    FROM employees
)
ORDER BY age DESC;
```

**Explanation:**

1. The inner query calculates the average employee age using `AVG()`.
2. The outer query compares each employee's age against that average.
3. Only employees older than the average are returned.
4. `ORDER BY age DESC` sorts the results from oldest to youngest.

### 3. Multiple-Row Subquery

This query identifies employees belonging to departments where at least one employee is older than 25.

```sql
SELECT name, department
FROM employees
WHERE department IN (
    SELECT department
    FROM employees
    WHERE age > 25
)
ORDER BY department, name;
```

**Explanation:**

1. The inner query retrieves departments belonging to employees older than 25.
2. The outer query checks employee departments against the returned values.
3. `IN` allows comparison against multiple values.
4. Employees can appear even if they are younger than 25, provided their department matches a qualifying department.

### 4. Parameterized Subqueries

The second query uses `$1` as a PostgreSQL parameter placeholder.

In Go:

```go
rows, err := db.Query(query, 25)
```

This passes the value `25` separately from the SQL statement, helping prevent SQL injection.

## Go Concepts Demonstrated

| Go Concept | Purpose |
|---|---|
| `database/sql` | Database interaction |
| `sql.Open()` | Creates a database handle |
| `db.Ping()` | Verifies database connectivity |
| `db.Query()` | Executes queries returning multiple rows |
| `rows.Next()` | Moves through returned records |
| `rows.Scan()` | Reads database values into Go variables |
| `rows.Err()` | Checks errors encountered during iteration |
| `defer rows.Close()` | Closes query result resources |
| `defer db.Close()` | Closes the database handle |
| `os.Getenv()` | Reads environment variables |
| `url.UserPassword()` | Safely constructs URL credentials |

## Installation and Setup

### 1. Initialize the project

```bash
go mod init employee-performance
```

### 2. Install dependencies

```bash
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/stdlib
```

### 3. Configure the database password

Set the PostgreSQL password without displaying it in the terminal:

```bash
read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD
```

The password must belong to the PostgreSQL `app_user` role.

### 4. Run the application

```bash
go run .
```

## Sample Output

```text
Successfully connected to PostgreSQL!

===== EMPLOYEES IN QUALIFYING DEPARTMENTS =====
Name: Sarah James | Department: Cybersecurity
Name: John Doe | Department: IT
Name: David Smith | Department: Unassigned

===== EMPLOYEES OLDER THAN AVERAGE AGE =====
Name: John Doe | Age: 30
Name: Sarah James | Age: 28
```

The output reflects the employee records in the database when the application was tested.

## Testing and Validation

The following commands were executed successfully:

```bash
gofmt -w .
go vet ./...
go test ./...
go build -o employee-performance .
```

The application was also executed successfully using the compiled binary.

**Note:** The project currently has no automated test files. The SQL queries and compiled application were manually verified against PostgreSQL.

## Learning Objectives Achieved

By completing this project, the following skills were practised:

1. Understanding SQL subqueries.
2. Writing single-row subqueries.
3. Writing multiple-row subqueries.
4. Using aggregate functions inside subqueries.
5. Using `IN` with multiple-row subqueries.
6. Combining subqueries with `WHERE`.
7. Passing parameters to SQL queries from Go.
8. Executing PostgreSQL queries using Go.
9. Processing multiple database records.
10. Handling database errors and resources.

## Author

Ali Samuel

**SIWES Programme — Go Engineering**

**Week 7, Day 49**
