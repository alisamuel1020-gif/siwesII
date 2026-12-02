# Employee Task Manager

## Overview

Employee Task Manager is a Go application that demonstrates how to manage concurrent employee-related tasks using Go's context package.

The application runs multiple goroutines simultaneously and allows them to be cancelled gracefully.

## Features

- Concurrent employee task processing.
- Context-based cancellation.
- Manual cancellation using `context.WithCancel()`.
- Graceful goroutine termination.
- Task synchronization using `sync.WaitGroup`.
- Periodic task processing using `time.Ticker`.

## Technologies Used

- Go
- Context package
- Goroutines
- Channels
- sync.WaitGroup
- time.Ticker

## Employee Tasks

The application processes three tasks concurrently:

1. Salary Calculation
2. Employee Record Retrieval
3. Bonus Calculation

## How to Run

Run the application:

```bash
go run .
```

Format the code:

```bash
gofmt -w main.go
```

## Key Concepts Demonstrated

- Creating contexts with `context.Background()`.
- Creating cancellable contexts with `context.WithCancel()`.
- Sending cancellation signals using `cancel()`.
- Detecting cancellation through `ctx.Done()`.
- Synchronizing goroutines with `sync.WaitGroup`.
- Stopping tickers using `ticker.Stop()`.

## Conclusion

This project demonstrates how Go's context package can be used to manage and cancel concurrent operations safely and efficiently.
