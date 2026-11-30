# Week 4 — Day 26: Software Testing and Quality Assurance

## 1. Introduction to Software Testing

Software testing is the process of examining and evaluating software
to ensure that it works as expected and meets its requirements.

Testing helps developers identify bugs, improve reliability, and
maintain software quality.

### Important Testing Terms

- **Bug:** An error or flaw that causes software to behave incorrectly.
- **Defect:** A problem in the software that causes it to fail to meet requirements.
- **Test Case:** A set of conditions used to verify a particular functionality.
- **Expected Result:** The result a test should produce.
- **Actual Result:** The result produced when the test runs.
- **Test Suite:** A collection of related test cases.

## 2. Why Software Testing Matters

Software testing helps to:

- Detect bugs early.
- Improve software reliability.
- Protect application security.
- Improve performance.
- Reduce maintenance costs.
- Ensure software meets requirements.

## 3. Types of Software Testing

### Functional Testing

Checks whether software features work as expected.

### Non-Functional Testing

Evaluates qualities such as performance, security, usability,
reliability, and scalability.

### Regression Testing

Ensures that new changes do not break previously working functionality.

### Smoke Testing

Performs preliminary checks to determine whether the main features
of an application work.

## 4. Levels of Software Testing

- **Unit Testing:** Tests individual functions or components.
- **Integration Testing:** Tests how different components work together.
- **System Testing:** Tests the complete application.
- **Acceptance Testing:** Verifies whether the application meets user requirements.

## 5. Manual vs Automated Testing

**Manual Testing:** Tests are performed directly by a human tester.

**Automated Testing:** Tests are executed using scripts, programs,
or testing tools.

Automated testing is useful for repeatedly checking application
functionality.

## 6. Go Testing

Go provides a built-in `testing` package for writing automated tests.

Important conventions:

- Test files must end with `_test.go`.
- Test functions must begin with `Test`.
- Test functions receive `*testing.T`.
- `t.Errorf()` reports test failures.

### Common Go Testing Commands

| Command | Purpose |
|---|---|
| `go test` | Runs tests in the current package |
| `go test -v` | Runs tests with detailed output |
| `go test ./...` | Runs tests across all packages |
| `go test -cover` | Reports test coverage |
| `go test -run TestName` | Runs a specific test |
| `go vet ./...` | Checks for suspicious code constructs |

## 7. Table-Driven Testing

Table-driven testing allows multiple test cases to be organized
inside a slice of structs.

Each test case contains:

- Name
- Input
- Expected result

The test cases are executed using a loop and `t.Run()`.

This makes tests easier to organize, extend, and maintain.

## 8. Edge Case Testing

Edge cases are unusual or boundary inputs that may cause unexpected
behaviour.

Examples include:

- Zero salary.
- Negative salary.
- Negative deductions.
- Deductions greater than gross salary.
- Deduction equal to gross salary.

Testing these conditions helps make software more reliable.

## 9. Test Coverage

Test coverage measures the percentage of statements executed
during testing.

Command:

```bash
go test -cover ./...
```

## 10. Practical Project: Employee Salary Testing System

### Project Structure

```text
day26/
├── go.mod
└── salary/
    ├── salary.go
    └── salary_test.go
```

### Features

The project contains two salary calculation functions.

**CalculateAnnualSalary(monthlySalary int)**

- Calculates annual salary by multiplying monthly salary by 12.
- Returns zero when monthly salary is zero or negative.

**CalculateNetSalary(grossSalary, deduction int)**

- Calculates net salary by subtracting deductions from gross salary.
- Returns zero for invalid gross salary.
- Returns zero for negative deductions.
- Returns zero when deductions exceed gross salary.

### Testing Implemented

The project uses table-driven tests to verify both functions.

Test cases include:

- Normal salary calculations.
- Zero salary.
- Negative salary.
- Normal deductions.
- No deductions.
- Full deductions.
- Negative deductions.
- Deductions greater than gross salary.

## 11. Final Testing Results

Commands executed:

```bash
gofmt -w .
go vet ./...
go test -v ./...
go test -cover ./...
```

Results:

- All 12 test cases passed.
- Both salary functions were tested.
- `go vet` reported no suspicious constructs.
- Test coverage: 100.0% of statements.

## 12. Key Lessons Learned

By completing this lesson, I learned:

1. What software testing means and why it matters.
2. Different types and levels of testing.
3. The difference between manual and automated testing.
4. How to write automated tests in Go.
5. How to use Go's built-in `testing` package.
6. How to write table-driven tests.
7. How to test edge cases and invalid inputs.
8. How to measure test coverage.
9. How to use `go vet` to identify suspicious code.

---

**Week:** 4  
**Day:** 26  
**Topic:** Software Testing and Quality Assurance  
**Language:** Go
