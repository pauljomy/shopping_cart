-- +goose Up
CREATE TABLE products (
    id          SERIAL PRIMARY KEY,
    name        TEXT           NOT NULL,
    description TEXT           NOT NULL,
    price       NUMERIC(10,2)  NOT NULL,
    quantity    INTEGER        NOT NULL,
    category    TEXT           NOT NULL,
    rating      NUMERIC(3,1)   NOT NULL,
    image_data  BYTEA          NOT NULL,
    image_type  TEXT           NOT NULL DEFAULT 'image/png'
);

-- +goose Down
DROP TABLE products;
