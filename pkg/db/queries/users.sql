-- name: CreateUser :one
INSERT INTO users (username, email, password_hash, role, active, created_at, updated_at)
VALUES (?, ?, ?, ?, 1, ?, ?)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY username;
