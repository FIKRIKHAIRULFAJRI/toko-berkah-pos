BEGIN;
-- Corrections replace sale lines. Retain just the product identity so removal of
-- the last line cannot make a previously sold product eligible for deletion.
CREATE TABLE pos.replaced_sale_products (
    product_id bigint PRIMARY KEY REFERENCES pos.products(id) ON DELETE RESTRICT,
    legacy_uncertain boolean NOT NULL DEFAULT false
);
LOCK TABLE pos.sale_items IN SHARE ROW EXCLUSIVE MODE;
-- Old corrections did not retain their removed lines. Protect products that
-- already existed when the last such correction was recorded.
INSERT INTO pos.replaced_sale_products(product_id, legacy_uncertain)
SELECT id, true FROM pos.products WHERE created_at <= (
    SELECT max(created_at) FROM pos.idempotency_records WHERE operation='SALE_UPDATE_ITEMS'
);
CREATE FUNCTION pos.remember_replaced_product() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO pos.replaced_sale_products(product_id) VALUES (OLD.product_id)
    ON CONFLICT DO NOTHING;
    RETURN OLD;
END;
$$;
CREATE TRIGGER remember_replaced_product BEFORE DELETE ON pos.sale_items
FOR EACH ROW EXECUTE FUNCTION pos.remember_replaced_product();
COMMIT;
