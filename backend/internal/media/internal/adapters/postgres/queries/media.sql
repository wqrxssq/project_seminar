-- name: InsertObject :exec
INSERT INTO objects (
    id, apartment_id, purpose, object_key, content_type, declared_size, status
) VALUES ($1, $2, $3, $4, $5, $6, 'reserved');

-- name: GetObject :one
SELECT id, apartment_id, purpose, object_key, content_type, declared_size,
       actual_size, sha256, status, reject_reason
FROM objects
WHERE id = $1;

-- name: MarkCommitted :execrows
UPDATE objects
SET status = 'committed',
    object_key = $2,
    actual_size = $3,
    sha256 = $4,
    reject_reason = ''
WHERE id = $1 AND status = 'reserved';

-- name: MarkRejected :exec
UPDATE objects
SET status = 'rejected',
    reject_reason = $2
WHERE id = $1 AND status = 'reserved';
