-- name: CreateUser :exec
INSERT INTO users (id, username, email, password, role) 
VALUES ($1, $2, $3, $4, $5);

-- name: GetUserByEmail :one
SELECT id, username, email, password, role, created_at, updated_at 
FROM users 
WHERE email = $1;

-- name: GetUserByID :one
SELECT id, username, email, password, role, created_at, updated_at 
FROM users 
WHERE id = $1;
