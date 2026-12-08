BEGIN;
SET LOCAL search_path = pos;

CREATE DOMAIN idr AS bigint CONSTRAINT idr_range_ck CHECK (VALUE BETWEEN 1 AND 999999999999999);

CREATE TABLE sales (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT sales_pk PRIMARY KEY,
    sale_number varchar(40) NOT NULL CONSTRAINT sales_number_uq UNIQUE,
    method varchar(12) NOT NULL CONSTRAINT sales_method_ck CHECK (method='CASH'),
    status varchar(24) NOT NULL CONSTRAINT sales_status_ck CHECK (status='SUCCESS'),
    revision integer NOT NULL DEFAULT 1 CONSTRAINT sales_revision_ck CHECK (revision>0),
    total_idr idr NOT NULL,
    created_by bigint NOT NULL CONSTRAINT sales_creator_fk REFERENCES app_users ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    confirmed_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    confirmed_by bigint NOT NULL CONSTRAINT sales_confirmer_fk REFERENCES app_users ON DELETE RESTRICT,
    confirmer_name varchar(120) NOT NULL,
    CONSTRAINT sales_number_ck CHECK (sale_number='TB-' || id::text)
);
CREATE INDEX sales_created_idx ON sales(created_at DESC,id DESC);

CREATE TABLE sale_items (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT sale_items_pk PRIMARY KEY,
    sale_id bigint NOT NULL CONSTRAINT sale_items_sale_fk REFERENCES sales ON DELETE RESTRICT,
    line_no integer NOT NULL CONSTRAINT sale_items_line_ck CHECK (line_no>0),
    product_id bigint NOT NULL,
    product_kind varchar(12) NOT NULL CONSTRAINT sale_items_kind_ck CHECK (product_kind='REGULAR'),
    sale_unit_id bigint NOT NULL,
    product_name varchar(160) NOT NULL,
    sale_unit_label label NOT NULL,
    quantity_sold qty NOT NULL CONSTRAINT sale_items_quantity_ck CHECK(quantity_sold>0),
    unit_price unit_price NOT NULL,
    subtotal_idr idr NOT NULL CONSTRAINT sale_items_subtotal_ck CHECK(subtotal_idr=round(quantity_sold*unit_price)),
    CONSTRAINT sale_items_line_uq UNIQUE(sale_id,line_no),
    CONSTRAINT sale_items_product_uq UNIQUE(id,product_id),
    CONSTRAINT sale_items_product_fk FOREIGN KEY(product_id,product_kind) REFERENCES products(id,kind) ON DELETE RESTRICT,
    CONSTRAINT sale_items_unit_fk FOREIGN KEY(sale_unit_id,product_id) REFERENCES product_sale_units(id,product_id) ON DELETE RESTRICT
);
CREATE TABLE sale_item_stock_lines (
    sale_item_id bigint NOT NULL,
    product_id bigint NOT NULL,
    stock_item_id bigint NOT NULL,
    base_unit label NOT NULL,
    sale_quantity qty NOT NULL CONSTRAINT stock_lines_quantity_ck CHECK(sale_quantity>0),
    stock_factor factor NOT NULL,
    stock_quantity qty NOT NULL CONSTRAINT stock_lines_conversion_ck CHECK(stock_quantity=sale_quantity*stock_factor),
    CONSTRAINT stock_lines_pk PRIMARY KEY(sale_item_id,stock_item_id),
    CONSTRAINT stock_lines_item_fk FOREIGN KEY(sale_item_id,product_id) REFERENCES sale_items(id,product_id) ON DELETE RESTRICT,
    CONSTRAINT stock_lines_stock_fk FOREIGN KEY(stock_item_id,product_id) REFERENCES stock_items(id,product_id) ON DELETE RESTRICT
);
CREATE INDEX stock_lines_stock_idx ON sale_item_stock_lines(stock_item_id,sale_item_id);

ALTER TABLE stock_events
    ADD COLUMN sale_id bigint CONSTRAINT stock_events_sale_fk REFERENCES sales ON DELETE RESTRICT,
    DROP CONSTRAINT stock_events_kind_ck,
    ADD CONSTRAINT stock_events_kind_ck CHECK (kind IN ('OPENING','RECEIPT','ADJUSTMENT','SALE')),
    ADD CONSTRAINT stock_events_source_ck CHECK ((kind='SALE')=(sale_id IS NOT NULL));
CREATE UNIQUE INDEX stock_events_sale_kind_uq ON stock_events(sale_id,kind) WHERE sale_id IS NOT NULL;
ALTER TABLE idempotency_records ADD COLUMN sale_id bigint CONSTRAINT idempotency_sale_fk REFERENCES sales ON DELETE RESTRICT;
COMMIT;
