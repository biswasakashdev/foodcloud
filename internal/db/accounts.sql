-- Active: 1795530485205@@127.0.0.1@5432@swiftmart_accounts_test

DROP TABLE IF EXISTS users;

CREATE TABLE users (
    id VARCHAR(50) PRIMARY KEY,
    email VARCHAR(100) NOT NULL UNIQUE,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    hashed_password VARCHAR(100) NOT NULL,
    account_locked BOOLEAN NOT NULL,
    created_at DATE NOT NULL,
    updated_at DATE NOT NULL,
    avatar VARCHAR(300)
);

CREATE TABLE shops (
    id VARCHAR(50) PRIMARY KEY,
    shop_name VARCHAR(50) NOT NULL,
    owner_id VARCHAR(100) NOT NULL,
    created_on DATE NOT NULL,
    UNIQUE (owner_id, shop_name),
    FOREIGN KEY (owner_id) REFERENCES users (id) ON DELETE CASCADE
);