package services

import (
	"testing"

	"employee-management-system/models"
	"employee-management-system/storage"
)

func TestRegisterEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	err := employeeService.RegisterEmployee(emp)

	if err != nil {
		t.Fatalf("Expected successful registration, got error: %v", err)
	}

	if len(employeeStorage.Employees) != 1 {
		t.Errorf("Expected 1 employee, got %d", len(employeeStorage.Employees))
	}
}

func TestRegisterDuplicateEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	// First registration should succeed.
	err := employeeService.RegisterEmployee(emp)

	if err != nil {
		t.Fatalf("First registration failed: %v", err)
	}

	// Second registration with the same ID should fail.
	err = employeeService.RegisterEmployee(emp)

	if err == nil {
		t.Error("Expected duplicate employee ID error, got nil")
	}
}

func TestRegisterEmployeeInvalidAge(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP003",
		Name:          "Invalid Age",
		Age:           17,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	err := employeeService.RegisterEmployee(emp)

	if err == nil {
		t.Error("Expected invalid age error, got nil")
	}
}

func TestRegisterEmployeeInvalidSalary(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP004",
		Name:          "Invalid Salary",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 0,
	}

	err := employeeService.RegisterEmployee(emp)

	if err == nil {
		t.Error("Expected invalid salary error, got nil")
	}
}

func TestGetEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP005",
		Name:          "Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	err := employeeService.RegisterEmployee(emp)
	if err != nil {
		t.Fatalf("Registration failed: %v", err)
	}

	retrievedEmployee, err := employeeService.GetEmployee("EMP005")

	if err != nil {
		t.Fatalf("Expected employee to be found, got error: %v", err)
	}

	if retrievedEmployee.Name != emp.Name {
		t.Errorf("Expected name %s, got %s", emp.Name, retrievedEmployee.Name)
	}
}

func TestGetNonExistentEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	_, err := employeeService.GetEmployee("EMP999")

	if err == nil {
		t.Error("Expected employee not found error, got nil")
	}
}

func TestUpdateEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP006",
		Name:          "Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	err := employeeService.RegisterEmployee(emp)
	if err != nil {
		t.Fatalf("Registration failed: %v", err)
	}

	emp.Name = "Samuel Updated"
	emp.MonthlySalary = 600000

	err = employeeService.UpdateEmployee(emp)
	if err != nil {
		t.Fatalf("Update failed: %v", err)
	}

	updatedEmployee, err := employeeService.GetEmployee("EMP006")
	if err != nil {
		t.Fatalf("Could not retrieve updated employee: %v", err)
	}

	if updatedEmployee.Name != "Samuel Updated" {
		t.Errorf("Expected updated name, got %s", updatedEmployee.Name)
	}

	if updatedEmployee.MonthlySalary != 600000 {
		t.Errorf("Expected salary 600000, got %.2f", updatedEmployee.MonthlySalary)
	}
}

func TestDeleteEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP007",
		Name:          "Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	err := employeeService.RegisterEmployee(emp)
	if err != nil {
		t.Fatalf("Registration failed: %v", err)
	}

	err = employeeService.DeleteEmployee("EMP007")
	if err != nil {
		t.Fatalf("Deletion failed: %v", err)
	}

	_, err = employeeService.GetEmployee("EMP007")

	if err == nil {
		t.Error("Expected employee to be deleted, but employee was found")
	}
}

func TestUpdateNonExistentEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	emp := models.Employee{
		ID:            "EMP999",
		Name:          "Unknown Employee",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	err := employeeService.UpdateEmployee(emp)

	if err == nil {
		t.Error("Expected employee not found error, got nil")
	}
}

func TestDeleteNonExistentEmployee(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	err := employeeService.DeleteEmployee("EMP999")

	if err == nil {
		t.Error("Expected employee not found error, got nil")
	}
}

func TestGetAllEmployees(t *testing.T) {
	employeeStorage := storage.NewEmployeeStorage()
	employeeService := NewEmployeeService(employeeStorage)

	employees := []models.Employee{
		{
			ID:            "EMP001",
			Name:          "Samuel",
			Age:           25,
			Department:    "Engineering",
			MonthlySalary: 500000,
		},
		{
			ID:            "EMP002",
			Name:          "John",
			Age:           30,
			Department:    "HR",
			MonthlySalary: 350000,
		},
	}

	for _, emp := range employees {
		err := employeeService.RegisterEmployee(emp)
		if err != nil {
			t.Fatalf("Registration failed: %v", err)
		}
	}

	result := employeeService.GetAllEmployees()

	if len(result) != 2 {
		t.Errorf("Expected 2 employees, got %d", len(result))
	}
}
