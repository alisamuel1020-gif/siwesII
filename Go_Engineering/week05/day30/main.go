package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Employee struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Age        int    `json:"age"`
	Department string `json:"department"`
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("===== JSON EMPLOYEE MANAGEMENT SYSTEM =====")
	fmt.Println("1. Add Employee")
	fmt.Println("2. View All Employees")
	fmt.Println("3. Search Employee")
	fmt.Println("4. Exit")

	fmt.Print("\nChoose an option: ")

	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	choice, err := strconv.Atoi(input)

	if err != nil {
		fmt.Println("Invalid input! Please enter a number.")
		return
	}

	switch choice {
	case 1:
		addEmployee(reader)
	case 2:
		fmt.Println("View All Employees selected.")
	case 3:
		fmt.Println("Search Employee selected.")
	case 4:
		fmt.Println("Exiting application...")
	default:
		fmt.Println("Invalid option!")
	}
}

func addEmployee(reader *bufio.Reader) {
	var employee Employee

	fmt.Println("\n===== ADD NEW EMPLOYEE =====")

	fmt.Print("Enter Employee ID: ")
	employee.ID, _ = reader.ReadString('\n')
	employee.ID = strings.TrimSpace(employee.ID)

	fmt.Print("Enter Employee Name: ")
	employee.Name, _ = reader.ReadString('\n')
	employee.Name = strings.TrimSpace(employee.Name)

	fmt.Print("Enter Employee Age: ")
	ageInput, _ := reader.ReadString('\n')
	ageInput = strings.TrimSpace(ageInput)

	age, err := strconv.Atoi(ageInput)

	if err != nil || age <= 0 {
		fmt.Println("Invalid employee age!")
		return
	}

	employee.Age = age

	fmt.Print("Enter Department: ")
	employee.Department, _ = reader.ReadString('\n')
	employee.Department = strings.TrimSpace(employee.Department)

	jsonData, err := json.MarshalIndent(employee, "", "    ")

	if err != nil {
		fmt.Println("Error encoding employee:", err)
		return
	}

	err = os.WriteFile("employees.json", jsonData, 0644)

	if err != nil {
		fmt.Println("Error saving employee:", err)
		return
	}

	fmt.Println("Employee registered and saved successfully!")
}
