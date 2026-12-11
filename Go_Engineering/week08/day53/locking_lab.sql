-- ============================================================
-- DAY 53: PostgreSQL Row-Level Locking and Deadlocks
-- Isolated practical database environment
-- ============================================================

BEGIN;

CREATE SCHEMA IF NOT EXISTS locking_lab;

-- ------------------------------------------------------------
-- 1. Accounts: concurrent balance updates
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS locking_lab.accounts (
    account_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_name VARCHAR(100) NOT NULL UNIQUE,
    balance NUMERIC(12, 2) NOT NULL CHECK (balance >= 0)
);

INSERT INTO locking_lab.accounts (account_name, balance)
VALUES
    ('Alice', 100000.00),
    ('Bob', 50000.00)
ON CONFLICT (account_name) DO NOTHING;

-- ------------------------------------------------------------
-- 2. Jobs: concurrent worker processing with SKIP LOCKED
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS locking_lab.jobs (
    job_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_name VARCHAR(100) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'completed'))
);

INSERT INTO locking_lab.jobs (job_name)
VALUES
    ('Generate monthly report'),
    ('Send customer notifications'),
    ('Process employee records'),
    ('Generate payroll summary')
ON CONFLICT (job_name) DO NOTHING;

-- ------------------------------------------------------------
-- 3. Doctors: concurrent row updates and deadlock practice
-- ------------------------------------------------------------

CREATE TABLE IF NOT EXISTS locking_lab.doctors (
    doctor_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    doctor_name VARCHAR(100) NOT NULL UNIQUE,
    on_call BOOLEAN NOT NULL DEFAULT TRUE
);

INSERT INTO locking_lab.doctors (doctor_name, on_call)
VALUES
    ('Doctor Alpha', TRUE),
    ('Doctor Beta', TRUE)
ON CONFLICT (doctor_name) DO NOTHING;

COMMIT;
