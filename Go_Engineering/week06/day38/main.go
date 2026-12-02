package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Employee struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Department string `json:"department"`
}

var employees = []Employee{
	{
		ID:         "EMP001",
		Name:       "Ali Samuel",
		Department: "Engineering",
	},
	{
		ID:         "EMP002",
		Name:       "John Doe",
		Department: "IT",
	},
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Employee Management System!")
}

func employeesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	err := json.NewEncoder(w).Encode(employees)
	if err != nil {
		http.Error(w, "Failed to encode employee data", http.StatusInternalServerError)
		return
	}
}

func addEmployeeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var employee Employee

	err := json.NewDecoder(r.Body).Decode(&employee)
	if err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	for _, existingEmployee := range employees {
		if existingEmployee.ID == employee.ID {
			http.Error(w, "Employee ID already exists", http.StatusConflict)
			return
		}
	}

	employees = append(employees, employee)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Employee registered successfully!",
		"id":      employee.ID,
		"name":    employee.Name,
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is healthy!")
}

func main() {
	fmt.Println("Starting Employee Management HTTP Server...")

	http.HandleFunc("/", homeHandler)

	http.HandleFunc("/health", healthHandler)

	http.HandleFunc("/employees", employeesHandler)

	http.HandleFunc("/add-employee", addEmployeeHandler)

	fmt.Println("Server running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
