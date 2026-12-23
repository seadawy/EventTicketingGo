CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100),
    email VARCHAR(225) UNIQUE,
    verified_at TIMESTAMP NULL,
    password VARCHAR(225)
);