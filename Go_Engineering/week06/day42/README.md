# Week 6 – Day 42: Employee Management REST API

## Project Overview

This project is the final project for Week 6 of my Go Software Engineering SIWES training.

It is an Employee Management REST API built using Go's standard library. The application supports creating, retrieving, updating, and deleting employee records through HTTP requests.

It also implements HTTP middleware for request logging and security headers, alongside automated tests for handlers and middleware.

## Technologies Used

- Go 1.26.8
- net/http
- encoding/json
- httptest
- testing
- Middleware
- REST API principles

## Project Structure

```text
day42/
├── go.mod
├── main.go
├── main_test.go
└── README.md
```

## Employee Structure

Each employee record contains:

- ID
- Name
- Department
- Age

## API Endpoints

| HTTP Method | Endpoint | Description |
|---|---|---|
| GET | `/employees` | Retrieve all employees |
| GET | `/employees/{id}` | Retrieve an employee by ID |
| POST | `/employees` | Register a new employee |
| PUT | `/employees/{id}` | Update an employee |
| DELETE | `/employees/{id}` | Delete an employee |

## Application Features

### 1. Employee Management
- Retrieve all employee records.
- Retrieve an individual employee.
- Register new employees.
- Update existing employee records.
- Delete employee records.

### 2. Input Validation
- Employee ID cannot be empty.
- Employee name cannot be empty.
- Department cannot be empty.
- Age must be greater than zero.
- Duplicate employee IDs are rejected.

### 3. Error Handling
The API handles:
- Invalid JSON requests.
- Invalid employee details.
- Duplicate employee records.
- Employees that cannot be found.
- Missing employee IDs.
- Unsupported HTTP methods.

### 4. Middleware

**Logging Middleware**

Records the HTTP method and request path for incoming requests.

**Security Middleware**

Adds the following security headers:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`

### 5. Automated Testing

The project uses Go's `testing` and `net/http/httptest` packages.

Tests cover:
- Security middleware.
- Logging middleware.
- GET, POST, PUT, and DELETE handlers.
- Employee creation and updates.
- Employee deletion.
- Invalid JSON.
- Invalid employee details.
- Duplicate employee registration.
- Missing employee records.
- Unsupported HTTP methods.

**Test Coverage: 85.5%**

## How to Run the Application

Navigate to the project directory:

```bash
cd Go_Engineering/week06/day42
```

Run the application:

```bash
go run .
```

The server starts at:

```text
http://localhost:8080
```

## How to Run Tests

Run all tests:

```bash
go test -v ./...
```

Check test coverage:

```bash
go test -cover
```

Check code quality:

```bash
go vet ./...
```

Format the code:

```bash
gofmt -w .
```

Build the application:

```bash
go build -o employee-management-api .
```

## What I Learned

By completing this project, I learned how to:

1. Build REST APIs using Go.
2. Handle HTTP requests and responses.
3. Encode and decode JSON data.
4. Implement CRUD operations.
5. Create HTTP middleware.
6. Apply security headers.
7. Log incoming HTTP requests.
8. Validate user input.
9. Handle HTTP errors and status codes.
10. Write automated tests for HTTP handlers.
11. Use `httptest` to simulate HTTP requests.
12. Measure application test coverage.

## Conclusion

This project brought together the major concepts covered during Week 6 of my Go SIWES training.

It strengthened my understanding of HTTP servers, REST API development, middleware, request validation, error handling, and automated testing in Go.
