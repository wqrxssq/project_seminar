-- name: UpsertApartment :exec
INSERT INTO apartments (apartment_id)
VALUES ($1)
ON CONFLICT (apartment_id) DO NOTHING;

-- name: ListApartments :many
SELECT apartment_id FROM apartments;

-- name: UpsertMeter :exec
INSERT INTO meters (meter_id, apartment_id)
VALUES ($1, $2)
ON CONFLICT (meter_id) DO NOTHING;

-- name: ListMeters :many
SELECT meter_id, apartment_id
FROM meters
WHERE apartment_id = $1;

-- name: GetMeter :one
SELECT meter_id, apartment_id
FROM meters
WHERE meter_id = $1;

-- name: UpsertCommittedReading :exec
INSERT INTO committed_readings (meter_id, month)
VALUES ($1, $2)
ON CONFLICT (meter_id, month) DO NOTHING;

-- name: HasCommittedReading :one
SELECT EXISTS(
    SELECT 1 FROM committed_readings WHERE meter_id = $1 AND month = $2
);

-- name: UpsertSettledPayment :exec
INSERT INTO settled_payments (apartment_id, month)
VALUES ($1, $2)
ON CONFLICT (apartment_id, month) DO NOTHING;

-- name: HasSettledPayment :one
SELECT EXISTS(
    SELECT 1 FROM settled_payments WHERE apartment_id = $1 AND month = $2
);

-- name: UpsertDocumentFact :exec
INSERT INTO document_facts (
    document_id, apartment_id, expires_on, visibility, author_user_id, author_role, tenant_generation, deleted
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (document_id) DO UPDATE SET
    apartment_id = EXCLUDED.apartment_id,
    expires_on = EXCLUDED.expires_on,
    visibility = EXCLUDED.visibility,
    author_user_id = EXCLUDED.author_user_id,
    author_role = EXCLUDED.author_role,
    tenant_generation = EXCLUDED.tenant_generation,
    deleted = EXCLUDED.deleted;

-- name: GetDocumentFact :one
SELECT document_id, apartment_id, expires_on, visibility, author_user_id, author_role, tenant_generation, deleted
FROM document_facts
WHERE document_id = $1;

-- name: InsertTask :exec
INSERT INTO tasks (id, apartment_id, kind, status, month, due_on, meter_id, document_id, title)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: GetTask :one
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE id = $1;

-- name: GetReadingTask :one
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE apartment_id = $1 AND meter_id = $2 AND month = $3 AND kind = 'reading';

-- name: GetPaymentTask :one
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE apartment_id = $1 AND month = $2 AND kind = 'payment';

-- name: GetDocumentTask :one
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE document_id = $1 AND kind = 'document';

-- name: ListMonthTasks :many
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE apartment_id = $1 AND kind <> 'document' AND (month = $2 OR (kind = 'maintenance' AND to_char(due_on, 'YYYY-MM') = $2))
ORDER BY due_on, kind, id;

-- name: CloseTask :exec
UPDATE tasks SET status = 'closed' WHERE id = $1;

-- name: RescheduleDocumentTask :exec
UPDATE tasks
SET status = 'open', month = $2, due_on = $3
WHERE id = $1 AND kind = 'document';

-- name: ListOpenDueTasks :many
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE status = 'open' AND due_on >= $1 AND due_on <= $2
ORDER BY due_on, id;

-- name: ListOpenReadingTasks :many
SELECT id, apartment_id, kind, status, month, due_on, meter_id, document_id, title
FROM tasks
WHERE kind = 'reading' AND status = 'open';
