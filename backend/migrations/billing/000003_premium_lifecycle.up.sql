-- Monthly Premium lifetime and store notification idempotency (FR-19).
ALTER TABLE entitlements
    ADD COLUMN expires_at timestamptz;

-- Existing Premium rows were perpetual; give them one month from the last grant.
UPDATE entitlements
SET expires_at = updated_at + interval '1 month'
WHERE plan = 'premium' AND expires_at IS NULL;

ALTER TABLE entitlements
    ADD CONSTRAINT entitlements_expiry CHECK (
        (plan = 'base' AND expires_at IS NULL)
        OR (plan = 'premium' AND expires_at IS NOT NULL)
    );

CREATE TABLE store_notifications (
    store text NOT NULL,
    notification_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (store, notification_id),
    CONSTRAINT store_notifications_store CHECK (store IN ('app_store', 'google_play')),
    CONSTRAINT store_notifications_id CHECK (notification_id <> '')
);
