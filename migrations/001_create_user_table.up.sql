CREATE TABLE users (
    `id` BIGSERIAL PRIMARY,
    `name` VARCHAR(100),
    `email` VARCHAR(225),
    `verifed_at` DATETIME NULL,
    `password` VARCHAR(225),
)