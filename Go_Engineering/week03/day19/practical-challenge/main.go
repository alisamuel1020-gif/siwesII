package main

import "fmt"

type Employee struct {
	ID            string
	Name          string
	Age           int
	Department    string
	MonthlySalary int
}

func registrationCleanup() {
	fmt.Println("Registration process ended.")
}

func handlePanic() {
	if r := recover(); r != nil {
		fmt.Println("Registration error:", r)
	}
}

func registerEmployee(emp Employee) {
	defer handlePanic()

	if emp.Age < 18 {
		panic("employee must be at least 18 years old")
	}

	fmt.Println("====== EMPLOYEE REGISTRATION SYSTEM ======")
	fmt.Println("Employee ID:", emp.ID)
	fmt.Println("Name:", emp.Name)
	fmt.Println("Age:", emp.Age)
	fmt.Println("Department:", emp.Department)
	fmt.Println("Monthly Salary:", emp.MonthlySalary)
}

func main() {

	defer registrationCleanup()

	emp := Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		Age:           25,
		Department:    "Engineering",
		MonthlySalary: 250000,
	}

	registerEmployee(emp)

	fmt.Println("Main function continues...")
}
