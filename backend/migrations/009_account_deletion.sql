BEGIN;
ALTER TABLE pos.app_users ADD COLUMN deleted_at timestamptz,
    ADD CONSTRAINT app_users_deleted_inactive_ck CHECK (deleted_at IS NULL OR NOT is_active);
ALTER TABLE pos.account_events DROP CONSTRAINT account_events_action_ck,
    ADD CONSTRAINT account_events_action_ck CHECK (action IN ('BOOTSTRAP','CREATE','DEACTIVATE','UPDATE','ACTIVATE','DELETE'));
COMMIT;
