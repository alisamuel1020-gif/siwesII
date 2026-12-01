# Employee File Management System

A simple command-line Employee File Management System built with Go. This project demonstrates file handling operations, user input processing, data persistence, and error handling.

## Features

- Add new employees.
- View all registered employees.
- Search for employees using their ID.
- Prevent duplicate employee IDs.
- Validate empty employee IDs, names, and departments.
- Store employee records in a text file.
- Handle missing files and file operation errors.

## Technologies

- Go
- `bufio` — Reading user input.
- `fmt` — Formatting and displaying output.
- `os` — File creation, reading, writing, and management.
- `strings` — Trimming and processing strings.

## Project Structure

```text
day29/
├── employees.txt
├── go.mod
├── main.go
└── README.md
```

## How to Run

Clone the repository and navigate to the project directory.

Run the application:

```bash
go run .
```

Alternatively, build and execute it:

```bash
go build -o employee-app .
./employee-app
```

## Employee Data Storage

Employee records are stored in `employees.txt` using comma-separated values.

Example:

```text
EMP001,Gabby,development
EMP002,Samuel John,IT
```

## Concepts Practised

- File creation with `os.Create()`.
- Reading files with `os.ReadFile()`.
- Writing data with `WriteString()`.
- Appending records with `os.OpenFile()`.
- File closing with `defer`.
- File existence checking with `os.IsNotExist()`.
- File metadata with `os.Stat()`.
- String processing with `strings`.
- Error handling in Go.

## Learning Outcome

This project demonstrates how to build a command-line application that stores and retrieves persistent employee records using Go's standard library.
