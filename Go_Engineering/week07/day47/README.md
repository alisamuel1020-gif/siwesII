# Day 47: SQL JOINs in Go

## Project: Employee Department Records System

### Overview

This project demonstrates how to retrieve related employee and department records from a PostgreSQL database using SQL JOINs in Go.

The application connects to PostgreSQL, executes a LEFT JOIN query, scans the results, and displays employee information alongside department names.

### Technologies Used

- Go
- PostgreSQL
- `database/sql`
- PostgreSQL driver: `github.com/jackc/pgx/v5/stdlib`
- SQL LEFT JOIN

### Features

- Connects to a PostgreSQL database.
- Retrieves employee records from the employees table.
- Uses LEFT JOIN to retrieve corresponding department names.
- Handles NULL department values using `sql.NullString`.
- Displays "Unassigned" when an employee has no department.
- Handles database connection, query, scanning, and iteration errors.

### SQL Query

```sql
SELECT
    employees.id,
    employees.name,
    departments.department_name
FROM employees
LEFT JOIN departments
ON employees.department_id = departments.department_id;
```

### Important Go Concepts

- `sql.NullString`: Handles nullable string values returned by PostgreSQL.
- `.Valid`: Checks whether a nullable database value is not NULL.
- `rows.Next()`: Moves through query results one row at a time.
- `rows.Scan()`: Copies database values into Go variables.
- `rows.Err()`: Checks for errors encountered during iteration.
- `defer rows.Close()`: Ensures query resources are released.

### Database Configuration

The application uses the following database:

- Database: `employee_management`
- PostgreSQL role: `app_user`
- Host: `localhost`
- Port: `5432`

The database password is supplied through the `DB_PASSWORD` environment variable.

### Running the Application

Set the database password securely:

```bash
read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD
```

Run:

```bash
go run .
```

### Sample Output

```text
Successfully connected to PostgreSQL!

===== EMPLOYEE DEPARTMENT RECORDS =====
EMP001 | Ali Samuel | Engineering
EMP002 | John Doe | IT
EMP003 | Sarah James | Cybersecurity
EMP004 | David Smith | Unassigned
```

### Learning Outcome

Successfully implemented SQL LEFT JOIN operations in Go, retrieved related records from multiple PostgreSQL tables, and handled nullable database values safely.
