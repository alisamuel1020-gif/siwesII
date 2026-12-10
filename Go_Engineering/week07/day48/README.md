# Employee Department Statistics System

A Go application that connects to PostgreSQL and generates employee statistics using SQL aggregate functions.

## Project Overview

This project demonstrates how to execute SQL aggregation queries from Go using the `database/sql` package and the PostgreSQL pgx driver.

The application retrieves employee statistics and generates department-level reports.

## Features

- PostgreSQL database connectivity.
- Total employee count using `COUNT()`.
- Combined employee age using `SUM()`.
- Average employee age using `AVG()`.
- Youngest employee age using `MIN()`.
- Oldest employee age using `MAX()`.
- Employee counts grouped by department using `GROUP BY`.
- Department filtering using `HAVING`.
- Alphabetical department sorting using `ORDER BY`.
- Database result iteration and error handling.

## Technology Stack

- Go 1.26.8
- PostgreSQL 18
- `database/sql`
- PostgreSQL pgx driver (`github.com/jackc/pgx/v5`)

## Project Structure

```text
day48/
├── go.mod
├── go.sum
├── main.go
└── README.md

Database Requirements

The application connects to the following PostgreSQL database:

Setting

Value

Database

employee_management

Username

app_user

Host

localhost

Port

5432

SSL Mode

disable

The application expects an existing employees table with these columns:

Column

Data Type

id

VARCHAR(20)

name

VARCHAR(100)

department

VARCHAR(100)

age

INTEGER

department_id

INTEGER

The application uses the department and age columns for its aggregation queries.

Note: The database and employee records are established separately. This application does not create or modify employee records.

Environment Configuration

The database password is supplied through an environment variable named DB_PASSWORD.

Set it securely in your terminal:

read -s -p "Enter PostgreSQL password: " DB_PASSWORD
echo
export DB_PASSWORD

The application checks this variable before attempting a database connection.

Never hardcode database passwords or commit them to Git.

Installation

Navigate to the project directory:

cd ~/Desktop/SIWES/Go_Engineering/week07/day48

Download the Go dependencies:

go mod tidy

Running the Application

Run:

go run .

The application connects to PostgreSQL and displays employee and department statistics.

SQL Concepts Demonstrated

1. COUNT()

Counts the total number of employee records.

SELECT COUNT(*) FROM employees;

2. SUM()

Calculates the combined age of all employees.

SELECT SUM(age) FROM employees;

3. AVG()

Calculates the average employee age.

SELECT AVG(age) FROM employees;

4. MIN()

Finds the youngest employee's age.

SELECT MIN(age) FROM employees;

5. MAX()

Finds the oldest employee's age.

SELECT MAX(age) FROM employees;

6. GROUP BY

Groups employee records by department and counts employees in each group.

SELECT department, COUNT(*)
FROM employees
GROUP BY department
ORDER BY department;

7. HAVING

Filters grouped results to show only departments with more than one employee.

SELECT department, COUNT(*)
FROM employees
GROUP BY department
HAVING COUNT(*) > 1
ORDER BY department;

8. ORDER BY

Sorts department names alphabetically in the department statistics.

Go Database Methods Demonstrated

Method

Purpose

sql.Open()

Initializes a database connection handle.

db.Ping()

Verifies database connectivity.

db.QueryRow()

Executes queries expected to return one row.

db.Query()

Executes queries that return multiple rows.

rows.Next()

Advances to the next result row.

rows.Scan()

Copies column values into Go variables.

rows.Err()

Checks for errors encountered while iterating.

rows.Close()

Closes a query result set.

Sample Output

The following output was obtained during testing:

Successfully connected to PostgreSQL!

===== EMPLOYEE STATISTICS =====
Total Employees: 4
Total Combined Age: 110
Average Employee Age: 27.50
Youngest Employee Age: 25
Oldest Employee Age: 30

===== DEPARTMENT STATISTICS =====
Cybersecurity: 1 employees
Engineering: 1 employees
IT: 1 employees
Unassigned: 1 employees

===== DEPARTMENTS WITH MORE THAN ONE EMPLOYEE =====
No departments found.

Results depend on the records currently stored in the database.

Testing and Validation

Run the following commands:

gofmt -w .
go vet ./...
go test ./...
go build -o employee-statistics .

Remove the generated executable after testing:

rm -f employee-statistics

Learning Outcomes

By completing this project, the learner demonstrates the ability to:

Connect Go applications to PostgreSQL.

Execute SQL aggregation functions from Go.

Retrieve and scan single-row query results.

Process multiple database result rows.

Group records using GROUP BY.

Filter grouped records using HAVING.

Sort query results using ORDER BY.

Handle database errors and manage query result sets.

Author

Ali Samuel

Project

Go SIWES Training — Week 7, Day 48

Topic: SQL Aggregations in Go
