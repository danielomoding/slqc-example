-- name: Createuser :one
INSERT INTO users(name)
VALUES ($1)
RETURNING id;
-- name: FetchAllUsers :many
SELECT *
FROM users;
-- name: FetchUserById :one
SELECT *
FROM users
WHERE id = $1;