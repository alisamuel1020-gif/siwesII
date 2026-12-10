package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/url"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	password := os.Getenv("DB_PASSWORD")

	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is not set")
	}

	connectionString := fmt.Sprintf(
		"postgres://%s@localhost:5432/employee_management?sslmode=disable",
		url.UserPassword("app_user", password).String(),
	)

	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		log.Fatal("Database connection error:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Database ping failed:", err)
	}

	fmt.Println("Successfully connected to PostgreSQL!")

	fmt.Println("\n===== EMPLOYEES IN QUALIFYING DEPARTMENTS =====")
	getEmployeesInQualifyingDepartments(db)

	fmt.Println("\n===== EMPLOYEES OLDER THAN AVERAGE AGE =====")
	getEmployeesAboveAverageAge(db)
}

func getEmployeesAboveAverageAge(db *sql.DB) {
	query := `
		SELECT name, age
		FROM employees
		WHERE age > (
			SELECT AVG(age)
			FROM employees
		)
		ORDER BY age DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Fatal("Query execution failed:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var age int

		err := rows.Scan(&name, &age)
		if err != nil {
			log.Fatal("Failed to scan employee:", err)
		}

		fmt.Printf("Name: %s | Age: %d\n", name, age)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error reading employees:", err)
	}
}

func getEmployeesInQualifyingDepartments(db *sql.DB) {
	query := `
		SELECT name, department
		FROM employees
		WHERE department IN (
			SELECT department
			FROM employees
			WHERE age > $1
		)
		ORDER BY department, name
	`

	rows, err := db.Query(query, 25)
	if err != nil {
		log.Fatal("Query execution failed:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		var department string

		err := rows.Scan(&name, &department)
		if err != nil {
			log.Fatal("Failed to scan employee:", err)
		}

		fmt.Printf("Name: %s | Department: %s\n", name, department)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error reading employees:", err)
	}
}
