-- name: ListLeaderboard :many
SELECT
  u.id,
  split_part(u.email, '@', 1) AS handle,
  u.avatar_emoji,
  u.coins_balance,
  u.streak,
  COUNT(ub.id) AS badges_count
FROM users u
LEFT JOIN user_badges ub ON ub.user_id = u.id
GROUP BY u.id
ORDER BY u.coins_balance DESC, u.streak DESC, badges_count DESC
LIMIT $1 OFFSET $2;
