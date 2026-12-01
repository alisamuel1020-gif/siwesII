package main

import (
	"fmt"
	"sync"
)

type Employee struct {
	ID            string
	Name          string
	Department    string
	MonthlySalary float64
}

func calculateAnnualSalary(employee Employee, wg *sync.WaitGroup) {
	defer wg.Done()

	annualSalary := employee.MonthlySalary * 12

	fmt.Printf("Employee: %s | Annual Salary: %.2f\n", employee.Name, annualSalary)
}

func main() {
	employees := []Employee{
		{
			ID:            "EMP001",
			Name:          "Ali Samuel",
			Department:    "Engineering",
			MonthlySalary: 500000,
		},
		{
			ID:            "EMP002",
			Name:          "John Doe",
			Department:    "Finance",
			MonthlySalary: 350000,
		},
		{
			ID:            "EMP003",
			Name:          "Samuel John",
			Department:    "IT",
			MonthlySalary: 400000,
		},
	}

	fmt.Println("===== EMPLOYEE SALARY PROCESSING SYSTEM =====")

	var wg sync.WaitGroup

	for _, employee := range employees {
		wg.Add(1)
		go calculateAnnualSalary(employee, &wg)
	}

	wg.Wait()

	fmt.Println("All employee salaries processed successfully!")
}
