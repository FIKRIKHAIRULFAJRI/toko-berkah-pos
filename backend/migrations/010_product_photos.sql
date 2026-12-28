BEGIN;
CREATE TABLE pos.product_photos (
    product_id bigint PRIMARY KEY REFERENCES pos.products(id) ON DELETE CASCADE,
    jpeg bytea NOT NULL CHECK (octet_length(jpeg) BETWEEN 1 AND 1048576),
    revision bigint NOT NULL DEFAULT 1
);
COMMIT;
