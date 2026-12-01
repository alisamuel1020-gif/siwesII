package main

import (
	"fmt"
	"time"
)

type Employee struct {
	ID            string
	Name          string
	MonthlySalary int
	Department    string
}

func calculateSalary(employee Employee, results chan<- string) {
	annualSalary := employee.MonthlySalary * 12

	results <- fmt.Sprintf(
		"Annual salary for %s: %d",
		employee.Name,
		annualSalary,
	)
}

func retrieveEmployee(employee Employee, results chan<- string) {
	time.Sleep(1 * time.Second)

	results <- fmt.Sprintf(
		"Employee: %s | ID: %s | Department: %s",
		employee.Name,
		employee.ID,
		employee.Department,
	)
}

func main() {
	employee := Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		MonthlySalary: 500000,
		Department:    "Engineering",
	}

	salaryResults := make(chan string)
	employeeResults := make(chan string)

	go calculateSalary(employee, salaryResults)
	go retrieveEmployee(employee, employeeResults)

	fmt.Println("===== EMPLOYEE TASK PROCESSING SYSTEM =====")

	for i := 0; i < 2; i++ {
		select {
		case salary := <-salaryResults:
			fmt.Println(salary)

		case record := <-employeeResults:
			fmt.Println(record)

		case <-time.After(3 * time.Second):
			fmt.Println("Task timeout!")
			return
		}
	}

	fmt.Println("All employee tasks completed!")
}
