-- name: GetEntitlement :one
SELECT user_id, plan, expires_at
FROM entitlements
WHERE user_id = $1;

-- name: UpsertPremium :exec
INSERT INTO entitlements (user_id, plan, expires_at, updated_at)
VALUES ($1, 'premium', $2, now())
ON CONFLICT (user_id) DO UPDATE
SET plan = 'premium',
    expires_at = EXCLUDED.expires_at,
    updated_at = now();

-- name: RevokePremium :exec
UPDATE entitlements
SET plan = 'base',
    expires_at = NULL,
    updated_at = now()
WHERE user_id = $1;

-- name: InsertReceipt :exec
INSERT INTO store_receipts (store, receipt, user_id)
VALUES ($1, $2, $3);

-- name: GetReceiptUser :one
SELECT user_id
FROM store_receipts
WHERE store = $1 AND receipt = $2;

-- name: InsertNotification :execrows
INSERT INTO store_notifications (store, notification_id)
VALUES ($1, $2)
ON CONFLICT (store, notification_id) DO NOTHING;

-- name: ExpireEntitlement :exec
UPDATE entitlements
SET expires_at = $2,
    updated_at = now()
WHERE user_id = $1 AND plan = 'premium';
