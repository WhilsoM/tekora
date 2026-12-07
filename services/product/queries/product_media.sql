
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
WHERE product_id = $1 AND id = $2;

-- name: GetProductByIDWithMedia :many

SELECT
    p.id,
    p.name,
    p.price,
    p.category,
    p.stock,
    p.created_at,
    p.updated_at,

    COALESCE(
        pm.id,
        '00000000-0000-0000-0000-000000000000'::uuid
    ) AS media_id,

    COALESCE(pm.media_type, '') AS media_type,
    COALESCE(pm.object_key, '') AS object_key,
    COALESCE(pm.original_filename, '') AS original_filename,
    COALESCE(pm.content_type, '') AS content_type,
    COALESCE(pm.size, 0)::BIGINT AS media_size,
    COALESCE(pm.position, 0)::SMALLINT AS media_position,
    COALESCE(pm.created_at, p.created_at) AS media_created_at

FROM product.products p

LEFT JOIN product.product_media pm
    ON pm.product_id = p.id

WHERE p.id = $1

ORDER BY
    pm.media_type,
    pm.position,
    pm.created_at,
    pm.id;
