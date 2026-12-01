# Employee Salary Synchronization System

## Overview

A simple Go application demonstrating safe concurrent salary updates using goroutines, mutexes, and wait groups.

## Features

- Employee information stored using a Go struct.
- Concurrent salary updates using goroutines.
- Mutex synchronization to protect shared employee data.
- WaitGroup to ensure all goroutines finish before displaying the final salary.
- Race detection using Go's race detector.

## Technologies Used

- Go
- Goroutines
- sync.Mutex
- sync.WaitGroup
- Race Detector

## How to Run

```bash
go run .
```

To check for data races:

```bash
go run -race .
```

## Expected Output

```text
Initial Salary: 250000
Salary updated by: 50000
Salary updated by: 30000
Final Salary: 330000
```

## Key Concepts Demonstrated

- Concurrent programming in Go.
- Mutual exclusion using mutexes.
- Waiting for goroutines using WaitGroup.
- Preventing race conditions when modifying shared data.
- Using defer to release mutex locks safely.

## Conclusion

This project demonstrates how Go synchronization tools help prevent data races and ensure safe concurrent access to shared employee salary data.
