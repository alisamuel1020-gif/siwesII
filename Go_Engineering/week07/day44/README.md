# Week 7 — Day 44: SQL Fundamentals

## Overview
Today, I learned SQL fundamentals using PostgreSQL. I practised creating databases and tables, inserting records, retrieving data, updating records, and deleting records.

## Learning Objectives
- Understand SQL and relational databases.
- Install and configure PostgreSQL.
- Create and connect to a database.
- Create tables with appropriate data types and constraints.
- Perform CRUD operations using SQL.
- Understand primary keys and the WHERE clause.

## Tools Used
- PostgreSQL 18.6
- PostgreSQL interactive terminal (psql)
- Ubuntu Linux
- SQL

## Practical Implementation

### 1. Database Creation

```sql
CREATE DATABASE employee_management;
```

### 2. Connect to Database

```sql
\c employee_management
```

### 3. Create Employees Table

```sql
CREATE TABLE employees (
    id VARCHAR(20) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    department VARCHAR(100) NOT NULL,
    age INT NOT NULL
);
```

### 4. Insert Employee Records

```sql
INSERT INTO employees (id, name, department, age)
VALUES
('EMP001', 'Ali Samuel', 'Engineering', 25),
('EMP002', 'John Doe', 'Cybersecurity', 30);
```

### 5. Retrieve Employee Records

```sql
SELECT * FROM employees;
```

### 6. Update Employee Records

```sql
UPDATE employees
SET department = 'Software Engineering'
WHERE id = 'EMP002';
```

### 7. Delete Employee Records

```sql
DELETE FROM employees
WHERE id = 'EMP002';
```

### 8. Verify Table Structure

```sql
\d employees
```

## Database Structure

| Column | Data Type | Constraint |
|---|---|---|
| id | VARCHAR(20) | PRIMARY KEY |
| name | VARCHAR(100) | NOT NULL |
| department | VARCHAR(100) | NOT NULL |
| age | INT | NOT NULL |

## Key Concepts Learned
- SQL stands for Structured Query Language.
- PostgreSQL is a relational database management system.
- A primary key uniquely identifies each record.
- NOT NULL prevents a column from accepting NULL values.
- INSERT adds records.
- SELECT retrieves records.
- UPDATE modifies existing records.
- DELETE removes records.
- WHERE filters records and identifies which records should be modified or deleted.

## Assessment Result
Score: 5/5 (100%)

## Conclusion
I successfully installed PostgreSQL, created an employee management database, designed an employees table, and performed the four fundamental SQL CRUD operations. I also learned how primary keys and constraints help maintain data integrity.
