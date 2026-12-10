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

	// COUNT EMPLOYEES
	var totalEmployees int

	err = db.QueryRow(
		"SELECT COUNT(*) FROM employees",
	).Scan(&totalEmployees)

	if err != nil {
		log.Fatal("Failed to count employees:", err)
	}

	// CALCULATE TOTAL AGE
	var totalAge int

	err = db.QueryRow(
		"SELECT SUM(age) FROM employees",
	).Scan(&totalAge)

	if err != nil {
		log.Fatal("Failed to calculate total age:", err)
	}

	// CALCULATE AVERAGE AGE
	var averageAge float64

	err = db.QueryRow(
		"SELECT AVG(age)::float8 FROM employees",
	).Scan(&averageAge)

	if err != nil {
		log.Fatal("Failed to calculate average age:", err)
	}

	fmt.Println("\n===== EMPLOYEE STATISTICS =====")
	fmt.Println("Total Employees:", totalEmployees)
	fmt.Println("Total Combined Age:", totalAge)
	fmt.Printf("Average Employee Age: %.2f\n", averageAge)

	// FIND YOUNGEST EMPLOYEE
	var youngestAge int

	err = db.QueryRow(
		"SELECT MIN(age) FROM employees",
	).Scan(&youngestAge)

	if err != nil {
		log.Fatal("Failed to find youngest employee:", err)
	}

	// FIND OLDEST EMPLOYEE
	var oldestAge int

	err = db.QueryRow(
		"SELECT MAX(age) FROM employees",
	).Scan(&oldestAge)

	if err != nil {
		log.Fatal("Failed to find oldest employee:", err)
	}

	fmt.Println("Youngest Employee Age:", youngestAge)
	fmt.Println("Oldest Employee Age:", oldestAge)

	// COUNT EMPLOYEES BY DEPARTMENT
	rows, err := db.Query(`
    SELECT department, COUNT(*)
    FROM employees
    GROUP BY department
    ORDER BY department
`)
	if err != nil {
		log.Fatal("Failed to count employees by department:", err)
	}
	defer rows.Close()

	fmt.Println("\n===== DEPARTMENT STATISTICS =====")

	for rows.Next() {
		var department string
		var employeeCount int

		if err := rows.Scan(&department, &employeeCount); err != nil {
			log.Fatal("Failed to scan department statistics:", err)
		}

		fmt.Printf("%s: %d employees\n", department, employeeCount)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error reading department statistics:", err)
	}

	if err := rows.Close(); err != nil {
		log.Fatal("Failed to close department statistics rows:", err)
	}

	// FILTER DEPARTMENTS USING HAVING
	filteredRows, err := db.Query(`
    SELECT department, COUNT(*)
    FROM employees
    GROUP BY department
    HAVING COUNT(*) > 1
    ORDER BY department
`)
	if err != nil {
		log.Fatal("Failed to filter departments:", err)
	}
	defer filteredRows.Close()

	fmt.Println("\n===== DEPARTMENTS WITH MORE THAN ONE EMPLOYEE =====")

	found := false

	for filteredRows.Next() {
		var department string
		var employeeCount int

		if err := filteredRows.Scan(&department, &employeeCount); err != nil {
			log.Fatal("Failed to scan filtered departments:", err)
		}

		fmt.Printf("%s: %d employees\n", department, employeeCount)
		found = true
	}

	if err := filteredRows.Err(); err != nil {
		log.Fatal("Error reading filtered departments:", err)
	}

	if !found {
		fmt.Println("No departments found.")
	}
}
