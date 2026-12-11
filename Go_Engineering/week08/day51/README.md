# Week 08 — Day 51: Advanced PostgreSQL Query Optimization

**Programme:** Go Software Engineering SIWES<br>
**Week:** 08<br>
**Day:** 51 of 80<br>
**Topic:** Advanced PostgreSQL Query Optimization<br>
**Database:** PostgreSQL<br>
**Practical Exercise:** Query Planner Decisions, Selectivity, Statistics and Indexes

---

## 1. Introduction

This lesson builds on Day 50, where I studied PostgreSQL indexing and basic query optimization.

In this lesson, I investigated how PostgreSQL chooses execution strategies and why it may use an index for one query but perform a sequential scan for another query, even when an appropriate index exists.

I created a test dataset containing 100,000 employee records with different department distributions. I examined execution plans before and after creating an index on the department column.

The experiment demonstrated that PostgreSQL uses a cost-based query planner. The existence of an index does not automatically mean that PostgreSQL will use it.

---

## 2. Learning Objectives

By completing this lesson, I learned how to:

1. Understand the PostgreSQL query planner.
2. Explain how PostgreSQL estimates query execution costs.
3. Distinguish between sequential scans, index scans and bitmap scans.
4. Understand selectivity and data distribution.
5. Investigate why PostgreSQL may ignore an available index.
6. Compare estimated row counts with actual row counts.
7. Use ANALYZE to update table statistics.
8. Inspect planner statistics using pg_stats.
9. Interpret EXPLAIN ANALYZE output.
10. Understand buffer information using BUFFERS.
11. Evaluate the effect of indexes on selective and non-selective queries.

---

## 3. Technologies and Tools

| Technology | Purpose |
|---|---|
| PostgreSQL | Relational database management |
| SQL | Database queries and operations |
| psql | PostgreSQL command-line client |
| EXPLAIN | Inspecting query execution plans |
| EXPLAIN ANALYZE | Measuring actual query execution |
| ANALYZE | Collecting table statistics |
| pg_stats | Inspecting planner statistics |
| Linux Terminal | Running database commands |

---

## 4. Important Concepts

### 4.1 PostgreSQL Query Planner

The PostgreSQL query planner determines how a SQL query should be executed.

It considers factors such as:

- Table size.
- Available indexes.
- Estimated matching rows.
- Data distribution.
- Table statistics.
- Estimated disk and CPU costs.

The planner compares possible execution strategies and selects one based on its cost estimates.

### 4.2 Sequential Scan

A sequential scan reads the table's rows and checks which ones satisfy the query condition.

Example:

    SELECT *
    FROM optimization_lab.employees
    WHERE department = 'Engineering';

A sequential scan can be efficient when a query needs a large percentage of the table.

### 4.3 Index Scan

An index scan uses an index to locate matching records rather than examining every table row.

It is particularly useful when a query retrieves a relatively small portion of a table.

### 4.4 Bitmap Scan

A bitmap scan is an index-assisted execution strategy.

It generally involves two operations:

- Bitmap Index Scan: identifies relevant table locations using an index.
- Bitmap Heap Scan: retrieves matching rows from the table.

PostgreSQL can use this strategy when it expects retrieving multiple matching rows through an index to be beneficial.

### 4.5 Selectivity

Selectivity describes how many rows match a query condition relative to the total number of rows.

    Selectivity = Matching Rows / Total Rows

The exercise generated the following department distribution:

| Department | Employees | Percentage |
|---|---:|---:|
| Engineering | 74,000 | 74% |
| HR | 15,000 | 15% |
| Finance | 10,000 | 10% |
| Research | 1,000 | 1% |
| **Total** | **100,000** | **100%** |

Research matches only 1% of the table, while Engineering matches 74%.

This difference helps explain why PostgreSQL can choose different execution strategies for the two queries.

### 4.6 Table Statistics

PostgreSQL maintains statistics about table data to help the query planner estimate how many rows a query will return.

The ANALYZE command collects and updates these statistics.

    ANALYZE optimization_lab.employees;

### 4.7 EXPLAIN ANALYZE

EXPLAIN ANALYZE executes a query and reports its actual execution plan and timing information.

Example:

    EXPLAIN (ANALYZE, BUFFERS)
    SELECT *
    FROM optimization_lab.employees
    WHERE department = 'Research';

Important information includes:

- Scan type.
- Estimated cost.
- Estimated rows.
- Actual rows.
- Actual execution time.
- Rows removed by filters.
- Buffer activity.

The BUFFERS option provides additional information about database page activity.

---

## 5. Project Structure

    day51/
    ├── README.md
    └── queries.sql

| File | Description |
|---|---|
| README.md | Lesson documentation, concepts, observations and results |
| queries.sql | SQL script for generating data, creating an index and analyzing execution plans |

---

## 6. Database Preparation

The exercise uses the existing PostgreSQL database.

| Setting | Value |
|---|---|
| Database | employee_management |
| User | app_user |
| Schema | optimization_lab |

The database role was granted the necessary database permissions to create the exercise schema and objects.

The SQL script creates a dedicated schema:

    CREATE SCHEMA IF NOT EXISTS optimization_lab;

It then removes the exercise table if it already exists:

    DROP TABLE IF EXISTS optimization_lab.employees;

This makes it possible to recreate the exercise dataset and repeat the experiment.

### Running the SQL Script

The initial local connection using peer authentication failed.

I switched to a TCP connection and supplied the database password:

    psql -h localhost -U app_user -d employee_management -W -f queries.sql

The first TCP attempt returned a database permission error because the application role did not have sufficient permissions.

The administrator granted the required permissions:

    sudo -u postgres psql -c "GRANT CONNECT, CREATE ON DATABASE employee_management TO app_user;"

After this change, the SQL script executed successfully.

---

## 7. Table Creation

The exercise creates an employee table with the following structure:

    CREATE TABLE optimization_lab.employees (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        employee_code VARCHAR(20) NOT NULL,
        full_name VARCHAR(100) NOT NULL,
        department VARCHAR(50) NOT NULL,
        salary NUMERIC(12, 2) NOT NULL,
        employment_status VARCHAR(20) NOT NULL,
        created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
    );

| Column | Description |
|---|---|
| id | Unique employee identifier |
| employee_code | Employee reference code |
| full_name | Employee name |
| department | Employee department |
| salary | Employee salary |
| employment_status | Employment status |
| created_at | Record creation timestamp |

The primary key automatically creates an index on the id column.

---

## 8. Generating 100,000 Records

I used PostgreSQL's generate_series() function to generate 100,000 employee records.

The department distribution was created using this CASE expression:

    CASE
        WHEN i % 100 = 0 THEN 'Research'
        WHEN i % 100 BETWEEN 1 AND 10 THEN 'Finance'
        WHEN i % 100 BETWEEN 11 AND 25 THEN 'HR'
        ELSE 'Engineering'
    END

This generated:

- 74,000 Engineering employees.
- 15,000 HR employees.
- 10,000 Finance employees.
- 1,000 Research employees.

The script also generated employee codes, names, salaries, employment statuses and timestamps.

The uneven distribution was important because it allowed me to investigate how data distribution influences PostgreSQL's query planner decisions.

---

## 9. Inspecting the Department Distribution

After inserting the records, I queried the table to inspect the department distribution.

The query uses:

- COUNT(*) to count employees.
- GROUP BY to group employees by department.
- SUM(COUNT(*)) OVER() to calculate the total using a window function.
- ROUND() to display percentages.

The observed results were:

| Department | Employee Count | Percentage |
|---|---:|---:|
| Engineering | 74,000 | 74.00% |
| HR | 15,000 | 15.00% |
| Finance | 10,000 | 10.00% |
| Research | 1,000 | 1.00% |

**Observation:** Engineering contains most of the records, while Research contains the fewest.

---

## 10. Query Optimization Before and After Indexing

### 10.1 Collecting Initial Statistics

Before examining the query plans, I ran:

    ANALYZE optimization_lab.employees;

This allowed PostgreSQL to collect statistics about the generated data.

### 10.2 Testing the Research Query Before Indexing

I inspected the execution plan for:

    EXPLAIN (ANALYZE, BUFFERS)
    SELECT *
    FROM optimization_lab.employees
    WHERE department = 'Research';

The observed execution plan used a sequential scan.

Important observations included:

- Actual rows returned: 1,000.
- Rows removed by filter: 99,000.
- Estimated rows: approximately 933.
- Execution time: approximately 9.347 ms.

**Observation:** Before creating the department index, PostgreSQL examined the table using a sequential scan.

### 10.3 Creating the Department Index

I created an index on the department column:

    CREATE INDEX idx_optimization_department
    ON optimization_lab.employees(department);

The index allows PostgreSQL to locate records by department.

After creating the index, I refreshed the table statistics:

    ANALYZE optimization_lab.employees;

### 10.4 Testing the Research Query After Indexing

I executed the Research query again:

    EXPLAIN (ANALYZE, BUFFERS)
    SELECT *
    FROM optimization_lab.employees
    WHERE department = 'Research';

The observed plan changed to:

    Bitmap Heap Scan on employees
      Recheck Cond: ((department)::text = 'Research'::text)
      -> Bitmap Index Scan on idx_optimization_department
           Index Cond: ((department)::text = 'Research'::text)

Important observations:

- Actual rows returned: 1,000.
- Estimated rows: approximately 960.
- Execution time: approximately 0.948 ms.

**Observation:** PostgreSQL used the department index through a Bitmap Index Scan and Bitmap Heap Scan.

The observed execution time decreased from approximately 9.347 ms to 0.948 ms in this experiment.

These timings are observations from the local exercise, not guaranteed performance improvements for every workload.

### 10.5 Testing the Engineering Query After Indexing

I also tested:

    EXPLAIN (ANALYZE, BUFFERS)
    SELECT *
    FROM optimization_lab.employees
    WHERE department = 'Engineering';

Although the department index existed, PostgreSQL selected a sequential scan.

Important observations:

- Actual rows returned: 74,000.
- Rows removed by filter: 26,000.
- Estimated rows: approximately 73,740.
- Execution time: approximately 35.916 ms.

**Observation:** PostgreSQL continued using a sequential scan for Engineering because the query matched a large proportion of the table.

Retrieving most of the table through an index can involve substantial additional work. In this situation, a sequential scan can be more efficient.

---

## 11. Understanding the Query Planner's Decisions

The experiment demonstrated two different execution strategies after indexing.

| Query | Matching Records | Percentage | Observed Plan |
|---|---:|---:|---|
| Research | 1,000 | 1% | Bitmap Heap Scan |
| Engineering | 74,000 | 74% | Sequential Scan |

### Why Research Used the Index

Research represents only 1% of the table.

PostgreSQL estimated that using the index to locate the matching records would be more efficient than scanning the entire table.

It therefore selected a bitmap-based execution strategy.

### Why Engineering Used a Sequential Scan

Engineering represents 74% of the table.

The query needs most of the table's records. Using the index to locate and retrieve such a large number of rows may cost more than scanning the table sequentially.

PostgreSQL therefore selected a sequential scan.

### Important Lesson

Creating an index does not force PostgreSQL to use it.

The query planner makes decisions based on estimated execution costs, table statistics, data distribution and the query being executed.

An index is a tool for improving query performance, not a guarantee that every query will become faster.

---

## 12. Estimated Rows vs Actual Rows

Execution plans contain estimated and actual row counts.

For the Research query before indexing:

- Estimated rows: approximately 933.
- Actual rows: 1,000.

After indexing:

- Estimated rows: approximately 960.
- Actual rows: 1,000.

For Engineering:

- Estimated rows: approximately 73,740.
- Actual rows: 74,000.

These estimates were reasonably close to the actual results.

The planner uses statistics to estimate how many records will match a condition.

If estimates are significantly inaccurate, PostgreSQL may choose a less efficient execution plan.

This is one reason why keeping table statistics up to date is important.

---

## 13. Inspecting PostgreSQL Statistics with pg_stats

I inspected planner statistics using:

    SELECT
        attname,
        n_distinct,
        most_common_vals,
        most_common_freqs
    FROM pg_stats
    WHERE schemaname = 'optimization_lab'
    AND tablename = 'employees';

The pg_stats view provides information about the statistical properties of table columns.

Important fields include:

| Field | Meaning |
|---|---|
| attname | Column name |
| n_distinct | Estimated number of distinct values |
| most_common_vals | Most common values in the column |
| most_common_freqs | Estimated frequencies of those values |

The observed department statistics included:

    n_distinct: 4

    most_common_vals:
    {Engineering,HR,Finance,Research}

    most_common_freqs:
    {0.7374,0.15183334,0.101166666,0.0096}

These frequencies are statistical estimates and may differ slightly from the exact generated distribution.

**Observation:** PostgreSQL's statistics identify Engineering as the most common department and Research as the least common department.

---

## 14. Understanding EXPLAIN ANALYZE Output

The practical exercise introduced several important execution-plan fields.

### cost

The estimated cost of a plan operation.

For example:

    cost=11.73..1218.72

These are planner cost estimates, not execution time in milliseconds.

### rows

The estimated number of rows the planner expects an operation to return.

### actual time

The measured execution time for a plan node.

### actual rows

The actual number of rows returned by a plan node.

### Rows Removed by Filter

The number of rows rejected by a filter condition.

### Buffers

Buffer information describes database page activity.

For example:

    Buffers: shared hit=1000 read=3

- shared hit: required pages were found in PostgreSQL's shared buffer cache.
- shared read: pages had to be read into shared buffers.

### Heap Blocks

For a bitmap heap scan, the plan can report the number of heap blocks accessed.

For example:

    Heap Blocks: exact=1000

This describes table blocks accessed, not the number of matching employee records.

---

## 15. Problems Encountered and Solutions

### 15.1 PostgreSQL Peer Authentication Failed

The initial command was:

    psql -U app_user -d employee_management -f queries.sql

It failed because PostgreSQL attempted peer authentication for the local connection.

**Solution:** I switched to a TCP connection and supplied the password:

    psql -h localhost -U app_user -d employee_management -W -f queries.sql

### 15.2 Permission Denied for Database

The TCP connection reached PostgreSQL, but the application role did not have sufficient database permissions to create the exercise schema.

**Solution:** The PostgreSQL administrator granted the required permissions:

    sudo -u postgres psql -c "GRANT CONNECT, CREATE ON DATABASE employee_management TO app_user;"

I then reran the SQL script successfully.

### 15.3 Understanding Why PostgreSQL Ignored an Index

After creating the department index, I expected PostgreSQL to use it for both department queries.

However, it continued using a sequential scan for Engineering.

**Solution:** I examined the department distribution and compared the number of matching rows.

Engineering represented 74% of the table, so a sequential scan was a reasonable planner decision.

This helped me understand that indexes are not automatically beneficial for every query.

---

## 16. Key Lessons Learned

Through this exercise, I learned that:

1. PostgreSQL uses a cost-based query planner.
2. The planner evaluates different execution strategies.
3. Sequential scans can be more efficient for queries returning many rows.
4. Indexes are particularly useful for selective queries.
5. Bitmap scans combine index lookup with table-page retrieval.
6. Data distribution affects query planner decisions.
7. ANALYZE updates statistics used by the planner.
8. pg_stats helps developers understand their data distribution.
9. Estimated and actual rows can be compared to evaluate planner accuracy.
10. EXPLAIN ANALYZE provides information for investigating query performance.
11. BUFFERS provides insight into database page access.
12. Index creation should be based on query patterns and measured performance rather than assumptions.

---

## 17. Assessment

The lesson included a three-question knowledge assessment.

| Question | Correct Answer | Concept |
|---|---|---|
| 1 | B | Index scans or bitmap scans can benefit selective queries |
| 2 | C | Retrieving most of a table through an index can cost more than a sequential scan |
| 3 | B | ANALYZE updates planner statistics |

**Assessment Result: 3/3 — All questions answered correctly.**

---

## 18. Skills Practised

The following practical skills were developed:

- PostgreSQL schema and table management.
- Synthetic data generation with generate_series().
- SQL aggregation and window functions.
- Index creation.
- Query execution-plan analysis.
- Selectivity and data-distribution analysis.
- PostgreSQL statistics inspection.
- Performance comparison.
- Database troubleshooting.
- Understanding cost-based query optimization.

---

## 19. Conclusion

Day 51 expanded my understanding of PostgreSQL query optimization.

I learned that query performance is influenced not only by the existence of indexes but also by the amount and distribution of data being retrieved.

The practical experiment demonstrated that PostgreSQL could use a bitmap-based index scan for Research, which represented only 1% of the table, while choosing a sequential scan for Engineering, which represented 74%.

I also learned how PostgreSQL uses table statistics to estimate query results and how ANALYZE, pg_stats, EXPLAIN ANALYZE and BUFFERS help developers investigate query performance.

This knowledge provides a stronger foundation for building efficient database-backed Go applications.

---

## 20. References and Further Reading

- PostgreSQL Documentation — EXPLAIN: https://www.postgresql.org/docs/current/sql-explain.html
- PostgreSQL Documentation — ANALYZE: https://www.postgresql.org/docs/current/sql-analyze.html
- PostgreSQL Documentation — Planner Statistics: https://www.postgresql.org/docs/current/planner-stats.html
- PostgreSQL Documentation — Using EXPLAIN: https://www.postgresql.org/docs/current/using-explain.html
- PostgreSQL Documentation — Indexes: https://www.postgresql.org/docs/current/indexes.html

---

## 21. Completion Record

| Item | Status |
|---|---|
| Query planner theory | Completed |
| Synthetic dataset creation | Completed |
| Department distribution analysis | Completed |
| Query plan before indexing | Completed |
| Department index creation | Completed |
| Query plan after indexing | Completed |
| Selectivity comparison | Completed |
| PostgreSQL statistics inspection | Completed |
| Knowledge assessment | Passed (3/3) |
| SQL script | Completed |
| README documentation | Completed |
| Git verification | Pending |
| Git commit and push | Pending |

**Week 08 — Day 51: Advanced PostgreSQL Query Optimization**

**Status:** Practical exercise and assessment completed. Git verification, commit and push remain.
