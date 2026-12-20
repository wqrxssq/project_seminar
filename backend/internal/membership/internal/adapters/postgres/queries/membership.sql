-- name: UpsertUserSlot :exec
INSERT INTO user_slots (user_id)
VALUES ($1)
ON CONFLICT (user_id) DO NOTHING;

-- name: LockUserSlot :one
SELECT user_id
FROM user_slots
WHERE user_id = $1
FOR UPDATE;

-- name: GetMembership :one
SELECT apartment_id, user_id, side, role, is_owner
FROM memberships
WHERE apartment_id = $1 AND user_id = $2;

-- name: CountUserApartments :one
SELECT count(*)::int
FROM memberships
WHERE user_id = $1;

-- name: InsertSide :exec
INSERT INTO sides (apartment_id, side)
VALUES ($1, $2)
ON CONFLICT (apartment_id, side) DO NOTHING;

-- name: InsertMembership :exec
INSERT INTO memberships (apartment_id, user_id, side, role, is_owner)
VALUES ($1, $2, $3, $4, $5);

-- name: ListMembershipsByUser :many
SELECT apartment_id, user_id, side, role, is_owner
FROM memberships
WHERE user_id = $1
ORDER BY created_at, apartment_id;

-- name: ListMembershipsByApartment :many
SELECT apartment_id, user_id, side, role, is_owner
FROM memberships
WHERE apartment_id = $1
ORDER BY created_at, user_id;
