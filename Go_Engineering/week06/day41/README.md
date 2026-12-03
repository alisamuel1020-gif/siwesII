# Day 41: Testing HTTP Handlers in Go

## Project Overview

This project demonstrates how to test HTTP handlers in Go using the built-in `testing` and `net/http/httptest` packages.

The application contains a simple HTTP handler that accepts GET requests and rejects unsupported HTTP methods.

## Features

- Handles HTTP GET requests.
- Rejects unsupported HTTP methods.
- Tests HTTP response status codes.
- Tests HTTP response body content.
- Uses table-driven tests to test multiple scenarios.

## Technologies Used

- Go
- `net/http`
- `testing`
- `net/http/httptest`

## Test Cases

| Test Case | HTTP Method | Expected Status |
|---|---|---|
| GET request | GET | 200 OK |
| POST request | POST | 405 Method Not Allowed |
| DELETE request | DELETE | 405 Method Not Allowed |

## Running the Application

```bash
go run .
```

The server starts at:

`http://localhost:8080`

## Running Tests

Run all tests:

```bash
go test -v
```

Check test coverage:

```bash
go test -cover
```

Generate a coverage report:

```bash
go test -coverprofile=coverage.out
go tool cover -func=coverage.out
```

Remember to remove `coverage.out` after generating the report if you do not intend to keep it.

## What I Learned

- How to test HTTP handlers in Go.
- How to simulate HTTP requests with `httptest.NewRequest`.
- How to capture HTTP responses with `httptest.NewRecorder`.
- How to verify HTTP status codes and response bodies.
- How to write table-driven tests using `t.Run`.
- How to measure test coverage.
