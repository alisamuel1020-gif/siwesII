package main

import (
	"fmt"

	"employee-management-system/models"
	"employee-management-system/services"
	"employee-management-system/storage"
)

func main() {
	// Initialize storage
	employeeStorage := storage.NewEmployeeStorage()

	// Initialize employee service
	employeeService := services.NewEmployeeService(employeeStorage)

	fmt.Println("================================")
	fmt.Println("   EMPLOYEE MANAGEMENT SYSTEM")
	fmt.Println("================================")

	// Register employees
	emp1 := models.Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 500000,
	}

	emp2 := models.Employee{
		ID:            "EMP002",
		Name:          "John Doe",
		Age:           30,
		Department:    "Human Resources",
		MonthlySalary: 350000,
	}

	err := employeeService.RegisterEmployee(emp1)
	if err != nil {
		fmt.Println("Registration failed:", err)
	} else {
		fmt.Println("Employee registered:", emp1.Name)
	}

	err = employeeService.RegisterEmployee(emp2)
	if err != nil {
		fmt.Println("Registration failed:", err)
	} else {
		fmt.Println("Employee registered:", emp2.Name)
	}

	// Test duplicate employee ID
	fmt.Println("\n--- DUPLICATE ID VALIDATION ---")

	duplicateEmployee := models.Employee{
		ID:            "EMP001",
		Name:          "Another Employee",
		Age:           28,
		Department:    "Finance",
		MonthlySalary: 400000,
	}

	err = employeeService.RegisterEmployee(duplicateEmployee)

	if err != nil {
		fmt.Println("Validation successful:", err)
	} else {
		fmt.Println("Unexpected: Duplicate employee was registered.")
	}

	// Display all employees
	fmt.Println("\n--- EMPLOYEE RECORDS ---")

	employees := employeeService.GetAllEmployees()

	for _, emp := range employees {
		fmt.Printf(
			"ID: %s | Name: %s | Age: %d | Department: %s | Monthly Salary: %.2f\n",
			emp.ID,
			emp.Name,
			emp.Age,
			emp.Department,
			emp.MonthlySalary,
		)
	}

	// Calculate annual salary
	fmt.Println("\n--- ANNUAL SALARY ---")

	for _, emp := range employees {
		annualSalary := emp.MonthlySalary * 12
		fmt.Printf("%s: %.2f\n", emp.Name, annualSalary)
	}

	// Update employee
	fmt.Println("\n--- UPDATE EMPLOYEE ---")

	emp1.Name = "Ali Samuel Updated"
	emp1.MonthlySalary = 600000

	err = employeeService.UpdateEmployee(emp1)

	if err != nil {
		fmt.Println("Update failed:", err)
	} else {
		fmt.Println("Employee updated successfully.")
	}

	// Verify update
	updatedEmployee, err := employeeService.GetEmployee("EMP001")

	if err == nil {
		fmt.Println("Updated Name:", updatedEmployee.Name)
		fmt.Printf("Updated Monthly Salary: %.2f\n", updatedEmployee.MonthlySalary)
	}

	// Delete employee
	fmt.Println("\n--- DELETE EMPLOYEE ---")

	err = employeeService.DeleteEmployee("EMP002")

	if err != nil {
		fmt.Println("Delete failed:", err)
	} else {
		fmt.Println("Employee EMP002 deleted successfully.")
	}

	// Verify deletion
	remainingEmployees := employeeService.GetAllEmployees()

	fmt.Println("Remaining Employees:", len(remainingEmployees))

	fmt.Println("\nApplication completed successfully.")
}
