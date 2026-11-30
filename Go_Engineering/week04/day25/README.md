# Software Design and Architecture: Employee Management System (Go)

## Table of Contents
1. [Introduction to Software Design](#1-introduction-to-software-design)
2. [Software Design Principles](#2-software-design-principles)
3. [Software Architecture](#3-software-architecture)
4. [Common Architecture Patterns](#4-common-architecture-patterns)
5. [Three-Tier Architecture](#5-three-tier-architecture)
6. [Tight Coupling vs Loose Coupling](#6-tight-coupling-vs-loose-coupling)
7. [Go Interfaces and Loose Coupling](#7-go-interfaces-and-loose-coupling)
8. [Employee Management System Architecture](#8-employee-management-system-architecture)
9. [Go Project Structure](#9-go-project-structure)
10. [Component Responsibilities](#10-component-responsibilities)
11. [Component Communication and Data Flow](#11-component-communication-and-data-flow)
12. [Conclusion](#12-conclusion)

---

## 1. Introduction to Software Design

**Software design** is the process of turning requirements into a plan for how the software will be built. It decides how the system is divided into parts, what each part is responsible for, and how the parts work together.

Design happens between *requirements analysis* and *implementation* in the SDLC. It answers the question: *"How will the system do what it is required to do?"*

Design is often discussed at two levels:

| Level | Focus | Examples |
|-------|-------|----------|
| **High-level design (architecture)** | The overall structure of the system and its major components. | Layers, services, databases, how components communicate. |
| **Low-level (detailed) design** | The internal design of each component. | Packages, functions, structs, interfaces, algorithms. |

**Why good design matters:** it makes software easier to understand, test, change, and scale, and it reduces the cost of maintenance over time.

---

## 2. Software Design Principles

### Separation of Concerns
Divide the system into distinct sections, each handling one specific concern (for example, data storage, business rules, or user interaction). Changing one concern should not force changes in unrelated areas.

*In this project:* `salary` handles pay calculations, `leave` handles leave rules, and `database` handles storage.

### Modularity
Break the system into small, self-contained modules that can be developed, tested, and maintained independently.

*In this project:* each feature lives in its own Go package (`employee`, `salary`, `leave`, `auth`, `database`).

### Abstraction
Hide complex details and expose only what is necessary. Users of a component need to know *what* it does, not *how* it does it.

*In this project:* the `employee` package exposes a `Repository` interface. It does not care whether data lives in memory, in PostgreSQL, or elsewhere.

### Encapsulation
Bundle data with the functions that operate on it, and restrict direct access to internal details. In Go, this is done with **exported** (capitalized) and **unexported** (lowercase) identifiers.

```go
type Service struct {
    repo Repository // unexported: cannot be changed from outside the package
}

func (s *Service) Add(e Employee) error { /* exported: part of the public API */ }
```

### Reusability
Design components so they can be used in more than one place without modification. Reusable code reduces duplication and bugs.

*In this project:* the `auth` package can protect the employee, salary, and leave features alike, and the `database` package can serve all of them.

---

## 3. Software Architecture

**Software architecture** is the high-level structure of a system: its major components, their responsibilities, and the relationships and communication paths between them. Architectural decisions are the most expensive to change later, so they are made early and carefully.

An architecture usually defines:
- The **components** (modules, layers, or services).
- The **connections** between them (function calls, APIs, messages).
- The **constraints and rules** (for example, "the UI must never talk to the database directly").
- The **technologies** used.

Architecture also directly shapes the **quality attributes** of a system, such as performance, security, scalability, and maintainability.

---

## 4. Common Architecture Patterns

### Monolithic Architecture
The whole application is built and deployed as a **single unit**.

| Advantages | Disadvantages |
|-----------|---------------|
| Simple to develop, test, and deploy. | Becomes harder to maintain as it grows. |
| Easy to run locally. | Must scale the entire application together. |
| No network overhead between components. | One fault or a large change can affect the whole system. |

*Best for:* small to medium applications and early-stage products.

### Microservices Architecture
The application is split into **small, independent services**, each owning one business capability and often its own database. Services communicate over the network (for example, HTTP/REST, gRPC, or messaging).

| Advantages | Disadvantages |
|-----------|---------------|
| Services can be deployed and scaled independently. | Much greater operational complexity. |
| Teams can work in parallel on different services. | Network latency and failure handling are required. |
| A failure can be isolated to one service. | Distributed data consistency is harder. |

*Best for:* large systems with multiple teams and different scaling needs.

### Layered Architecture
The system is organized into **horizontal layers**, where each layer has a specific role and only communicates with the layer directly below it.

```
+---------------------+
| Presentation Layer  |   <- user interaction
+---------------------+
| Business Layer      |   <- rules and logic
+---------------------+
| Data Access Layer   |   <- storage operations
+---------------------+
| Database            |
+---------------------+
```

| Advantages | Disadvantages |
|-----------|---------------|
| Clear separation of concerns. | Can add overhead if requests pass through many layers. |
| Easy to understand and test each layer. | Layers can become tightly tied if rules are not enforced. |
| Layers can be replaced independently. | |

---

## 5. Three-Tier Architecture

**Three-tier architecture** is a specific form of layered architecture that divides an application into three tiers:

| Tier | Role | In the Employee Management System |
|------|------|-----------------------------------|
| **1. Presentation Tier** | The user interface and the entry point for user requests. Displays information and collects input. | The presentation code: HTTP handlers, CLI commands, or UI components. (`main.go` only starts and wires these up.) |
| **2. Application (Logic) Tier** | Business rules and processing. Sits between the presentation and data tiers. Authentication and authorization protect access to it. | `employee`, `salary`, `leave`, and `auth` packages. |
| **3. Data Tier** | Stores and retrieves data. | `database` package and the database itself. |

**Key rule:** the presentation tier never accesses the data tier directly. All requests go through the application tier.

### Layer vs Tier

The two words are often used interchangeably, but they mean different things:

| Term | Meaning | Example |
|------|---------|---------|
| **Layer** | A **logical** separation of responsibilities inside the code. | Presentation, application, and data code organized in separate packages, even if everything runs in one program. |
| **Tier** | A **physical** (deployment or runtime) boundary, often a separate process or machine. | A web front end on one server, the application on another, and the database on a third. |

In this project, the Employee Management System is organized into **three logical layers** inside a single Go program (a monolith). It can later be deployed as **three physical tiers** (UI, application server, and database server) without changing the layered design.

**Benefits:** each tier can be developed, scaled, secured, and replaced independently. For example, you can change the database without touching the business rules.

---

## 6. Tight Coupling vs Loose Coupling

**Coupling** describes how much one component depends on the internal details of another.

| Aspect | Tight Coupling | Loose Coupling |
|--------|----------------|----------------|
| **Dependency** | Depends on a **concrete implementation**. | Depends on an **abstraction (interface)**. |
| **Changes** | A change in one component often forces changes in others. | Components can change independently. |
| **Testing** | Hard to test in isolation (cannot easily use fakes or mocks). | Easy to test with mock or in-memory implementations. |
| **Reusability** | Low. | High. |
| **Maintenance** | Difficult and risky. | Easier and safer. |

**Goal of good design:** *high cohesion* (each component does one focused job) and *loose coupling* (components know as little about each other as possible).

### Tightly Coupled Example (avoid)

```go
package employee

import "employee-management-system/database"

type Service struct {
    db *database.PostgresDB // locked to one concrete database
}
```

If the database changes from PostgreSQL to MySQL, the `employee` package must be rewritten.

---

## 7. Go Interfaces and Loose Coupling

In Go, an interface defines a set of method signatures. Any type that has those methods **automatically satisfies** the interface, with no `implements` keyword needed. This makes it simple to achieve loose coupling.

The business package **defines the interface it needs**, and the infrastructure package **provides an implementation**.

### Step 1: Define the interface where it is used

```go
// employee/employee.go
package employee

import "errors"

type Employee struct {
    ID         int
    Name       string
    Department string
    Position   string
}

// Repository is the abstraction the service depends on.
type Repository interface {
    Save(e Employee) error
    FindByID(id int) (Employee, error)
    FindAll() ([]Employee, error)
    Delete(id int) error
}

type Service struct {
    repo Repository
}

// Dependency injection: the repository is passed in.
func NewService(repo Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) Add(e Employee) error {
    if e.Name == "" {
        return errors.New("employee name is required")
    }
    return s.repo.Save(e)
}

func (s *Service) Get(id int) (Employee, error) {
    return s.repo.FindByID(id)
}
```

### Step 2: Implement it in the data layer

```go
// database/database.go
package database

import (
    "errors"
    "sync"

    "employee-management-system/employee"
)

type Store struct {
    mu        sync.RWMutex
    employees map[int]employee.Employee
}

func New() *Store {
    return &Store{employees: make(map[int]employee.Employee)}
}

func (s *Store) Save(e employee.Employee) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.employees[e.ID] = e
    return nil
}

func (s *Store) FindByID(id int) (employee.Employee, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    e, ok := s.employees[id]
    if !ok {
        return employee.Employee{}, errors.New("employee not found")
    }
    return e, nil
}

// FindAll and Delete are omitted for brevity (see the note below).
```

> **Note:** The `FindAll` and `Delete` methods are omitted for brevity. They must also be implemented for `Store` to satisfy the `Repository` interface. Without them, the code will not compile when you pass `store` to `employee.NewService`. A complete version looks like this:
>
> ```go
> func (s *Store) FindAll() ([]employee.Employee, error) {
>     s.mu.RLock()
>     defer s.mu.RUnlock()
>     all := make([]employee.Employee, 0, len(s.employees))
>     for _, e := range s.employees {
>         all = append(all, e)
>     }
>     return all, nil
> }
>
> func (s *Store) Delete(id int) error {
>     s.mu.Lock()
>     defer s.mu.Unlock()
>     if _, ok := s.employees[id]; !ok {
>         return errors.New("employee not found")
>     }
>     delete(s.employees, id)
>     return nil
> }
> ```

### Step 3: Wire them together in `main.go`

```go
store := database.New()                  // could be swapped for a SQL implementation
empService := employee.NewService(store) // injected through the interface
```

### Benefits
- **Swap implementations** (in-memory, PostgreSQL, MySQL) without touching business logic.
- **Easy testing:** pass a fake repository in unit tests.
- **Clear dependency direction:** `database` depends on `employee`, never the reverse.

---

## 8. Employee Management System Architecture

The system follows a layered design. **Authentication and authorization are cross-cutting concerns**: they are not a processing step that happens after the features run. They guard access to the application layer, so every request is checked before any feature is used.

- **Authentication** verifies *identity* (who is the user?).
- **Authorization** checks *permissions* (what is this user allowed to do?).

```
             PRESENTATION LAYER
                     |
                     v
              APPLICATION LAYER
                     |
          +----------+----------+
          |          |          |
          v          v          v
       Employee    Salary      Leave
       Management Management Management
          |          |          |
          +----------+----------+
                     |
                     v
                 DATA LAYER
                     |
                     v
                  DATABASE

     AUTHENTICATION & AUTHORIZATION
       Protect access to all features
```

Authentication and authorization are **not a layer in the vertical flow**. They sit alongside it and protect access to the application components, so a request is checked before any feature runs.

### Mapping Layers to Go Packages

| Architectural Layer | Go Component |
|---------------------|--------------|
| Presentation Layer | HTTP handlers, CLI commands, or UI components (not `main.go`; see note below) |
| Authentication and Authorization (cross-cutting, not a layer) | `auth/` |
| Application Layer: Employee Management | `employee/` |
| Application Layer: Salary Management | `salary/` |
| Application Layer: Leave Management | `leave/` |
| Data Layer and Database | `database/` |
| Entry point and composition root | `main.go` |

> **Note on `main.go`:** `main.go` is the application's **entry point and composition root**. It starts the program, creates the components, and connects their dependencies. It is *not* the presentation layer by itself. The presentation layer is the code that interacts with users: HTTP handlers in a web app, CLI commands in a command-line app, or UI components in a graphical app. In this small example, `main.go` also contains a few simple calls that stand in for the presentation layer, to keep the demonstration short.

---

## 9. Go Project Structure

```
employee-management-system/
│
├── employee/
│   └── employee.go
│
├── salary/
│   └── salary.go
│
├── leave/
│   └── leave.go
│
├── auth/
│   └── auth.go
│
├── database/
│   └── database.go
│
├── main.go
│
└── go.mod
```

| Path | Purpose |
|------|---------|
| `employee/` | Employee model, business rules, and the `Repository` interface. |
| `salary/` | Salary and payroll calculation logic. |
| `leave/` | Leave requests, approvals, and balance rules. |
| `auth/` | Login, credential verification, and role-based authorization. |
| `database/` | Data storage and retrieval; implements the repository interfaces. |
| `main.go` | Application entry point and composition root: starts the app, creates components, and wires dependencies together. |
| `go.mod` | Defines the Go module (`employee-management-system`) and its dependencies. |

Each folder is one Go package, which is the language's natural unit of **modularity**.

**Entry point vs presentation layer:** `main.go` starts the application and connects its dependencies. The presentation layer is separate code that handles user interaction. In a larger project it would get its own package, for example `handlers/` (HTTP), `cli/` (commands), or `ui/` (graphical components), and `main.go` would simply create it and start it.

---

## 10. Component Responsibilities

| Component | Responsibilities | Should NOT |
|-----------|------------------|------------|
| **`main.go` (Entry point / composition root)** | Start the application, create the components, and wire dependencies together. | Contain business rules or talk to the database directly. |
| **Presentation code (HTTP handlers, CLI commands, or UI)** | Receive user input, call the right services, and display results. | Contain business rules or talk to the database directly. |
| **`employee`** | Add, update, view, and delete employee records; validate employee data. | Know how or where data is stored. |
| **`salary`** | Calculate gross/net pay, deductions, and bonuses; retrieve salary details. | Handle leave or authentication logic. |
| **`leave`** | Create leave requests, approve or reject them, check and update leave balances. | Handle salary calculation. |
| **`auth`** | Authentication (verify who the user is) and authorization (check whether the user's role may perform an action: Admin, Manager, Employee). A cross-cutting concern that guards the application layer. | Store employee records or business data. |
| **`database`** | Persist and retrieve data; implement the repository interfaces defined by the business packages. | Contain business rules. |

### Example of the `auth` and `leave` packages

```go
// auth/auth.go
package auth

type Role string

const (
    Admin    Role = "admin"
    Manager  Role = "manager"
    Employee Role = "employee"
)

type User struct {
    Username string
    Role     Role
}

// CanApproveLeave is a simple role-based permission check.
func (u User) CanApproveLeave() bool {
    return u.Role == Manager || u.Role == Admin
}
```

```go
// leave/leave.go
package leave

type Status string

const (
    Pending  Status = "Pending"
    Approved Status = "Approved"
    Rejected Status = "Rejected"
)

type Request struct {
    ID         int
    EmployeeID int
    Days       int
    Status     Status
}

func (r *Request) Approve() { r.Status = Approved }
func (r *Request) Reject()  { r.Status = Rejected }
```

---

## 11. Component Communication and Data Flow

Components communicate through **function calls and interfaces**. Dependencies point **downward**, from presentation to application to data, and the data layer is reached only through interfaces.

### Dependency Direction

```
Presentation  ──►  employee / salary / leave  ──►  Repository interfaces  ◄──  database
                          ▲
                          │  protects access (checks identity and permissions)
                        auth

main.go  (composition root): creates all components and wires their dependencies
```

### Data Flow: Adding a New Employee

1. **User** submits the new employee's details through the presentation layer (an HTTP handler, CLI command, or UI).
2. **`auth`** authenticates the user (confirms who they are) and authorizes the action (confirms they have the Admin role).
3. **`employee.Service.Add()`** validates the data (for example, the name is required).
4. The service calls **`Repository.Save()`** (the interface).
5. **`database.Store`** stores the record and returns success or an error.
6. The result passes back up through the service to the presentation layer, which shows a confirmation message to the user.

```
User ─► Presentation ─► auth ─► employee.Service ─► Repository (interface) ─► database ─► DB
 ▲                                                                                  │
 └────────────────────────────── result / confirmation ◄────────────────────────────┘
```

### Data Flow: Approving a Leave Request

1. Manager chooses "Approve" in the presentation layer.
2. `auth` authenticates the manager and authorizes the action (`CanApproveLeave`).
3. `leave` loads the request, applies the approval rule, and updates the status and balance.
4. The updated request is saved through the repository interface to the `database`.
5. A confirmation is returned to the user.

### Putting It Together in `main.go` (Composition Root)

```go
package main

import (
    "fmt"

    "employee-management-system/database"
    "employee-management-system/employee"
)

func main() {
    // Data layer
    store := database.New()

    // Application layer (dependencies injected through interfaces)
    empService := employee.NewService(store)

    // Stand-in for the presentation layer (a real app would use HTTP handlers, CLI commands, or UI)
    err := empService.Add(employee.Employee{
        ID: 1, Name: "Ada Okafor", Department: "Engineering", Position: "Developer",
    })
    if err != nil {
        fmt.Println("Error:", err)
        return
    }

    emp, err := empService.Get(1)
    if err != nil {
        fmt.Println("Error retrieving employee:", err)
        return
    }

    fmt.Println("Added:", emp.Name)
}
```

---

## 12. Conclusion

Good software design turns requirements into a structure that is easy to understand, change, and grow. For the Employee Management System:

- **Design principles** (separation of concerns, modularity, abstraction, encapsulation, and reusability) guide how the code is organized.
- A **three-tier, layered architecture** separates the presentation, application, and data layers so each can evolve independently. Layers are logical separations in the code, while tiers are physical deployment boundaries.
- **Authentication and authorization** are cross-cutting concerns that guard access to the application layer rather than a step that runs after it.
- A **monolithic** deployment is a sensible starting point for this system, and the modular package structure leaves the door open to move to **microservices** later if needed.
- **Loose coupling through Go interfaces** keeps business logic independent of the database, making the system easier to test and maintain.
- A clear **project structure** and defined **component responsibilities** make the roles and data flow of every package easy to follow.

Together, these decisions produce a system that is maintainable, testable, secure, and ready to scale.