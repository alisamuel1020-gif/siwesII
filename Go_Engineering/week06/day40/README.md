# Employee REST API

## Overview

A RESTful Employee Management API built using Go's standard `net/http` and `encoding/json` packages.

The API supports creating, retrieving, updating, and deleting employee records through HTTP requests.

## Technologies Used

- Go
- net/http
- encoding/json
- REST API
- JSON

## Employee Structure

Each employee contains:

- ID
- Name
- Department
- Age

## API Endpoints

| HTTP Method | Endpoint | Description |
|---|---|---|
| GET | `/employees` | Retrieve all employees |
| GET | `/employees/{id}` | Retrieve an employee by ID |
| POST | `/employees` | Create a new employee |
| PUT | `/employees/{id}` | Update an employee |
| DELETE | `/employees/{id}` | Delete an employee |

## Example Requests

### Create an Employee

```bash
curl -X POST http://localhost:8080/employees \
-H "Content-Type: application/json" \
-d '{"id":"EMP003","name":"Samuel John","department":"Software Engineering","age":26}'
```

### Retrieve All Employees

```bash
curl http://localhost:8080/employees
```

### Retrieve One Employee

```bash
curl http://localhost:8080/employees/EMP001
```

### Update an Employee

```bash
curl -X PUT http://localhost:8080/employees/EMP001 \
-H "Content-Type: application/json" \
-d '{"name":"Ali Samuel Updated","department":"Engineering","age":26}'
```

### Delete an Employee

```bash
curl -X DELETE http://localhost:8080/employees/EMP001
```

## HTTP Status Codes

- `200 OK` — Request successful.
- `201 Created` — Employee created successfully.
- `204 No Content` — Employee deleted successfully.
- `400 Bad Request` — Invalid JSON data.
- `404 Not Found` — Employee does not exist.
- `405 Method Not Allowed` — Unsupported HTTP method.
- `409 Conflict` — Employee ID already exists.

## How to Run

```bash
go run .
```

The API runs at:

```text
http://localhost:8080
```

## Storage

Employee records are stored in an in-memory Go slice. Data is reset whenever the server restarts.

## Learning Outcomes

- Understanding REST API architecture.
- Creating HTTP handlers in Go.
- Working with HTTP methods.
- Encoding and decoding JSON.
- Implementing CRUD operations.
- Handling HTTP status codes.
- Managing employee records using slices.
