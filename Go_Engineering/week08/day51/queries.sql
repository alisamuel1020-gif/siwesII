-- =========================================================
-- DAY 51: ADVANCED POSTGRESQL QUERY OPTIMIZATION
-- Week 08
-- Database: employee_management
-- =========================================================


-- =========================================================
-- 1. CREATE OPTIMIZATION LABORATORY
-- =========================================================

CREATE SCHEMA IF NOT EXISTS optimization_lab;

DROP TABLE IF EXISTS optimization_lab.employees;

CREATE TABLE optimization_lab.employees (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    employee_code VARCHAR(20) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    department VARCHAR(50) NOT NULL,
    salary NUMERIC(12, 2) NOT NULL,
    employment_status VARCHAR(20) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);


-- =========================================================
-- 2. INSERT 100,000 EMPLOYEE RECORDS
-- =========================================================

INSERT INTO optimization_lab.employees (
    employee_code,
    full_name,
    department,
    salary,
    employment_status,
    created_at
)
SELECT
    'EMP' || LPAD(i::TEXT, 6, '0'),
    'Employee ' || i,

    CASE
        WHEN i % 100 = 0 THEN 'Research'
        WHEN i % 100 BETWEEN 1 AND 10 THEN 'Finance'
        WHEN i % 100 BETWEEN 11 AND 25 THEN 'HR'
        ELSE 'Engineering'
    END,

    30000 + (i % 70000),

    CASE
        WHEN i % 5 = 0 THEN 'inactive'
        ELSE 'active'
    END,

    CURRENT_TIMESTAMP - (
        (i % 365) * INTERVAL '1 day'
    )

FROM generate_series(1, 100000) AS i;


-- =========================================================
-- 3. INSPECT DATA DISTRIBUTION
-- =========================================================

SELECT
    department,
    COUNT(*) AS total_employees,
    ROUND(
        COUNT(*) * 100.0 /
        SUM(COUNT(*)) OVER (),
        2
    ) AS percentage
FROM optimization_lab.employees
GROUP BY department
ORDER BY total_employees DESC;


-- =========================================================
-- 4. UPDATE TABLE STATISTICS
-- =========================================================

ANALYZE optimization_lab.employees;


-- =========================================================
-- 5. QUERY PERFORMANCE BEFORE INDEXING
-- =========================================================

-- Rare department: Research

EXPLAIN (ANALYZE, BUFFERS)
SELECT *
FROM optimization_lab.employees
WHERE department = 'Research';


-- Common department: Engineering

EXPLAIN (ANALYZE, BUFFERS)
SELECT *
FROM optimization_lab.employees
WHERE department = 'Engineering';


-- =========================================================
-- 6. CREATE DEPARTMENT INDEX
-- =========================================================

CREATE INDEX idx_optimization_department
ON optimization_lab.employees(department);


-- =========================================================
-- 7. UPDATE STATISTICS AFTER INDEXING
-- =========================================================

ANALYZE optimization_lab.employees;


-- =========================================================
-- 8. QUERY PERFORMANCE AFTER INDEXING
-- =========================================================

-- Rare department

EXPLAIN (ANALYZE, BUFFERS)
SELECT *
FROM optimization_lab.employees
WHERE department = 'Research';


-- Common department

EXPLAIN (ANALYZE, BUFFERS)
SELECT *
FROM optimization_lab.employees
WHERE department = 'Engineering';


-- =========================================================
-- 9. INSPECT POSTGRESQL COLUMN STATISTICS
-- =========================================================

SELECT
    attname,
    n_distinct,
    most_common_vals,
    most_common_freqs
FROM pg_stats
WHERE schemaname = 'optimization_lab'
AND tablename = 'employees';


-- =========================================================
-- END OF DAY 51 EXERCISE
-- =========================================================
