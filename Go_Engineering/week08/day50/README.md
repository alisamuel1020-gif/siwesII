# Day 50: PostgreSQL Indexing and Query Optimization

## Overview

Day 50 focused on PostgreSQL indexing and query optimization. I explored how indexes improve data retrieval and how PostgreSQL chooses execution plans.

This is the seventh and final day of Week 07 of my Go Engineering SIWES training.

## Learning Objectives

1. Understand database indexes.
2. Create and inspect PostgreSQL indexes.
3. Use EXPLAIN and EXPLAIN ANALYZE.
4. Identify Sequential Scans, Index Scans, and Bitmap Scans.
5. Create single-column and composite indexes.
6. Understand the leftmost-prefix principle.
7. Understand query planner decisions and index trade-offs.

## Environment

- Database: PostgreSQL
- Database name: employee_management
- Main table: employees
- Related table: departments

Connect to the database:

~~~bash
psql -U app_user -d employee_management
~~~

## Database Structure

### Employees table

| Column | Data type | Description |
|---|---|---|
| id | VARCHAR(20) | Primary key |
| name | VARCHAR(100) | Employee name |
| department | VARCHAR(100) | Department name |
| age | INTEGER | Employee age |
| department_id | INTEGER | Foreign key |

### Departments table

| Column | Data type | Description |
|---|---|---|
| department_id | INTEGER | Primary key |
| department_name | VARCHAR(100) | Unique department name |

The departments used were Engineering, IT, and Cybersecurity.

## Practical Exercises

### 1. Inspecting existing indexes

The initial indexes included:

- employees_pkey on id
- idx_employees_department on department

PostgreSQL automatically creates an index for a primary key constraint.

### 2. Examining query execution plans

I used EXPLAIN ANALYZE to inspect how PostgreSQL executed queries.

~~~sql
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE id = 'EMP15000';
~~~

The execution plan showed an Index Scan using employees_pkey.

### 3. Comparing Sequential Scans and Index Scans

A Sequential Scan checks rows in the table to find matching records. An Index Scan uses an index to locate matching records.

I temporarily disabled sequential scans to observe index-based execution:

~~~sql
SET enable_seqscan = OFF;

EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE id = 'EMP15000';

SET enable_seqscan = ON;
~~~

I restored the setting afterward.

PostgreSQL does not always use an available index. Its query planner estimates the costs of different execution strategies and chooses a plan it considers efficient.

### 4. Increasing the dataset

The original employees table contained four records.

I inserted 10,000 additional records using PostgreSQL's generate_series() function.

The insertion distributed employees across the three departments.

The resulting table contained 10,004 employees.

| Department | Employee count |
|---|---:|
| Cybersecurity | 3,334 |
| Engineering | 3,335 |
| IT | 3,334 |
| Unassigned | 1 |
| **Total** | **10,004** |

### 5. Examining department queries

I examined queries filtering employees by department.

The execution plans demonstrated:

- Bitmap Index Scan
- Bitmap Heap Scan

A Bitmap Index Scan identifies matching row locations through an index. A Bitmap Heap Scan retrieves the corresponding table rows.

### 6. Creating an age index

Before creating an age index, I examined:

~~~sql
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE age = 30;
~~~

The query initially used a Sequential Scan.

I created an index:

~~~sql
CREATE INDEX idx_employees_age
ON employees(age);
~~~

After creating the index, the query plan used bitmap-based index access.

### 7. Creating a composite index

I created a composite index on department and age:

~~~sql
CREATE INDEX idx_employees_department_age
ON employees(department, age);
~~~

The composite index supports queries filtering by both columns and queries filtering by the leading column, department.

This demonstrates the leftmost-prefix principle.

A query filtering only by age generally cannot use this composite index as effectively because age is not the leading column. The separate idx_employees_age index supports age-only queries.

## Final Indexes

| Index | Column(s) |
|---|---|
| employees_pkey | id |
| idx_employees_department | department |
| idx_employees_age | age |
| idx_employees_department_age | department, age |

## Important Concepts

### Sequential Scan

PostgreSQL reads table rows and checks each row against the query condition. It can be efficient for small tables or queries that return a large proportion of the records.

### Index Scan

PostgreSQL uses an index to locate matching rows.

### Bitmap Index Scan

PostgreSQL identifies matching row locations through an index and builds a bitmap.

### Bitmap Heap Scan

PostgreSQL uses the bitmap to retrieve matching rows from the table.

### Composite Index

A composite index contains multiple columns. The order of its columns matters when PostgreSQL determines whether it can use the index.

### Query Planner

The PostgreSQL query planner estimates the costs of available execution plans and selects one it considers efficient.

### Index Trade-offs

Indexes can improve read performance, but they also:

- Consume additional disk space.
- Add overhead to INSERT, UPDATE, and DELETE operations.
- Require maintenance as table data changes.

Indexes should be created based on actual query patterns and performance requirements.

## Lessons Learned

1. Indexes can improve data retrieval, particularly when queries return a small subset of records.
2. PostgreSQL's query planner chooses execution strategies based on estimated costs.
3. Having an index does not guarantee that PostgreSQL will use it.
4. Sequential Scans can be optimal for small tables.
5. Bitmap Scans are useful when many matching rows need to be retrieved.
6. Composite index column order matters.
7. The leftmost-prefix principle is important when designing multicolumn indexes.
8. EXPLAIN ANALYZE helps developers understand query execution.
9. Unnecessary indexes increase storage usage and make data modifications more expensive.

## Conclusion

Day 50 provided practical experience with PostgreSQL indexing and query optimization. I learned how to create single-column and composite indexes, inspect execution plans, understand PostgreSQL scan strategies, and interpret the factors that influence the query planner.

This concludes Week 07 of my Go Engineering SIWES training.
