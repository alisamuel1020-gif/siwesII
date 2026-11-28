package main

import (
	"fmt"

	"employee-management/employee"
	"employee-management/salary"
)

func main() {
	emp := employee.Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 250000,
	}

	annualSalary := salary.CalculateAnnualSalary(emp.MonthlySalary)

	fmt.Println("====== EMPLOYEE MANAGEMENT SYSTEM ======")
	fmt.Println("Employee ID:", emp.ID)
	fmt.Println("Name:", emp.Name)
	fmt.Println("Age:", emp.Age)
	fmt.Println("Department:", emp.Department)
	fmt.Println("Monthly Salary:", emp.MonthlySalary)
	fmt.Println("Annual Salary:", annualSalary)
}
