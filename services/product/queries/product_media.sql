
-- name: CreateProductMedia :one

INSERT INTO product.product_media (
    id,
    product_id,
    media_type,
    object_key,
    original_filename,
    content_type,
    size,
    position
)
VALUES (
    gen_random_uuid(),
    $1, $2, $3, $4, $5, $6, $7
)
RETURNING
    id,
    product_id,
    media_type,
    object_key,
    original_filename,
    content_type,
    size,
    position,
    created_at;


-- name: GetProductMediaByProductID :many

SELECT
    id,
    product_id,
    media_type,
    object_key,
    original_filename,
    content_type,
    size,
    position,
    created_at
FROM product.product_media
WHERE product_id = $1
ORDER BY media_type, position, created_at;


-- name: CountProductMediaByType :one

SELECT COUNT(*)
FROM product.product_media
WHERE product_id = $1
  AND media_type = $2;


-- name: DeleteProductMediaByID :execrows

DELETE FROM product.product_media
WHERE product_id = $1
  AND id = $2;
