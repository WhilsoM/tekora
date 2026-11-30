-- name: GetUserByPhone :one
SELECT
    id,
    phone_number,
    full_name,
    address,
    created_at
FROM users.users
WHERE phone_number = $1;


-- name: GetUserByID :one
SELECT
    id,
    phone_number,
    full_name,
    address,
    created_at
FROM users.users
WHERE id = $1;


-- name: CreateUser :one
INSERT INTO users.users (
    phone_number,
    full_name
)
VALUES ($1, $2)
RETURNING
    id,
    phone_number,
    full_name,
    address,
    created_at;


-- name: UpdateUserByID :one
UPDATE users.users
SET
    phone_number = COALESCE(sqlc.narg('phone_number')::varchar, phone_number),
    full_name = COALESCE(sqlc.narg('full_name')::varchar, full_name),
    address = COALESCE(sqlc.narg('address')::varchar, address)
WHERE id = sqlc.arg('id')
RETURNING
    id,
    phone_number,
    full_name,
    address,
    created_at;


-- name: DeleteUser :execrows
DELETE FROM users.users
WHERE id = $1;
