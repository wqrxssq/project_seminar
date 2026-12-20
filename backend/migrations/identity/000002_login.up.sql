-- Phone login: users, one-time codes, sessions, devices.
-- Secrets are stored hashed (ADR 0011).

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    phone text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_phone_key UNIQUE (phone),
    CONSTRAINT users_phone_e164 CHECK (phone ~ '^\+[1-9][0-9]{7,14}$')
);

CREATE TABLE sign_in_codes (
    phone text PRIMARY KEY,
    code_hash text NOT NULL,
    expires_at timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    sent_at timestamptz NOT NULL DEFAULT now(),
    consumed_at timestamptz,
    send_count integer NOT NULL DEFAULT 1,
    window_started_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sign_in_codes_attempts CHECK (attempts >= 0 AND attempts <= 5),
    CONSTRAINT sign_in_codes_send_count CHECK (send_count >= 1),
    CONSTRAINT sign_in_codes_hash CHECK (code_hash <> '')
);

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id),
    refresh_hash text NOT NULL,
    prev_refresh_hash text,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT sessions_refresh_hash_key UNIQUE (refresh_hash),
    CONSTRAINT sessions_prev_refresh_hash_key UNIQUE (prev_refresh_hash),
    CONSTRAINT sessions_refresh_hash CHECK (refresh_hash <> '')
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

CREATE TABLE devices (
    user_id uuid NOT NULL REFERENCES users (id),
    platform text NOT NULL,
    push_token text NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, platform),
    CONSTRAINT devices_platform CHECK (platform IN ('ios', 'android')),
    CONSTRAINT devices_push_token CHECK (push_token <> '')
);
