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
	ID         string
	Name       string
	Department string
	Age        int
}

func main() {
	password := os.Getenv("DB_PASSWORD")

	if password == "" {
		log.Fatal("DB_PASSWORD environment variable is not set")
	}

	connStr := "postgres://" +
		url.UserPassword("app_user", password).String() +
		"@localhost:5432/employee_management?sslmode=disable"

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal("Failed to open database:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL:", err)
	}

	fmt.Println("Successfully connected to PostgreSQL!")

	// INSERT EMPLOYEE
	result, err := db.Exec(
		`INSERT INTO employees (id, name, department, age)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (id) DO NOTHING`,
		"EMP002",
		"John Doe",
		"Cybersecurity",
		30,
	)

	if err != nil {
		log.Fatal("Failed to insert employee:", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		log.Fatal("Failed to check inserted rows:", err)
	}

	if rowsAffected == 0 {
		fmt.Println("\nEmployee already exists. No insertion performed.")
	} else {
		fmt.Printf("\nEmployee inserted successfully! Rows affected: %d\n", rowsAffected)
	}

	// UPDATE EMPLOYEE
	result, err = db.Exec(
		"UPDATE employees SET department = $1 WHERE id = $2",
		"Software Engineering",
		"EMP002",
	)

	if err != nil {
		log.Fatal("Failed to update employee:", err)
	}

	rowsAffected, err = result.RowsAffected()
	if err != nil {
		log.Fatal("Failed to check updated rows:", err)
	}

	if rowsAffected == 0 {
		fmt.Println("\nNo employee found to update.")
	} else {
		fmt.Printf("\nEmployee updated successfully! Rows affected: %d\n", rowsAffected)
	}

	// DELETE EMPLOYEE
	result, err = db.Exec(
		"DELETE FROM employees WHERE id = $1",
		"EMP002",
	)

	if err != nil {
		log.Fatal("Failed to delete employee:", err)
	}

	rowsAffected, err = result.RowsAffected()
	if err != nil {
		log.Fatal("Failed to check deleted rows:", err)
	}

	if rowsAffected == 0 {
		fmt.Println("\nNo employee found to delete.")
	} else {
		fmt.Printf("\nEmployee deleted successfully! Rows affected: %d\n", rowsAffected)
	}

	// SELECT EMPLOYEES
	rows, err := db.Query(
		"SELECT id, name, department, age FROM employees",
	)
	if err != nil {
		log.Fatal("Failed to query employees:", err)
	}
	defer rows.Close()

	fmt.Println("\n===== EMPLOYEE RECORDS =====")

	for rows.Next() {
		var emp Employee

		err := rows.Scan(
			&emp.ID,
			&emp.Name,
			&emp.Department,
			&emp.Age,
		)
		if err != nil {
			log.Fatal("Failed to scan employee:", err)
		}

		fmt.Printf("%s | %s | %s | %d\n",
			emp.ID,
			emp.Name,
			emp.Department,
			emp.Age,
		)
	}

	if err := rows.Err(); err != nil {
		log.Fatal("Error while reading employees:", err)
	}
}
