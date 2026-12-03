package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type Employee struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
	Age        int    `json:"age"`
}

var employees = []Employee{
	{
		ID:         "EMP001",
		Name:       "Ali Samuel",
		Department: "Engineering",
		Age:        25,
	},
	{
		ID:         "EMP002",
		Name:       "John Doe",
		Department: "Cybersecurity",
		Age:        30,
	},
}

func getEmployeesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")

		if r.URL.Path == "/employees" {
			json.NewEncoder(w).Encode(employees)
			return
		}

		id := strings.TrimPrefix(r.URL.Path, "/employees/")

		if id == "" {
			http.Error(w, "Employee ID is required", http.StatusBadRequest)
			return
		}

		for _, employee := range employees {
			if employee.ID == id {
				json.NewEncoder(w).Encode(employee)
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	case http.MethodPost:
		var newEmployee Employee

		err := json.NewDecoder(r.Body).Decode(&newEmployee)
		if err != nil {
			http.Error(w, "Invalid JSON data", http.StatusBadRequest)
			return
		}

		if newEmployee.ID == "" || newEmployee.Name == "" ||
			newEmployee.Department == "" || newEmployee.Age <= 0 {
			http.Error(w, "Invalid employee details", http.StatusBadRequest)
			return
		}

		for _, employee := range employees {
			if employee.ID == newEmployee.ID {
				http.Error(w, "Employee already exists", http.StatusConflict)
				return
			}
		}

		employees = append(employees, newEmployee)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)

		json.NewEncoder(w).Encode(newEmployee)

	case http.MethodPut:
		id := strings.TrimPrefix(r.URL.Path, "/employees/")

		if id == "" || id == r.URL.Path {
			http.Error(w, "Employee ID is required", http.StatusBadRequest)
			return
		}

		var updatedEmployee Employee

		err := json.NewDecoder(r.Body).Decode(&updatedEmployee)
		if err != nil {
			http.Error(w, "Invalid JSON data", http.StatusBadRequest)
			return
		}

		if updatedEmployee.Name == "" ||
			updatedEmployee.Department == "" ||
			updatedEmployee.Age <= 0 {
			http.Error(w, "Invalid employee details", http.StatusBadRequest)
			return
		}

		for i, employee := range employees {
			if employee.ID == id {
				employees[i].Name = updatedEmployee.Name
				employees[i].Department = updatedEmployee.Department
				employees[i].Age = updatedEmployee.Age

				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(employees[i])
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	case http.MethodDelete:
		id := strings.TrimPrefix(r.URL.Path, "/employees/")

		if id == "" || id == r.URL.Path {
			http.Error(w, "Employee ID is required", http.StatusBadRequest)
			return
		}

		for i, employee := range employees {
			if employee.ID == id {
				employees = append(employees[:i], employees[i+1:]...)

				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("Method: %s | Path: %s", r.Method, r.URL.Path)

		next.ServeHTTP(w, r)
	})
}

func securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")

		next.ServeHTTP(w, r)
	})
}

func main() {
	handler := securityMiddleware(
		loggingMiddleware(http.HandlerFunc(getEmployeesHandler)),
	)
	http.Handle("/employees", handler)
	http.Handle("/employees/", handler)

	fmt.Println("Employee Management API running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
