-- +goose Up
ALTER TABLE product.product_media ALTER COLUMN original_filename SET NOT NULL;

-- +goose Down
ALTER TABLE product.product_media ALTER COLUMN original_filename SET NULL;
