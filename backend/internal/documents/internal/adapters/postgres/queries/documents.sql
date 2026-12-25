-- name: InsertDocument :exec
INSERT INTO documents (
    id, apartment_id, title, type, visibility, expires_on,
    author_user_id, author_role, tenant_generation, object_id, status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11);

-- name: GetDocument :one
SELECT id, apartment_id, title, type, visibility, expires_on,
       author_user_id, author_role, tenant_generation, object_id, status, deleted
FROM documents
WHERE apartment_id = $1 AND id = $2;

-- name: GetDocumentByObject :one
SELECT id, apartment_id, title, type, visibility, expires_on,
       author_user_id, author_role, tenant_generation, object_id, status, deleted
FROM documents
WHERE object_id = $1;

-- name: ListDocuments :many
SELECT id, apartment_id, title, type, visibility, expires_on,
       author_user_id, author_role, tenant_generation, object_id, status, deleted
FROM documents
WHERE apartment_id = $1 AND deleted = false AND status = 'available'
ORDER BY created_at, id;

-- name: MarkAvailable :execrows
UPDATE documents
SET status = 'available'
WHERE object_id = $1 AND deleted = false AND status = 'awaiting_upload';

-- name: DeleteByObject :exec
UPDATE documents
SET deleted = true
WHERE object_id = $1 AND status = 'awaiting_upload';

-- name: MarkDeleted :execrows
UPDATE documents
SET deleted = true
WHERE apartment_id = $1 AND id = $2 AND deleted = false;
