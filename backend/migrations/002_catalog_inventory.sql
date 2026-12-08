BEGIN;
SET LOCAL search_path = pos;

CREATE DOMAIN qty AS numeric CONSTRAINT qty_range_ck CHECK (
    VALUE > -1000000000000 AND VALUE < 1000000000000 AND VALUE = trunc(VALUE, 6));
CREATE DOMAIN factor AS qty CONSTRAINT factor_positive_ck CHECK (VALUE > 0);
CREATE DOMAIN unit_price AS qty CONSTRAINT unit_price_positive_ck CHECK (VALUE > 0);
CREATE DOMAIN label AS varchar(80) CONSTRAINT label_nonempty_ck CHECK (btrim(VALUE) <> '');

CREATE TABLE products (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT products_pk PRIMARY KEY,
    name varchar(160) NOT NULL CONSTRAINT products_name_ck CHECK (btrim(name) <> ''),
    kind varchar(12) NOT NULL CONSTRAINT products_kind_ck CHECK (kind IN ('REGULAR','THREAD')),
    is_active boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT products_id_kind_uq UNIQUE (id, kind)
);
CREATE INDEX products_active_name_idx ON products (lower(name), id) WHERE is_active;

CREATE TABLE product_sale_units (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT product_sale_units_pk PRIMARY KEY,
    product_id bigint NOT NULL,
    product_kind varchar(12) NOT NULL DEFAULT 'REGULAR' CONSTRAINT sale_units_kind_ck CHECK (product_kind='REGULAR'),
    label label NOT NULL,
    label_key label GENERATED ALWAYS AS (lower(btrim(label))) STORED NOT NULL,
    price unit_price NOT NULL,
    stock_factor factor NOT NULL,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sale_units_product_fk FOREIGN KEY(product_id,product_kind) REFERENCES products(id,kind) ON DELETE RESTRICT,
    CONSTRAINT sale_units_label_uq UNIQUE(product_id,label_key),
    CONSTRAINT sale_units_product_id_uq UNIQUE(id,product_id)
);

CREATE TABLE stock_items (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT stock_items_pk PRIMARY KEY,
    product_id bigint NOT NULL,
    product_kind varchar(12) NOT NULL,
    base_unit label NOT NULL,
    color_name label,
    color_key label GENERATED ALWAYS AS (lower(btrim(color_name))) STORED,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT stock_items_kind_color_ck CHECK ((product_kind='THREAD') = (color_name IS NOT NULL)),
    CONSTRAINT stock_items_product_fk FOREIGN KEY(product_id,product_kind) REFERENCES products(id,kind) ON DELETE RESTRICT,
    CONSTRAINT stock_items_product_id_uq UNIQUE(id,product_id)
);
CREATE UNIQUE INDEX stock_items_regular_uq ON stock_items(product_id) WHERE product_kind='REGULAR';
CREATE UNIQUE INDEX stock_items_color_uq ON stock_items(product_id,color_key) WHERE product_kind='THREAD';

CREATE TABLE stock_balances (
    stock_item_id bigint CONSTRAINT stock_balances_pk PRIMARY KEY
        CONSTRAINT stock_balances_item_fk REFERENCES stock_items ON DELETE RESTRICT,
    quantity qty NOT NULL DEFAULT 0 CONSTRAINT stock_balances_qty_ck CHECK (quantity>=0),
    revision bigint NOT NULL DEFAULT 0 CONSTRAINT stock_balances_revision_ck CHECK (revision>=0),
    opening_set_at timestamptz,
    opening_set_by bigint CONSTRAINT stock_balances_actor_fk REFERENCES app_users ON DELETE RESTRICT,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT stock_balances_opening_ck CHECK ((opening_set_at IS NULL) = (opening_set_by IS NULL))
);
CREATE TABLE stock_events (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT stock_events_pk PRIMARY KEY,
    kind varchar(24) NOT NULL CONSTRAINT stock_events_kind_ck CHECK (kind IN ('OPENING','RECEIPT','ADJUSTMENT')),
    actor_id bigint NOT NULL CONSTRAINT stock_events_actor_fk REFERENCES app_users ON DELETE RESTRICT,
    occurred_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    reason varchar(500),
    CONSTRAINT stock_events_reason_ck CHECK (kind <> 'ADJUSTMENT' OR nullif(btrim(reason),'') IS NOT NULL)
);
CREATE TABLE stock_movements (
    event_id bigint NOT NULL CONSTRAINT stock_movements_event_fk REFERENCES stock_events ON DELETE RESTRICT,
    stock_item_id bigint NOT NULL CONSTRAINT stock_movements_item_fk REFERENCES stock_items ON DELETE RESTRICT,
    delta qty NOT NULL CONSTRAINT stock_movements_delta_ck CHECK (delta<>0),
    balance_before qty NOT NULL,
    balance_after qty NOT NULL,
    base_unit label NOT NULL,
    CONSTRAINT stock_movements_pk PRIMARY KEY (event_id,stock_item_id),
    CONSTRAINT stock_movements_balance_ck CHECK (balance_before>=0 AND balance_after>=0 AND balance_after=balance_before+delta)
);
CREATE INDEX stock_movements_item_event_idx ON stock_movements(stock_item_id,event_id DESC);

CREATE TABLE idempotency_records (
    actor_id bigint NOT NULL CONSTRAINT idempotency_actor_fk REFERENCES app_users ON DELETE RESTRICT,
    operation varchar(40) NOT NULL,
    request_key uuid NOT NULL,
    request_digest bytea NOT NULL CONSTRAINT idempotency_digest_ck CHECK(octet_length(request_digest)=32),
    created_at timestamptz NOT NULL DEFAULT now(),
    response_status smallint,
    response_body jsonb,
    stock_event_id bigint CONSTRAINT idempotency_event_fk REFERENCES stock_events ON DELETE RESTRICT,
    CONSTRAINT idempotency_pk PRIMARY KEY(actor_id,operation,request_key)
);
CREATE FUNCTION pos.require_operation_result() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT FROM pos.idempotency_records
        WHERE actor_id=NEW.actor_id AND operation=NEW.operation AND request_key=NEW.request_key
        AND (response_status IS NULL OR response_body IS NULL)) THEN
        RAISE EXCEPTION 'idempotency result missing' USING ERRCODE='23514';
    END IF;
    RETURN NULL;
END;
$$;
CREATE CONSTRAINT TRIGGER idempotency_complete_ck AFTER INSERT OR UPDATE ON idempotency_records
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION pos.require_operation_result();
COMMIT;
