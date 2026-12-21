-- Demo Bank Banking Database Schema
-- PostgreSQL 16

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL PRIMARY KEY,
    first_name    VARCHAR(100) NOT NULL,
    last_name     VARCHAR(100) NOT NULL,
    email         VARCHAR(255) NOT NULL UNIQUE,
    ssn           VARCHAR(20)  NOT NULL,
    phone         VARCHAR(30)  NOT NULL,
    address       TEXT         NOT NULL,
    salary        DECIMAL(12,2) NOT NULL,
    department    VARCHAR(100),
    hire_date     DATE,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS accounts (
    id              SERIAL PRIMARY KEY,
    account_number  VARCHAR(30)   NOT NULL UNIQUE,
    balance         DECIMAL(15,2) NOT NULL DEFAULT 0.00,
    currency        VARCHAR(3)    NOT NULL DEFAULT 'PEN',
    account_type    VARCHAR(20)   NOT NULL DEFAULT 'savings',
    owner_id        INTEGER       NOT NULL REFERENCES users(id),
    status          VARCHAR(20)   NOT NULL DEFAULT 'active',
    created_at      TIMESTAMPTZ   DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_department ON users(department);
CREATE INDEX IF NOT EXISTS idx_accounts_owner ON accounts(owner_id);
CREATE INDEX IF NOT EXISTS idx_accounts_status ON accounts(status);
