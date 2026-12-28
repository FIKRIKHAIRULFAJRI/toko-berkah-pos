BEGIN;

ALTER TABLE pos.app_users
    ADD COLUMN recovery_pin_hash text,
    ADD COLUMN pin_failed_attempts smallint NOT NULL DEFAULT 0
        CONSTRAINT app_users_pin_attempts_ck CHECK (pin_failed_attempts >= 0),
    ADD COLUMN pin_locked_until timestamptz;

ALTER TABLE pos.account_events
    DROP CONSTRAINT account_events_action_ck,
    ADD CONSTRAINT account_events_action_ck
        CHECK (action IN ('BOOTSTRAP','CREATE','DEACTIVATE','UPDATE','ACTIVATE','DELETE','RESET_PASSWORD'));

COMMIT;
