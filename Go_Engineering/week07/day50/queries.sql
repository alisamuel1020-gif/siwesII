-- =========================================================
-- DAY 50: POSTGRESQL INDEXING AND QUERY OPTIMIZATION
-- Week 07 - Final Day
-- Database: employee_management
-- =========================================================


-- 1. Inspect existing employee records
SELECT *
FROM employees
LIMIT 10;


-- 2. Count employee records
SELECT COUNT(*) AS total_employees
FROM employees;


-- 3. Inspect existing indexes
SELECT
    indexname,
    indexdef
FROM pg_indexes
WHERE tablename = 'employees'
ORDER BY indexname;


-- 4. Examine a primary-key lookup
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE id = 'EMP15000';


-- 5. Temporarily disable Sequential Scans
-- This is an experiment to observe index-based execution.
SET enable_seqscan = OFF;

EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE id = 'EMP15000';

-- Restore the normal planner setting.
SET enable_seqscan = ON;


-- 6. Insert 10,000 additional employees
-- ON CONFLICT prevents duplicate IDs if this script is rerun.
INSERT INTO employees (id, name, department, age, department_id)
SELECT
    'EMP' || LPAD(gs::TEXT, 5, '0'),
    'Employee ' || gs,
    d.department_name,
    20 + (gs % 25)::INTEGER,
    d.department_id
FROM generate_series(10000, 19999) AS gs
CROSS JOIN LATERAL (
    SELECT department_name, department_id
    FROM departments
    ORDER BY department_id
    LIMIT 1
    OFFSET ((gs - 10000) % 3)
) AS d
ON CONFLICT (id) DO NOTHING;


-- 7. Confirm the total number of employees
SELECT COUNT(*) AS total_employees
FROM employees;


-- 8. Examine employee distribution by department
SELECT
    department,
    COUNT(*) AS employee_count
FROM employees
GROUP BY department
ORDER BY department;


-- 9. Examine department-filter query execution
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE department = 'Engineering';


-- 10. Remove the age index temporarily
-- This allows the next query to demonstrate execution before indexing.
DROP INDEX IF EXISTS idx_employees_age;


-- 11. Examine age-filter execution before creating the index
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE age = 30;


-- 12. Create a single-column index on age
CREATE INDEX idx_employees_age
ON employees(age);


-- 13. Examine age-filter execution after creating the index
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE age = 30;


-- 14. Examine primary-key lookup again
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE id = 'EMP15000';


-- 15. Create a composite index on department and age
CREATE INDEX IF NOT EXISTS idx_employees_department_age
ON employees(department, age);


-- 16. Examine a query filtering by both indexed columns
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE department = 'Engineering'
AND age = 30;


-- 17. Examine a query filtering by the leading column
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE department = 'Engineering';


-- 18. Examine a query filtering by age alone
-- The standalone age index can support this query.
EXPLAIN ANALYZE
SELECT *
FROM employees
WHERE age = 30;


-- 19. Inspect all employee indexes
SELECT
    indexname,
    indexdef
FROM pg_indexes
WHERE tablename = 'employees'
ORDER BY indexname;


-- 20. Confirm the Sequential Scan setting
SHOW enable_seqscan;


-- =========================================================
-- END OF DAY 50 SQL EXERCISES
-- =========================================================
