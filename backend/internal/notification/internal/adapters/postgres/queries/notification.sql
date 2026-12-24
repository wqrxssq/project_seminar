-- name: GetPreferences :one
SELECT user_id, readings, payments, maintenance, document_deadlines
FROM preferences
WHERE user_id = $1;

-- name: UpsertPreferences :one
INSERT INTO preferences (user_id, readings, payments, maintenance, document_deadlines)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id) DO UPDATE SET
    readings = EXCLUDED.readings,
    payments = EXCLUDED.payments,
    maintenance = EXCLUDED.maintenance,
    document_deadlines = EXCLUDED.document_deadlines
RETURNING user_id, readings, payments, maintenance, document_deadlines;

-- name: InsertDelivery :execrows
INSERT INTO deliveries (user_id, task_id, local_due_day, type, collapse_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, task_id, local_due_day, type) DO NOTHING;

-- name: DeleteDelivery :exec
DELETE FROM deliveries
WHERE user_id = $1 AND task_id = $2 AND local_due_day = $3 AND type = $4;

-- name: ListDeliveries :many
SELECT user_id, task_id, local_due_day, type, collapse_id, delivered_at
FROM deliveries
ORDER BY delivered_at, user_id, task_id;
