BEGIN;
SET LOCAL search_path = pos;
ALTER TABLE sales
    DROP CONSTRAINT sales_method_ck, DROP CONSTRAINT sales_status_ck,
    ALTER COLUMN confirmed_at DROP NOT NULL, ALTER COLUMN confirmed_at DROP DEFAULT,
    ALTER COLUMN confirmed_by DROP NOT NULL, ALTER COLUMN confirmer_name DROP NOT NULL,
    ADD COLUMN sender_name varchar(160), ADD COLUMN bank_reference varchar(120),
    ADD CONSTRAINT sales_method_ck CHECK(method IN ('CASH','TRANSFER')),
    ADD CONSTRAINT sales_status_ck CHECK(status IN ('SUCCESS','PENDING_CONFIRMATION','CANCELLED')),
    ADD CONSTRAINT sales_confirmation_ck CHECK (
        (confirmed_at IS NULL)=(confirmed_by IS NULL) AND (confirmed_at IS NULL)=(confirmer_name IS NULL)
        AND (method<>'CASH' OR confirmed_at IS NOT NULL)
        AND (status<>'SUCCESS' OR confirmed_at IS NOT NULL)
        AND (status<>'PENDING_CONFIRMATION' OR confirmed_at IS NULL)),
    ADD CONSTRAINT sales_bank_ck CHECK (
        (method='TRANSFER' AND confirmed_at IS NOT NULL AND nullif(btrim(sender_name),'') IS NOT NULL
          AND nullif(btrim(bank_reference),'') IS NOT NULL AND bank_reference=btrim(bank_reference))
        OR ((method='CASH' OR confirmed_at IS NULL) AND sender_name IS NULL AND bank_reference IS NULL));
CREATE UNIQUE INDEX sales_bank_reference_uq ON sales(bank_reference COLLATE "C") WHERE bank_reference IS NOT NULL;
CREATE INDEX sales_pending_idx ON sales(created_at,id) WHERE method='TRANSFER' AND status='PENDING_CONFIRMATION';
CREATE TABLE sale_cancellations (
    sale_id bigint CONSTRAINT sale_cancellations_pk PRIMARY KEY CONSTRAINT sale_cancellations_sale_fk REFERENCES sales ON DELETE RESTRICT,
    previous_status varchar(24) NOT NULL CONSTRAINT sale_cancellations_status_ck CHECK(previous_status IN ('PENDING_CONFIRMATION','SUCCESS')),
    cancelled_at timestamptz NOT NULL DEFAULT statement_timestamp(),
    cancelled_by bigint NOT NULL CONSTRAINT sale_cancellations_actor_fk REFERENCES app_users ON DELETE RESTRICT,
    canceller_name varchar(120) NOT NULL,
    reason varchar(500) CONSTRAINT sale_cancellations_reason_ck CHECK(previous_status<>'SUCCESS' OR nullif(btrim(reason),'') IS NOT NULL)
);
ALTER TABLE stock_events DROP CONSTRAINT stock_events_kind_ck, DROP CONSTRAINT stock_events_source_ck,
    ADD CONSTRAINT stock_events_kind_ck CHECK(kind IN ('OPENING','RECEIPT','ADJUSTMENT','SALE','SALE_REVERSAL')),
    ADD CONSTRAINT stock_events_source_ck CHECK((kind IN ('SALE','SALE_REVERSAL'))=(sale_id IS NOT NULL));
COMMIT;
