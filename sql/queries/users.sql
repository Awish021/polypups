-- name: CreateUser :one
INSERT INTO users (group_id, email, password_hash, role, avatar_emoji, coins_balance, streak)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at;

-- name: GetUserByEmail :one
SELECT id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at
FROM users
WHERE email = $1
LIMIT 1;

-- name: GetUserByID :one
SELECT id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at
FROM users
WHERE id = $1
LIMIT 1;

-- name: ListUsers :many
SELECT id, group_id, email, role, avatar_emoji, coins_balance, streak, created_at
FROM users
ORDER BY created_at DESC;

-- name: DeleteUser :one
DELETE FROM users
WHERE id = $1
RETURNING id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at;

-- name: AddUserCoins :one
UPDATE users
SET coins_balance = coins_balance + $2
WHERE id = $1
RETURNING id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at;

-- name: SetUserStreak :one
UPDATE users
SET streak = $2
WHERE id = $1
RETURNING id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at;

-- name: IncrementUserStreak :one
UPDATE users
SET streak = streak + 1
WHERE id = $1
RETURNING id, group_id, email, password_hash, role, avatar_emoji, coins_balance, streak, created_at;
