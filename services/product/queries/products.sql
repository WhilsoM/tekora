-- name: GetProducts :many

SELECT
    p.id,
    p.name,
    p.price,
    COALESCE(main_image.object_key, '') AS main_image_key
FROM product.products p

LEFT JOIN LATERAL (
    SELECT
        pm.object_key
    FROM product.product_media pm
    WHERE pm.product_id = p.id
      AND pm.media_type = 'image'
    ORDER BY
        pm.position ASC,
        pm.created_at ASC,
        pm.id ASC
    LIMIT 1
) AS main_image ON TRUE

ORDER BY p.id DESC;


-- name: GetProductByID :one
SELECT
    id,
    name,
    price,
    category,
    stock,
    created_at,
    updated_at
FROM product.products
WHERE id = $1;


-- name: DeleteProductByID :execrows
DELETE FROM product.products
WHERE id = $1;


-- name: CreateProduct :one
INSERT INTO product.products (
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
UPDATE product.products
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
