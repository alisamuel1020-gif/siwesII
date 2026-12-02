# Week 6 - Day 39: HTTP Middleware in Go

## Project: Employee HTTP Middleware Server

### Overview
This project demonstrates how to implement and use HTTP middleware in Go. It includes logging and request timing middleware applied to multiple HTTP endpoints.

### Features
- HTTP server running on port 8080.
- Employee welcome endpoint.
- Employee records endpoint.
- Request logging middleware.
- Request timing middleware.
- Reusable middleware functions.
- Middleware chaining.

### HTTP Endpoints

| Endpoint | Method | Description |
|---|---|---|
| `/` | GET | Displays a welcome message |
| `/employees` | GET | Displays employee records |

### Middleware Implemented

**1. Logging Middleware**
- Records the HTTP request method.
- Records the requested URL.

**2. Timing Middleware**
- Records the start time of a request.
- Measures request processing duration.
- Displays the duration in the terminal.

### Concepts Learned
- HTTP middleware.
- `http.Handler`.
- `http.HandlerFunc`.
- `next.ServeHTTP(w, r)`.
- Middleware chaining.
- Request logging.
- Request timing using `time.Now()` and `time.Since()`.
- Middleware reusability.

### How to Run

Start the server:

```bash
go run .
```

Test the welcome endpoint:

```bash
curl http://localhost:8080/
```

Test the employee endpoint:

```bash
curl http://localhost:8080/employees
```

### Conclusion
This project provided practical experience implementing reusable HTTP middleware in Go, logging incoming requests and measuring request processing time.