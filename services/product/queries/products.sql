-- name: GetProducts :many
SELECT id, name, price
FROM products
ORDER BY id DESC;


-- name: GetProductByID :one
SELECT
    id,
    name,
    price,
    category,
    stock,
    created_at,
    updated_at
FROM products
WHERE id = $1;


-- name: DeleteProductByID :execrows
DELETE FROM products
WHERE id = $1;


-- name: CreateProduct :one
INSERT INTO products (
    name,
    price,
    category,
    stock
)
VALUES ($1, $2, $3, $4)
RETURNING
    id,
    name,
    price,
    category,
    stock,
    created_at,
    updated_at;


-- name: UpdateProductByID :one
UPDATE products
SET
    name = COALESCE(sqlc.narg('name')::varchar, name),
    price = COALESCE(sqlc.narg('price')::integer, price),
    category = COALESCE(sqlc.narg('category')::varchar, category),
    stock = COALESCE(sqlc.narg('stock')::integer, stock),
    updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING
    id,
    name,
    price,
    category,
    stock,
    created_at,
    updated_at;
