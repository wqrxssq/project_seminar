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

-- name: LockApartmentSides :many
SELECT apartment_id, side
FROM sides
WHERE apartment_id = $1
FOR UPDATE;

-- name: CountSideMembers :one
SELECT count(*)::int
FROM memberships
WHERE apartment_id = $1 AND side = $2;

-- name: UpdateMembershipRole :exec
UPDATE memberships
SET role = $3
WHERE apartment_id = $1 AND user_id = $2;

-- name: ClearOwner :exec
UPDATE memberships
SET is_owner = false
WHERE apartment_id = $1 AND user_id = $2;

-- name: SetOwner :exec
UPDATE memberships
SET is_owner = true
WHERE apartment_id = $1 AND user_id = $2;

-- name: DeleteMembership :execrows
DELETE FROM memberships
WHERE apartment_id = $1 AND user_id = $2;

-- name: InsertInvite :exec
INSERT INTO invites (
    code, apartment_id, kind, invited_role, invited_side, created_by, created_at, expires_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: GetInvite :one
SELECT code, apartment_id, kind, invited_role, invited_side, created_by, created_at, expires_at
FROM invites
WHERE code = $1;

-- name: GetInviteForUpdate :one
SELECT code, apartment_id, kind, invited_role, invited_side, created_by, created_at, expires_at
FROM invites
WHERE code = $1
FOR UPDATE;

-- name: GetSideGeneration :one
SELECT generation
FROM sides
WHERE apartment_id = $1 AND side = $2;

-- name: BumpSideGeneration :execrows
UPDATE sides
SET generation = generation + 1
WHERE apartment_id = $1 AND side = $2;

-- name: DeleteSideMemberships :exec
DELETE FROM memberships
WHERE apartment_id = $1 AND side = $2;

-- name: DeleteInvitesBySide :exec
DELETE FROM invites
WHERE apartment_id = $1 AND invited_side = $2;

-- name: ExpireInvite :execrows
-- Keep expires_at > created_at while moving the window into the past.
UPDATE invites
SET created_at = $2::timestamptz - interval '8 days',
    expires_at = $2
WHERE code = $1;
