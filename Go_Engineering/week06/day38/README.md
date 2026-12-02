# Week 6 - Day 38: Building HTTP Servers in Go

## Project: Employee HTTP Server

### Overview
This project demonstrates how to build an HTTP server in Go using the standard `net/http` package. It provides endpoints for welcoming users, checking server health, retrieving employee records and registering new employees.

### Features
- HTTP server running on port 8080.
- Welcome endpoint.
- Server health-check endpoint.
- Retrieve employee records in JSON format.
- Register employees through POST requests.
- Duplicate employee ID detection.
- Invalid JSON handling.
- HTTP method validation.
- Appropriate HTTP status codes.

### HTTP Endpoints

| Endpoint | Method | Description |
|---|---|---|
| `/` | GET | Displays welcome message |
| `/health` | GET | Checks server health |
| `/employees` | GET | Returns all employees as JSON |
| `/add-employee` | POST | Registers a new employee |

### Concepts Learned
- HTTP handlers
- `http.ResponseWriter`
- `*http.Request`
- `http.HandleFunc()`
- `http.ListenAndServe()`
- GET and POST methods
- JSON encoding and decoding
- HTTP status codes
- Request validation
- In-memory employee storage

### Testing

Run the server:

```bash
go run .
```

Test the employee endpoint:

```bash
curl http://localhost:8080/employees
```

Register an employee:

```bash
curl -X POST http://localhost:8080/add-employee \
-H "Content-Type: application/json" \
-d '{"id":"EMP003","name":"Samuel John","department":"Software Engineering"}'
```

### Storage Limitation
Employee records are stored in memory using a Go slice. Records added during execution are lost when the server restarts.

### Conclusion
This project provided practical experience building HTTP servers and handling client requests and responses in Go.
