# Week 5 — Day 32: Channels in Go

## 1. Introduction

Channels in Go provide a communication mechanism that allows goroutines to exchange data safely.

They help concurrent tasks communicate and coordinate their execution.

## 2. Learning Objectives

By completing this lesson, I learned how to:

- Understand channels in Go.
- Create channels using `make()`.
- Send and receive data through channels.
- Understand unbuffered channels.
- Understand buffered channels.
- Close channels using `close()`.
- Receive values using `range`.
- Check channel status using the `ok` value.
- Use send-only and receive-only channels.
- Combine goroutines and channels.

## 3. Creating Channels

An unbuffered integer channel:

```go
salaries := make(chan int)
```

A buffered integer channel with capacity three:

```go
salaries := make(chan int, 3)
```

## 4. Sending and Receiving Data

Sending:

```go
salaries <- 500000
```

Receiving:

```go
salary := <-salaries
```

## 5. Buffered and Unbuffered Channels

### Unbuffered Channels

An unbuffered channel has no storage capacity. Sending and receiving operations synchronize with each other.

### Buffered Channels

A buffered channel temporarily stores values up to its specified capacity without requiring an immediate receiver.

## 6. Closing Channels

Channels can be closed using:

```go
close(salaries)
```

Closing a channel indicates that no more values will be sent.

Buffered values can still be received after a channel is closed.

## 7. Receiving Values with Range

```go
for salary := range salaries {
    fmt.Println(salary)
}
```

The loop receives values until the channel is closed and all buffered values have been received.

## 8. Checking Channel Status

```go
salary, ok := <-salaries
```

- `ok == true`: A value was successfully received.
- `ok == false`: The channel is closed and drained.

## 9. Channel Directions

Send-only channel:

```go
chan<- int
```

Receive-only channel:

```go
<-chan int
```

These channel directions restrict which operations a function can perform.

## 10. Practical Project: Employee Salary Communication System

### Project Overview

A Go application demonstrating communication between goroutines using channels.

### Employee Structure

Each employee has:

- ID
- Name
- Monthly Salary

### Application Features

- Stores employee information in a slice.
- Calculates annual salaries.
- Uses a goroutine to process employee salaries.
- Sends calculated salaries through a channel.
- Receives and displays salary results.
- Uses channel directions to separate sending and receiving responsibilities.
- Closes the channel after processing all employees.

### Annual Salary Formula

Annual Salary = Monthly Salary × 12

### Sample Output

```text
===== EMPLOYEE SALARY COMMUNICATION SYSTEM =====
Calculating salary for Ali Samuel...
Calculating salary for John Doe...
Annual Salary: 6000000
Annual Salary: 4200000
Calculating salary for Samuel John...
Annual Salary: 4800000
All employee salaries processed successfully!
```

The order of messages may vary because goroutines execute concurrently.

## 11. Technologies Used

- Go
- fmt package
- Goroutines
- Channels

## 12. How to Run

Navigate to the project directory:

```bash
cd Go_Engineering/week05/day32
```

Format the code:

```bash
gofmt -w main.go
```

Run the application:

```bash
go run .
```

## 13. Key Lessons Learned

- Channels allow goroutines to communicate.
- Unbuffered channels synchronize sending and receiving.
- Buffered channels temporarily store values.
- Channels can be closed after sending is complete.
- The `range` keyword can receive values from channels.
- Channel directions improve code safety and clarity.
- Goroutines and channels work together to support concurrent programming.

## 14. Conclusion

Day 32 introduced channels as an important feature of Go concurrency.

I learned how to create channels, send and receive data, use buffered and unbuffered channels, and coordinate goroutines through communication.

I applied these concepts by building an Employee Salary Communication System.
