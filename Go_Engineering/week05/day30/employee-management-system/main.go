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

	for {
		fmt.Println("\n===== JSON EMPLOYEE MANAGEMENT SYSTEM =====")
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
			continue
		}

		switch choice {
		case 1:
			addEmployee(reader)
		case 2:
			viewEmployees()
		case 3:
			searchEmployee(reader)
		case 4:
			fmt.Println("Exiting application...")
			return
		default:
			fmt.Println("Invalid option!")
		}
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

	if err != nil || age < 18 || age > 65 {
		fmt.Println("Invalid employee age! Age must be between 18 and 65.")
		return
	}

	employee.Age = age

	fmt.Print("Enter Department: ")
	employee.Department, _ = reader.ReadString('\n')
	employee.Department = strings.TrimSpace(employee.Department)

	if employee.ID == "" || employee.Name == "" || employee.Department == "" {
		fmt.Println("Employee ID, name, and department cannot be empty!")
		return
	}

	employees, err := loadEmployees()

	if err != nil {
		fmt.Println("Error loading employees:", err)
		return
	}

	for _, existingEmployee := range employees {
		if existingEmployee.ID == employee.ID {
			fmt.Println("Employee ID already exists!")
			return
		}
	}

	employees = append(employees, employee)

	jsonData, err := json.MarshalIndent(employees, "", "    ")

	if err != nil {
		fmt.Println("Error encoding employees:", err)
		return
	}

	err = os.WriteFile("employees.json", jsonData, 0644)

	if err != nil {
		fmt.Println("Error saving employees:", err)
		return
	}

	fmt.Println("Employee registered and saved successfully!")
}

func viewEmployees() {
	employees, err := loadEmployees()

	if err != nil {
		fmt.Println("Error loading employees:", err)
		return
	}
	if len(employees) == 0 {
		fmt.Println("No employee records found!")
		return
	}

	fmt.Println("\n===== ALL EMPLOYEE DETAILS =====")

	for _, employee := range employees {
		fmt.Println("-----------------------------")
		fmt.Println("ID:", employee.ID)
		fmt.Println("Name:", employee.Name)
		fmt.Println("Age:", employee.Age)
		fmt.Println("Department:", employee.Department)
	}
}

func searchEmployee(reader *bufio.Reader) {
	employees, err := loadEmployees()

	if err != nil {
		fmt.Println("Error loading employees:", err)
		return
	}

	if len(employees) == 0 {
		fmt.Println("No employee records found!")
		return
	}

	fmt.Print("\nEnter Employee ID to search: ")

	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	for _, employee := range employees {
		if employee.ID == id {
			fmt.Println("\n===== EMPLOYEE FOUND =====")
			fmt.Println("ID:", employee.ID)
			fmt.Println("Name:", employee.Name)
			fmt.Println("Age:", employee.Age)
			fmt.Println("Department:", employee.Department)
			return
		}
	}

	fmt.Println("Employee not found!")
}

func loadEmployees() ([]Employee, error) {
	var employees []Employee

	jsonData, err := os.ReadFile("employees.json")

	if err != nil {
		if os.IsNotExist(err) {
			return employees, nil
		}

		return nil, err
	}

	err = json.Unmarshal(jsonData, &employees)

	if err != nil {
		return nil, err
	}

	return employees, nil
}
