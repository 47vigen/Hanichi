-- name: CreateUser :one
INSERT INTO users (email, name, password_hash)
VALUES ($1, $2, $3)
RETURNING id, email, name, created_at, onboarded_at;

-- name: GetUserByEmail :one
SELECT id, email, name, password_hash, created_at, onboarded_at, avatar_key
FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT id, email, name, created_at, onboarded_at
FROM users
WHERE id = $1;
