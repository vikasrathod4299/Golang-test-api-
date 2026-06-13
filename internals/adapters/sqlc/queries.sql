-- name: Signup :one
-- Insert a new user and return their ID and email
INSERT INTO users (email, password)
VALUES ($1, $2)
RETURNING id, email, created_at;

-- name: GetUserByEmail :one
-- Retrieve a user by their email
SELECT id, email, password,created_at
FROM users
WHERE email = $1;

-- name: GetUserByID :one
-- Retrieve a user by their ID
SELECT id, email, password, created_at
FROM users
WHERE id = $1;
