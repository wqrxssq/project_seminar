DROP TABLE IF EXISTS store_notifications;

ALTER TABLE entitlements
    DROP CONSTRAINT IF EXISTS entitlements_expiry;

ALTER TABLE entitlements
    DROP COLUMN IF EXISTS expires_at;
