package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Employee struct {
	ID             string
	Name           string
	DepartmentName sql.NullString
}

func main() {

	// GET DATABASE PASSWORD
	password := os.Getenv("DB_PASSWORD")

	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is not set")
	}

	// BUILD DATABASE CONNECTION STRING
	connStr := "postgres://" +
		url.UserPassword("app_user", password).String() +
		"@localhost:5432/employee_management?sslmode=disable"

	// CONNECT TO DATABASE
	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer db.Close()

	// VERIFY DATABASE CONNECTION
	if err := db.Ping(); err != nil {
		log.Fatal("Database ping failed:", err)
	}

	fmt.Println("Successfully connected to PostgreSQL!")

	// RETRIEVE EMPLOYEES USING LEFT JOIN
	rows, err := db.Query(`
		SELECT
			employees.id,
			employees.name,
			departments.department_name
		FROM employees
		LEFT JOIN departments
		ON employees.department_id = departments.department_id
	`)
	if err != nil {
		log.Fatal("Failed to retrieve employees:", err)
	}
	defer rows.Close()

	fmt.Println("\n===== EMPLOYEE DEPARTMENT RECORDS =====")

	// READ QUERY RESULTS
	for rows.Next() {

		var employee Employee

		err := rows.Scan(
			&employee.ID,
			&employee.Name,
			&employee.DepartmentName,
		)
		if err != nil {
			log.Fatal("Failed to scan employee:", err)
		}

		department := "Unassigned"

		if employee.DepartmentName.Valid {
			department = employee.DepartmentName.String
		}

		fmt.Printf(
			"%s | %s | %s\n",
			employee.ID,
			employee.Name,
			department,
		)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error reading employee records:", err)
	}
}
