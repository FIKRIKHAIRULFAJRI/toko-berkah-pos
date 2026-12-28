BEGIN;
ALTER TABLE pos.sales
    ADD COLUMN bank_name varchar(160),
    ADD COLUMN account_or_phone varchar(120),
    DROP CONSTRAINT sales_bank_ck,
    ADD CONSTRAINT sales_bank_ck CHECK (
        (method = 'TRANSFER' AND confirmed_at IS NOT NULL
            AND nullif(btrim(sender_name), '') IS NOT NULL AND (
                (nullif(btrim(bank_reference), '') IS NOT NULL AND bank_reference = btrim(bank_reference)
                    AND bank_name IS NULL AND account_or_phone IS NULL)
                OR (bank_reference IS NULL AND nullif(btrim(bank_name), '') IS NOT NULL
                    AND nullif(btrim(account_or_phone), '') IS NOT NULL)))
        OR ((method = 'CASH' OR confirmed_at IS NULL) AND sender_name IS NULL
            AND bank_reference IS NULL AND bank_name IS NULL AND account_or_phone IS NULL));
COMMIT;
