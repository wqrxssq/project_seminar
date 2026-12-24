-- name: GetUserByPhone :one
SELECT id, phone, created_at
FROM users
WHERE phone = $1;

-- name: GetUserByID :one
SELECT id, phone, created_at
FROM users
WHERE id = $1;

-- name: InsertUser :one
INSERT INTO users (phone)
VALUES ($1)
ON CONFLICT (phone) DO UPDATE SET phone = users.phone
RETURNING id, phone, created_at;

-- name: GetSignInCode :one
SELECT phone, code_hash, expires_at, attempts, sent_at, consumed_at, send_count, window_started_at
FROM sign_in_codes
WHERE phone = $1;

-- name: GetSignInCodeForUpdate :one
SELECT phone, code_hash, expires_at, attempts, sent_at, consumed_at, send_count, window_started_at
FROM sign_in_codes
WHERE phone = $1
FOR UPDATE;

-- name: UpsertSignInCode :exec
INSERT INTO sign_in_codes (
    phone, code_hash, expires_at, attempts, sent_at, consumed_at, send_count, window_started_at
) VALUES (
    $1, $2, $3, 0, $4, NULL, $5, $6
)
ON CONFLICT (phone) DO UPDATE SET
    code_hash = EXCLUDED.code_hash,
    expires_at = EXCLUDED.expires_at,
    attempts = 0,
    sent_at = EXCLUDED.sent_at,
    consumed_at = NULL,
    send_count = EXCLUDED.send_count,
    window_started_at = EXCLUDED.window_started_at;

-- name: IncrementSignInAttempts :one
UPDATE sign_in_codes
SET attempts = attempts + 1
WHERE phone = $1 AND attempts < 5
RETURNING attempts;

-- name: ConsumeSignInCode :execrows
UPDATE sign_in_codes
SET consumed_at = $2
WHERE phone = $1 AND consumed_at IS NULL;

-- name: InsertSession :one
INSERT INTO sessions (user_id, refresh_hash, expires_at)
VALUES ($1, $2, $3)
RETURNING id, user_id, refresh_hash, prev_refresh_hash, expires_at, revoked_at, created_at;

-- name: GetSessionByRefreshHash :one
SELECT id, user_id, refresh_hash, prev_refresh_hash, expires_at, revoked_at, created_at
FROM sessions
WHERE refresh_hash = $1;

-- name: GetSessionByRefreshHashForUpdate :one
SELECT id, user_id, refresh_hash, prev_refresh_hash, expires_at, revoked_at, created_at
FROM sessions
WHERE refresh_hash = $1
FOR UPDATE;

-- name: GetSessionByPrevRefreshHash :one
SELECT id, user_id, refresh_hash, prev_refresh_hash, expires_at, revoked_at, created_at
FROM sessions
WHERE prev_refresh_hash = $1;

-- name: GetSessionByID :one
SELECT id, user_id, refresh_hash, prev_refresh_hash, expires_at, revoked_at, created_at
FROM sessions
WHERE id = $1;

-- name: RotateSessionRefresh :execrows
UPDATE sessions
SET prev_refresh_hash = refresh_hash,
    refresh_hash = $2,
    expires_at = $3
WHERE id = $1 AND revoked_at IS NULL AND refresh_hash = $4;

-- name: RevokeSession :execrows
UPDATE sessions
SET revoked_at = $2
WHERE id = $1 AND user_id = $3 AND revoked_at IS NULL;

-- name: UpsertDevice :exec
INSERT INTO devices (user_id, platform, push_token, timezone, updated_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (user_id, platform) DO UPDATE SET
    push_token = EXCLUDED.push_token,
    timezone = EXCLUDED.timezone,
    updated_at = EXCLUDED.updated_at;

-- name: GetDevice :one
SELECT user_id, platform, push_token, timezone, updated_at
FROM devices
WHERE user_id = $1 AND platform = $2;

-- name: ListUserDevices :many
SELECT user_id, platform, push_token, timezone, updated_at
FROM devices
WHERE user_id = $1
ORDER BY updated_at DESC, platform;
