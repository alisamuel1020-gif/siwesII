package main

import (
	"fmt"
	"sync"
)

type Employee struct {
	ID            string
	Name          string
	MonthlySalary int
}

var mutex sync.Mutex

func main() {
	employee := Employee{
		ID:            "EMP001",
		Name:          "Ali Samuel",
		MonthlySalary: 250000,
	}
	var wg sync.WaitGroup

	fmt.Println("Initial Salary:", employee.MonthlySalary)

	wg.Add(2)

	go updateSalary(&employee, 50000, &wg)
	go updateSalary(&employee, 30000, &wg)

	wg.Wait()

	fmt.Println("Final Salary:", employee.MonthlySalary)
}

func updateSalary(employee *Employee, amount int, wg *sync.WaitGroup) {
	defer wg.Done()

	mutex.Lock()
	defer mutex.Unlock()

	employee.MonthlySalary += amount

	fmt.Println("Salary updated by:", amount)
}
