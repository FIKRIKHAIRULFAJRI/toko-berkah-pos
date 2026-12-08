BEGIN;
CREATE SCHEMA IF NOT EXISTS pos;
SET LOCAL search_path = pos;

CREATE TABLE app_users (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT app_users_pk PRIMARY KEY,
    username varchar(80) NOT NULL,
    username_key varchar(80) GENERATED ALWAYS AS (lower(btrim(username))) STORED
        CONSTRAINT app_users_username_key_uq UNIQUE,
    display_name varchar(120) NOT NULL,
    password_hash text NOT NULL,
    role varchar(16) NOT NULL CONSTRAINT app_users_role_ck CHECK (role IN ('MANAGER','CASHIER')),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE user_sessions (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT user_sessions_pk PRIMARY KEY,
    user_id bigint NOT NULL CONSTRAINT user_sessions_user_fk REFERENCES app_users ON DELETE RESTRICT,
    token_digest bytea NOT NULL CONSTRAINT user_sessions_token_uq UNIQUE
        CONSTRAINT user_sessions_digest_ck CHECK (octet_length(token_digest) = 32),
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL CONSTRAINT user_sessions_expiry_ck CHECK (expires_at > created_at),
    revoked_at timestamptz CONSTRAINT user_sessions_revoked_ck CHECK (revoked_at >= created_at)
);
CREATE INDEX user_sessions_user_expiry_idx ON user_sessions (user_id, expires_at);

CREATE TABLE anonymous_sessions (
    token_digest bytea CONSTRAINT anonymous_sessions_pk PRIMARY KEY
        CONSTRAINT anonymous_sessions_digest_ck CHECK (octet_length(token_digest) = 32),
    expires_at timestamptz NOT NULL
);
CREATE INDEX anonymous_sessions_expiry_idx ON anonymous_sessions (expires_at);

CREATE TABLE account_events (
    id bigint GENERATED ALWAYS AS IDENTITY CONSTRAINT account_events_pk PRIMARY KEY,
    action varchar(24) NOT NULL CONSTRAINT account_events_action_ck CHECK (action IN ('BOOTSTRAP','CREATE','DEACTIVATE')),
    actor_id bigint NOT NULL CONSTRAINT account_events_actor_fk REFERENCES app_users ON DELETE RESTRICT,
    target_user_id bigint NOT NULL CONSTRAINT account_events_target_fk REFERENCES app_users ON DELETE RESTRICT,
    occurred_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
COMMIT;
