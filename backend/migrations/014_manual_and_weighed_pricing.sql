BEGIN;
SET LOCAL search_path = pos;

ALTER TABLE products
    ADD COLUMN pricing_mode varchar(12) NOT NULL DEFAULT 'FIXED';

UPDATE products
    SET pricing_mode = 'WEIGHED'
    WHERE kind = 'THREAD';

ALTER TABLE products
    ADD CONSTRAINT products_pricing_mode_ck CHECK (
        (kind = 'REGULAR' AND pricing_mode = 'FIXED') OR
        (kind = 'THREAD' AND pricing_mode IN ('WEIGHED', 'MANUAL'))
    );

ALTER TABLE stock_items
    DROP CONSTRAINT stock_items_kind_color_ck,
    ADD CONSTRAINT stock_items_kind_color_ck CHECK (
        (product_kind = 'REGULAR' AND color_name IS NULL) OR
        (product_kind = 'THREAD')
    );

DROP INDEX IF EXISTS stock_items_color_uq;
CREATE UNIQUE INDEX stock_items_color_uq ON stock_items(product_id, color_key)
    WHERE product_kind = 'THREAD' AND color_name IS NOT NULL;
CREATE UNIQUE INDEX stock_items_thread_single_uq ON stock_items(product_id)
    WHERE product_kind = 'THREAD' AND color_name IS NULL;

ALTER TABLE sale_items
    ADD COLUMN weighed_kg qty CONSTRAINT sale_items_weighed_kg_ck CHECK (weighed_kg IS NULL OR weighed_kg > 0),
    DROP CONSTRAINT sale_items_subtotal_ck,
    ADD CONSTRAINT sale_items_subtotal_ck CHECK (
        product_kind = 'THREAD' OR subtotal_idr = round(quantity_sold * unit_price)
    );

COMMIT;
