package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n===== EMPLOYEE FILE MANAGEMENT SYSTEM =====")
		fmt.Println("1. Add Employee")
		fmt.Println("2. View Employees")
		fmt.Println("3. Search Employee")
		fmt.Println("4. Exit")

		fmt.Print("\nChoose an option: ")

		choice, err := reader.ReadString('\n')

		if err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			addEmployee(reader)

		case "2":
			viewEmployees()

		case "3":
			searchEmployee(reader)
		case "4":
			fmt.Println("Thank you for using the system!")
			return

		default:
			fmt.Println("Invalid option! Please choose between 1 and 4.")
		}
	}
}

func addEmployee(reader *bufio.Reader) {
	fmt.Print("Enter Employee ID: ")
	id, _ := reader.ReadString('\n')
	id = strings.TrimSpace(id)

	if id == "" {
		fmt.Println("Employee ID cannot be empty!")
		return
	}

	exists, err := employeeExists(id)

	if err != nil {
		fmt.Println("Error checking employee ID:", err)
		return
	}

	if exists {
		fmt.Println("Employee ID already exists!")
		return
	}

	fmt.Print("Enter Employee Name: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	if name == "" {
		fmt.Println("Employee name cannot be empty!")
		return
	}

	fmt.Print("Enter Department: ")
	department, _ := reader.ReadString('\n')
	department = strings.TrimSpace(department)

	if department == "" {
		fmt.Println("Employee department cannot be empty!")
		return
	}

	employee := fmt.Sprintf(
		"%s,%s,%s\n",
		id,
		name,
		department,
	)

	file, err := os.OpenFile(
		"employees.txt",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)

	if err != nil {
		fmt.Println("Error opening employee file:", err)
		return
	}

	defer file.Close()

	_, err = file.WriteString(employee)

	if err != nil {
		fmt.Println("Error saving employee:", err)
		return
	}

	fmt.Println("Employee registered successfully!")
}

func viewEmployees() {
	content, err := os.ReadFile("employees.txt")

	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No employee records found!")
			return
		}

		fmt.Println("Error reading employee file:", err)
		return
	}

	if len(content) == 0 {
		fmt.Println("No employee records found!")
		return
	}

	fmt.Println("\n===== REGISTERED EMPLOYEES =====")
	fmt.Println(string(content))
}

func searchEmployee(reader *bufio.Reader) {
	fmt.Print("Enter Employee ID to search: ")

	id, err := reader.ReadString('\n')

	if err != nil {
		fmt.Println("Error reading employee ID:", err)
		return
	}

	id = strings.TrimSpace(id)

	content, err := os.ReadFile("employees.txt")

	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No employee records found!")
			return
		}

		fmt.Println("Error reading employee file:", err)
		return
	}

	employees := strings.Split(strings.TrimSpace(string(content)), "\n")

	for _, employee := range employees {
		details := strings.Split(employee, ",")

		if len(details) == 3 && details[0] == id {
			fmt.Println("\n===== EMPLOYEE FOUND =====")
			fmt.Println("Employee ID:", details[0])
			fmt.Println("Employee Name:", details[1])
			fmt.Println("Department:", details[2])
			return
		}
	}

	fmt.Println("Employee not found!")
}

func employeeExists(id string) (bool, error) {
	content, err := os.ReadFile("employees.txt")

	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}

		return false, err
	}

	employees := strings.Split(strings.TrimSpace(string(content)), "\n")

	for _, employee := range employees {
		details := strings.SplitN(employee, ",", 2)

		if len(details) > 0 && details[0] == id {
			return true, nil
		}
	}

	return false, nil
}
