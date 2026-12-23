-- Active: 1794497145305@@127.0.0.1@5432@listing_app

CREATE TABLE IF NOT EXISTS listings (
    id VARCHAR(255) PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT NOT NULL,
    price NUMERIC(10, 2) NOT NULL,
    city TEXT NOT NULL
);
