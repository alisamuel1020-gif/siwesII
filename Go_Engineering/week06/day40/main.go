package main

import (
	"encoding/json"
	"fmt"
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
		Department: "IT",
		Age:        28,
	},
}

func getEmployees(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(employees)

	case http.MethodPost:
		createEmployee(w, r)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getEmployeeByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/employees/")

	switch r.Method {
	case http.MethodGet:
		for _, employee := range employees {
			if employee.ID == id {
				w.Header().Set("Content-Type", "application/json")
				json.NewEncoder(w).Encode(employee)
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	case http.MethodPut:
		updateEmployee(w, r, id)

	case http.MethodDelete:
		deleteEmployee(w, r, id)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func createEmployee(w http.ResponseWriter, r *http.Request) {
	var newEmployee Employee

	err := json.NewDecoder(r.Body).Decode(&newEmployee)
	if err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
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
}

func updateEmployee(w http.ResponseWriter, r *http.Request, id string) {
	var updatedEmployee Employee

	err := json.NewDecoder(r.Body).Decode(&updatedEmployee)
	if err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	for i, employee := range employees {
		if employee.ID == id {
			updatedEmployee.ID = id
			employees[i] = updatedEmployee

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedEmployee)
			return
		}
	}

	http.Error(w, "Employee not found", http.StatusNotFound)
}

func deleteEmployee(w http.ResponseWriter, r *http.Request, id string) {
	for i, employee := range employees {
		if employee.ID == id {
			employees = append(employees[:i], employees[i+1:]...)

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Employee not found", http.StatusNotFound)
}

func main() {

	http.HandleFunc("/employees", getEmployees)

	http.HandleFunc("/employees/", getEmployeeByID)

	fmt.Println("Employee REST API running at http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
