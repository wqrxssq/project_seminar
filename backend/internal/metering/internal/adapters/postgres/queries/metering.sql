-- name: InsertMeter :exec
INSERT INTO meters (id, apartment_id, kind, name)
VALUES ($1, $2, $3, $4);

-- name: ListMeters :many
SELECT id, apartment_id, kind, name
FROM meters
WHERE apartment_id = $1
ORDER BY created_at, id;

-- name: GetMeter :one
SELECT id, apartment_id, kind, name
FROM meters
WHERE id = $1 AND apartment_id = $2;

-- name: ListReadings :many
SELECT meter_id, month, value, read_on, photo_object_id
FROM readings
WHERE meter_id = $1
ORDER BY month;

-- name: GetReading :one
SELECT meter_id, month, value, read_on, photo_object_id
FROM readings
WHERE meter_id = $1 AND month = $2;

-- name: UpsertReading :exec
INSERT INTO readings (meter_id, month, value, read_on, photo_object_id, committed_at)
VALUES ($1, $2, $3, $4, $5, now())
ON CONFLICT (meter_id, month) DO UPDATE
SET value = EXCLUDED.value,
    read_on = EXCLUDED.read_on,
    photo_object_id = EXCLUDED.photo_object_id,
    committed_at = now();

-- name: UpsertUpload :exec
INSERT INTO reading_uploads (meter_id, month, value, read_on, photo_object_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (meter_id, month) DO UPDATE
SET value = EXCLUDED.value,
    read_on = EXCLUDED.read_on,
    photo_object_id = EXCLUDED.photo_object_id,
    created_at = now();

-- name: GetUploadByObject :one
SELECT meter_id, month, value, read_on, photo_object_id
FROM reading_uploads
WHERE photo_object_id = $1;

-- name: DeleteUpload :exec
DELETE FROM reading_uploads
WHERE meter_id = $1 AND month = $2;

-- name: DeleteUploadByObject :exec
DELETE FROM reading_uploads
WHERE photo_object_id = $1;
