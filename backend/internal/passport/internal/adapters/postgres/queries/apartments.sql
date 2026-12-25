-- name: InsertApartment :exec
INSERT INTO apartments (id, status)
VALUES ($1, $2);

-- name: GetApartment :one
SELECT id, status
FROM apartments
WHERE id = $1;

-- name: ActivateApartment :execrows
UPDATE apartments
SET status = 'active'
WHERE id = $1 AND status IN ('provisioning', 'active');

-- name: DeleteProvisioningApartment :exec
DELETE FROM apartments
WHERE id = $1 AND status = 'provisioning';

-- name: ListActiveApartmentsByIDs :many
SELECT id, status
FROM apartments
WHERE id = ANY($1::uuid[]) AND status = 'active';

-- name: ListActiveApartmentIDs :many
SELECT id
FROM apartments
WHERE status = 'active'
ORDER BY id;
