-- name: InsertEntry :exec
INSERT INTO history_entries (id, apartment_id, kind, at, text, source_key)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (apartment_id, source_key) DO NOTHING;

-- name: ListEntries :many
SELECT id, apartment_id, kind, at, text, source_key
FROM history_entries
WHERE apartment_id = $1
ORDER BY at DESC, id DESC;
