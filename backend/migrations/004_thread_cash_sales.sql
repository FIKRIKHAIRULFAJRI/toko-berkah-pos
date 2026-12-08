BEGIN;
ALTER TABLE pos.sale_items
    ALTER COLUMN sale_unit_id DROP NOT NULL,
    DROP CONSTRAINT sale_items_kind_ck,
    ADD CONSTRAINT sale_items_kind_ck CHECK (
        (product_kind='REGULAR' AND sale_unit_id IS NOT NULL) OR
        (product_kind='THREAD' AND sale_unit_id IS NULL)
    );
ALTER TABLE pos.sale_item_stock_lines ADD COLUMN color_name pos.label;
COMMIT;
