-- +goose Up

ALTER TABLE product.product_images
RENAME TO product_media;

ALTER TABLE product.product_media
RENAME CONSTRAINT fk_product_images_product
TO fk_product_media_product;

ALTER TABLE product.product_media
ADD COLUMN media_type TEXT NOT NULL DEFAULT 'image'
CHECK (media_type IN ('image', 'video'));

ALTER TABLE product.product_media
ALTER COLUMN content_type SET NOT NULL;

ALTER TABLE product.product_media
ALTER COLUMN size SET NOT NULL;

ALTER TABLE product.product_media
ADD COLUMN position SMALLINT NOT NULL DEFAULT 0
CHECK (position >= 0);

DROP INDEX IF EXISTS product.idx_product_images_product_id;

CREATE INDEX idx_product_media_product_type_position
ON product.product_media(product_id, media_type, position);


-- +goose Down

DROP INDEX IF EXISTS product.idx_product_media_product_type_position;

ALTER TABLE product.product_media
DROP COLUMN position;

ALTER TABLE product.product_media
DROP COLUMN media_type;

ALTER TABLE product.product_media
ALTER COLUMN content_type DROP NOT NULL;

ALTER TABLE product.product_media
ALTER COLUMN size DROP NOT NULL;

ALTER TABLE product.product_media
RENAME CONSTRAINT fk_product_media_product
TO fk_product_images_product;

ALTER TABLE product.product_media
RENAME TO product_images;

CREATE INDEX idx_product_images_product_id
ON product.product_images(product_id);
