-- name: InsertRoom :exec
INSERT INTO rooms (id, apartment_id, name)
VALUES ($1, $2, $3);

-- name: GetRoom :one
SELECT id, apartment_id, name
FROM rooms
WHERE apartment_id = $1 AND id = $2;

-- name: UpdateRoom :execrows
UPDATE rooms
SET name = $3
WHERE apartment_id = $1 AND id = $2;

-- name: ListRooms :many
SELECT id, apartment_id, name
FROM rooms
WHERE apartment_id = $1
ORDER BY created_at, id;

-- name: ListRoomsByApartmentIDs :many
SELECT id, apartment_id, name
FROM rooms
WHERE apartment_id = ANY($1::uuid[])
ORDER BY created_at, id;

-- name: InsertAppliance :exec
INSERT INTO appliances (id, apartment_id, room_id, name)
VALUES ($1, $2, $3, $4);

-- name: GetAppliance :one
SELECT id, apartment_id, room_id, name
FROM appliances
WHERE apartment_id = $1 AND id = $2;

-- name: UpdateAppliance :execrows
UPDATE appliances
SET name = $3, room_id = $4
WHERE apartment_id = $1 AND id = $2;

-- name: ListAppliances :many
SELECT id, apartment_id, room_id, name
FROM appliances
WHERE apartment_id = $1
ORDER BY created_at, id;

-- name: ListAppliancesByApartmentIDs :many
SELECT id, apartment_id, room_id, name
FROM appliances
WHERE apartment_id = ANY($1::uuid[])
ORDER BY created_at, id;
