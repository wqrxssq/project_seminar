-- name: GetEntitlement :one
SELECT user_id, plan
FROM entitlements
WHERE user_id = $1;

-- name: UpsertPremium :exec
INSERT INTO entitlements (user_id, plan, updated_at)
VALUES ($1, 'premium', now())
ON CONFLICT (user_id) DO UPDATE
SET plan = 'premium',
    updated_at = now();

-- name: InsertReceipt :exec
INSERT INTO store_receipts (store, receipt, user_id)
VALUES ($1, $2, $3);
