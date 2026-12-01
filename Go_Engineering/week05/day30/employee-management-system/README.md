# JSON Employee Management System

## 1. Introduction

The JSON Employee Management System is a command-line application developed using Go. It manages employee records and stores employee information in a JSON file for persistent storage.

## 2. Project Features

- Register new employees.
- View all registered employees.
- Search for employees using their ID.
- Prevent duplicate employee IDs.
- Validate employee information.
- Enforce employee age restrictions (18–65).
- Save employee records in a JSON file.
- Load employee records from a JSON file.
- Interactive menu that allows multiple operations.

## 3. Technologies Used

- Go programming language
- `encoding/json` package
- `os` package
- `bufio` package
- `strconv` package
- `strings` package

## 4. Project Structure

```text
employee-management-system/
├── main.go
├── employees.json
├── go.mod
└── README.md
```

## 5. JSON Data Storage

Employee records are stored in `employees.json`.

Example:

```json
[
    {
        "id": "EMP001",
        "name": "Saamuel Ali",
        "age": 26,
        "department": "Backend Engineering"
    }
]
```

## 6. Go Concepts Practised

- Structs and struct tags.
- JSON encoding using `json.MarshalIndent()`.
- JSON decoding using `json.Unmarshal()`.
- Reading files using `os.ReadFile()`.
- Writing files using `os.WriteFile()`.
- Error handling.
- Slices and the `append()` function.
- Loops and conditional statements.
- Functions and multiple return values.
- User input using `bufio.Reader`.
- Input validation.
- Duplicate record prevention.

## 7. How to Run the Application

Navigate to the project directory:

```bash
cd employee-management-system
```

Run the application:

```bash
go run .
```

## 8. Application Menu

```text
===== JSON EMPLOYEE MANAGEMENT SYSTEM =====
1. Add Employee
2. View All Employees
3. Search Employee
4. Exit
```

## 9. Validation Rules

- Employee ID cannot be empty.
- Employee name cannot be empty.
- Department cannot be empty.
- Employee IDs must be unique.
- Employee age must be between 18 and 65.

## 10. Conclusion

This project demonstrates how to use JSON for data storage in Go. It also provides practical experience with file handling, data encoding and decoding, error handling, validation, and building command-line applications.
