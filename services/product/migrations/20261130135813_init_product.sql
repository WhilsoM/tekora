
-- +goose Up

CREATE SCHEMA IF NOT EXISTS product;

CREATE TABLE product.products (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(300) NOT NULL,
    price INT NOT NULL,
    category VARCHAR(100) NOT NULL,
    stock INT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE product.product_images (
    id UUID PRIMARY KEY,
    product_id BIGINT NOT NULL,
    object_key TEXT NOT NULL UNIQUE,
    original_filename TEXT,
    content_type TEXT,
    size BIGINT,
    uploaded_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_product_images_product
        FOREIGN KEY (product_id)
        REFERENCES product.products(id)
        ON DELETE CASCADE
);

CREATE INDEX idx_product_images_product_id
    ON product.product_images(product_id);

-- +goose Down

DROP TABLE IF EXISTS product.product_images;

DROP TABLE IF EXISTS product.products;
