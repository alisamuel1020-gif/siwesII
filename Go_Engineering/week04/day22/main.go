package main

import (
	"errors"
	"fmt"
)

type Employee struct {
	ID            string
	Name          string
	Age           int
	Department    string
	MonthlySalary int
}

func validateAge(age int) error {
	if age < 18 {
		return errors.New("employee must be at least 18 years old")
	}

	return nil
}

func calculateAnnualSalary(monthlySalary int) int {
	annualSalary := monthlySalary * 12
	return annualSalary
}

func displayEmployeeDetails(emp Employee) {

	annualSalary := calculateAnnualSalary(emp.MonthlySalary)

	fmt.Println("--- Employee Details ---")
	fmt.Printf("Employee ID:    %s\n", emp.ID)
	fmt.Printf("Employee Name:  %s\n", emp.Name)
	fmt.Printf("Employee Age:   %d\n", emp.Age)
	fmt.Printf("Department:     %s\n", emp.Department)
	fmt.Printf("Monthly Salary: $%d\n", emp.MonthlySalary)
	fmt.Printf("Annual Salary:  $%d\n", annualSalary)
}

func validateSalary(salary int) error {
	if salary <= 0 {
		return errors.New("monthly salary must be greater than zero")
	}

	return nil
}

func main() {
	employee := Employee{
		ID:            "EMP001",
		Name:          "Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 250000,
	}

	err := validateAge(employee.Age)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	err = validateSalary(employee.MonthlySalary)

	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	displayEmployeeDetails(employee)
}
