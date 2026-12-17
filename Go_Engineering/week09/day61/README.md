# Day 61: Go Project Architecture and Dependency Injection

## Overview

This project demonstrates a layered Go application using interfaces,
dependency inversion, dependency injection, and constructor validation.

The application implements a simple task management service with an
in-memory repository.

## Project Structure

    day61/
    ├── cmd/
    │   └── app/
    │       └── main.go
    ├── internal/
    │   ├── memory/
    │   │   ├── task_repository.go
    │   │   └── task_repository_test.go
    │   ├── task/
    │   │   ├── task.go
    │   │   └── task_test.go
    │   └── taskservice/
    │       ├── repository.go
    │       ├── service.go
    │       └── service_test.go
    ├── go.mod
    └── README.md

## Architecture

### Domain Layer

`internal/task` contains the Task entity, its validation rules,
and its completion behavior.

### Application Layer

`internal/taskservice` contains the application service and the
Repository interface.

The service depends on the Repository abstraction rather than a
specific storage implementation.

### Infrastructure Layer

`internal/memory` implements the Repository interface using an
in-memory map protected by a read-write mutex.

### Composition Root

`cmd/app` constructs the concrete repository and injects it into
the application service.

This keeps dependency wiring outside the business logic.

## Key Concepts

- Dependency inversion
- Dependency injection
- Interface-based design
- Implicit interface satisfaction
- Layered project architecture
- Constructor validation
- Typed nil interfaces and reflection
- Context-aware repository operations
- Thread-safe in-memory storage

## Run the Application

    go run ./cmd/app

## Run Tests

    go test ./... -count=1

Run the race detector:

    go test -race ./... -count=1

## Expected Behavior

The application creates a task, marks it as completed, and lists
the stored tasks.

The output should report one task.

## Learning Outcome

The application demonstrates how Go interfaces make application
logic independent of infrastructure implementations.

The in-memory repository can later be replaced with another
implementation, such as PostgreSQL, without changing the service
logic, provided the replacement satisfies the Repository interface.
