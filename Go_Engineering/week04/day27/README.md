# Week 4 — Day 27: Software Deployment and Maintenance

## 1. Introduction

Software deployment is the process of making a software application available for users to access and use.

Software maintenance involves modifying and improving software after deployment to fix bugs, improve performance, enhance security, and support changing requirements.

## 2. Deployment Environments

There are three common deployment environments:

- **Development:** Where developers write, modify, and run code.
- **Testing:** Where applications are tested before release.
- **Production:** Where the application is made available to actual users.

## 3. Deployment Strategies

- **Recreate Deployment:** Stops the old version before deploying the new version.
- **Rolling Deployment:** Gradually replaces the old version with the new version.
- **Blue-Green Deployment:** Uses two environments and switches traffic to the new environment when ready.
- **Canary Deployment:** Releases the new version to a small group of users before making it available to everyone.

## 4. Types of Software Maintenance

1. **Corrective Maintenance:** Fixing bugs and errors.
2. **Adaptive Maintenance:** Modifying software to work with changes in its environment.
3. **Perfective Maintenance:** Improving existing features or adding new functionality.
4. **Preventive Maintenance:** Improving code to prevent future problems.

## 5. Building Go Applications

Go provides commands for compiling and running applications.

### Run an application

```bash
go run .
```

### Build an executable

```bash
go build
```

### Build with a custom executable name

```bash
go build -o employee-app .
```

### Run the executable on Linux

```bash
./employee-app
```

## 6. Cross-Compilation in Go

Cross-compilation allows developers to build applications for operating systems and architectures different from the current development machine.

- `GOOS` specifies the target operating system.
- `GOARCH` specifies the target architecture.

Examples:

```bash
GOOS=windows GOARCH=amd64 go build -o employee-app.exe .
GOOS=linux GOARCH=amd64 go build -o employee-app .
GOOS=darwin GOARCH=amd64 go build -o employee-app .
```

## 7. Deployment Best Practices

- Run tests before deployment.
- Format code using `gofmt`.
- Check code using `go vet`.
- Build the application before deployment.
- Avoid hardcoding sensitive credentials.
- Use environment variables for configuration.
- Implement logging and monitoring.
- Maintain backups.
- Document deployment procedures.

Useful commands:

```bash
gofmt -w .
go vet ./...
go test ./...
go build .
```

## 8. Practical Project: Employee Management Deployment

Created a simple Go application to demonstrate building and running an application for deployment.

### Project Structure

```text
day27/
├── go.mod
├── main.go
└── README.md
```

### Application Code

```go
package main

import "fmt"

func main() {
    fmt.Println("==============================")
    fmt.Println("EMPLOYEE MANAGEMENT SYSTEM")
    fmt.Println("==============================")

    fmt.Println("Application Status: Running")
    fmt.Println("Environment: Production")
    fmt.Println("Deployment: Successful")
}
```

### Build and Run

```bash
go build -o employee-app .
./employee-app
```

### Expected Output

```text
==============================
EMPLOYEE MANAGEMENT SYSTEM
==============================
Application Status: Running
Environment: Production
Deployment: Successful
```

## 9. Knowledge Assessment

Completed a 10-question assessment covering software deployment, deployment environments, deployment strategies, software maintenance, Go build commands, cross-compilation, and deployment best practices.

**Assessment Score: 9/10 (90%)**

## 10. Conclusion

This lesson introduced software deployment and maintenance, including deployment environments, deployment strategies, maintenance types, building Go applications, cross-compilation, and deployment best practices.

The practical exercise demonstrated how to build and execute a Go application as a standalone executable.