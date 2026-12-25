-- name: GetPayment :one
SELECT apartment_id, month, status, receipt_object_id, confirmed_at
FROM payments
WHERE apartment_id = $1 AND month = $2;

-- name: UpsertPayment :exec
INSERT INTO payments (apartment_id, month, status, receipt_object_id, confirmed_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (apartment_id, month) DO UPDATE
SET status = EXCLUDED.status,
    receipt_object_id = EXCLUDED.receipt_object_id,
    confirmed_at = EXCLUDED.confirmed_at;

-- name: UpsertUpload :exec
INSERT INTO payment_uploads (apartment_id, month, object_id)
VALUES ($1, $2, $3)
ON CONFLICT (apartment_id, month) DO UPDATE
SET object_id = EXCLUDED.object_id;

-- name: GetUploadByObject :one
SELECT apartment_id, month, object_id
FROM payment_uploads
WHERE object_id = $1;

-- name: DeleteUploadByObject :exec
DELETE FROM payment_uploads
WHERE object_id = $1;
