# Concurrent Task Processor

## Overview

A Go application demonstrating concurrent task processing using goroutines, channels, and synchronization.

## Features

- Concurrent execution of employee-related tasks.
- Annual salary calculation task.
- Employee information retrieval task.
- Employee bonus calculation task.
- Communication between goroutines using channels.
- Synchronization using `sync.WaitGroup`.
- Safe channel closure after all tasks complete.

## Technologies Used

- Go
- Goroutines
- Channels
- sync.WaitGroup
- Race Detector

## How to Run

```bash
go run .
```

## Check for Data Races

```bash
go run -race .
```

## Expected Output

```text
===== CONCURRENT TASK PROCESSOR =====
Employee information retrieved.
Annual salary calculation completed.
Employee bonus calculation completed.
All tasks completed.
```

## Key Concepts Demonstrated

- Concurrent task execution.
- Goroutine communication through channels.
- Send-only channels.
- Receiving values from channels.
- Channel closure.
- Waiting for concurrent operations to finish.

## Conclusion

This project demonstrates how Go supports concurrent task processing and communication between goroutines using channels and synchronization tools.
