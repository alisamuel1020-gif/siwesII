# Concurrent Employee Salary Processing System

## Week 5 — Day 31: Goroutines and Concurrency

### 1. Project Overview

The Concurrent Employee Salary Processing System is a Go application that demonstrates concurrent execution using goroutines and synchronization using `sync.WaitGroup`.

The application stores employee records and calculates their annual salaries concurrently.

### 2. Learning Objectives

- Understand concurrency and parallelism.
- Understand goroutines in Go.
- Start goroutines using the `go` keyword.
- Understand how Go schedules goroutines.
- Use `sync.WaitGroup` to coordinate concurrent tasks.
- Understand the `Add()`, `Done()`, and `Wait()` methods.

### 3. Technologies Used

- Go Programming Language
- `fmt` package
- `sync` package

### 4. Project Structure

```text
employee-salary-system/
├── go.mod
├── main.go
└── README.md
```

### 5. Employee Structure

Each employee record contains:

- ID
- Name
- Department
- Monthly Salary

### 6. Application Features

1. Stores multiple employee records.
2. Calculates annual salaries.
3. Processes employees using separate goroutines.
4. Uses `sync.WaitGroup` to wait for all goroutines.
5. Displays a completion message after processing.

### 7. Concurrency Implementation

The application uses:

**Goroutines**

The `go` keyword starts salary calculations concurrently.

```go
go calculateAnnualSalary(employee, &wg)
```

**WaitGroup**

The application uses three important operations:

- `wg.Add(1)` registers a task.
- `wg.Done()` signals that a task has finished.
- `wg.Wait()` waits for all registered tasks to complete.

### 8. Salary Calculation

Annual Salary = Monthly Salary × 12

Example:

Monthly Salary: ₦500,000

Annual Salary: ₦6,000,000

### 9. Sample Output

```text
===== EMPLOYEE SALARY PROCESSING SYSTEM =====
Employee: Samuel John | Annual Salary: 4800000.00
Employee: John Doe | Annual Salary: 4200000.00
Employee: Ali Samuel | Annual Salary: 6000000.00
All employee salaries processed successfully!
```

Note: The order of employee processing may change because goroutines are scheduled independently.

### 10. How to Run the Project

Initialize the project:

```bash
go mod init employee-salary-system
```

Format the code:

```bash
gofmt -w .
```

Run the application:

```bash
go run .
```

Build the application:

```bash
go build -o employee-salary-app .
```

### 11. Key Concepts Learned

- Concurrency
- Parallelism
- Goroutines
- Go scheduler
- Synchronization
- `sync.WaitGroup`
- Concurrent function execution

### 12. Conclusion

This project demonstrates how Go supports concurrent programming through lightweight goroutines.

Using `sync.WaitGroup`, the application ensures that all employee salary calculations finish before the program terminates.

This practical provides a foundation for building more advanced concurrent applications in Go.
