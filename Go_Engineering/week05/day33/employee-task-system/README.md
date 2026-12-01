# Employee Task Processing System

## Overview

A simple employee task processing application built with Go. It demonstrates the use of goroutines, channels, and the select statement to execute and coordinate concurrent tasks.

## Features

- Calculates employee annual salary.
- Retrieves employee information.
- Executes tasks concurrently using goroutines.
- Communicates results using channels.
- Uses the select statement to receive results from multiple channels.
- Implements timeout handling with `time.After()`.

## Employee Information

| Field | Value |
|---|---|
| ID | EMP001 |
| Name | Ali Samuel |
| Monthly Salary | 500000 |
| Department | Engineering |

## Go Concepts Practiced

1. Structs
2. Functions
3. Goroutines
4. Channels
5. Select statement
6. Channel communication
7. Timeouts using `time.After()`
8. Concurrent task processing

## Project Structure

```text
employee-task-system/
├── go.mod
├── main.go
└── README.md
```

## How to Run

```bash
go run .
```

## Expected Output

```text
===== EMPLOYEE TASK PROCESSING SYSTEM =====
Annual salary for Ali Samuel: 6000000
Employee: Ali Samuel | ID: EMP001 | Department: Engineering
All employee tasks completed!
```

The order of the two task results may vary because they execute concurrently.

## Timeout Demonstration

The application uses `time.After(3 * time.Second)` to handle tasks that take too long.

If a task does not return its result within the timeout period, the application displays:

```text
Task timeout!
```

## Conclusion

This project demonstrates how Go's select statement manages multiple channel operations and how timeouts can prevent a program from waiting indefinitely for a result.
