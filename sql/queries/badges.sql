-- name: CreateBadge :one
INSERT INTO badges (id, title, description, tier, icon)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET title = EXCLUDED.title, description = EXCLUDED.description, tier = EXCLUDED.tier, icon = EXCLUDED.icon
RETURNING id, title, description, tier, icon;

-- name: GetUserBadges :many
SELECT id, badge_id, user_id, awarded_at
FROM user_badges
WHERE user_id = $1
ORDER BY awarded_at DESC;

-- name: CreateUserBadge :one
INSERT INTO user_badges (user_id, badge_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING
RETURNING id, user_id, badge_id, awarded_at;
