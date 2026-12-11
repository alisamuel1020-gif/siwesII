-- =========================================================
-- DAY 52: POSTGRESQL TRANSACTIONS AND ISOLATION LEVELS
-- Week 08 - Day 3
-- Database: employee_management
-- =========================================================

-- 1. Create a dedicated schema.
CREATE SCHEMA IF NOT EXISTS transaction_lab;

-- 2. Create accounts table.
DROP TABLE IF EXISTS transaction_lab.accounts;

CREATE TABLE transaction_lab.accounts (
    account_id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    account_name VARCHAR(100) NOT NULL,
    balance NUMERIC(12, 2) NOT NULL CHECK (balance >= 0)
);

-- 3. Insert sample accounts.
INSERT INTO transaction_lab.accounts (account_name, balance)
VALUES
    ('Account A', 50000.00),
    ('Account B', 30000.00);

-- 4. Inspect initial balances.
SELECT *
FROM transaction_lab.accounts
ORDER BY account_id;

-- 5. Demonstrate a successful transaction.
BEGIN;

UPDATE transaction_lab.accounts
SET balance = balance - 10000
WHERE account_id = 1;

UPDATE transaction_lab.accounts
SET balance = balance + 10000
WHERE account_id = 2;

COMMIT;

-- 6. Verify balances after commit.
SELECT *
FROM transaction_lab.accounts
ORDER BY account_id;

-- 7. Demonstrate rollback.
BEGIN;

UPDATE transaction_lab.accounts
SET balance = balance - 5000
WHERE account_id = 1;

-- Undo the change.
ROLLBACK;

-- 8. Verify that the rollback restored the balance.
SELECT *
FROM transaction_lab.accounts
ORDER BY account_id;
