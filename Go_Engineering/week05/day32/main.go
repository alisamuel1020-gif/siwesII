package main

import "fmt"

type Employee struct {
	ID            string
	Name          string
	MonthlySalary int
}

func calculateSalary(employees []Employee, results chan<- int) {
	for _, employee := range employees {
		annualSalary := employee.MonthlySalary * 12

		fmt.Printf("Calculating salary for %s...\n", employee.Name)

		results <- annualSalary
	}

	close(results)
}

func displaySalaries(results <-chan int) {
	for salary := range results {
		fmt.Printf("Annual Salary: %d\n", salary)
	}
}

func main() {
	employees := []Employee{
		{
			ID:            "EMP001",
			Name:          "Ali Samuel",
			MonthlySalary: 500000,
		},
		{
			ID:            "EMP002",
			Name:          "John Doe",
			MonthlySalary: 350000,
		},
		{
			ID:            "EMP003",
			Name:          "Samuel John",
			MonthlySalary: 400000,
		},
	}

	results := make(chan int)

	fmt.Println("===== EMPLOYEE SALARY COMMUNICATION SYSTEM =====")

	go calculateSalary(employees, results)

	displaySalaries(results)

	fmt.Println("All employee salaries processed successfully!")
}
