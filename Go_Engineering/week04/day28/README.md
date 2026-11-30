# Employee Management System

A command-line Employee Management System built with Go as the Week 4 final project of the SIWES Go Engineering training programme.

## 1. Project Overview

The Employee Management System manages employee records through basic CRUD operations (Create, Read, Update, Delete).

It demonstrates Go programming concepts alongside software engineering principles, package organisation, layered architecture, validation and automated testing.

## 2. Features

- Register new employees.
- Prevent duplicate employee IDs.
- Validate employee information.
- Retrieve an employee by ID.
- Retrieve all registered employees.
- Update employee records.
- Delete employee records.
- Calculate annual salaries.
- Handle invalid operations using errors.

## 3. Project Structure

```text
day28/
├── go.mod
├── main.go
├── models/
│   └── employee.go
├── services/
│   ├── employee_service.go
│   └── employee_service_test.go
└── storage/
    └── employee_storage.go
```

## 4. Architecture

The application follows a three-layer architecture.

### Presentation Layer
`main.go`

Handles application execution, displays information and coordinates operations.

### Business Logic Layer
`services/employee_service.go`

Handles employee registration, validation, retrieval, updates and deletion.

### Data Layer
`storage/employee_storage.go`

Manages employee records using a Go map.

### Model Layer
`models/employee.go`

Defines the Employee structure.

## 5. Employee Data Structure

```go
type Employee struct {
    ID            string
    Name          string
    Age           int
    Department    string
    MonthlySalary float64
}
```

## 6. Validation Rules

- Employee ID cannot be empty.
- Employee name cannot be empty.
- Employee age must be between 18 and 65.
- Monthly salary must be greater than zero.
- Duplicate employee IDs are not allowed.
- Employees must exist before they can be updated or deleted.

## 7. Technologies Used

- Go
- Go standard library
- Go maps
- Go structs
- Go packages and modules
- Go error handling
- Go testing package

## 8. Running the Application

Navigate to the project directory:

```bash
cd Go_Engineering/week04/day28
```

Run the application:

```bash
go run .
```

Build an executable:

```bash
go build -o employee-app .
```

Run the executable:

```bash
./employee-app
```

## 9. Running Tests

Run all project tests:

```bash
go test -v ./...
```

Check test coverage:

```bash
go test -cover ./...
```

Run static analysis:

```bash
go vet ./...
```

## 10. Testing Summary

The project includes 11 automated tests covering:

- Successful employee registration.
- Duplicate employee registration.
- Invalid employee age.
- Invalid monthly salary.
- Retrieving an existing employee.
- Retrieving a nonexistent employee.
- Updating employee information.
- Deleting an employee.
- Updating a nonexistent employee.
- Deleting a nonexistent employee.
- Retrieving all employees.

Latest service test coverage: **85.7%**.

## 11. Current Limitation

Employee records are stored in an in-memory map.

Consequently, all records are lost when the application terminates.

A future improvement would be integrating a persistent database such as PostgreSQL or SQLite.

## 12. Learning Outcomes

This project demonstrates practical understanding of:

- Software requirements and design.
- Three-layer software architecture.
- Go structs and methods.
- Maps and slices.
- Package organisation.
- CRUD operations.
- Input validation and error handling.
- Unit testing and test coverage.
- Building and executing Go applications.

---

**Project:** Employee Management System  
**Programme:** SIWES — Go Engineering  
**Week:** 4  
**Day:** 28
